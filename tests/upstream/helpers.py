from __future__ import annotations

import subprocess
from pathlib import Path
from textwrap import dedent

ROOT = Path(__file__).resolve().parents[2]


def git(repo: Path, *args: str) -> str:
    completed = subprocess.run(
        ["git", "-c", "user.name=Upstream Test", "-c", "user.email=upstream@example.com", *args],
        cwd=repo,
        capture_output=True,
        text=True,
        check=False,
    )
    if completed.returncode != 0:
        raise AssertionError(f"git {' '.join(args)} failed: {completed.stderr}")
    return completed.stdout.strip()


def make_repo(tmp: Path, files: dict[str, str], branch: str = "main") -> tuple[Path, str]:
    repo = tmp / "remote"
    repo.mkdir()
    git(repo, "init", "-b", branch)
    commit(repo, files, "initial")
    return repo, rev(repo)


def commit(repo: Path, files: dict[str, str], message: str) -> str:
    for relative, content in files.items():
        path = repo / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")
    git(repo, "add", "-A")
    git(repo, "commit", "--no-verify", "-m", message)
    return rev(repo)


def rev(repo: Path) -> str:
    return git(repo, "rev-parse", "HEAD")


def local_file(root: Path, relative: str, content: str) -> Path:
    path = root / relative
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")
    return path


def write_manifests(
    root: Path,
    sources: str,
    mappings: str = "",
    lock: str = "",
    policies: str = "",
) -> None:
    directory = root / "upstream"
    directory.mkdir(parents=True, exist_ok=True)
    (directory / "sources.toml").write_text(dedent(sources).strip() + "\n", encoding="utf-8")
    (directory / "mappings.toml").write_text(dedent(mappings).strip() + "\n", encoding="utf-8")
    (directory / "policies.toml").write_text(
        dedent(policies).strip()
        + '\n\n[[verify]]\nname = "ok"\ngroup = "tests"\ncommand = ["python3", "-c", "print(\'ok\')"]\ncwd = "."\n',
        encoding="utf-8",
    )
    if lock:
        (directory / "upstream.lock").write_text(dedent(lock).strip() + "\n", encoding="utf-8")


def lock_block(source_id: str, resolved: str, version: str = "", license_sha: str = "") -> str:
    lines = [f"[source.{source_id}]"]
    if version:
        lines.append(f'version = "{version}"')
    if resolved:
        lines.append(f'resolved = "{resolved}"')
    if license_sha:
        lines.append(f'license_sha256 = "{license_sha}"')
    lines.append('recorded_at = "2026-12-01T00:00:00Z"')
    return "\n".join(lines)
