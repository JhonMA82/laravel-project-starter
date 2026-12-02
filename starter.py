#!/usr/bin/env python3
"""Run the repository's portable scaffold tooling."""
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parent

if len(sys.argv) > 1 and sys.argv[1] == "upstream":
    from tools.upstream.cli import main as upstream_main

    raise SystemExit(upstream_main(sys.argv[2:]))

sys.path.insert(0, str(ROOT / "templates" / "base" / "tools"))

from starter import main

if __name__ == "__main__":
    raise SystemExit(main(repository=ROOT))
