from __future__ import annotations

from pathlib import Path
import tempfile
import unittest

from tests.upstream.helpers import make_repo
from tools.upstream.gitrepo import GitCache, GitError
from tools.upstream.model import Source


class GitAdapterTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        self.repo, self.commit = make_repo(self.root, {
            "src/app.rs": "fn main() {}\n",
            "assets/logo.bin": "\u0000\u00ff",
        })
        self.source = Source(
            id="fixture",
            category="B",
            kind="git",
            repo=str(self.repo),
            track="commit",
            ref=self.commit,
            fetch="main",
            license="MIT",
        )

    def tearDown(self) -> None:
        self.temp.cleanup()

    def test_snapshot_is_byte_exact_and_supports_trees(self) -> None:
        cache = GitCache(self.source, self.root)
        files = cache.list_files(self.commit, "src")
        self.assertEqual(files, ["src/app.rs"])
        data = cache.read_files(self.commit, ["src/app.rs", "assets/logo.bin"])
        self.assertEqual(data["src/app.rs"], b"fn main() {}\n")
        self.assertEqual(data["assets/logo.bin"], "\u0000\u00ff".encode())

    def test_file_and_tree_detection(self) -> None:
        cache = GitCache(self.source, self.root)
        self.assertEqual(cache.tree_type(self.commit, "src/app.rs"), "blob")
        self.assertEqual(cache.tree_type(self.commit, "src"), "tree")
        self.assertIsNone(cache.tree_type(self.commit, "missing"))

    def test_missing_commit_is_actionable(self) -> None:
        cache = GitCache(self.source, self.root)
        with self.assertRaises(GitError):
            cache.ensure_commit("0" * 40)


if __name__ == "__main__":
    unittest.main()
