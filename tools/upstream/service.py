"""High-level operations shared by the CLI, tests and reports."""
from __future__ import annotations

from dataclasses import dataclass, field
from pathlib import Path
from typing import Iterable

from .compare import Comparison, compare_source
from .config import ConfigError, ROOT, load_lock, load_mappings, load_policies, load_sources, now_iso, save_lock
from .gitrepo import GitCache, GitError, ls_remote
from .model import Item, Mapping, Plan, Source, SourceState
from .registry import RegistryError, latest_crate, latest_npm, satisfies


@dataclass
class Resolution:
    plan: Plan
    comparisons: dict[str, Comparison] = field(default_factory=dict)
    targets: dict[str, str] = field(default_factory=dict)
    changes: dict[str, bytes | None] = field(default_factory=dict)
    states: dict[str, SourceState] = field(default_factory=dict)


class UpstreamRepository:
    def __init__(self, root: Path = ROOT):
        self.root = root
        self.sources = load_sources(root)
        self.mappings = load_mappings(root)
        self.policies = load_policies(root)
        self.lock = load_lock(root)

    def select(self, ids: Iterable[str] | None) -> list[Source]:
        if not ids:
            return list(self.sources.values())
        selected: list[Source] = []
        missing: list[str] = []
        for source_id in ids:
            if source_id in self.sources:
                selected.append(self.sources[source_id])
            else:
                missing.append(source_id)
        if missing:
            raise ValueError(f"unknown source(s): {', '.join(sorted(missing))}")
        return selected

    def mappings_for(self, source: Source) -> list[Mapping]:
        return [mapping for mapping in self.mappings if mapping.source == source.id]

    @property
    def protected_kinds(self) -> set[str]:
        configured = self.policies.get("sync", {}).get("protected_kinds", ["own", "generated"])
        return {str(kind) for kind in configured}

    @property
    def block_on_license_change(self) -> bool:
        return bool(self.policies.get("sync", {}).get("block_on_license_change", True))

    @property
    def advance_lock_on_partial(self) -> bool:
        return bool(self.policies.get("sync", {}).get("advance_lock_on_partial", False))

    def framework_version(self) -> str:
        for candidate in ("laravel-framework", "laravel-rust"):
            source = self.sources.get(candidate)
            if source:
                return self.lock.resolved_for(source) or source.version
        return ""

    def _compatible(self, source: Source) -> bool:
        if not source.compatible_with:
            return True
        framework = self.framework_version()
        return bool(framework) and satisfies(framework, source.compatible_with)

    def _lock_value(self, source: Source) -> str:
        entry = self.lock.sources.get(source.id)
        if entry:
            return entry.resolved or entry.version
        return source.version or source.ref

    def status(self, ids: Iterable[str] | None = None) -> list[SourceState]:
        states: list[SourceState] = []
        for source in self.select(ids):
            locked = self._lock_value(source)
            state = SourceState(
                source=source,
                status="locked" if source.id in self.lock.sources else "untracked",
                current=locked,
                locked=locked,
                detail="",
                compatible=self._compatible(source),
            )
            entry = self.lock.sources.get(source.id)
            if entry:
                state.recorded_at = entry.recorded_at
                state.checked_at = entry.checked_at
            mappings = self.mappings_for(source)
            if mappings and locked:
                cache = GitCache(source, self.root)
                if cache.has_commit(locked):
                    try:
                        comparison = compare_source(
                            source,
                            mappings,
                            cache,
                            locked,
                            locked,
                            self.root,
                            self.protected_kinds,
                            self.block_on_license_change,
                        )
                        state.license_changed = comparison.license_changed
                        local = [
                            item for item in comparison.items
                            if item.status in {"preserve", "adapted", "conflict", "own"}
                        ]
                        state.detail = (
                            f"{len(local)} local difference(s) on mapped files"
                            if local
                            else "no local differences on mapped files"
                        )
                    except (ConfigError, GitError, ValueError) as error:
                        state.detail = f"cannot inspect local changes: {error}"
                else:
                    state.detail = "cache not populated; run upstream check"
            if not state.compatible:
                state.status = "incompatible"
                state.detail = f"requires Laravel Rust {source.compatible_with}; lock has {self.framework_version()}"
            if entry and entry.recorded_at:
                state.detail = f"{state.detail}; recorded {entry.recorded_at}" if state.detail else f"recorded {entry.recorded_at}"
            states.append(state)
        return states

    def check(self, ids: Iterable[str] | None = None, timeout: int = 45) -> list[SourceState]:
        states: list[SourceState] = []
        for source in self.select(ids):
            locked = self._lock_value(source)
            current = locked
            status = "unchanged"
            detail = ""
            if source.kind == "git":
                if source.track == "commit":
                    current = source.ref
                    status = "pinned"
                    detail = "immutable commit; no remote lookup"
                else:
                    try:
                        current = ls_remote(source.repo, source.ref, source.track, timeout=timeout)
                        status = "unchanged" if current == locked else "update"
                    except GitError as error:
                        status = "error"
                        detail = str(error)
            elif source.kind in {"crate", "npm"}:
                try:
                    if source.kind == "crate":
                        current = latest_crate(source.package, timeout=timeout)
                    else:
                        current = latest_npm(source.package, timeout=timeout)
                    if not locked:
                        status = "untracked"
                    elif current == locked:
                        status = "unchanged"
                    else:
                        status = "update"
                except RegistryError as error:
                    status = "error"
                    detail = str(error)
            else:
                status = "reference"
                detail = "catalogue reference; no automatic synchronization"
            compatible = self._compatible(source)
            if not compatible:
                status = "incompatible"
                detail = f"requires Laravel Rust {source.compatible_with}; lock has {self.framework_version()}"
            entry = self.lock.sources.get(source.id)
            states.append(
                SourceState(
                    source=source,
                    status=status,
                    current=current,
                    locked=locked,
                    detail=detail,
                    compatible=compatible,
                    recorded_at=entry.recorded_at if entry else "",
                    checked_at=entry.checked_at if entry else "",
                )
            )
        return states

    def resolve_target(
        self,
        source: Source,
        target_override: str | None,
        timeout: int = 45,
    ) -> tuple[str, str]:
        if target_override and source.kind == "git":
            return target_override, ""
        if source.kind != "git":
            return self._lock_value(source), ""
        if source.track == "commit":
            return source.ref, ""
        try:
            return ls_remote(source.repo, source.ref, source.track, timeout=timeout), ""
        except GitError as error:
            return "", str(error)

    def plan(
        self,
        ids: Iterable[str] | None = None,
        target_override: str | None = None,
        timeout: int = 45,
    ) -> Resolution:
        selected = self.select(ids)
        resolution = Resolution(plan=Plan())

        for source in selected:
            mappings = self.mappings_for(source)
            entry = self.lock.sources.get(source.id)
            state = SourceState(
                source=source,
                status="unchanged",
                current=self._lock_value(source),
                locked=self._lock_value(source),
                compatible=self._compatible(source),
                recorded_at=entry.recorded_at if entry else "",
                checked_at=entry.checked_at if entry else "",
            )
            if source.kind == "reference":
                state.status = "reference"
                note = source.note or "catalogue reference"
                if not state.compatible:
                    note += f"; requires Laravel Rust {source.compatible_with}"
                resolution.plan.items.append(Item(source.id, "reference", "", "", "reference", note))
                resolution.states[source.id] = state
                continue

            if not state.compatible:
                state.status = "incompatible"
                resolution.plan.items.append(
                    Item(
                        source.id,
                        "blocked",
                        "",
                        "",
                        "dependency",
                        f"requires Laravel Rust {source.compatible_with}; lock has {self.framework_version()}",
                    )
                )
                resolution.states[source.id] = state
                continue

            if not mappings:
                if source.kind in {"crate", "npm"}:
                    resolution.plan.items.append(
                        Item(
                            source.id,
                            "manual",
                            "",
                            "",
                            source.kind,
                            "update through cargo/npm and its official lockfile",
                        )
                    )
                elif source.kind == "reference":
                    resolution.plan.items.append(
                        Item(source.id, "reference", "", "", "reference", source.note or "catalogue reference")
                    )
                resolution.states[source.id] = state
                continue

            target, error = self.resolve_target(source, target_override, timeout=timeout)
            locked = self._lock_value(source)
            if error:
                state.status = "error"
                state.detail = error
                resolution.plan.items.append(Item(source.id, "blocked", "", "", "network", error))
                resolution.states[source.id] = state
                continue
            if not locked:
                locked = target
                state.detail = "no lock entry; the first sync records the current revision"
            if target == locked:
                state.status = "unchanged"
                state.current = target
                resolution.states[source.id] = state
                resolution.targets[source.id] = target
                # Compute the license digest even when nothing changed.
                cache = GitCache(source, self.root)
                try:
                    comparison = compare_source(
                        source,
                        mappings,
                        cache,
                        locked,
                        target,
                        self.root,
                        self.protected_kinds,
                        self.block_on_license_change,
                    )
                except (ConfigError, GitError, ValueError) as error:
                    resolution.plan.items.append(Item(source.id, "blocked", "", "", "git", str(error)))
                else:
                    resolution.comparisons[source.id] = comparison
                    state.license_changed = comparison.license_changed
                    resolution.plan.items.extend(comparison.items)
                    resolution.changes.update(comparison.changes)
                continue

            cache = GitCache(source, self.root)
            try:
                comparison = compare_source(
                    source,
                    mappings,
                    cache,
                    locked,
                    target,
                    self.root,
                    self.protected_kinds,
                    self.block_on_license_change,
                )
            except (ConfigError, GitError, ValueError) as error:
                state.status = "error"
                state.detail = str(error)
                resolution.plan.items.append(Item(source.id, "blocked", "", "", "git", str(error)))
                resolution.states[source.id] = state
                continue
            resolution.comparisons[source.id] = comparison
            state.license_changed = comparison.license_changed
            resolution.targets[source.id] = target
            state.current = target
            state.status = "update"
            resolution.plan.items.extend(comparison.items)
            resolution.changes.update(comparison.changes)
            resolution.states[source.id] = state

        return resolution

    def informational_plan(self, ids: Iterable[str] | None = None) -> Resolution:
        """Offline plan with the actions that never run through the synchronizer."""
        resolution = Resolution(plan=Plan())
        for source in self.select(ids):
            if source.kind == "reference":
                resolution.plan.items.append(
                    Item(source.id, "reference", "", "", "reference", source.note or "catalogue reference")
                )
            elif source.kind in {"crate", "npm"}:
                resolution.plan.items.append(
                    Item(source.id, "manual", "", "", source.kind, "update through cargo/npm")
                )
        return resolution

    def advance_lock(self, resolution: Resolution) -> bool:
        has_dirty = bool(resolution.plan.conflicts or resolution.plan.blocked)
        if has_dirty and not self.advance_lock_on_partial:
            return False
        dirty_sources = {
            item.source
            for item in resolution.plan.items
            if item.status in {"conflict", "blocked"}
        }
        changed = False
        for source_id, target in resolution.targets.items():
            source = self.sources[source_id]
            if source_id in dirty_sources:
                continue
            if not self.mappings_for(source) or source.kind != "git":
                continue
            comparison = resolution.comparisons.get(source_id)
            entry = self.lock.entry(source_id)
            license_sha = comparison.license_sha256 if comparison else ""
            if entry.ref == source.ref and entry.resolved == target and (not license_sha or entry.license_sha256 == license_sha):
                continue
            entry.ref = source.ref
            entry.resolved = target
            entry.recorded_at = now_iso()
            entry.checked_at = now_iso()
            if license_sha:
                entry.license_sha256 = license_sha
            changed = True
        if changed:
            save_lock(self.lock, self.root)
        return changed
