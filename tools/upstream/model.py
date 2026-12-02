"""Data model for the repository-only upstream maintenance subsystem."""
from __future__ import annotations

from dataclasses import dataclass, field
from typing import Literal

ItemStatus = Literal[
    "safe",
    "preserve",
    "adapted",
    "conflict",
    "blocked",
    "added",
    "removed",
    "modified",
    "unchanged",
    "own",
    "generated",
    "manual",
    "reference",
]

SOURCE_CATEGORIES = {"A", "B", "C"}
MAPPING_KINDS = {"exact", "adapted", "own", "generated", "license"}


@dataclass(frozen=True)
class Source:
    id: str
    category: str
    kind: str
    repo: str = ""
    track: str = "branch"
    ref: str = ""
    fetch: str = ""
    package: str = ""
    version: str = ""
    license: str = ""
    license_path: str = ""
    strategy: str = "three-way"
    note: str = ""
    compatible_with: str = ""
    tests: tuple[str, ...] = ()
    registry: str = ""

    def validate(self) -> None:
        if self.category not in SOURCE_CATEGORIES:
            raise ValueError(f"source {self.id}: category must be A, B or C")
        if self.kind not in {"git", "crate", "npm", "reference"}:
            raise ValueError(f"source {self.id}: unsupported kind {self.kind!r}")
        if self.kind == "git" and not self.repo:
            raise ValueError(f"source {self.id}: git sources need repo")
        if self.kind == "git" and not self.ref:
            raise ValueError(f"source {self.id}: git sources need ref")
        if self.kind in {"crate", "npm"} and not self.package:
            raise ValueError(f"source {self.id}: {self.kind} sources need package")
        if self.kind == "crate" and not self.version:
            raise ValueError(f"source {self.id}: crate sources need version")


@dataclass(frozen=True)
class Mapping:
    source: str
    upstream: str
    local: str
    kind: str
    mode: str = "file"

    def validate(self) -> None:
        if self.kind not in MAPPING_KINDS:
            raise ValueError(f"mapping {self.source}:{self.upstream}: unsupported kind {self.kind!r}")
        if self.mode not in {"file", "tree"}:
            raise ValueError(f"mapping {self.source}:{self.upstream}: mode must be file or tree")
        for label, value in (("upstream", self.upstream), ("local", self.local)):
            if not value or value.startswith("/") or ".." in value.split("/"):
                raise ValueError(f"mapping {self.source}: unsafe {label} path {value!r}")


@dataclass
class LockEntry:
    ref: str = ""
    resolved: str = ""
    version: str = ""
    license_sha256: str = ""
    recorded_at: str = ""
    checked_at: str = ""


@dataclass
class Lock:
    version: int = 1
    sources: dict[str, LockEntry] = field(default_factory=dict)

    def entry(self, source_id: str) -> LockEntry:
        return self.sources.setdefault(source_id, LockEntry())

    def resolved_for(self, source: Source) -> str:
        entry = self.sources.get(source.id)
        if entry is None:
            return ""
        return entry.resolved or entry.version


@dataclass(frozen=True)
class Item:
    source: str
    status: ItemStatus
    upstream_path: str
    local_path: str
    kind: str
    reason: str
    resolved: str = ""

    @property
    def writable(self) -> bool:
        return self.status in {"safe", "added", "removed", "modified"}

    def to_dict(self) -> dict[str, str]:
        return {
            "source": self.source,
            "status": self.status,
            "upstream": self.upstream_path,
            "local": self.local_path,
            "kind": self.kind,
            "reason": self.reason,
            "resolved": self.resolved,
        }


@dataclass
class SourceState:
    source: Source
    status: str
    current: str
    locked: str
    detail: str = ""
    license_changed: bool = False
    compatible: bool = True
    recorded_at: str = ""
    checked_at: str = ""

    def to_dict(self) -> dict[str, object]:
        return {
            "id": self.source.id,
            "category": self.source.category,
            "kind": self.source.kind,
            "track": self.source.track,
            "ref": self.source.ref,
            "locked": self.locked,
            "current": self.current,
            "status": self.status,
            "license": self.source.license,
            "license_changed": self.license_changed,
            "compatible": self.compatible,
            "detail": self.detail,
            "recorded_at": self.recorded_at,
            "checked_at": self.checked_at,
        }


@dataclass
class Plan:
    items: list[Item] = field(default_factory=list)

    @property
    def conflicts(self) -> list[Item]:
        return [item for item in self.items if item.status == "conflict"]

    @property
    def blocked(self) -> list[Item]:
        return [item for item in self.items if item.status == "blocked"]

    @property
    def safe(self) -> list[Item]:
        return [item for item in self.items if item.status in {"safe", "added", "removed", "modified"}]

    @property
    def preserved(self) -> list[Item]:
        return [item for item in self.items if item.status in {"preserve", "adapted"}]

    def grouped(self) -> dict[str, list[Item]]:
        groups: dict[str, list[Item]] = {
            "safe": [],
            "preserve": [],
            "conflict": [],
            "blocked": [],
            "manual": [],
            "reference": [],
            "own": [],
            "generated": [],
        }
        for item in self.items:
            if item.status in {"safe", "added", "removed", "modified"}:
                groups["safe"].append(item)
            elif item.status in {"preserve", "adapted"}:
                groups["preserve"].append(item)
            elif item.status == "conflict":
                groups["conflict"].append(item)
            elif item.status == "blocked":
                groups["blocked"].append(item)
            elif item.status == "manual":
                groups["manual"].append(item)
            elif item.status == "reference":
                groups["reference"].append(item)
            elif item.status == "own":
                groups["own"].append(item)
            elif item.status == "generated":
                groups["generated"].append(item)
        return groups

    def to_dict(self) -> dict[str, object]:
        return {name: [item.to_dict() for item in items] for name, items in self.grouped().items()}


@dataclass
class ApplyResult:
    written: list[str] = field(default_factory=list)
    removed: list[str] = field(default_factory=list)
    skipped: list[Item] = field(default_factory=list)
    conflicts: list[Item] = field(default_factory=list)
    blocked: list[Item] = field(default_factory=list)
    lock_advanced: bool = False

    def to_dict(self) -> dict[str, object]:
        return {
            "written": self.written,
            "removed": self.removed,
            "skipped": [item.to_dict() for item in self.skipped],
            "conflicts": [item.to_dict() for item in self.conflicts],
            "blocked": [item.to_dict() for item in self.blocked],
            "lock_advanced": self.lock_advanced,
        }
