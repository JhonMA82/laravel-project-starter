from __future__ import annotations

from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from tests.upstream.helpers import ROOT


class GeneratedAppExclusionTests(unittest.TestCase):
    def test_generated_application_has_no_upstream_subsystem(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            target = Path(temporary) / "app"
            completed = subprocess.run(
                [
                    sys.executable,
                    "starter.py",
                    "new",
                    "Exclusion Probe",
                    "--identifier",
                    "exclusion-probe",
                    "--profile",
                    "admin",
                    "--database",
                    "sqlite",
                    "--no-customers",
                    "--target",
                    str(target),
                ],
                cwd=ROOT,
                capture_output=True,
                text=True,
                check=False,
            )
            self.assertEqual(completed.returncode, 0, completed.stderr)
            self.assertFalse((target / "upstream").exists())
            self.assertFalse((target / "tools" / "upstream").exists())
            self.assertFalse((target / "tools" / "upstream.py").exists())
            upstream_workflows = sorted((target / ".github" / "workflows").glob("upstream-*.yml"))
            self.assertEqual(upstream_workflows, [])
            help_result = subprocess.run(
                [sys.executable, "tools/starter.py", "--help"],
                cwd=target,
                capture_output=True,
                text=True,
                check=False,
            )
            self.assertEqual(help_result.returncode, 0, help_result.stderr)
            self.assertNotIn("upstream", help_result.stdout.lower())


if __name__ == "__main__":
    unittest.main()
