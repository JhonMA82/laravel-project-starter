"""Transactional apply for upstream plans."""
from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
import os
from pathlib import Path
import tempfile

from .config import safe_join
from .model import ApplyResult, Item, Plan


class SyncError(RuntimeError):
    """Applying a plan failed; the previous state was restored."""


@dataclass
class Change:
    local_path: str
    data: bytes | None
    item: Item


def _atomic_write(path: Path, data: bytes) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    descriptor, temp_name = tempfile.mkstemp(prefix=f".{path.name}.", suffix=".upstream-tmp", dir=path.parent)
    try:
        with os.fdopen(descriptor, "wb") as handle:
            handle.write(data)
        mode = path.stat().st_mode & 0o777 if path.exists() else 0o644
        os.chmod(temp_name, mode)
        os.replace(temp_name, path)
    except BaseException:
        Path(temp_name).unlink(missing_ok=True)
        raise


def _default_writer(path: Path, data: bytes | None) -> None:
    if data is None:
        if path.exists():
            path.unlink()
        return
    _atomic_write(path, data)


def apply_plan(
    plan: Plan,
    changes: dict[str, bytes | None],
    root: Path,
    *,
    dry_run: bool = False,
    writer=_default_writer,
) -> ApplyResult:
    result = ApplyResult(
        skipped=[item for item in plan.items if item.status in {"preserve", "adapted", "own", "manual", "reference"}],
        conflicts=plan.conflicts,
        blocked=plan.blocked,
    )
    blocked_sources = {item.source for item in plan.blocked}
    ordered = [
        Item(
            source=item.source,
            status=item.status,
            upstream_path=item.upstream_path,
            local_path=item.local_path,
            kind=item.kind,
            reason=item.reason,
            resolved=item.resolved,
        )
        for item in plan.safe
        if item.local_path in changes and item.source not in blocked_sources
    ]
    result.skipped.extend(
        item for item in plan.safe if item.local_path in changes and item.source in blocked_sources
    )
    if not ordered:
        return result

    if dry_run:
        for item in ordered:
            if changes[item.local_path] is None:
                result.removed.append(item.local_path)
            else:
                result.written.append(item.local_path)
        return result

    backup_root = root / ".starter-cache" / "upstream" / "backups" / datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    backups: list[tuple[Path, bytes | None]] = []
    applied: list[Path] = []
    try:
        for item in ordered:
            destination = safe_join(root, item.local_path)
            previous = destination.read_bytes() if destination.is_file() else None
            backup = backup_root / item.local_path
            backup = safe_join(root, backup.relative_to(root).as_posix())
            if previous is not None:
                backup.parent.mkdir(parents=True, exist_ok=True)
                backup.write_bytes(previous)
            else:
                backup.parent.mkdir(parents=True, exist_ok=True)
                backup.with_suffix(backup.suffix + ".absent").write_text("", encoding="utf-8")
            backups.append((destination, previous))
            data = changes[item.local_path]
            writer(destination, data)
            applied.append(destination)
            if data is None:
                result.removed.append(item.local_path)
            else:
                result.written.append(item.local_path)
    except BaseException as error:
        rollback_errors: list[str] = []
        for destination, previous in reversed(backups):
            try:
                if previous is None:
                    if destination.exists():
                        destination.unlink()
                else:
                    _atomic_write(destination, previous)
            except OSError as rollback_error:
                rollback_errors.append(f"{destination}: {rollback_error}")
        if rollback_errors:
            raise SyncError(
                "apply failed and the rollback could not restore: " + "; ".join(rollback_errors)
            ) from error
        if isinstance(error, Exception):
            raise SyncError(f"apply failed and was rolled back: {error}") from error
        raise

    return result
