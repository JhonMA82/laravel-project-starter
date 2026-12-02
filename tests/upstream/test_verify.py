from __future__ import annotations

from pathlib import Path
import tempfile
import unittest

from tools.upstream.verify import run_verify


class VerifyTests(unittest.TestCase):
    def test_pass_and_fail_are_reported(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            policies = {
                "verify": [
                    {"name": "pass", "command": ["python3", "-c", "print('ok')"], "cwd": "."},
                    {"name": "fail", "command": ["python3", "-c", "raise SystemExit(7)"], "cwd": "."},
                ]
            }
            results = run_verify(root, policies)
            self.assertEqual([result["returncode"] for result in results], [0, 7])
            self.assertIn("ok", results[0]["output"])

    def test_missing_command_is_a_failure(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            results = run_verify(Path(temporary), {"verify": [{"name": "missing", "command": ["definitely-not-a-command"]}]})
            self.assertEqual(results[0]["returncode"], 127)

    def test_group_filter(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            policies = {
                "verify": [
                    {"name": "tests", "group": "tests", "command": ["python3", "-c", "pass"]},
                    {"name": "generated", "group": "generated", "command": ["python3", "-c", "pass"]},
                ]
            }
            results = run_verify(Path(temporary), policies, group="tests")
            self.assertEqual([result["name"] for result in results], ["tests"])


if __name__ == "__main__":
    unittest.main()
