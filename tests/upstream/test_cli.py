from __future__ import annotations

import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from tests.upstream.helpers import ROOT, commit, lock_block, make_repo, write_manifests


class CliTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        write_manifests(
            self.root,
            '''
[[source]]
id = "reference"
category = "C"
kind = "reference"
version = "1.0.0"
license = "MIT"
note = "catalogue reference"
''',
            lock=lock_block("reference", "", "1.0.0"),
        )

    def tearDown(self) -> None:
        self.temp.cleanup()

    def run_cli(self, *args: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [sys.executable, "starter.py", "upstream", *args, "--root", str(self.root)],
            cwd=ROOT,
            capture_output=True,
            text=True,
            check=False,
        )

    def test_status_json(self) -> None:
        completed = self.run_cli("status", "--json")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        payload = json.loads(completed.stdout)
        source = payload["sources"][0]
        self.assertEqual(source["id"], "reference")
        self.assertEqual(source["locked"], "1.0.0")
        self.assertEqual(source["current"], "1.0.0")
        self.assertEqual(source["recorded_at"], "2026-12-01T00:00:00Z")
        self.assertIn("checked_at", source)
        self.assertIn("license_changed", source)

    def test_report_offline_json(self) -> None:
        completed = self.run_cli("report", "--offline", "--json")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        payload = json.loads(completed.stdout)
        self.assertEqual(payload["sources"][0]["status"], "locked")
        self.assertIn("plan", payload)

    def test_plan_with_reference_does_not_block(self) -> None:
        completed = self.run_cli("plan", "--json")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        payload = json.loads(completed.stdout)
        self.assertEqual(payload["plan"]["reference"][0]["source"], "reference")
        self.assertEqual(payload["plan"]["blocked"], [])
        self.assertEqual(payload["plan"]["safe"], [])

    def sync_fixture(self) -> tuple[Path, str, str]:
        root = Path(tempfile.mkdtemp())
        self.addCleanup(lambda: __import__("shutil").rmtree(root, ignore_errors=True))
        repo, first = make_repo(root, {"item.txt": "one\n"})
        (root / "local").mkdir(parents=True)
        (root / "local/item.txt").write_text("one\n", encoding="utf-8")
        sources = f'''
[[source]]
id = "fixture"
category = "B"
kind = "git"
repo = "{repo.as_posix()}"
track = "branch"
ref = "main"
fetch = "main"
license = "MIT"
'''
        mappings = '''
[[mapping]]
source = "fixture"
upstream = "item.txt"
local = "local/item.txt"
kind = "exact"
'''
        write_manifests(root, sources, mappings, lock_block("fixture", first))
        second = commit(repo, {"item.txt": "two\n"}, "update")
        return root, first, second

    def test_sync_apply_writes_and_advances_lock(self) -> None:
        from contextlib import redirect_stdout
        import io
        from tools.upstream.cli import main

        root, first, second = self.sync_fixture()
        output = io.StringIO()
        with redirect_stdout(output):
            code = main(["sync", "--apply", "--target", second, "--root", str(root)])
        self.assertEqual(code, 0, output.getvalue())
        self.assertEqual((root / "local/item.txt").read_text(), "two\n")
        self.assertIn(f'resolved = "{second}"', (root / "upstream/upstream.lock").read_text())

    def test_sync_dry_run_does_not_write(self) -> None:
        from contextlib import redirect_stdout
        import io
        from tools.upstream.cli import main

        root, first, second = self.sync_fixture()
        output = io.StringIO()
        with redirect_stdout(output):
            code = main(["sync", "--dry-run", "--target", second, "--root", str(root)])
        self.assertEqual(code, 0, output.getvalue())
        self.assertEqual((root / "local/item.txt").read_text(), "one\n")
        self.assertIn(f'resolved = "{first}"', (root / "upstream/upstream.lock").read_text())

    def test_unmatched_verify_group_fails(self) -> None:
        from contextlib import redirect_stderr, redirect_stdout
        import io
        from tools.upstream.cli import main

        with redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()):
            self.assertEqual(main(["verify", "--group", "nope", "--root", str(self.root)]), 2)

    def test_sync_rejects_apply_and_dry_run_together(self) -> None:
        from contextlib import redirect_stderr, redirect_stdout
        import io
        from tools.upstream.cli import main

        with redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit):
                main(["sync", "--apply", "--dry-run", "--root", str(self.root)])

    def test_verify_exit_code_is_not_swallowed(self) -> None:
        from contextlib import redirect_stderr, redirect_stdout
        import io
        from tools.upstream.cli import main

        (self.root / "upstream/policies.toml").write_text(
            '[[verify]]\nname = "fails"\ngroup = "tests"\ncommand = ["python3", "-c", "raise SystemExit(7)"]\ncwd = "."\n',
            encoding="utf-8",
        )
        with redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()):
            self.assertEqual(main(["verify", "--root", str(self.root)]), 1)


if __name__ == "__main__":
    unittest.main()
