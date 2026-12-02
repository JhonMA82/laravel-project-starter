from __future__ import annotations

import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from tests.upstream.helpers import ROOT, write_manifests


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
        self.assertEqual(payload["sources"][0]["id"], "reference")

    def test_report_offline_json(self) -> None:
        completed = self.run_cli("report", "--offline", "--json")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        payload = json.loads(completed.stdout)
        self.assertEqual(payload["sources"][0]["status"], "untracked")
        self.assertIn("plan", payload)

    def test_plan_with_reference_does_not_block(self) -> None:
        completed = self.run_cli("plan", "--json")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        payload = json.loads(completed.stdout)
        self.assertEqual(payload["plan"]["reference"][0]["source"], "reference")
        self.assertEqual(payload["plan"]["blocked"], [])


if __name__ == "__main__":
    unittest.main()
