from __future__ import annotations

from pathlib import Path
import tempfile
import unittest

from tools.upstream.model import Item, Plan
from tools.upstream.sync import SyncError, apply_plan


class ApplyTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)

    def tearDown(self) -> None:
        self.temp.cleanup()

    def plan(self) -> tuple[Plan, dict[str, bytes | None]]:
        items = [
            Item("fixture", "added", "a.txt", "local/a.txt", "exact", "add"),
            Item("fixture", "added", "b.txt", "local/b.txt", "exact", "add"),
        ]
        return Plan(items=items), {"local/a.txt": b"a", "local/b.txt": b"b"}

    def test_dry_run_writes_nothing(self) -> None:
        plan, changes = self.plan()
        result = apply_plan(plan, changes, self.root, dry_run=True)
        self.assertEqual(sorted(result.written), ["local/a.txt", "local/b.txt"])
        self.assertFalse((self.root / "local").exists())

    def test_failed_write_restores_previous_state(self) -> None:
        plan, changes = self.plan()
        calls = 0

        def writer(path: Path, data: bytes | None) -> None:
            nonlocal calls
            calls += 1
            if calls == 2:
                raise OSError("injected failure")
            path.parent.mkdir(parents=True, exist_ok=True)
            if data is None:
                path.unlink(missing_ok=True)
            else:
                path.write_bytes(data)

        with self.assertRaises(SyncError):
            apply_plan(plan, changes, self.root, writer=writer)
        self.assertFalse((self.root / "local/a.txt").exists())
        self.assertFalse((self.root / "local/b.txt").exists())

    def test_interrupt_rolls_back_written_files(self) -> None:
        plan, changes = self.plan()
        calls = 0

        def writer(path: Path, data: bytes | None) -> None:
            nonlocal calls
            calls += 1
            if calls == 2:
                raise KeyboardInterrupt
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data or b"")

        with self.assertRaises(KeyboardInterrupt):
            apply_plan(plan, changes, self.root, writer=writer)
        self.assertFalse((self.root / "local/a.txt").exists())
        self.assertFalse((self.root / "local/b.txt").exists())

    def test_removed_files_are_backed_up(self) -> None:
        target = self.root / "local/old.txt"
        target.parent.mkdir(parents=True)
        target.write_text("old", encoding="utf-8")
        plan = Plan(items=[Item("fixture", "removed", "old.txt", "local/old.txt", "exact", "remove")])
        result = apply_plan(plan, {"local/old.txt": None}, self.root)
        self.assertEqual(result.removed, ["local/old.txt"])
        self.assertFalse(target.exists())
        backups = list((self.root / ".starter-cache/upstream/backups").rglob("local/old.txt"))
        self.assertEqual(len(backups), 1)
        self.assertEqual(backups[0].read_text(encoding="utf-8"), "old")


if __name__ == "__main__":
    unittest.main()
