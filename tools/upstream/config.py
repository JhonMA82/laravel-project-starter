"""Load and persist the upstream manifest, mappings, policies and lock."""
from __future__ import annotations

from datetime import datetime, timezone
from pathlib import Path
import tomllib
from typing import Any

from .model import Lock, LockEntry, Mapping, Source

ROOT = Path(__file__).resolve().parents[2]
MANIFEST_DIR = ROOT / "upstream"
CACHE_DIR = ROOT / ".starter-cache" / "upstream"


class ConfigError(RuntimeError):
    """An actionable manifest error."""


def _read_toml(path: Path) -> dict[str, Any]:
    try:
        with path.open("rb") as handle:
            return tomllib.load(handle)
    except FileNotFoundError as error:
        try:
            shown = path.relative_to(ROOT).as_posix()
        except ValueError:
            shown = path.as_posix()
        raise ConfigError(f"Missing {shown}. Run from the repository root.") from error
    except tomllib.TOMLDecodeError as error:
        try:
            shown = path.relative_to(ROOT).as_posix()
        except ValueError:
            shown = path.as_posix()
        raise ConfigError(f"Invalid TOML in {shown}: {error}") from error


def load_sources(root: Path = ROOT) -> dict[str, Source]:
    data = _read_toml(root / "upstream" / "sources.toml")
    sources: dict[str, Source] = {}
    for raw in data.get("source", []):
        try:
            source = Source(
                id=str(raw["id"]),
                category=str(raw["category"]),
                kind=str(raw["kind"]),
                repo=str(raw.get("repo", "")),
                track=str(raw.get("track", "branch")),
                ref=str(raw.get("ref", "")),
                fetch=str(raw.get("fetch", "")),
                package=str(raw.get("package", "")),
                version=str(raw.get("version", "")),
                license=str(raw.get("license", "")),
                license_path=str(raw.get("license_path", "")),
                strategy=str(raw.get("strategy", "three-way")),
                note=str(raw.get("note", "")),
                compatible_with=str(raw.get("compatible_with", "")),
                tests=tuple(str(item) for item in raw.get("tests", [])),
                registry=str(raw.get("registry", "")),
            )
            source.validate()
        except KeyError as error:
            raise ConfigError(f"source entry missing {error}") from error
        except ValueError as error:
            raise ConfigError(str(error)) from error
        if source.id in sources:
            raise ConfigError(f"duplicate source id {source.id!r}")
        sources[source.id] = source
    if not sources:
        raise ConfigError("upstream/sources.toml declares no [[source]] entries.")
    return sources


def load_mappings(root: Path = ROOT) -> list[Mapping]:
    data = _read_toml(root / "upstream" / "mappings.toml")
    mappings: list[Mapping] = []
    for raw in data.get("mapping", []):
        try:
            mapping = Mapping(
                source=str(raw["source"]),
                upstream=str(raw["upstream"]).strip("/"),
                local=str(raw["local"]).strip("/"),
                kind=str(raw["kind"]),
                mode=str(raw.get("mode", "file")),
            )
            mapping.validate()
        except KeyError as error:
            raise ConfigError(f"mapping entry missing {error}") from error
        except ValueError as error:
            raise ConfigError(str(error)) from error
        mappings.append(mapping)
    sources = load_sources(root)
    for mapping in mappings:
        if mapping.source not in sources:
            raise ConfigError(f"mapping references unknown source {mapping.source!r}")
    return mappings


def load_policies(root: Path = ROOT) -> dict[str, Any]:
    return _read_toml(root / "upstream" / "policies.toml")


def load_lock(root: Path = ROOT) -> Lock:
    path = root / "upstream" / "upstream.lock"
    if not path.exists():
        return Lock()
    data = _read_toml(path)
    lock = Lock(version=int(data.get("version", 1)))
    for source_id, raw in data.get("source", {}).items():
        if not isinstance(raw, dict):
            raise ConfigError(f"upstream.lock: source {source_id!r} must be a table")
        lock.sources[source_id] = LockEntry(
            ref=str(raw.get("ref", "")),
            resolved=str(raw.get("resolved", "")),
            version=str(raw.get("version", "")),
            license_sha256=str(raw.get("license_sha256", "")),
            recorded_at=str(raw.get("recorded_at", "")),
            checked_at=str(raw.get("checked_at", "")),
        )
    return lock


def _toml_value(value: Any) -> str:
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, (int, float)):
        return str(value)
    if isinstance(value, str):
        escaped = value.replace("\\", "\\\\").replace('"', '\\"')
        return f'"{escaped}"'
    if isinstance(value, (list, tuple)):
        return "[" + ", ".join(_toml_value(item) for item in value) + "]"
    raise ConfigError(f"cannot serialize {type(value).__name__} to TOML")


def dump_lock(lock: Lock, root: Path = ROOT) -> str:
    lines = [f"version = {lock.version}", ""]
    for source_id in sorted(lock.sources):
        entry = lock.sources[source_id]
        lines.append(f"[source.{source_id}]")
        for key in ("ref", "resolved", "version", "license_sha256", "recorded_at", "checked_at"):
            value = getattr(entry, key)
            if value:
                lines.append(f"{key} = {_toml_value(value)}")
        lines.append("")
    return "\n".join(lines)


def save_lock(lock: Lock, root: Path = ROOT) -> None:
    path = root / "upstream" / "upstream.lock"
    temp = path.with_suffix(".lock.tmp")
    temp.write_text(dump_lock(lock, root), encoding="utf-8", newline="\n")
    temp.replace(path)


def now_iso() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def safe_join(root: Path, relative_path: str) -> Path:
    root = root.resolve()
    relative = Path(relative_path)
    if relative.is_absolute() or ".." in relative.parts:
        raise ConfigError(f"refusing path outside the repository: {relative_path}")
    candidate = root / relative
    current = root
    for part in relative.parts:
        current = current / part
        if current.is_symlink():
            raise ConfigError(f"refusing to traverse symlink {current.relative_to(root)}")
    try:
        candidate.relative_to(root)
    except ValueError as error:
        raise ConfigError(f"refusing path outside the repository: {relative_path}") from error
    return candidate
