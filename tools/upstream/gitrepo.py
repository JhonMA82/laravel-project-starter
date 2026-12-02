"""Read-only git plumbing and a local object cache for upstream sources."""
from __future__ import annotations

from pathlib import Path
import subprocess
from typing import Iterable

from .model import Source

DEFAULT_TIMEOUT = 120


class GitError(RuntimeError):
    """A git operation failed with an actionable message."""


def _run(args: list[str], cwd: Path | None = None, timeout: int = DEFAULT_TIMEOUT) -> subprocess.CompletedProcess[bytes]:
    try:
        return subprocess.run(args, cwd=cwd, capture_output=True, timeout=timeout, check=False)
    except FileNotFoundError as error:
        raise GitError("git is not installed; install Git and retry.") from error
    except subprocess.TimeoutExpired as error:
        raise GitError(f"git command timed out after {timeout}s: {' '.join(args)}") from error


def _ok(args: list[str], cwd: Path | None = None, timeout: int = DEFAULT_TIMEOUT) -> bytes:
    result = _run(args, cwd=cwd, timeout=timeout)
    if result.returncode != 0:
        detail = result.stderr.decode("utf-8", "replace").strip() or result.stdout.decode("utf-8", "replace").strip()
        raise GitError(f"git {' '.join(args)} failed: {detail}")
    return result.stdout


def ls_remote(repo: str, ref: str, track: str, timeout: int = 45) -> str:
    """Return the remote commit for a moving ref without populating the cache."""
    prefix = "refs/heads/" if track == "branch" else "refs/tags/"
    result = _run(["git", "ls-remote", repo, prefix + ref], timeout=timeout)
    if result.returncode != 0:
        detail = result.stderr.decode("utf-8", "replace").strip()
        raise GitError(f"cannot reach {repo} ({detail or 'network error'})")
    for line in result.stdout.decode("utf-8", "replace").splitlines():
        parts = line.split()
        if len(parts) == 2 and parts[1] == prefix + ref:
            return parts[0]
    raise GitError(f"{repo} does not advertise {prefix + ref}")


class GitCache:
    """A bare repository per source, fetched on demand."""

    def __init__(self, source: Source, root: Path):
        self.source = source
        self.directory = root / ".starter-cache" / "upstream" / f"{source.id}.git"

    def _ensure_repo(self) -> None:
        if self.directory.is_dir():
            return
        self.directory.parent.mkdir(parents=True, exist_ok=True)
        _ok(["git", "init", "--bare", "--quiet", str(self.directory)])
        _ok(["git", "-C", str(self.directory), "remote", "add", "origin", self.source.repo])

    def has_commit(self, commit: str) -> bool:
        if not self.directory.is_dir():
            return False
        result = _run(["git", "-C", str(self.directory), "cat-file", "-e", f"{commit}^{{commit}}"])
        return result.returncode == 0

    def fetch(self) -> None:
        self._ensure_repo()
        fetch_ref = self.source.fetch or self.source.ref
        result = _run(
            ["git", "-C", str(self.directory), "fetch", "--depth=1", "--no-tags", "origin", fetch_ref],
            timeout=180,
        )
        if result.returncode != 0:
            detail = result.stderr.decode("utf-8", "replace").strip()
            raise GitError(f"cannot fetch {self.source.id} from {self.source.repo}: {detail}")

    def ensure_commit(self, commit: str) -> None:
        if not commit:
            raise GitError(f"source {self.source.id} has no resolved commit")
        if self.has_commit(commit):
            return
        self._ensure_repo()
        # A lock revision is often an ancestor of the moving ref. Fetch the
        # commit itself first; shallow ref fetches do not contain history.
        attempts = [commit]
        for candidate in (self.source.fetch or self.source.ref, self.source.ref):
            if candidate and candidate not in attempts:
                attempts.append(candidate)
        for candidate in attempts:
            result = _run(
                ["git", "-C", str(self.directory), "fetch", "--depth=1", "--no-tags", "origin", candidate],
                timeout=180,
            )
            if self.has_commit(commit):
                return
        # Last resort for servers that refuse fetch-by-SHA or histories deeper
        # than the shallow window: fetch the tracked ref with full history.
        fetch_ref = self.source.fetch or self.source.ref
        _run(
            ["git", "-C", str(self.directory), "fetch", "--unshallow", "--no-tags", "origin", fetch_ref],
            timeout=600,
        )
        if self.has_commit(commit):
            return
        _run(
            ["git", "-C", str(self.directory), "fetch", "--no-tags", "origin", fetch_ref],
            timeout=600,
        )
        if self.has_commit(commit):
            return
        raise GitError(
            f"source {self.source.id}: commit {commit} is not reachable from "
            f"{self.source.repo} ({fetch_ref})"
        )

    def resolve(self, commit: str) -> str:
        self.ensure_commit(commit)
        output = _ok(["git", "-C", str(self.directory), "rev-parse", f"{commit}^{{commit}}"])
        return output.decode().strip()

    def tree_type(self, commit: str, path: str) -> str | None:
        self.ensure_commit(commit)
        result = _run(["git", "-C", str(self.directory), "cat-file", "-t", f"{commit}:{path}"])
        if result.returncode != 0:
            return None
        return result.stdout.decode().strip()

    def list_files(self, commit: str, path: str) -> list[str]:
        """Files under a blob or tree path at an immutable commit."""
        kind = self.tree_type(commit, path)
        if kind is None:
            return []
        if kind == "blob":
            return [path]
        if kind != "tree":
            return []
        output = _ok(
            ["git", "-C", str(self.directory), "ls-tree", "-r", "-z", "--full-tree", commit, "--", path]
        )
        files: list[str] = []
        for record in output.split(b"\0"):
            if not record:
                continue
            meta, _, name = record.partition(b"\t")
            parts = meta.split()
            if len(parts) >= 3 and parts[1] == b"blob":
                files.append(name.decode("utf-8", "surrogateescape"))
        return files

    def read_files(self, commit: str, paths: Iterable[str], binary: bool = False) -> dict[str, bytes]:
        """Read blobs in one `git cat-file --batch` call; bytes are never decoded."""
        unique = sorted(set(paths))
        if not unique:
            return {}
        self.ensure_commit(commit)
        request = "".join(f"{commit}:{path}\n" for path in unique).encode()
        process = subprocess.Popen(
            ["git", "-C", str(self.directory), "cat-file", "--batch"],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )
        try:
            stdout, stderr = process.communicate(request, timeout=180)
        except subprocess.TimeoutExpired as error:
            process.kill()
            process.communicate()
            raise GitError(f"git cat-file timed out reading {self.source.id}") from error
        if process.returncode != 0:
            raise GitError(
                f"git cat-file failed for {self.source.id}: {stderr.decode('utf-8', 'replace').strip()}"
            )
        return _parse_batch(stdout, unique)


def _parse_batch(output: bytes, requested: list[str]) -> dict[str, bytes]:
    files: dict[str, bytes] = {}
    index = 0
    for path in requested:
        end = output.find(b"\n", index)
        if end == -1:
            raise GitError("truncated git cat-file output")
        header = output[index:end].split()
        index = end + 1
        if not header or header[0] == b"missing":
            raise GitError(f"git object missing for {path}")
        if len(header) < 3 or header[1] != b"blob":
            raise GitError(f"unexpected git object for {path}: {' '.join(part.decode() for part in header)}")
        size = int(header[2])
        files[path] = output[index : index + size]
        index += size + 1  # trailing newline emitted by cat-file --batch
    return files


def check_source(source: Source, timeout: int = 45) -> tuple[str, str]:
    """Return (status, current_ref) for a source without writing anything."""
    if source.kind == "git":
        if source.track == "commit":
            return "pinned", source.ref
        try:
            return "reachable", ls_remote(source.repo, source.ref, source.track, timeout=timeout)
        except GitError as error:
            return "error", str(error)
    if source.kind in {"crate", "npm"}:
        return "version", source.version
    return "reference", source.version or source.ref
