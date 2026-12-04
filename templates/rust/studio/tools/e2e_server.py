"""Start a disposable real Laravel Rust application and worker for Playwright."""

import base64
import os
from pathlib import Path
import secrets
import shutil
import signal
import subprocess
import sys
from tempfile import TemporaryDirectory
import threading
import time
import tomllib
from urllib.parse import urlsplit


APP_ROOT = Path(__file__).resolve().parent.parent


def app_binary(env: dict[str, str]) -> Path:
    if override := env.get("STARTER_E2E_BINARY"):
        return Path(override).resolve()
    manifest = tomllib.loads((APP_ROOT / "Cargo.toml").read_text(encoding="utf-8"))
    name = manifest["package"]["name"]
    if os.name == "nt":
        name += ".exe"
    return Path(env.get("CARGO_TARGET_DIR", "target")).resolve() / "debug" / name


def run(state: Path, sqlite: Path) -> None:
    env = os.environ.copy()
    binary = app_binary(env)
    if not binary.is_file():
        raise RuntimeError(f"App binary missing at {binary}. Run cargo build --locked from the app first.")
    if not (APP_ROOT / "public" / "build" / "manifest.json").is_file():
        raise RuntimeError("Frontend manifest is missing. Run npm ci and npm run build first.")

    database_url = env.get("STARTER_E2E_DATABASE_URL")
    database = "postgres" if database_url else "sqlite"
    if database_url and urlsplit(database_url).scheme not in ("postgres", "postgresql"):
        raise ValueError("STARTER_E2E_DATABASE_URL requires a disposable PostgreSQL database")
    app_key = base64.b64encode(secrets.token_bytes(32)).decode("ascii")
    port = env.get("STARTER_E2E_PORT", "8765")
    mailbox = state / "mailbox"
    mailbox.mkdir(mode=0o700, exist_ok=True)
    env.update(
        APP_BASE_PATH=str(APP_ROOT),
        APP_ENV="testing",
        APP_KEY=f"base64:{app_key}",
        APP_DEBUG="false",
        SERVER_HOST="127.0.0.1",
        SERVER_PORT=port,
        APP_URL=f"http://127.0.0.1:{port}",
        DB_CONNECTION=database,
        DATABASE_URL=database_url or f"sqlite://{sqlite.as_posix()}?mode=rwc",
        STARTER_REGISTRATION="true",
        STARTER_ADMIN_NAME="Browser test administrator",
        STARTER_ADMIN_EMAIL=env["STARTER_E2E_ADMIN_EMAIL"],
        STARTER_ADMIN_PASSWORD=env["STARTER_E2E_ADMIN_PASSWORD"],
        CACHE_STORE="database",
        SESSION_DRIVER="database",
        SESSION_ENCRYPT="true",
        SESSION_SECURE_COOKIE="false",
        QUEUE_CONNECTION="database",
        WORKFLOW_STORE="database",
        MAIL_MAILER="test-mailbox",
        STARTER_E2E_MAIL_DIR=str(mailbox),
        BROADCAST_CONNECTION=env.get("STARTER_E2E_BROADCAST", "discard"),
        FILESYSTEM_DISK="local",
        INERTIA_SSR="false",
        BCRYPT_ROUNDS="4",
        LOG_CHANNEL="stderr",
        LOG_FORMAT="json",
        LOG_LEVEL="debug",
        OTEL_SDK_DISABLED="true",
    )

    def command(*args: str, **options):
        return subprocess.run([str(binary), *args], cwd=APP_ROOT, env=env, check=True, **options)

    command("migrate", "--force")
    command("starter:admin")
    stopping = threading.Event()
    for signum in (signal.SIGINT, signal.SIGTERM):
        signal.signal(signum, lambda *_: stopping.set())

    with (state / "server.log").open("wb") as server_log, (state / "worker.log").open("wb") as worker_log:
        children: list[subprocess.Popen] = []
        try:
            children.append(
                subprocess.Popen(
                    [str(binary), "serve", "--host", "127.0.0.1", "--port", port],
                    cwd=APP_ROOT,
                    env=env,
                    stdout=server_log,
                    stderr=subprocess.STDOUT,
                )
            )
            children.append(
                subprocess.Popen(
                    [str(binary), "queue:work", "--sleep", "1"],
                    cwd=APP_ROOT,
                    env=env,
                    stdout=worker_log,
                    stderr=subprocess.STDOUT,
                )
            )
            print(f"Laravel Rust E2E server on port {port} ({database})", flush=True)
            while not stopping.is_set():
                for name, child in zip(("Application", "Worker"), children):
                    if child.poll() is not None:
                        raise RuntimeError(f"{name} terminated during the test run (exit {child.returncode}).")
                time.sleep(0.25)
        finally:
            for child in children:
                if child.poll() is None:
                    child.terminate()
            for child in children:
                try:
                    child.wait(timeout=6)
                except subprocess.TimeoutExpired:
                    child.kill()
                    child.wait()


def main() -> int:
    state = Path(os.environ["STARTER_E2E_STATE"]).resolve()
    state.mkdir(parents=True, exist_ok=True)
    try:
        with TemporaryDirectory(prefix="laravel-db-") as db_path:
            run(state, Path(db_path, "database.sqlite"))
    except (OSError, RuntimeError, KeyError, ValueError, subprocess.SubprocessError) as error:
        print(str(error), file=sys.stderr)
        return 1
    finally:
        shutil.rmtree(state / "mailbox", ignore_errors=True)
        # Test logs are discarded after the browser stops.
        for name in ("server.log", "worker.log"):
            (state / name).unlink(missing_ok=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
