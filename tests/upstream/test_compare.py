from __future__ import annotations

from pathlib import Path
import tempfile
import unittest

from tools.upstream.compare import compare_source
from tools.upstream.model import Mapping, Source


class FakeCache:
    def __init__(self, commits: dict[str, dict[str, bytes]]):
        self.commits = commits

    def ensure_commit(self, commit: str) -> None:
        if commit not in self.commits:
            raise AssertionError(f"missing fixture commit {commit}")

    def list_files(self, commit: str, path: str) -> list[str]:
        files = self.commits[commit]
        if path in files:
            return [path]
        prefix = path.rstrip("/") + "/"
        return sorted(item for item in files if item.startswith(prefix))

    def read_files(self, commit: str, paths) -> dict[str, bytes]:
        files = self.commits[commit]
        return {path: files[path] for path in paths if path in files}


def source(**overrides) -> Source:
    values = {
        "id": "fixture",
        "category": "B",
        "kind": "git",
        "repo": "/tmp/fixture",
        "track": "branch",
        "ref": "main",
        "license": "MIT",
        "license_path": "LICENSE",
    }
    values.update(overrides)
    return Source(**values)


class ComparisonTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)

    def tearDown(self) -> None:
        self.temp.cleanup()

    def compare(self, mapping: Mapping, base: bytes, target: bytes, local: bytes | None):
        (self.root / mapping.local).parent.mkdir(parents=True, exist_ok=True)
        if local is not None:
            (self.root / mapping.local).write_bytes(local)
        cache = FakeCache({
            "A": {mapping.upstream: base},
            "C": {mapping.upstream: target},
        })
        return compare_source(
            source(),
            [mapping],
            cache,
            "A",
            "C",
            self.root,
        )

    def mapping(self, kind: str = "exact") -> Mapping:
        return Mapping("fixture", "item.txt", "local/item.txt", kind)

    def test_unchanged(self) -> None:
        result = self.compare(self.mapping(), b"a", b"a", b"a")
        self.assertEqual(result.items, [])

    def test_local_adaptation_preserved_when_upstream_unchanged(self) -> None:
        result = self.compare(self.mapping(), b"a", b"a", b"adapted")
        self.assertEqual(result.items[0].status, "preserve")

    def test_safe_update_when_local_untouched(self) -> None:
        result = self.compare(self.mapping(), b"a", b"b", b"a")
        self.assertEqual(result.items[0].status, "modified")
        self.assertEqual(result.changes["local/item.txt"], b"b")

    def test_already_current(self) -> None:
        result = self.compare(self.mapping(), b"a", b"b", b"b")
        self.assertEqual(result.items, [])

    def test_adapted_file_is_preserved_for_review(self) -> None:
        result = self.compare(self.mapping("adapted"), b"a", b"b", b"adapted")
        self.assertEqual(result.items[0].status, "adapted")
        self.assertNotIn("local/item.txt", result.changes)

    def test_conflict_when_both_changed(self) -> None:
        result = self.compare(self.mapping(), b"a", b"b", b"other")
        self.assertEqual(result.items[0].status, "conflict")

    def test_removed_upstream(self) -> None:
        (self.root / "local").mkdir(parents=True, exist_ok=True)
        (self.root / "local/item.txt").write_bytes(b"a")
        cache = FakeCache({"A": {"item.txt": b"a"}, "C": {}})
        result = compare_source(source(), [self.mapping()], cache, "A", "C", self.root)
        self.assertEqual(result.items[0].status, "removed")
        self.assertIsNone(result.changes["local/item.txt"])

    def test_added_upstream(self) -> None:
        cache = FakeCache({"A": {}, "C": {"item.txt": b"new"}})
        mapping = Mapping("fixture", "item.txt", "local/item.txt", "exact")
        result = compare_source(source(), [mapping], cache, "A", "C", self.root)
        self.assertEqual(result.items[0].status, "added")
        self.assertEqual(result.changes["local/item.txt"], b"new")

    def test_conflict_on_added_path(self) -> None:
        (self.root / "local").mkdir(parents=True, exist_ok=True)
        (self.root / "local/item.txt").write_bytes(b"mine")
        cache = FakeCache({"A": {}, "C": {"item.txt": b"theirs"}})
        mapping = Mapping("fixture", "item.txt", "local/item.txt", "exact")
        result = compare_source(source(), [mapping], cache, "A", "C", self.root)
        self.assertEqual(result.items[0].status, "conflict")

    def test_license_change_blocks(self) -> None:
        mapping = Mapping("fixture", "LICENSE", "LICENSE", "license")
        (self.root / "LICENSE").write_bytes(b"MIT")
        cache = FakeCache({"A": {"LICENSE": b"MIT"}, "C": {"LICENSE": b"Proprietary"}})
        result = compare_source(source(), [mapping], cache, "A", "C", self.root)
        self.assertEqual(result.items[0].status, "blocked")
        self.assertTrue(result.license_changed)

    def test_own_and_generated_are_never_writable(self) -> None:
        for kind in ("own", "generated"):
            mapping = Mapping("fixture", "item.txt", "local/item.txt", kind)
            result = self.compare(mapping, b"a", b"b", b"a")
            self.assertEqual(result.items[0].status, kind)
            self.assertNotIn("local/item.txt", result.changes)

    def test_tree_mapping_reports_local_extras(self) -> None:
        mapping = Mapping("fixture", "up", "local", "adapted", "tree")
        (self.root / "local").mkdir(parents=True, exist_ok=True)
        (self.root / "local/extra.tsx").write_bytes(b"mine")
        cache = FakeCache({"A": {"up/a.tsx": b"a"}, "C": {"up/a.tsx": b"b"}})
        result = compare_source(source(), [mapping], cache, "A", "C", self.root)
        statuses = {item.local_path: item.status for item in result.items}
        self.assertEqual(statuses["local/extra.tsx"], "own")

    def test_protected_kinds_policy_prevents_adapted_overwrite(self) -> None:
        (self.root / "local").mkdir(parents=True, exist_ok=True)
        (self.root / "local/item.txt").write_bytes(b"a")
        mapping = self.mapping("adapted")
        cache = FakeCache({"A": {"item.txt": b"a"}, "C": {"item.txt": b"b"}})
        result = compare_source(
            source(),
            [mapping],
            cache,
            "A",
            "C",
            self.root,
            protected_kinds={"adapted"},
        )
        self.assertEqual(result.items[0].status, "adapted")
        self.assertNotIn("local/item.txt", result.changes)

    def test_license_policy_can_require_manual_review(self) -> None:
        mapping = Mapping("fixture", "LICENSE", "LICENSE", "license")
        (self.root / "LICENSE").write_bytes(b"MIT")
        cache = FakeCache({"A": {"LICENSE": b"MIT"}, "C": {"LICENSE": b"Proprietary"}})
        result = compare_source(
            source(),
            [mapping],
            cache,
            "A",
            "C",
            self.root,
            block_on_license_change=False,
        )
        self.assertEqual(result.items[0].status, "manual")

    def test_own_items_have_their_own_plan_group(self) -> None:
        from tools.upstream.model import Item, Plan

        plan = Plan(items=[Item("fixture", "own", "up.txt", "local/up.txt", "own", "local file")])
        self.assertEqual(plan.to_dict()["own"][0]["local"], "local/up.txt")

    def test_deleted_local_file_is_not_resurrected(self) -> None:
        result = self.compare(self.mapping(), b"a", b"b", None)
        self.assertEqual(result.items[0].status, "preserve")


if __name__ == "__main__":
    unittest.main()
