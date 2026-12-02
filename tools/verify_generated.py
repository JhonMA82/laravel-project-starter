"""Generate, move, build, and verify one complete application profile."""
from __future__ import annotations

import argparse
import os
from pathlib import Path
import subprocess
import sys
import tempfile

REPOSITORY = Path(__file__).resolve().parent.parent
PYTHON = sys.executable
NPM = "npm.cmd" if os.name == "nt" else "npm"


def run(folder: Path, *args: str) -> None:
    print("+", *args, flush=True)
    subprocess.run(args, cwd=folder, check=True)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--profile", choices=("admin", "saas", "enterprise"), required=True)
    parser.add_argument("--database", choices=("sqlite", "postgres"), default="sqlite")
    parser.add_argument("--browser", action="store_true")
    parser.add_argument("--examples", action="store_true")
    parser.add_argument("--no-customers", action="store_true")
    parser.add_argument("--no-tenancy", action="store_true")
    args = parser.parse_args()
    tenant = args.profile != "admin" and not args.no_tenancy
    if args.browser and args.database == "postgres" and not os.environ.get("STARTER_E2E_DATABASE_URL"):
        parser.error("Set STARTER_E2E_DATABASE_URL to a disposable PostgreSQL database.")
    with tempfile.TemporaryDirectory(prefix="rust-admin-starter-") as temp:
        parent = Path(temp)
        initial = parent / "initial"
        app = parent / "moved"
        run(REPOSITORY, PYTHON, "starter.py", "new", "Verify Starter", "--identifier", "verify-starter",
            "--profile", args.profile, "--database", args.database, "--locale", "en", "--target", str(initial),
            "--tenancy" if tenant else "--no-tenancy",
            "--customers" if not args.no_customers else "--no-customers",
            "--examples" if args.examples else "--no-examples")
        initial.rename(app)
        run(app, "git", "init", "--quiet")
        run(app, PYTHON, "tools/starter.py", "make:module", "procurement")
        run(app, PYTHON, "tools/starter.py", "make:resource", "Supplier", "--module", "procurement",
            "--fields", "name:string,email:email,status:enum(active|inactive)", "--audit", "--tests",
            "--tenant" if tenant else "--no-tenant")
        run(app, PYTHON, "tools/starter.py", "make:dashboard", "procurement",
            "--resources", "procurement.suppliers")
        run(app, NPM, "ci")
        run(app, NPM, "run", "check")
        run(app, NPM, "run", "types:check")
        run(app, NPM, "run", "build")
        run(app, "cargo", "fmt", "--check")
        run(app, "cargo", "clippy", "--locked", "--all-targets", "--", "-D", "warnings")
        run(app, "cargo", "test", "--locked")
        run(app, "cargo", "build", "--locked")
        if args.browser:
            run(app, NPM, "run", "test:e2e")


if __name__ == "__main__":
    main()
