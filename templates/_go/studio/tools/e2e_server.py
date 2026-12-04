"""Start a disposable Go Studio application for Playwright."""

import base64
import os
from pathlib import Path
import secrets
import signal
import subprocess
import sys
from tempfile import TemporaryDirectory
import threading
import time


APP_ROOT = Path(__file__).resolve().parent.parent


def binary(state: Path, env: dict[str, str]) -> Path:
    override = env.get("STARTER_E2E_BINARY")
    if override:
        return Path(override).resolve()
    target = state / "app"
    subprocess.run(["go", "build", "-o", str(target), "."], cwd=APP_ROOT, env=env, check=True)
    return target


def run(state: Path, database: Path) -> None:
    env = os.environ.copy()
    if not (APP_ROOT / "public" / "build" / "manifest.json").is_file():
        raise RuntimeError("Frontend manifest is missing. Run npm ci and npm run build first.")

    app_key = base64.b64encode(secrets.token_bytes(32)).decode("ascii")
    port = env.get("STARTER_E2E_PORT", "8765")
    database_url = f"sqlite://{database.as_posix()}"
    env.update(
        APP_BASE_PATH=str(APP_ROOT),
        APP_ENV="testing",
        APP_KEY=f"base64:{app_key}",
        APP_DEBUG="false",
        APP_URL=f"http://127.0.0.1:{port}",
        SERVER_HOST="127.0.0.1",
        SERVER_PORT=port,
        DATABASE_URL=database_url,
        STARTER_ADMIN_NAME="Browser test administrator",
        STARTER_ADMIN_EMAIL=env["STARTER_E2E_ADMIN_EMAIL"],
        STARTER_ADMIN_PASSWORD=env["STARTER_E2E_ADMIN_PASSWORD"],
        STARTER_REGISTRATION="false",
        CACHE_STORE="database",
        SESSION_DRIVER="database",
        SESSION_ENCRYPT="true",
        QUEUE_CONNECTION="database",
        MAIL_MAILER="log",
        INERTIA_SSR="false",
        BCRYPT_ROUNDS="4",
        FILESYSTEM_DISK="local",
        LOG_LEVEL="info",
    )

    app = binary(state, env)
    subprocess.run([str(app), "migrate", "--force"], cwd=APP_ROOT, env=env, check=True)
    subprocess.run([str(app), "starter:admin"], cwd=APP_ROOT, env=env, check=True)

    stopping = threading.Event()
    for signum in (signal.SIGINT, signal.SIGTERM):
        signal.signal(signum, lambda *_: stopping.set())

    with (state / "server.log").open("wb") as log:
        child = subprocess.Popen(
            [str(app), "serve", "--host", "127.0.0.1", "--port", port],
            cwd=APP_ROOT,
            env=env,
            stdout=log,
            stderr=subprocess.STDOUT,
        )
        try:
            print(f"Go Studio E2E server on {port} (sqlite)", flush=True)
            while not stopping.is_set():
                if child.poll() is not None:
                    raise RuntimeError(f"Application terminated during the test run (exit {child.returncode})")
                time.sleep(0.25)
        finally:
            if child.poll() is None:
                child.terminate()
            try:
                child.wait(timeout=6)
            except subprocess.TimeoutExpired:
                child.kill()
                child.wait()


def main() -> int:
    state = Path(os.environ["STARTER_E2E_STATE"]).resolve()
    state.mkdir(parents=True, exist_ok=True)
    try:
        with TemporaryDirectory(prefix="go-studio-db-") as db_path:
            run(state, Path(db_path, "database.sqlite"))
    except (OSError, RuntimeError, KeyError, ValueError, subprocess.SubprocessError) as error:
        print(str(error), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
