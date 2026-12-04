#!/usr/bin/env python3
"""Upstream maintenance entry point.

Application creation and updates are handled by the `lps` Go executable.
This script is optional maintenance tooling and is never required by `lps`
or by a generated application.
"""
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parent

if len(sys.argv) > 1 and sys.argv[1] == "upstream":
    from tools.upstream.cli import main as upstream_main

    raise SystemExit(upstream_main(sys.argv[2:]))

print("Use `lps` to create applications.")
print("Upstream maintenance only: python starter.py upstream <command>")
raise SystemExit(2)
