"""Three-way comparison and plan construction."""
from __future__ import annotations

from dataclasses import dataclass
from hashlib import sha256
from pathlib import Path

from .config import ConfigError, safe_join
from .gitrepo import GitCache
from .model import Item, Mapping, Plan, Source


@dataclass(frozen=True)
class Snapshot:
    commit: str
    files: dict[str, bytes]


@dataclass
class Comparison:
    items: list[Item]
    changes: dict[str, bytes | None]
    license_changed: bool = False
    license_sha256: str = ""


def _local_path(mapping: Mapping, upstream_path: str) -> str:
    if mapping.mode == "tree":
        prefix = mapping.upstream.rstrip("/") + "/"
        relative = upstream_path[len(prefix) :] if upstream_path.startswith(prefix) else upstream_path
        return f"{mapping.local.rstrip('/')}/{relative}"
    return mapping.local


def _read_local(path: Path) -> bytes | None:
    if path.is_symlink():
        raise ValueError(f"refusing to sync through symlink {path}")
    if not path.is_file():
        return None
    return path.read_bytes()


def license_digest(files: dict[str, bytes], path: str) -> str:
    content = files.get(path)
    if content is None:
        return ""
    return sha256(content).hexdigest()


def build_snapshot(cache: GitCache, commit: str, mappings: list[Mapping]) -> Snapshot:
    cache.ensure_commit(commit)
    paths: list[str] = []
    for mapping in mappings:
        paths.extend(cache.list_files(commit, mapping.upstream))
    files = cache.read_files(commit, paths)
    return Snapshot(commit=commit, files=files)


def _classify(
    mapping: Mapping,
    base: bytes | None,
    target: bytes | None,
    local: bytes | None,
    protected_kinds: set[str],
    block_on_license_change: bool,
) -> tuple[str, str] | None:
    if mapping.kind in protected_kinds:
        return mapping.kind, "starter-owned path; never synchronized"
    if mapping.kind == "license":
        if base is None and target is None:
            return None
        if base != target:
            if block_on_license_change:
                return "blocked", "upstream license changed; review before accepting"
            return "manual", "upstream license changed; review before accepting"
        return None

    if base == target:
        if base is not None and local is None:
            return "own", "upstream file not incorporated locally"
        if local is not None and local == base:
            return None
        return "preserve", "local adaptation; upstream unchanged"

    if target is None:
        if local is None:
            return None
        if local == base:
            return "removed", "file removed upstream and untouched locally"
        return "conflict", "file removed upstream but adapted locally"

    if base is None:
        if local is None:
            return "added", "file added upstream"
        if local == target:
            return None
        return "conflict", "upstream added a file that already exists locally with other content"

    if local is None:
        return "preserve", "deleted locally while upstream changed; not resurrected"
    if local == target:
        return None
    if local == base:
        return "modified", "upstream changed; local copy was untouched"

    if mapping.kind == "adapted":
        return "adapted", "upstream changed; local adaptation preserved for review"
    return "conflict", "both upstream and local changed differently"


def compare_source(
    source: Source,
    mappings: list[Mapping],
    cache: GitCache,
    base_commit: str,
    target_commit: str,
    root: Path,
    protected_kinds: set[str] | None = None,
    block_on_license_change: bool = True,
) -> Comparison:
    protected = protected_kinds or {"own", "generated"}
    base = build_snapshot(cache, base_commit, mappings) if base_commit else Snapshot("", {})
    target = build_snapshot(cache, target_commit, mappings)
    items: list[Item] = []
    changes: dict[str, bytes | None] = {}

    for mapping in mappings:
        base_paths = {path for path in base.files if path == mapping.upstream or path.startswith(mapping.upstream.rstrip("/") + "/")}
        target_paths = {path for path in target.files if path == mapping.upstream or path.startswith(mapping.upstream.rstrip("/") + "/")}
        if mapping.mode == "file":
            base_paths = {mapping.upstream} if mapping.upstream in base.files else set()
            target_paths = {mapping.upstream} if mapping.upstream in target.files else set()
        paths = sorted(base_paths | target_paths)
        for upstream_path in paths:
            local_relative = _local_path(mapping, upstream_path)
            try:
                local = _read_local(safe_join(root, local_relative))
            except (ConfigError, ValueError) as error:
                items.append(Item(source.id, "conflict", upstream_path, local_relative, mapping.kind, str(error)))
                continue
            base_content = base.files.get(upstream_path)
            target_content = target.files.get(upstream_path)
            classification = _classify(
                mapping,
                base_content,
                target_content,
                local,
                protected,
                block_on_license_change,
            )
            if classification is None:
                continue
            status, reason = classification
            items.append(
                Item(
                    source=source.id,
                    status=status,  # type: ignore[arg-type]
                    upstream_path=upstream_path,
                    local_path=local_relative,
                    kind=mapping.kind,
                    reason=reason,
                    resolved=target_commit,
                )
            )
            if status in {"added", "modified"} and target_content is not None:
                changes[local_relative] = target_content
            elif status == "removed":
                changes[local_relative] = None

        if mapping.mode == "tree" and mapping.kind not in {"own", "generated"}:
            local_dir = safe_join(root, mapping.local)
            if local_dir.is_dir():
                for local_file in sorted(path for path in local_dir.rglob("*") if path.is_file()):
                    relative = local_file.relative_to(local_dir).as_posix()
                    upstream_path = f"{mapping.upstream.rstrip('/')}/{relative}"
                    if upstream_path in base.files or upstream_path in target.files:
                        continue
                    items.append(
                        Item(
                            source.id,
                            "own",
                            upstream_path,
                            f"{mapping.local.rstrip('/')}/{relative}",
                            "own",
                            "local file not present upstream; preserved",
                            target_commit,
                        )
                    )

    license_changed = any(item.status == "blocked" and item.kind == "license" for item in items)
    license_sha = ""
    if source.license_path:
        license_sha = license_digest(target.files, source.license_path)
    if not license_sha:
        for mapping in mappings:
            if mapping.kind == "license":
                license_sha = license_digest(target.files, mapping.upstream)
                break
    return Comparison(
        items=items,
        changes=changes,
        license_changed=license_changed,
        license_sha256=license_sha,
    )


def make_plan(comparisons: list[Comparison]) -> Plan:
    return Plan(items=[item for comparison in comparisons for item in comparison.items])
