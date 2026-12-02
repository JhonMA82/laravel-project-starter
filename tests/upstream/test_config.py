from __future__ import annotations

import os
from pathlib import Path
import tempfile
import unittest

from tests.upstream.helpers import ROOT
from tools.upstream.config import ConfigError, load_lock, load_mappings, load_policies, load_sources, safe_join


class ManifestTests(unittest.TestCase):
    def test_real_manifests_parse_and_cover_sources(self) -> None:
        sources = load_sources(ROOT)
        mappings = load_mappings(ROOT)
        lock = load_lock(ROOT)
        policies = load_policies(ROOT)

        self.assertIn("laravel-skeleton", sources)
        self.assertEqual(sources["laravel-skeleton"].category, "B")
        self.assertEqual(sources["laravel-skeleton"].license, "MIT")
        self.assertEqual(sources["laravel-framework"].category, "A")
        self.assertTrue(policies["sync"]["block_on_license_change"])
        for mapping in mappings:
            self.assertIn(mapping.source, sources)
        self.assertGreaterEqual(len(mappings), 15)
        for source in sources.values():
            if source.kind in {"git", "crate", "npm"}:
                self.assertTrue(source.id in lock.sources, f"{source.id} has no lock entry")
            self.assertTrue(source.license, f"{source.id} declares no license")
            self.assertTrue(source.strategy, f"{source.id} declares no update strategy")

    def test_lock_records_audited_revisions(self) -> None:
        lock = load_lock(ROOT)
        self.assertEqual(lock.sources["laravel-skeleton"].resolved, "af5a71e6cc376e17101377af2498388d3012c1b6")
        self.assertEqual(lock.sources["laravel-framework"].version, "0.1.4")
        self.assertEqual(lock.sources["studio-admin-next"].resolved, "57dba9d48237ea104a929942b98fbe9a199e6cdc")
        self.assertEqual(lock.sources["inertia-react"].version, "3.8.0")
        self.assertEqual(len(lock.sources["laravel-skeleton"].license_sha256), 64)

    def test_invalid_lock_is_an_error_not_an_empty_lock(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / "upstream").mkdir()
            (root / "upstream" / "upstream.lock").write_text("<<<<<<< HEAD\nversion = 1\n", encoding="utf-8")
            with self.assertRaises(ConfigError):
                load_lock(root)

    @unittest.skipIf(os.name == "nt", "symlink creation needs extra privileges on Windows")
    def test_safe_join_rejects_symlink_components(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            outside = root.parent / (root.name + "-outside")
            outside.mkdir()
            (root / "linked").symlink_to(outside, target_is_directory=True)
            with self.assertRaises(ConfigError):
                safe_join(root, "linked/item.txt")
            (root / "linked").unlink()
            (root / "file.txt").write_text("outside", encoding="utf-8")
            (root / "file-link.txt").symlink_to(root / "file.txt")
            with self.assertRaises(ConfigError):
                safe_join(root, "file-link.txt")
            outside.rmdir()

    def test_generator_template_has_no_upstream_command(self) -> None:
        import subprocess
        import sys

        completed = subprocess.run(
            [sys.executable, "templates/base/tools/starter.py", "--help"],
            cwd=ROOT,
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(completed.returncode, 0, completed.stderr)
        self.assertNotIn("upstream", completed.stdout.lower())
        self.assertFalse((ROOT / "templates" / "base" / "upstream").exists())
        self.assertFalse((ROOT / "templates" / "base" / "tools" / "upstream").exists())


if __name__ == "__main__":
    unittest.main()
