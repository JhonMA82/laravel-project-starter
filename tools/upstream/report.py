"""Human and machine reports for upstream maintenance."""
from __future__ import annotations

from pathlib import Path
from typing import Any

from .model import Plan, SourceState
from .service import Resolution


def _state_table(states: list[SourceState]) -> str:
    lines = [
        "| Source | Category | Kind | Locked | Current | Status |",
        "| --- | --- | --- | --- | --- | --- |",
    ]
    for state in states:
        lines.append(
            f"| {state.source.id} | {state.source.category} | {state.source.kind} | "
            f"`{state.locked or '—'}` | `{state.current or '—'}` | {state.status} |"
        )
    return "\n".join(lines)


def _plan_section(plan: Plan) -> str:
    groups = plan.grouped()
    lines: list[str] = []
    for name in ("safe", "preserve", "conflict", "blocked", "manual", "reference", "own", "generated"):
        lines.append(f"### {name} ({len(groups[name])})")
        lines.append("")
        if not groups[name]:
            lines.append("_None._")
        else:
            lines.append("| Source | Status | Local path | Reason |")
            lines.append("| --- | --- | --- | --- |")
            for item in groups[name]:
                lines.append(
                    f"| {item.source} | {item.status} | `{item.local_path or '—'}` | {item.reason} |"
                )
        lines.append("")
    return "\n".join(lines)


def render_markdown(
    states: list[SourceState],
    resolution: Resolution | None = None,
    verify_results: list[dict[str, Any]] | None = None,
) -> str:
    lines = ["# Upstream report", "", "## Sources", "", _state_table(states), ""]
    if resolution is not None:
        lines.extend(["## Plan", "", _plan_section(resolution.plan)])
    if verify_results is not None:
        lines.extend(["## Verification", "", "| Check | Result |", "| --- | --- |"])
        for result in verify_results:
            outcome = "pass" if result["returncode"] == 0 else f"fail ({result['returncode']})"
            lines.append(f"| {result['name']} | {outcome} |")
        lines.append("")
    return "\n".join(lines)


def render_json(
    states: list[SourceState],
    resolution: Resolution | None = None,
    verify_results: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    payload: dict[str, Any] = {"sources": [state.to_dict() for state in states]}
    if resolution is not None:
        payload["plan"] = resolution.plan.to_dict()
        payload["targets"] = resolution.targets
    if verify_results is not None:
        payload["verification"] = verify_results
    return payload


def write_report(path: Path, content: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8", newline="\n")
