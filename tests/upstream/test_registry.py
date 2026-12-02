from __future__ import annotations

import unittest
from unittest.mock import patch

from tools.upstream import registry


class RegistryTests(unittest.TestCase):
    def test_semver_and_constraints(self) -> None:
        self.assertGreater(registry.semver_key("0.1.5"), registry.semver_key("0.1.4"))
        self.assertLess(registry.semver_key("0.1.4-beta"), registry.semver_key("0.1.4"))
        self.assertTrue(registry.satisfies("0.1.4", "=0.1.4"))
        self.assertFalse(registry.satisfies("0.1.4", "=0.1.0"))
        self.assertTrue(registry.satisfies("0.1.4", ">=0.1.0"))
        self.assertFalse(registry.satisfies("0.1.4", "<0.1.0"))

    def test_crate_index_ignores_yanked_and_picks_latest(self) -> None:
        payload = b'{"vers":"0.1.3","yanked":false}\n{"vers":"0.1.4","yanked":false}\n{"vers":"0.2.0","yanked":true}\n'
        with patch("tools.upstream.registry._fetch", return_value=payload):
            self.assertEqual(registry.latest_crate("laravel-rust"), "0.1.4")

    def test_npm_latest_reads_version(self) -> None:
        with patch("tools.upstream.registry._fetch", return_value=b'{"version":"3.11.0"}'):
            self.assertEqual(registry.latest_npm("@inertiajs/react"), "3.11.0")

    def test_registry_error_is_actionable(self) -> None:
        with patch("tools.upstream.registry._fetch", side_effect=registry.RegistryError("offline")):
            with self.assertRaises(registry.RegistryError):
                registry.latest_crate("laravel-rust")


if __name__ == "__main__":
    unittest.main()
