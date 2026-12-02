"""Command-line interface: python starter.py upstream <command>."""
from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys

from .config import ConfigError, ROOT
from .gitrepo import GitError
from .model import Plan, SourceState
from .registry import RegistryError
from .report import render_json, render_markdown, write_report
from .service import UpstreamRepository
from .sync import SyncError, apply_plan
from .verify import run_verify


def _table(states: list[SourceState]) -> str:
    rows = [("SOURCE", "CAT", "KIND", "LOCKED", "CURRENT", "STATUS")]
    for state in states:
        rows.append(
            (
                state.source.id,
                state.source.category,
                state.source.kind,
                state.locked or "—",
                state.current or "—",
                state.status,
            )
        )
    widths = [max(len(row[index]) for row in rows) for index in range(len(rows[0]))]
    return "\n".join("  ".join(value.ljust(widths[index]) for index, value in enumerate(row)) for row in rows)


def _print_plan(plan: Plan, verbose: bool = True) -> None:
    grouped = plan.grouped()
    for name in ("safe", "preserve", "conflict", "blocked", "manual", "reference", "own", "generated"):
        items = grouped[name]
        print(f"{name}: {len(items)}")
        if verbose:
            for item in items:
                target = f" -> {item.local_path}" if item.local_path else ""
                print(f"  [{item.status}] {item.source}{target}: {item.reason}")


def _repository(args: argparse.Namespace) -> UpstreamRepository:
    return UpstreamRepository(Path(args.root).resolve())


def _common(parser: argparse.ArgumentParser) -> None:
    parser.add_argument("--root", default=str(ROOT), help="repository root (defaults to the checkout)")
    parser.add_argument("--json", action="store_true", help="machine-readable output")


def _source_args(parser: argparse.ArgumentParser) -> None:
    parser.add_argument("--source", action="append", default=[], help="limit to a source id (repeatable)")


def status_command(args: argparse.Namespace) -> int:
    repo = _repository(args)
    states = repo.status(args.source or None)
    if args.json:
        print(json.dumps({"sources": [state.to_dict() for state in states]}, indent=2))
    else:
        print(_table(states))
        for state in states:
            if state.detail:
                print(f"{state.source.id}: {state.detail}")
    return 0


def check_command(args: argparse.Namespace) -> int:
    repo = _repository(args)
    states = repo.check(args.source or None, timeout=args.timeout)
    if args.json:
        print(json.dumps({"sources": [state.to_dict() for state in states]}, indent=2))
    else:
        print(_table(states))
        for state in states:
            if state.detail:
                print(f"{state.source.id}: {state.detail}")
    if args.strict:
        return 1 if any(state.status in {"update", "error", "incompatible"} for state in states) else 0
    return 0


def plan_command(args: argparse.Namespace) -> int:
    repo = _repository(args)
    resolution = repo.plan(args.source or None, target_override=args.target, timeout=args.timeout)
    if args.json:
        print(
            json.dumps(
                {
                    "plan": resolution.plan.to_dict(),
                    "targets": resolution.targets,
                    "states": [state.to_dict() for state in resolution.states.values()],
                },
                indent=2,
            )
        )
    else:
        if args.command == "diff":
            for item in resolution.plan.items:
                target = f" -> {item.local_path}" if item.local_path else ""
                print(f"[{item.status}] {item.source}{target}: {item.reason}")
        else:
            _print_plan(resolution.plan)
    if args.strict and (resolution.plan.conflicts or resolution.plan.blocked):
        return 2
    return 0


def sync_command(args: argparse.Namespace) -> int:
    repo = _repository(args)
    resolution = repo.plan(args.source or None, target_override=args.target, timeout=args.timeout)
    dry_run = not args.apply
    result = apply_plan(resolution.plan, resolution.changes, repo.root, dry_run=dry_run)
    advanced = False
    if args.apply:
        advanced = repo.advance_lock(resolution)
    result.lock_advanced = advanced
    if args.json:
        print(
            json.dumps(
                {
                    "dry_run": dry_run,
                    "result": result.to_dict(),
                    "plan": resolution.plan.to_dict(),
                },
                indent=2,
            )
        )
    else:
        mode = "dry-run" if dry_run else "apply"
        print(f"upstream sync ({mode})")
        _print_plan(resolution.plan)
        if result.written:
            print(f"{'would write' if dry_run else 'wrote'}: {len(result.written)} file(s)")
        if result.removed:
            print(f"{'would remove' if dry_run else 'removed'}: {len(result.removed)} file(s)")
        print(f"lock advanced: {'yes' if advanced else 'no'}")
    if resolution.plan.conflicts or resolution.plan.blocked:
        return 2
    return 0


def verify_command(args: argparse.Namespace) -> int:
    repo = _repository(args)
    results = run_verify(repo.root, repo.policies, group=args.group, timeout=args.timeout)
    if args.group and not results:
        print(f"error: no verification checks match group {args.group!r}", file=sys.stderr)
        return 2
    if args.json:
        print(json.dumps({"verification": results}, indent=2))
    else:
        for result in results:
            outcome = "pass" if result["returncode"] == 0 else f"FAIL ({result['returncode']})"
            print(f"{result['name']}: {outcome}")
            if result["returncode"] != 0 and result["output"]:
                print(result["output"].strip())
    return 0 if all(result["returncode"] == 0 for result in results) else 1


def report_command(args: argparse.Namespace) -> int:
    repo = _repository(args)
    states = repo.status(args.source or None)
    resolution = (
        repo.informational_plan(args.source or None)
        if args.offline
        else repo.plan(args.source or None, timeout=args.timeout)
    )
    verification = run_verify(repo.root, repo.policies, group=args.group, timeout=args.timeout) if args.verify else None
    if args.output:
        content = render_markdown(states, resolution, verification)
        write_report(Path(args.output), content)
        if not args.json:
            print(f"report written to {args.output}")
    if args.json:
        print(json.dumps(render_json(states, resolution, verification), indent=2))
    elif not args.output:
        print(render_markdown(states, resolution, verification))
    if args.strict and resolution is not None and (resolution.plan.conflicts or resolution.plan.blocked):
        return 2
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="starter.py upstream",
        description="Maintain the starter's incorporated upstream code.",
    )
    sub = parser.add_subparsers(dest="command", required=True)

    status = sub.add_parser("status", help="show locked revisions and cached local differences")
    _common(status)
    _source_args(status)
    status.set_defaults(func=status_command)

    check = sub.add_parser("check", help="read-only detection of published upstream changes")
    _common(check)
    _source_args(check)
    check.add_argument("--timeout", type=int, default=45)
    check.add_argument("--strict", action="store_true", help="exit 1 when an update or error is detected")
    check.set_defaults(func=check_command)

    for name, help_text in (("diff", "compare locked and current upstream revisions"), ("plan", "group the changes into a verifiable plan")):
        command = sub.add_parser(name, help=help_text)
        _common(command)
        _source_args(command)
        command.add_argument("--target", help="compare against this git commit instead of the tracked ref")
        command.add_argument("--timeout", type=int, default=45)
        command.add_argument("--strict", action="store_true", help="exit 2 when conflicts or blocked items exist")
        command.set_defaults(func=plan_command)

    sync = sub.add_parser("sync", help="apply safe changes; defaults to a dry run")
    _common(sync)
    _source_args(sync)
    sync.add_argument("--target", help="synchronize to this git commit instead of the tracked ref")
    mode = sync.add_mutually_exclusive_group()
    mode.add_argument("--dry-run", action="store_true", help="show the changes without writing (default)")
    mode.add_argument("--apply", action="store_true", help="write the safe changes and advance the lock on success")
    sync.add_argument("--timeout", type=int, default=45)
    sync.set_defaults(func=sync_command)

    verify = sub.add_parser("verify", help="run the quality gates declared in upstream/policies.toml")
    _common(verify)
    verify.add_argument("--group", help="only run a policy group (tests, generated, …)")
    verify.add_argument("--timeout", type=int, default=900)
    verify.set_defaults(func=verify_command)

    report = sub.add_parser("report", help="render a human or JSON report")
    _common(report)
    _source_args(report)
    report.add_argument("--offline", action="store_true", help="use the lock and cache without network access")
    report.add_argument("--verify", action="store_true", help="include the policy verification result")
    report.add_argument("--group", help="verification group to run with --verify")
    report.add_argument("--output", help="write the Markdown report to this path")
    report.add_argument("--timeout", type=int, default=45)
    report.add_argument("--strict", action="store_true", help="exit 2 when conflicts or blocked items exist")
    report.set_defaults(func=report_command)
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    try:
        return int(args.func(args))
    except (ConfigError, GitError, RegistryError, SyncError, ValueError) as error:
        print(f"error: {error}", file=sys.stderr)
        return 2
