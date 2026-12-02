from __future__ import annotations

from hashlib import sha256
from pathlib import Path
import tempfile
import unittest

from tests.upstream.helpers import commit, local_file, lock_block, make_repo, write_manifests
from tools.upstream.model import Plan
from tools.upstream.report import render_json, render_markdown
from tools.upstream.service import UpstreamRepository
from tools.upstream.sync import apply_plan


def source_block(repo: Path, track: str = "branch", ref: str = "main") -> str:
    return f'''
[[source]]
id = "fixture"
category = "B"
kind = "git"
repo = "{repo.as_posix()}"
track = "{track}"
ref = "{ref}"
fetch = "main"
license = "MIT"
license_path = "LICENSE"
strategy = "three-way"
'''


MAPPINGS = '''
[[mapping]]
source = "fixture"
upstream = "LICENSE"
local = "LICENSE"
kind = "license"

[[mapping]]
source = "fixture"
upstream = "item.txt"
local = "local/item.txt"
kind = "exact"
'''


class ServiceTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory()
        self.base = Path(self.temp.name)
        self.repo, self.commit1 = make_repo(self.base, {"item.txt": "one\n", "LICENSE": "MIT\n"})
        self.root = self.base / "root"
        (self.root / "upstream").mkdir(parents=True)
        local_file(self.root, "local/item.txt", "one\n")
        local_file(self.root, "LICENSE", "MIT\n")

    def tearDown(self) -> None:
        self.temp.cleanup()

    def manifests(self, track: str = "branch", ref: str = "main", lock_resolved: str | None = None) -> None:
        write_manifests(
            self.root,
            source_block(self.repo, track, ref),
            MAPPINGS,
            lock_block("fixture", lock_resolved or self.commit1),
        )

    def test_status_and_check_detect_update(self) -> None:
        self.manifests()
        repository = UpstreamRepository(self.root)
        state = repository.status(["fixture"])[0]
        self.assertEqual(state.status, "locked")
        self.assertEqual(repository.check(["fixture"])[0].status, "unchanged")

        commit(self.repo, {"item.txt": "two\n"}, "update")
        self.assertEqual(repository.check(["fixture"])[0].status, "update")

    def test_plan_sync_apply_and_idempotency(self) -> None:
        self.manifests()
        target = commit(self.repo, {"item.txt": "two\n"}, "update")
        repository = UpstreamRepository(self.root)
        resolution = repository.plan(["fixture"], target_override=target)
        statuses = {item.local_path: item.status for item in resolution.plan.items}
        self.assertEqual(statuses["local/item.txt"], "modified")
        self.assertIn("local/item.txt", {item.local_path for item in resolution.plan.grouped()["safe"]})

        result = apply_plan(resolution.plan, resolution.changes, self.root, dry_run=True)
        self.assertEqual((self.root / "local/item.txt").read_text(), "one\n")
        self.assertFalse(result.written == [])

        result = apply_plan(resolution.plan, resolution.changes, self.root)
        self.assertEqual((self.root / "local/item.txt").read_text(), "two\n")
        self.assertTrue(repository.advance_lock(resolution))
        entry = repository.lock.sources["fixture"]
        self.assertEqual(entry.resolved, target)
        self.assertEqual(entry.ref, "main")
        self.assertEqual(len(entry.license_sha256), 64)
        self.assertTrue(entry.recorded_at)
        self.assertTrue(entry.checked_at)

        lock_bytes = (self.root / "upstream/upstream.lock").read_bytes()
        second = UpstreamRepository(self.root)
        again = second.plan(["fixture"], target_override=target)
        self.assertFalse(any(item.writable for item in again.plan.items))
        self.assertFalse(again.changes)
        self.assertFalse(second.advance_lock(again))
        self.assertEqual((self.root / "upstream/upstream.lock").read_bytes(), lock_bytes)

    def test_conflict_preserves_local_file_and_lock(self) -> None:
        self.manifests()
        local_file(self.root, "local/item.txt", "adapted\n")
        target = commit(self.repo, {"item.txt": "two\n"}, "update")
        repository = UpstreamRepository(self.root)
        resolution = repository.plan(["fixture"], target_override=target)
        self.assertEqual(resolution.plan.conflicts[0].local_path, "local/item.txt")
        apply_plan(resolution.plan, resolution.changes, self.root)
        self.assertFalse(repository.advance_lock(resolution))
        self.assertEqual((self.root / "local/item.txt").read_text(), "adapted\n")
        self.assertEqual(UpstreamRepository(self.root).lock.sources["fixture"].resolved, self.commit1)

    def test_safe_changes_apply_while_conflict_keeps_lock(self) -> None:
        mappings = MAPPINGS.replace(
            "[[mapping]]\nsource = \"fixture\"\nupstream = \"item.txt\"",
            "[[mapping]]\nsource = \"fixture\"\nupstream = \"other.txt\"\nlocal = \"local/other.txt\"\nkind = \"exact\"\n\n"
            "[[mapping]]\nsource = \"fixture\"\nupstream = \"item.txt\"",
        )
        write_manifests(
            self.root,
            source_block(self.repo),
            mappings,
            lock_block("fixture", self.commit1),
        )
        local_file(self.root, "local/item.txt", "adapted\n")
        target = commit(self.repo, {"item.txt": "two\n", "other.txt": "two\n"}, "update")
        repository = UpstreamRepository(self.root)
        resolution = repository.plan(["fixture"], target_override=target)
        apply_plan(resolution.plan, resolution.changes, self.root)
        self.assertEqual((self.root / "local/other.txt").read_text(), "two\n")
        self.assertEqual((self.root / "local/item.txt").read_text(), "adapted\n")
        self.assertFalse(repository.advance_lock(resolution))
        self.assertEqual(UpstreamRepository(self.root).lock.sources["fixture"].resolved, self.commit1)

    def test_license_change_blocks_sync(self) -> None:
        self.manifests()
        target = commit(self.repo, {"item.txt": "two\n", "LICENSE": "Proprietary\n"}, "license")
        repository = UpstreamRepository(self.root)
        resolution = repository.plan(["fixture"], target_override=target)
        self.assertTrue(resolution.plan.blocked)
        self.assertTrue(resolution.states["fixture"].license_changed)
        apply_plan(resolution.plan, resolution.changes, self.root)
        self.assertEqual((self.root / "local/item.txt").read_text(), "one\n")
        self.assertFalse(repository.advance_lock(resolution))

    def test_network_error_is_reported_not_raised(self) -> None:
        missing = self.base / "missing"
        write_manifests(self.root, source_block(missing), MAPPINGS, lock_block("fixture", self.commit1))
        repository = UpstreamRepository(self.root)
        self.assertEqual(repository.check(["fixture"])[0].status, "error")
        resolution = repository.plan(["fixture"])
        self.assertTrue(resolution.plan.blocked)
        self.assertIn("cannot reach", resolution.plan.blocked[0].reason)

    def test_compatible_constraint_is_not_blocked(self) -> None:
        sources = f'''
[[source]]
id = "fixture"
category = "B"
kind = "git"
repo = "{self.repo.as_posix()}"
track = "commit"
ref = "{self.commit1}"
fetch = "main"
license = "MIT"
compatible_with = ">=0.1.0"

[[source]]
id = "laravel-framework"
category = "A"
kind = "crate"
package = "laravel-rust"
version = "0.1.4"
track = "version"
license = "MIT"
'''
        write_manifests(
            self.root,
            sources,
            MAPPINGS,
            lock_block("fixture", self.commit1) + "\n\n" + lock_block("laravel-framework", "", "0.1.4"),
        )
        repository = UpstreamRepository(self.root)
        resolution = repository.plan(["fixture"])
        self.assertFalse(resolution.plan.blocked)

    def test_incompatible_dependency_is_blocked(self) -> None:
        sources = f'''
[[source]]
id = "fixture"
category = "B"
kind = "git"
repo = "{self.repo.as_posix()}"
track = "commit"
ref = "{self.commit1}"
fetch = "main"
license = "MIT"
license_path = "LICENSE"
compatible_with = "=0.1.0"

[[source]]
id = "laravel-framework"
category = "A"
kind = "crate"
package = "laravel-rust"
version = "0.1.4"
track = "version"
license = "MIT"
'''
        write_manifests(
            self.root,
            sources,
            MAPPINGS,
            lock_block("fixture", self.commit1) + "\n\n" + lock_block("laravel-framework", "", "0.1.4"),
        )
        repository = UpstreamRepository(self.root)
        resolution = repository.plan(["fixture"])
        self.assertTrue(resolution.plan.blocked)
        self.assertIn("requires Laravel Rust", resolution.plan.blocked[0].reason)

    def test_report_renders_both_formats_and_verification(self) -> None:
        self.manifests()
        repository = UpstreamRepository(self.root)
        states = repository.status(["fixture"])
        resolution = repository.plan(["fixture"], target_override=self.commit1)
        verification = [{"name": "ok", "command": ["true"], "returncode": 0, "output": ""}]
        markdown = render_markdown(states, resolution, verification)
        payload = render_json(states, resolution, verification)
        self.assertIn("# Upstream report", markdown)
        self.assertIn("## Verification", markdown)
        self.assertEqual(payload["sources"][0]["id"], "fixture")
        self.assertEqual(payload["verification"][0]["name"], "ok")
        self.assertIn("safe", payload["plan"])

    def test_symlink_local_path_is_a_conflict_and_never_written(self) -> None:
        self.manifests()
        outside = self.base / "outside.txt"
        outside.write_text("outside\n", encoding="utf-8")
        (self.root / "local/item.txt").unlink()
        (self.root / "local/item.txt").symlink_to(outside)
        target = commit(self.repo, {"item.txt": "two\n"}, "update")
        repository = UpstreamRepository(self.root)
        resolution = repository.plan(["fixture"], target_override=target)
        self.assertEqual((self.root / "local/item.txt").is_symlink(), True)
        self.assertEqual(outside.read_text(), "outside\n")
        self.assertTrue(any(item.status == "conflict" for item in resolution.plan.items))
        self.assertNotIn("local/item.txt", resolution.changes)
        apply_plan(resolution.plan, resolution.changes, self.root)
        self.assertEqual(outside.read_text(), "outside\n")

    def test_license_digest_is_recorded(self) -> None:
        self.manifests()
        repository = UpstreamRepository(self.root)
        repository.status(["fixture"])
        state = repository.check(["fixture"])[0]
        self.assertEqual(state.status, "unchanged")
        resolution = repository.plan(["fixture"], target_override=self.commit1)
        self.assertEqual(
            resolution.comparisons["fixture"].license_sha256,
            sha256(b"MIT\n").hexdigest(),
        )


if __name__ == "__main__":
    unittest.main()
