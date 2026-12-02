"""Run the quality gates declared by upstream/policies.toml."""
from __future__ import annotations

import os
from pathlib import Path
import subprocess
import sys
from typing import Any


def verify_commands(policies: dict[str, Any], group: str | None = None) -> list[dict[str, Any]]:
    commands = policies.get("verify", [])
    if group:
        commands = [command for command in commands if command.get("group", "tests") == group]
    return commands


def run_verify(root: Path, policies: dict[str, Any], group: str | None = None, timeout: int = 900) -> list[dict[str, Any]]:
    results: list[dict[str, Any]] = []
    for entry in verify_commands(policies, group):
        name = str(entry.get("name", "verify"))
        command = [str(part) for part in entry.get("command", [])]
        if not command:
            results.append({"name": name, "command": command, "returncode": 1, "output": "empty command"})
            continue
        cwd = root / str(entry.get("cwd", "."))
        if os.name == "nt":
            if command[0] == "npm":
                command[0] = "npm.cmd"
            elif command[0] == "python3":
                command[0] = sys.executable
        try:
            completed = subprocess.run(
                command,
                cwd=cwd,
                capture_output=True,
                text=True,
                timeout=timeout,
                check=False,
            )
            output = (completed.stdout or "") + (completed.stderr or "")
            results.append(
                {
                    "name": name,
                    "command": command,
                    "returncode": completed.returncode,
                    "output": output[-8000:],
                }
            )
        except FileNotFoundError:
            results.append(
                {
                    "name": name,
                    "command": command,
                    "returncode": 127,
                    "output": f"command not found: {command[0]}",
                }
            )
        except subprocess.TimeoutExpired:
            results.append(
                {
                    "name": name,
                    "command": command,
                    "returncode": 124,
                    "output": f"timed out after {timeout}s",
                }
            )
    return results
