"""Read-only registry checks for crates.io and npm."""
from __future__ import annotations

import json
import re
import urllib.error
import urllib.request

CRATE_INDEX = "https://index.crates.io"
NPM_REGISTRY = "https://registry.npmjs.org"
USER_AGENT = "rust-admin-starter-upstream/1"


class RegistryError(RuntimeError):
    """Registry lookup failed with an actionable message."""


def _fetch(url: str, timeout: int) -> bytes:
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT, "Accept": "application/json"})
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return response.read()
    except urllib.error.URLError as error:
        raise RegistryError(f"cannot reach {url}: {error.reason}") from error
    except TimeoutError as error:
        raise RegistryError(f"request to {url} timed out") from error


def crate_index_path(package: str) -> str:
    name = package.lower()
    if len(name) == 1:
        return f"1/{name}"
    if len(name) == 2:
        return f"2/{name}"
    if len(name) == 3:
        return f"3/{name[0]}/{name}"
    return f"{name[:2]}/{name[2:4]}/{name}"


def semver_key(version: str) -> tuple:
    core, _, prerelease = version.partition("-")
    numbers = []
    for part in core.split(".")[:3]:
        numbers.append(int(part) if part.isdigit() else 0)
    while len(numbers) < 3:
        numbers.append(0)
    pre_key: tuple = () if not prerelease else tuple(
        0 if part.isdigit() else 1 for part in re.split(r"[.+-]", prerelease)
    )
    return (*numbers, 1 if not prerelease else 0, pre_key)


def latest_crate(package: str, timeout: int = 30, index_url: str = CRATE_INDEX) -> str:
    url = f"{index_url.rstrip('/')}/{crate_index_path(package)}"
    payload = _fetch(url, timeout).decode("utf-8", "replace")
    versions: list[str] = []
    for line in payload.splitlines():
        if not line.strip():
            continue
        try:
            record = json.loads(line)
        except json.JSONDecodeError as error:
            raise RegistryError(f"invalid crates index response for {package}") from error
        if record.get("yanked"):
            continue
        version = record.get("vers")
        if isinstance(version, str):
            versions.append(version)
    if not versions:
        raise RegistryError(f"crates index lists no published version for {package}")
    return max(versions, key=semver_key)


def latest_npm(package: str, timeout: int = 30, registry: str = NPM_REGISTRY) -> str:
    url = f"{registry.rstrip('/')}/{package.replace('/', '%2F')}/latest"
    payload = _fetch(url, timeout)
    try:
        record = json.loads(payload)
    except json.JSONDecodeError as error:
        raise RegistryError(f"invalid npm response for {package}") from error
    version = record.get("version")
    if not isinstance(version, str):
        raise RegistryError(f"npm response for {package} has no version")
    return version


def parse_constraint(constraint: str) -> tuple[str, str]:
    match = re.fullmatch(r"\s*(==|=|>=|<=|>|<|\^)?\s*([0-9][0-9A-Za-z.\-+]*)\s*", constraint)
    if not match:
        raise RegistryError(f"unsupported version constraint {constraint!r}")
    return match.group(1) or "=", match.group(2)


def satisfies(version: str, constraint: str) -> bool:
    operator, expected = parse_constraint(constraint)
    current_key = semver_key(version)
    expected_key = semver_key(expected)
    if operator in {"=", "=="}:
        return current_key[:3] == expected_key[:3] and version == expected
    if operator == ">=":
        return current_key >= expected_key
    if operator == "<=":
        return current_key <= expected_key
    if operator == ">":
        return current_key > expected_key
    if operator == "<":
        return current_key < expected_key
    if operator == "^":
        return current_key[:2] == expected_key[:2] and current_key >= expected_key
    return False
