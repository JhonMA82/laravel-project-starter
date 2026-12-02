from __future__ import annotations

import unittest

from tests.upstream.helpers import ROOT
from tools.upstream.config import load_lock, load_mappings, load_policies, load_sources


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
