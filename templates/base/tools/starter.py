#!/usr/bin/env python3
"""Portable scaffolding and development checks for Rust Admin Starter."""

from __future__ import annotations

import argparse
import base64
from dataclasses import asdict, dataclass
from datetime import datetime, timedelta, timezone
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import tomllib
from typing import Any
from urllib.parse import urlsplit

APP_ROOT = Path(__file__).resolve().parents[1]
DOCKER_FILES = {"Dockerfile", "compose.yaml", "compose.yml", ".dockerignore", ".env.compose.example"}
EXCLUDED = {
    ".git",
    ".env",
    ".env.compose",
    ".env.testing",
    ".starter-generate.lock",
    ".vite",
    ".cache",
    "__pycache__",
    "node_modules",
    "playwright-report",
    "target",
    "test-results",
}
EXCLUDED_PATHS = {"public/build", "public/hot", "bootstrap/ssr", ".cargo/config.local.toml", "storage/app/private", "storage/framework"}
SLUG_PATTERN = re.compile(r"[a-z][a-z0-9]*(?:-[a-z0-9]+)*\Z")
FIELD_PATTERN = re.compile(r"[a-z][a-z0-9]*(?:_[a-z][a-z0-9]*)*\Z")
NAME_PATTERN = re.compile(r"[A-Z][A-Za-z0-9]*\Z")
CONTROL = re.compile(r"[\x00-\x1f\x7f]")
PROFILE_NAMES = ("admin", "saas", "enterprise")
THEMES = ("light", "dark", "system")
LOCALES = ("en", "es-MX")


class StarterError(Exception):
    """A configuration or filesystem error actionable by the developer."""


@dataclass(frozen=True)
class AppOptions:
    name: str
    identifier: str
    profile: str
    database: str
    locale: str
    theme: str
    storage: str
    tenancy: bool
    customers: bool
    examples: bool
    docker: bool

    @property
    def features(self) -> list[str]:
        candidates = {
            "tenancy": self.tenancy,
            "enterprise": self.profile == "enterprise",
            "customers": self.customers,
            "studio-examples": self.examples,
            "s3": self.storage == "s3",
        }
        return [feature for feature, enabled in candidates.items() if enabled]


def read_text(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def write_text(path: Path, content: str) -> None:
    with path.open("w", encoding="utf-8", newline="\n") as file:
        file.write(content)


def json_text(value: Any) -> str:
    return json.dumps(value, indent=4, ensure_ascii=False) + "\n"


def require_slug(value: str, description: str) -> str:
    forbidden_windows = {"con", "prn", "aux", "nul", "com1", "com2", "com3", "com4",
                         "com5", "com6", "com7", "com8", "com9", "lpt1", "lpt2",
                         "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9"}
    if (
        not isinstance(value, str)
        or len(value) > 48
        or SLUG_PATTERN.fullmatch(value) is None
        or value in forbidden_windows
    ):
        raise StarterError(f"{description} must be 1–48 lowercase kebab-case ASCII characters.")
    return value


def app_options(args: argparse.Namespace) -> AppOptions:
    name = args.name.strip()
    if not 1 <= len(name) <= 100 or CONTROL.search(name) or any(ch in name for ch in ('"', "\\", "$")):
        raise StarterError("App name must contain 1–100 visible characters without quotes, backslashes or dollar signs.")
    fallback_id = re.sub(r"[^a-z0-9]+", "-", name.lower()).strip("-")
    identifier = require_slug(args.identifier or fallback_id, "App identifier")
    tenancy = args.tenancy if args.tenancy is not None else args.profile != "admin"
    if args.profile == "saas" and not tenancy:
        raise StarterError("SaaS requires tenancy. Use Enterprise for an optional tenant boundary.")
    if args.profile == "admin" and tenancy:
        raise StarterError("Admin is single-organization. Use SaaS or Enterprise to enable tenancy.")
    return AppOptions(
        name=name,
        identifier=identifier,
        profile=args.profile,
        database=args.database or ("sqlite" if args.profile == "admin" else "postgres"),
        locale=args.locale,
        theme=args.theme,
        storage=args.storage,
        tenancy=tenancy,
        customers=args.customers,
        examples=args.examples,
        docker=args.docker,
    )


def source_files(folder: Path):
    for directory, directories, files in os.walk(folder):
        current = Path(directory)
        directories[:] = sorted(
            entry
            for entry in directories
            if entry not in EXCLUDED
            and (current / entry).relative_to(folder).as_posix() not in EXCLUDED_PATHS
        )
        for name in sorted(files):
            source = current / name
            relative = source.relative_to(folder)
            if name in EXCLUDED or relative.as_posix() in EXCLUDED_PATHS or name.endswith((".pyc", ".sqlite", ".sqlite-shm", ".sqlite-wal", ".log")):
                continue
            if source.is_symlink():
                raise StarterError(f"Cannot generate from template symlink {source}")
            yield relative, source


def overlay_files(repository: Path, options: AppOptions) -> dict[Path, Path]:
    base = repository / "templates" / "base"
    if not (base / "Cargo.toml").is_file():
        raise StarterError("The repository does not contain a Laravel Rust base template.")
    files = dict(source_files(base))
    overlay = repository / "profiles" / "examples"
    if options.examples:
        example_files = dict(source_files(overlay))
        if not example_files:
            raise StarterError("The Studio example assets are missing from the repository.")
        files.update(example_files)
    if not options.customers:
        excluded_customer_files = {
            "database/migrations/0002_01_01_000041_create_customers.rs",
            "resources/js/pages/Starter/Customer.tsx",
        }
        files = {relative: source for relative, source in files.items() if relative.as_posix() not in excluded_customer_files}
    if not options.docker:
        files = {relative: source for relative, source in files.items() if str(relative) not in DOCKER_FILES}
    return files


def replace_unique(text: str, pattern: str, replacement: str, description: str) -> str:
    result, count = re.subn(pattern, lambda _: replacement, text, flags=re.MULTILINE)
    if count != 1:
        raise StarterError(f"Expected one {description} in the upstream template, found {count}.")
    return result


def update_env(text: str, values: dict[str, str]) -> str:
    for key, value in values.items():
        pattern = rf"^{re.escape(key)}=.*$"
        if re.search(pattern, text, flags=re.MULTILINE):
            text = replace_unique(text, pattern, f"{key}={value}", key)
        else:
            text = text.rstrip("\n") + f"\n{key}={value}\n"
    return text


def configure_generated_app(folder: Path, options: AppOptions) -> None:
    cargo_path = folder / "Cargo.toml"
    manifest = read_text(cargo_path)
    original_name = tomllib.loads(manifest)["package"]["name"]
    manifest = replace_unique(manifest, rf'^name = "{re.escape(original_name)}"$',
                              f'name = "{options.identifier}"', "Cargo package name")
    manifest = replace_unique(manifest, r"^default = \[.*\]$",
                              f"default = {json.dumps(options.features)}", "Cargo default features")
    write_text(cargo_path, manifest)
    cargo_lock = folder / "Cargo.lock"
    if cargo_lock.is_file():
        lock = read_text(cargo_lock)
        locked_names = {pkg["name"] for pkg in tomllib.loads(lock).get("package", [])}
        if original_name in locked_names:
            write_text(cargo_lock, replace_unique(lock, rf'^name = "{re.escape(original_name)}"$',
                                                  f'name = "{options.identifier}"', "Cargo lock package name"))
        else:
            raise StarterError(f"The Cargo lockfile is missing template package {original_name}")

    package_path = folder / "package.json"
    package = json.loads(read_text(package_path))
    package = {"name": options.identifier, **{key: value for key, value in package.items() if key != "name"}}
    write_text(package_path, json_text(package))
    lock_path = folder / "package-lock.json"
    if lock_path.is_file():
        lock = json.loads(read_text(lock_path))
        lock["name"] = options.identifier
        lock["packages"][""]["name"] = options.identifier
        write_text(lock_path, json_text(lock))

    db_url = (
        "sqlite://database/database.sqlite?mode=rwc"
        if options.database == "sqlite"
        else f"postgres://starter:starter@127.0.0.1:5432/{options.identifier.replace('-', '_')}"
    )
    env_path = folder / ".env.example"
    values = {
        "APP_NAME": json.dumps(options.name, ensure_ascii=False),
        "APP_BINARY": options.identifier,
        "APP_KEY": "",
        "DB_CONNECTION": options.database,
        "DATABASE_URL": db_url,
        "FILESYSTEM_DISK": options.storage,
        "STARTER_PROFILE": options.profile,
        "STARTER_LOCALE": options.locale,
        "STARTER_THEME": options.theme,
    }
    example = update_env(read_text(env_path), values)
    write_text(env_path, example)
    key = base64.b64encode(os.urandom(32)).decode("ascii")
    local = folder / ".env"
    write_text(local, update_env(example, {"APP_KEY": f"base64:{key}"}))
    if os.name != "nt":
        local.chmod(0o600)
    write_text(folder / "starter.json", json_text(asdict(options)))
    compose = folder / ".env.compose.example"
    if compose.is_file():
        compose_values = {"APP_BINARY": options.identifier}
        if options.database == "postgres":
            compose_values.update({
                "DB_CONNECTION": "postgres",
                "COMPOSE_PROFILES": "postgres",
                "COMPOSE_DATABASE_URL": "postgres://starter:URL_ENCODED_PASSWORD@postgres:5432/starter",
            })
        write_text(compose, update_env(read_text(compose), compose_values))


def new_app(repository: Path, args: argparse.Namespace) -> None:
    options = app_options(args)
    destination = Path(args.target or options.identifier).expanduser().absolute()
    if destination.exists() or destination.is_symlink():
        raise StarterError(f"Target already exists: {destination}. Choose a new directory.")
    if not destination.parent.is_dir():
        raise StarterError(f"Create the target parent directory first: {destination.parent}")
    files = overlay_files(repository, options)
    if args.dry_run:
        print(f"Application {destination} ({options.profile}, {options.database})")
        for path in sorted([*files, Path(".env"), Path("starter.json")]):
            print(f"  create {path.as_posix()}")
        return

    new_folder = Path(tempfile.mkdtemp(prefix=".starter-new-", dir=destination.parent))
    try:
        for relative, source in files.items():
            target = new_folder / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(source, target)
        configure_generated_app(new_folder, options)
        try:
            destination.mkdir()
        except FileExistsError as error:
            raise StarterError(f"Target appeared during generation: {destination}") from error
        created_paths = []
        try:
            for entry in new_folder.iterdir():
                entry.rename(destination / entry.name)
                created_paths.append(destination / entry.name)
        except OSError:
            for path in reversed(created_paths):
                path.rename(new_folder / path.name)
            destination.rmdir()
            raise
    finally:
        shutil.rmtree(new_folder)
    print(f"Created {options.profile} app in {destination}")
    print("Run npm ci and then cargo run -- migrate in the generated directory.")
    print("Run npm run dev to start the web server, queue worker and Vite.")


def command(app: Path, args: list[str], *, capture: bool = False) -> subprocess.CompletedProcess:
    binary = shutil.which(args[0])
    if binary is None:
        raise StarterError(f"Command not found: {args[0]}. Install it and add it to PATH.")
    return subprocess.run([binary, *args[1:]], cwd=app, check=True, capture_output=capture,
                          text=capture, encoding="utf-8" if capture else None)


def get_app(app: Path) -> Path:
    if not (app / "Cargo.toml").is_file() or not (app / "package.json").is_file():
        raise StarterError(f"{app} is missing Cargo.toml or package.json.")
    return app


def env_values(path: Path) -> dict[str, str]:
    if not path.is_file():
        return {}
    values = {}
    for line in read_text(path).splitlines():
        if "=" in line and not line.lstrip().startswith("#"):
            key, value = line.split("=", 1)
            values[key.strip()] = value.strip().strip('"').strip("'")
    return values


def doctor(app: Path, deep: bool) -> None:
    errors = []

    def report(label: str, valid: bool, detail: str) -> None:
        print(f'{"OK" if valid else "ERROR"} {label}: {detail}')
        if not valid:
            errors.append(label)

    def version(args: list[str]) -> str:
        try:
            return command(app, args, capture=True).stdout.strip()
        except (StarterError, subprocess.CalledProcessError) as error:
            return str(error)

    rust = version(["rustc", "--version"])
    rust_version = re.search(r"rustc (\d+)\.(\d+)", rust)
    report("Rust", bool(rust_version and tuple(map(int, rust_version.groups())) >= (1, 99)),
           f"{rust}. Requires Rust 1.99 or newer.")
    cargo = version(["cargo", "--version"])
    report("Cargo", cargo.startswith("cargo "), cargo)
    laravel = version(["laravel", "--version"])
    if not laravel.startswith("Command not found:"):
        report("Laravel Rust CLI", laravel.startswith("Laravel CLI"), f"{laravel}. Check which Laravel binary is on PATH.")
    else:
        print("INFO Laravel Rust CLI is optional after generation. Cargo runs the application commands.")
    node = version(["node", "--version"])
    node_version = re.match(r"v(\d+)\.(\d+)\.", node)
    node_supported = False
    if node_version:
        major, minor = map(int, node_version.groups())
        node_supported = major >= 26 or (major == 24 and minor >= 11) or (major == 22 and minor >= 18)
    report("Node", node_supported, f"{node}. Requires Node 22.18+, 24.11+ or 26+.")
    npm = version(["npm", "--version"])
    report("npm", bool(re.match(r"\d+\.\d+\.\d+", npm)), npm)
    report("Frontend dependencies", (app / "node_modules").is_dir(), "Run npm ci if missing.")
    local_env = env_values(app / ".env")
    report("Local configuration", bool(local_env), "Use .env.example if .env is missing.")
    app_key = os.environ.get("APP_KEY", local_env.get("APP_KEY", ""))
    report("Application key", bool(app_key), "Run cargo run -- key:generate if missing.")
    db_url = os.environ.get("DATABASE_URL", local_env.get("DATABASE_URL", ""))
    scheme = urlsplit(db_url).scheme
    report("Database configuration", scheme in {"sqlite", "postgres", "postgresql"},
           f"Dialect {scheme or 'missing'}. Set DATABASE_URL in .env.")
    report("Migrations source", any((app / "database" / "migrations").glob("*.rs")),
           "database/migrations")
    if db_url.startswith(("postgres:", "postgresql:")):
        print("INFO PostgreSQL requires a reachable service. Use --deep to check migrations.")
    if local_env.get("FILESYSTEM_DISK") == "s3":
        configured = all(os.environ.get(key, local_env.get(key)) for key in (
            "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_BUCKET"
        ))
        report("S3 credentials", configured, "Set AWS credentials and AWS_BUCKET before running.")
    if deep and not errors:
        command(app, ["cargo", "run", "--locked", "--", "migrate:status"])
    if errors:
        raise StarterError(f"{len(errors)} development checks failed.")


def verify(app: Path, browsers: bool, audit: bool) -> None:
    scripts = json.loads(read_text(app / "package.json")).get("scripts", {})
    commands = [
        ["cargo", "fmt", "--check"],
        ["cargo", "clippy", "--locked", "--all-targets", "--", "-D", "warnings"],
        ["cargo", "test", "--locked"],
        ["npm", "run", "check"],
        ["npm", "run", "types:check"],
        ["npm", "run", "build"],
    ]
    for name in ("test:components", "test:contracts"):
        if name in scripts:
            commands.append(["npm", "run", name])
    if browsers:
        if "test:e2e" not in scripts:
            raise StarterError("This app does not declare the test:e2e npm script.")
        commands.append(["npm", "run", "test:e2e"])
    if audit:
        commands.extend([["cargo", "audit"], ["npm", "audit"]])
    for args in commands:
        print(f"$ {' '.join(args)}", flush=True)
        command(app, args)


def list_components(app: Path) -> None:
    components = set()
    for folder in ("components", "studio"):
        root = app / "resources" / "js" / folder
        for path in root.rglob("*.tsx"):
            for name in re.findall(r"^export (?:default )?(?:function|const|class) ([A-Z]\w+)", read_text(path), re.M):
                components.add((name, path.relative_to(app).as_posix()))
    if not components:
        raise StarterError("No named React component exports were found.")
    for name, path in sorted(components):
        print(f"{name:<32} {path}")


FIELD_KINDS = {
    "string": ("String", "string", 'string("{name}")'),
    "email": ("String", "string", 'string("{name}")'),
    "text": ("String", "string", 'text("{name}")'),
    "integer": ("i64", "string", 'big_integer("{name}")'),
    "decimal": ("Decimal", "string", 'decimal("{name}", 18, 4)'),
    "boolean": ("bool", "boolean", 'boolean("{name}")'),
    "date": ("String", "string", 'text("{name}")'),
    "datetime": ("String", "string", 'text("{name}")'),
    "uuid": ("String", "string", 'text("{name}")'),
    "enum": ("String", "", 'text("{name}")'),
    "json": ("String", "string", 'text("{name}")'),
    "relation": ("i64", "string", 'big_integer("{name}")'),
}

RUST_KINDS = {
    "string": "String", "email": "Email", "text": "Text", "integer": "Integer",
    "decimal": "Decimal", "boolean": "Boolean", "date": "Date", "datetime": "DateTime",
    "uuid": "Uuid", "enum": "Enum", "json": "Json", "relation": "Relation",
}

RESERVED_FIELDS = {
    "id", "tenant_id", "scope_id", "created_at", "updated_at", "deleted_at",
    "as", "async", "await", "break", "const", "continue", "crate", "dyn", "else", "enum",
    "extern", "false", "fn", "for", "gen", "if", "impl", "in", "let", "loop", "match",
    "mod", "move", "mut", "pub", "ref", "return", "self", "static", "struct", "super",
    "trait", "true", "try", "type", "union", "unsafe", "use", "where", "while", "yield",
    "abstract", "become", "box", "do", "final", "macro", "override", "priv", "typeof",
    "unsized", "virtual",
}

CATALOG = Path("tools/starter-catalog.json")
REGISTRY = Path("src/starter/generated/mod.rs")
GENERATED = REGISTRY.parent


@dataclass(frozen=True)
class Field:
    name: str
    kind: str
    label: str
    required: bool = True
    searchable: bool = False
    filterable: bool = False
    sortable: bool = False
    unique: bool = False
    values: tuple[str, ...] = ()
    table: str | None = None

    @property
    def rust_kind(self) -> str:
        variant = f"Kind::{RUST_KINDS[self.kind]}"
        if self.kind == "enum":
            choices = ", ".join(rust_string(value) for value in self.values)
            return f"{variant}(&[{choices}])"
        if self.kind == "relation":
            return f"{variant}({rust_string(self.table)})"
        return variant

    @property
    def rust_type(self) -> str:
        kind = FIELD_KINDS[self.kind][0]
        return kind if self.required else f"Option<{kind}>"

    @property
    def ts_type(self) -> str:
        kind = FIELD_KINDS[self.kind][1]
        if self.kind == "enum":
            kind = " | ".join(ts_string(value) for value in self.values)
        return kind if self.required else f"{kind} | null"


@dataclass(frozen=True)
class Resource:
    name: str
    module: str
    label: str
    singular: str
    plural: str
    tenant_scoped: bool
    auditable: bool
    tests: bool
    fields: tuple[Field, ...]

    @property
    def key(self) -> str:
        return f"{self.module}.{self.plural}"

    @property
    def scope(self) -> str:
        return self.module.replace("-", "_")

    @property
    def table(self) -> str:
        return f"{self.scope}_{self.plural.replace('-', '_')}"

    @property
    def base_path(self) -> str:
        return f"/{self.module}/{self.plural}"

    def entry(self) -> dict[str, Any]:
        return {
            "name": self.name,
            "module": self.module,
            "key": self.key,
            "table": self.table,
            "path": f"{self.module}/{self.singular}.rs",
            "label": self.label,
            "tenant_scoped": self.tenant_scoped,
        }


def rust_string(value: str | None) -> str:
    return json.dumps(value, ensure_ascii=False)


def ts_string(value: str) -> str:
    quoted = json.dumps(value, ensure_ascii=False)
    if value.count("'") > value.count('"'):
        return quoted
    return "'" + quoted[1:-1].replace(r'\"', '"').replace("'", r"\'") + "'"


def catalog_text(value: dict) -> str:
    text = json_text(value)
    for dashboard in value["dashboards"].values():
        entries = dashboard["resources"]
        if not entries:
            continue
        multiline = '"resources": [\n' + ',\n'.join(
            '                ' + json.dumps(entry) for entry in entries
        ) + '\n            ]'
        compact = '"resources": ' + json.dumps(entries)
        if len(compact) + 12 <= 120:
            text = text.replace(multiline, compact)
    return text


def pascal_words(name: str) -> str:
    words = re.sub(r"([A-Z])([A-Z][a-z])", r"\1 \2", name)
    return re.sub(r"([a-z0-9])([A-Z])", r"\1 \2", words)


def pluralize(slug: str) -> str:
    if re.search(r"[^aeiou]y$", slug):
        return slug[:-1] + "ies"
    if slug.endswith(("ch", "sh", "s", "x", "z")):
        return slug + "es"
    return slug + "s"


def require_keys(options: dict, allowed: set[str], subject: str) -> None:
    extra = set(options) - allowed
    if extra:
        raise StarterError(f"Unknown {subject} options: {', '.join(sorted(extra))}")


def label_string(value: str, subject: str) -> str:
    if not isinstance(value, str) or not 1 <= len(value) <= 100 or CONTROL.search(value):
        raise StarterError(f"{subject} must be 1–100 visible characters.")
    return value


def boolean(options: dict, field_name: str, default: bool) -> bool:
    value = options.get(field_name, default)
    if not isinstance(value, bool):
        raise StarterError(f"{field_name} must be a boolean.")
    return value


def validate_field(name: str, options: Any) -> Field:
    if (
        not isinstance(name, str) or FIELD_PATTERN.fullmatch(name) is None
        or len(name) > 30 or name in RESERVED_FIELDS
    ):
        raise StarterError(f"Invalid or reserved field name: {name}. Use lowercase snake_case.")
    if isinstance(options, str):
        options = {"type": options}
    if not isinstance(options, dict):
        raise StarterError(f"Field {name} must be a type or an object.")
    require_keys(options, {"type", "format", "label", "required", "searchable", "filterable",
                           "sortable", "unique", "values", "table"}, f"field {name}")
    kind = options.get("type")
    if not isinstance(kind, str) or kind not in FIELD_KINDS:
        raise StarterError(f"Field {name} has unsupported type {kind!r}.")
    field_format = options.get("format")
    if field_format is not None:
        if field_format == "email" and kind == "string":
            kind = "email"
        else:
            raise StarterError(f"Unsupported format {field_format!r} for {name}.")
    values = options.get("values", [])
    if kind == "enum":
        if not isinstance(values, list) or not 1 <= len(values) <= 30:
            raise StarterError(f"Enum field {name} needs 1–30 values.")
        values = [require_slug(value, f"Enum value in {name}") for value in values]
        if len(set(values)) != len(values):
            raise StarterError(f"Enum field {name} has duplicate values.")
    elif "values" in options:
        raise StarterError(f"Only enum fields accept values: {name}.")
    table = options.get("table")
    if kind == "relation":
        if not isinstance(table, str) or FIELD_PATTERN.fullmatch(table) is None or len(table) > 55:
            raise StarterError(f"Relation {name} requires the snake_case table of a generated resource.")
    elif "table" in options:
        raise StarterError(f"Only relation fields accept a table: {name}.")
    required = boolean(options, "required", True)
    searchable = boolean(options, "searchable", False)
    filterable = boolean(options, "filterable", False)
    sortable = boolean(options, "sortable", False)
    unique = boolean(options, "unique", False)
    if searchable and kind not in {"string", "email", "text", "enum", "uuid"}:
        raise StarterError(f"Field {name} cannot use text search with type {kind}.")
    if kind == "json" and (filterable or sortable or unique):
        raise StarterError(f"JSON field {name} cannot be a scalar filter, sort or constraint.")
    return Field(
        name=name, kind=kind, label=label_string(options.get("label", name.replace("_", " ").capitalize()), "Field label"),
        required=required, searchable=searchable, filterable=filterable, sortable=sortable,
        unique=unique, values=tuple(values), table=table,
    )


def cli_fields(short: str) -> dict[str, Any]:
    fields = {}
    for expression in short.split(","):
        match = re.fullmatch(r"([a-z0-9_]+):([a-z]+)(?:\(([^)]+)\))?(\?)?", expression.strip())
        if not match:
            raise StarterError(f"Invalid field {expression!r}. Use name:type or name:type?.")
        name, kind, argument, optional = match.groups()
        if name in fields:
            raise StarterError(f"Field {name} appears twice.")
        options = {"type": kind, "required": optional is None}
        if kind == "enum" and argument is not None:
            options["values"] = argument.split("|")
        elif kind == "relation" and argument is not None:
            options["table"] = argument
        elif argument is not None:
            raise StarterError(f"Type {kind} does not accept an argument.")
        fields[name] = options
    return fields


def tenancy_enabled(app: Path) -> bool:
    manifest = tomllib.loads(read_text(app / "Cargo.toml"))
    return "tenancy" in manifest.get("features", {}).get("default", [])


def validate_resource(spec: Any, app: Path) -> Resource:
    if not isinstance(spec, dict):
        raise StarterError("Resource specification must be a JSON object.")
    require_keys(spec, {"resource", "module", "label", "plural", "tenant_scoped", "auditable",
                        "tests", "fields"}, "resource")
    name = spec.get("resource")
    if not isinstance(name, str) or not NAME_PATTERN.fullmatch(name) or len(name) > 35:
        raise StarterError("Resource name must use ASCII PascalCase, for example SupplierContact.")
    singular = pascal_words(name).replace(" ", "-").lower()
    plural = require_slug(spec.get("plural", pluralize(singular)), "Resource plural")
    module = require_slug(spec.get("module", "admin"), "Module identifier")
    label = label_string(spec.get("label", plural.replace("-", " ").capitalize()), "Resource label")
    fields = spec.get("fields")
    if not isinstance(fields, dict) or not 1 <= len(fields) <= 32:
        raise StarterError("Resource specification must contain between 1 and 32 fields.")
    available = tenancy_enabled(app)
    tenant = boolean(spec, "tenant_scoped", available)
    if tenant and not available:
        raise StarterError("Tenant-scoped resources require an application generated with tenancy.")
    if len(f"{module}_{plural}") > 50:
        raise StarterError("Module and plural are too long for portable SQL table names.")
    return Resource(
        name, module, label, singular, plural, tenant, boolean(spec, "auditable", False),
        boolean(spec, "tests", True),
        tuple(validate_field(key, value) for key, value in fields.items()),
    )


def duplicate_free(pairs: list[tuple[str, Any]]) -> dict[str, Any]:
    result = {}
    for key, value in pairs:
        if key in result:
            raise StarterError(f"Repeated JSON key: {key}")
        result[key] = value
    return result


def specification(path: Path) -> Any:
    return json.loads(read_text(path), object_pairs_hook=duplicate_free)


def rust_bool(value: bool) -> str:
    return "true" if value else "false"


def migration(content: Resource) -> str:
    lines = [
        "use laravel::db::AnyTransaction;",
        "",
        "pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {",
        "    tx.schema()",
        f'        .create("{content.table}", |table| {{',
        "            table.id();",
        '            table.big_integer("scope_id");',
    ]
    for item in content.fields:
        method = FIELD_KINDS[item.kind][2].format(name=item.name)
        nullable = "" if item.required else ".nullable()"
        lines.append(f"            table.{method}{nullable};")
    lines.extend([
        "            table.timestamps();",
        f'            table.unique(["scope_id", "id"]).name("{sql_index(content.table, "scope_id_id", "u")}");',
    ])
    for item in content.fields:
        if item.unique or item.filterable or item.sortable or item.kind == "relation":
            method = "unique" if item.unique else "index"
            prefix = "u" if item.unique else "i"
            lines.append(
                f'            table.{method}(["scope_id", "{item.name}"])'
                f'.name("{sql_index(content.table, item.name, prefix)}");'
            )
        if item.kind == "relation":
            lines.extend([
                f'            table.foreign(["scope_id", "{item.name}"])',
                f'                .references("{item.table}", ["scope_id", "id"])',
                f'                .name("{sql_index(content.table, item.name, "f")}")',
                "                .restrict_on_delete();",
            ])
    lines.extend(["        })", "        .await", "}", ""])
    return "\n".join(lines)


def sql_index(table: str, field: str, prefix: str) -> str:
    name = f"{prefix}_{table}_{field}"
    if len(name) <= 60:
        return name
    digest = sha256(name.encode("ascii")).hexdigest()[:12]
    return f"{name[:47]}_{digest}"


def resource_rust(item: Resource) -> str:
    lines = [
        "use laravel::model::model;",
        "use laravel::prelude::Router;",
        "use laravel::time::Timestamp;",
    ]
    if any(field.kind == "decimal" for field in item.fields):
        lines.append("use laravel::numeric::Decimal;")
    lines.extend([
        "",
        "use crate::starter::resources::{Field, Kind, Resource, register};",
        "",
        f'#[model(table = "{item.table}")]',
        f"pub struct {item.name} {{",
        "    pub id: i64,",
        "    pub scope_id: i64,",
    ])
    lines.extend(f"    pub {field.name}: {field.rust_type}," for field in item.fields)
    lines.extend([
        "    pub created_at: Timestamp,",
        "    pub updated_at: Timestamp,",
        "}",
        "",
        "pub static RESOURCE: Resource = Resource {",
        f"    key: {rust_string(item.key)},",
        f"    label: {rust_string(item.label)},",
        f"    table: {rust_string(item.table)},",
        f"    base_path: {rust_string(item.base_path)},",
        f"    tenant_scoped: {rust_bool(item.tenant_scoped)},",
        f"    auditable: {rust_bool(item.auditable)},",
        "    fields: &[",
    ])
    for field in item.fields:
        lines.extend([
            "        Field {",
            f"            name: {rust_string(field.name)},",
            f"            label: {rust_string(field.label)},",
            f"            kind: {field.rust_kind},",
            f"            required: {rust_bool(field.required)},",
            f"            searchable: {rust_bool(field.searchable)},",
            f"            filterable: {rust_bool(field.filterable)},",
            f"            sortable: {rust_bool(field.sortable)},",
            f"            unique: {rust_bool(field.unique)},",
            "        },",
        ])
    lines.extend([
        "    ],",
        "};",
        "",
        "pub fn routes(router: &mut Router) {",
        "    register(router, &RESOURCE);",
        "}",
        "",
    ])
    return "\n".join(lines)


def ts_contract(item: Resource) -> str:
    lines = ["// Generated from the same field specification as the Rust resource."]
    lines.extend(["", f"export interface {item.name}Fields {{"])
    lines.extend(f"    {field.name}: {field.ts_type};" for field in item.fields)
    lines.extend([
        "}",
        "",
        f"export interface {item.name}Row extends {item.name}Fields {{",
        "    id: number;",
        "}",
        "",
    ])
    return "\n".join(lines)


def resource_test(item: Resource) -> str:
    columns = ", ".join(rust_string(field.name) for field in item.fields)
    return f"""use app::models::User;
use laravel::db;
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn resource_migration_and_route_are_available(app: Application) -> laravel::Result<()> {{
    assert!(db::default_connection()?.schema().has_columns("{item.table}", [{columns}]).await?);
    app.get("{item.base_path}")
        .header("Accept", "application/json")
        .await
        .assert_status(401);
    Ok(())
}}

#[laravel::test]
async fn unprivileged_user_cannot_list_resource(app: Application) -> laravel::Result<()> {{
    let user = create!(User {{
        name: "Unprivileged {item.name} user",
        email: "unprivileged-{item.singular}@example.test",
        email_verified_at: laravel::now(),
        password: "generated-test-fixture",
    }})
    .await?;

    app.get("{item.base_path}")
        .acting_as(&user)
        .await
        .assert_status(403);
    Ok(())
}}
"""


def read_catalog(app: Path) -> dict:
    catalog = specification(app / CATALOG)
    if not isinstance(catalog, dict) or set(catalog) != {"modules", "resources", "dashboards"}:
        raise StarterError("The local starter catalog is invalid.")
    return catalog


def registry_id(path: str) -> str:
    slug = path.removesuffix(".rs").replace("/", "_").replace("-", "_")
    return "generated_" + slug + "_" + sha256(path.encode("ascii")).hexdigest()[:8]


def registry(catalog: dict) -> str:
    lines = [
        "// This index is maintained by tools/starter.py.",
        "use laravel::prelude::Router;",
        "",
        "use crate::starter::resources::Resource;",
    ]
    entries = [*catalog["resources"].values(), *catalog["dashboards"].values()]
    for item in entries:
        path = item["path"]
        lines.extend(["", f"#[path = {rust_string(path)}]", f"pub mod {registry_id(path)};"])
    values = [f"&{registry_id(item['path'])}::RESOURCE" for item in catalog["resources"].values()]
    lines.extend(["", "static RESOURCES: &[&Resource] = &[", *[f"    {name}," for name in values], "];"])
    lines.extend(["", "pub fn resources() -> &'static [&'static Resource] {", "    RESOURCES", "}"])
    router_argument = "router" if entries else "_router"
    lines.extend(["", f"pub fn routes({router_argument}: &mut Router) {{"])
    lines.extend(f"    {registry_id(item['path'])}::routes(router);" for item in entries)
    lines.extend(["}", ""])
    return "\n".join(lines)


def resource_files(app: Path, item: Resource, catalog: dict, start: datetime) -> dict[Path, str]:
    if item.key in catalog["resources"]:
        raise StarterError(f"Resource {item.key} already exists.")
    for entry in catalog["resources"].values():
        if item.table == entry["table"]:
            raise StarterError(f"Resource table {item.table} is already registered.")
        if any(field.table == entry["table"] for field in item.fields) and (
            item.tenant_scoped != entry["tenant_scoped"]
        ):
            raise StarterError(f"Relation to {entry['table']} crosses different scope types.")
    tables = {entry["table"] for entry in catalog["resources"].values()} | {item.table}
    for field in item.fields:
        if field.table and field.table not in tables:
            raise StarterError(f"Generate related table {field.table} before {item.key}.")
    if any((app / "database" / "migrations").glob(f"*_create_{item.table}_table.rs")):
        raise StarterError(f"Migration already exists for table {item.table}.")

    timestamp = start.strftime("%Y_%m_%d_%H%M%S")
    migration_path = Path(f"database/migrations/{timestamp}_create_{item.table}_table.rs")
    files = {
        migration_path: migration(item),
        GENERATED / item.module / f"{item.singular}.rs": resource_rust(item),
        Path(f"resources/js/types/generated/{item.module}/{item.singular}.ts"): ts_contract(item),
    }
    if item.tests:
        files[Path(f"tests/generated_{item.table}.rs")] = resource_test(item)
    catalog["resources"][item.key] = item.entry()
    return files


def module_files(module: str, label: str, catalog: dict) -> dict[Path, str]:
    if module in catalog["modules"]:
        return {}
    selected_label = label_string(label, "Module label")
    catalog["modules"][module] = {"label": selected_label}
    text = f"""# {selected_label}

Generated resource descriptors for this module live in `src/starter/generated/{module}`.
The application registers each resource through Laravel Rust routes and uses the shared Inertia pages.

For a new resource in this module, generate a model, migration, route, and frontend contract:

```bash
python tools/starter.py make:resource Record --module {module} --fields name:string
cargo run -- migrate
```
"""
    return {Path(f"docs/modules/{module}.md"): text}


def format_rust(app: Path, code: str) -> str:
    formatter = shutil.which("rustfmt")
    if formatter is None:
        raise StarterError("Install the Rust formatter with rustup component add rustfmt.")
    result = subprocess.run(
        [formatter, "--edition", "2024", "--config", "skip_children=true", "--emit", "stdout"],
        input=code, cwd=app, text=True, encoding="utf-8", capture_output=True,
    )
    if result.returncode:
        raise StarterError(f"Formatting generated Rust failed: {result.stderr.strip()}")
    return result.stdout


def safe_generated_path(app: Path, relative: Path) -> Path:
    path = app / relative
    for ancestor in [path, *path.parents]:
        if ancestor == app:
            return path
        if ancestor.is_symlink():
            raise StarterError(f"Refusing to generate through symlink {ancestor}")
    raise StarterError(f"Generated path is outside the application: {relative}")


def verify_plan(app: Path, files: dict[Path, str], previous: dict) -> None:
    for relative in files:
        target = safe_generated_path(app, relative)
        if target.exists():
            raise StarterError(f"Refusing to overwrite {relative.as_posix()}.")
    registry_path = safe_generated_path(app, REGISTRY)
    safe_generated_path(app, CATALOG)
    current = re.sub(r",(?=\])", "", re.sub(r"\s+", "", read_text(registry_path)))
    expected = re.sub(r",(?=\])", "", re.sub(r"\s+", "", registry(previous)))
    if current != expected:
        raise StarterError(f"{REGISTRY.as_posix()} differs from the catalog. Restore its generated index before continuing.")


def apply_plan(app: Path, files: dict[Path, str], before: dict, after: dict, dry_run: bool) -> None:
    verify_plan(app, files, before)
    for relative in sorted(files):
        print(f"  create {relative.as_posix()}")
    print(f"  update {REGISTRY.as_posix()}")
    print(f"  update {CATALOG.as_posix()}")
    if dry_run:
        return

    lock = app / ".starter-generate.lock"
    try:
        handle = lock.open("x", encoding="utf-8")
    except FileExistsError as error:
        raise StarterError("Another scaffold command is active. If it ended unexpectedly, remove .starter-generate.lock.") from error
    with handle:
        try:
            if read_catalog(app) != before:
                raise StarterError("The resource catalog changed during planning. Retry the generation command.")
            verify_plan(app, files, before)
            prepared = {
                relative: format_rust(app, content) if relative.suffix == ".rs" else content
                for relative, content in files.items()
            }
            tracked = {
                REGISTRY: format_rust(app, registry(after)),
                CATALOG: catalog_text(after),
            }
            old = {relative: read_text(app / relative) for relative in tracked}
            created = []
            replaced = []
            try:
                for relative, content in prepared.items():
                    target = app / relative
                    target.parent.mkdir(parents=True, exist_ok=True)
                    with target.open("x", encoding="utf-8", newline="\n") as file:
                        created.append(target)
                        file.write(content)
                for relative, content in tracked.items():
                    replace_file(app / relative, content)
                    replaced.append(relative)
            except BaseException:
                for relative in reversed(replaced):
                    replace_file(app / relative, old[relative])
                for path in reversed(created):
                    path.unlink()
                raise
        finally:
            handle.close()
            lock.unlink()


def replace_file(path: Path, content: str) -> None:
    temporary = tempfile.NamedTemporaryFile(
        mode="w", encoding="utf-8", newline="\n", prefix=".starter-", dir=path.parent, delete=False,
    )
    with temporary:
        temporary.write(content)
    try:
        os.replace(temporary.name, path)
    finally:
        Path(temporary.name).unlink(missing_ok=True)


def make_resource(app: Path, args: argparse.Namespace) -> None:
    if args.spec and (args.name or args.fields or args.module or args.audit or args.tenant is not None
                      or args.tests is not None):
        raise StarterError("Supply a JSON specification or inline resource options.")
    if args.spec:
        source = specification(args.spec)
    else:
        if not args.name or not args.fields:
            raise StarterError("Supply a resource name and --fields, or use --spec with a JSON file.")
        source = {
            "resource": args.name,
            "module": args.module or "admin",
            "auditable": args.audit,
            "fields": cli_fields(args.fields),
        }
        if args.tenant is not None:
            source["tenant_scoped"] = args.tenant
        if args.tests is not None:
            source["tests"] = args.tests
    item = validate_resource(source, app)
    before = read_catalog(app)
    after = json.loads(json.dumps(before))
    files = module_files(item.module, item.module.replace("-", " ").capitalize(), after)
    files.update(resource_files(app, item, after, datetime.now(timezone.utc)))
    apply_plan(app, files, before, after, args.dry_run)


def make_module(app: Path, args: argparse.Namespace) -> None:
    if args.spec and (args.name or args.label):
        raise StarterError("Supply a JSON specification or an inline module name.")
    if args.spec:
        source = specification(args.spec)
    else:
        source = {"module": args.name, "label": args.label or (args.name or "").replace("-", " ").capitalize()}
    if not isinstance(source, dict):
        raise StarterError("Module specification must be a JSON object.")
    require_keys(source, {"module", "label", "resources"}, "module")
    module = require_slug(source.get("module"), "Module identifier")
    label = source.get("label", module.replace("-", " ").capitalize())
    resources = source.get("resources", [])
    if not isinstance(resources, list) or not all(isinstance(item, dict) for item in resources):
        raise StarterError("Module resources must be an array of resource objects.")
    if any(item.get("module", module) != module for item in resources):
        raise StarterError("All resources in a module specification must use the same module identifier.")

    before = read_catalog(app)
    if module in before["modules"]:
        raise StarterError(f"Module {module} already exists. Add resources with make:resource.")
    after = json.loads(json.dumps(before))
    files = module_files(module, label, after)
    start = datetime.now(timezone.utc)
    for offset, spec in enumerate(resources):
        item = validate_resource(spec | {"module": module}, app)
        additions = resource_files(app, item, after, start + timedelta(seconds=offset))
        collisions = set(files).intersection(additions)
        if collisions:
            raise StarterError(f"Module would generate duplicate paths: {sorted(str(path) for path in collisions)}")
        files.update(additions)
    apply_plan(app, files, before, after, args.dry_run)


def dashboard_rust(slug: str, component: str, resources: list[str]) -> str:
    keys = ", ".join(rust_string(key) for key in resources)
    return f"""use laravel::inertia::{{self, Page, props}};
use laravel::prelude::*;
use serde_json::json;

use crate::models::User;
use crate::starter::generated;

const RESOURCE_KEYS: &[&str] = &[{keys}];

pub fn routes(route: &mut Router) {{
    route.get("/dashboards/{slug}", show);
}}

async fn show(user: Authenticated<User>, request: Request) -> laravel::Result<Page> {{
    let mut metrics = Vec::new();
    for resource in generated::resources().iter().filter(|r| RESOURCE_KEYS.contains(&r.key)) {{
        let scope = match resource.authorize(&request, &user, "read").await {{
            Ok(scope) => scope,
            Err(error) if error.status() == 403 => continue,
            Err(error) => return Err(error),
        }};
        metrics.push(json!({{
            "label": resource.label,
            "value": scope.query(resource.table).count().await?,
            "href": resource.base_path,
        }}));
    }}
    if metrics.is_empty() {{
        return Err(laravel::abort(403));
    }}
    Ok(inertia::render("Starter/Generated/{component}", props! {{ metrics => metrics }}))
}}
"""


def dashboard_tsx(component: str, title: str) -> str:
    value = ts_string(title)
    return f"""import {{ DashboardGrid, PageContainer, PageHeader, StatsCard }} from '@/components/enterprise';
import AppShell from '@/layouts/app-shell';

type Metric = {{ label: string; value: number; href: string }};

export default function {component}({{ metrics }}: {{ metrics: Metric[] }}) {{
    const title = {value};

    return (
        <AppShell title={{title}}>
            <PageContainer>
                <PageHeader title={{title}} />
                <DashboardGrid>
                    {{metrics.map((metric) => (
                        <StatsCard key={{metric.href}} {{...metric}} />
                    ))}}
                </DashboardGrid>
            </PageContainer>
        </AppShell>
    );
}}
"""


def make_dashboard(app: Path, args: argparse.Namespace) -> None:
    slug = require_slug(args.name, "Dashboard identifier")
    title = label_string(args.title or slug.replace("-", " ").title(), "Dashboard title")
    keys = list(dict.fromkeys(key.strip() for key in args.resources.split(",")))
    before = read_catalog(app)
    unknown = set(keys) - set(before["resources"])
    if unknown:
        raise StarterError(f"Unknown resource keys: {', '.join(sorted(unknown))}")
    if slug in before["dashboards"]:
        raise StarterError(f"Dashboard already exists: {slug}")
    component = "Dashboard" + "".join(part.capitalize() for part in slug.split("-"))
    module_path = f"dashboards/{slug}.rs"
    after = json.loads(json.dumps(before))
    after["dashboards"][slug] = {
        "label": title,
        "path": module_path,
        "href": f"/dashboards/{slug}",
        "resources": keys,
    }
    files = {
        GENERATED / module_path: dashboard_rust(slug, component, keys),
        Path(f"resources/js/pages/Starter/Generated/{component}.tsx"): dashboard_tsx(component, title),
    }
    apply_plan(app, files, before, after, args.dry_run)
    print(f"Dashboard route: /dashboards/{slug}")


def parser(repository: Path | None) -> argparse.ArgumentParser:
    cli = argparse.ArgumentParser(description="Scaffold Laravel Rust applications and admin modules.")
    if repository is not None:
        cli.add_argument("--app", type=Path, help="Existing generated app for development commands.")
    sub = cli.add_subparsers(dest="task", required=True)
    bool_arg = argparse.BooleanOptionalAction

    if repository is not None:
        new = sub.add_parser("new", help="Create an autonomous application.")
        new.add_argument("name", help="Display name.")
        new.add_argument("--identifier", help="Cargo package name and directory name.")
        new.add_argument("--target", type=Path, help="New output directory.")
        new.add_argument("--profile", choices=PROFILE_NAMES, default="admin")
        new.add_argument("--database", choices=("sqlite", "postgres"))
        new.add_argument("--locale", choices=LOCALES, default="es-MX")
        new.add_argument("--theme", choices=THEMES, default="system")
        new.add_argument("--storage", choices=("local", "s3"), default="local")
        new.add_argument("--tenancy", action=bool_arg)
        new.add_argument("--customers", action=bool_arg, default=False)
        new.add_argument("--examples", action=bool_arg, default=False)
        new.add_argument("--docker", action=bool_arg, default=True)
        new.add_argument("--dry-run", action="store_true")

    diagnostic = sub.add_parser("doctor", help="Check toolchain, configuration and optional database status.")
    diagnostic.add_argument("--deep", action="store_true", help="Query migration status through Laravel Rust.")
    checks = sub.add_parser("verify", help="Run application checks.")
    checks.add_argument("--browsers", action="store_true", help="Also run the Playwright suite.")
    checks.add_argument("--audit", action="store_true", help="Also audit installed dependencies.")

    resource = sub.add_parser("make:resource", help="Generate a native model and an administrative resource.")
    resource.add_argument("name", nargs="?")
    resource.add_argument("--module")
    resource.add_argument("--fields")
    resource.add_argument("--permissions", action="store_true", help="Permissions are built into every resource.")
    resource.add_argument("--audit", action="store_true")
    resource.add_argument("--tenant", action=bool_arg)
    resource.add_argument("--tests", action=bool_arg)
    resource.add_argument("--spec", type=Path)
    resource.add_argument("--dry-run", action="store_true")

    module = sub.add_parser("make:module", help="Register a module and optionally generate its resources.")
    module.add_argument("name", nargs="?")
    module.add_argument("--label")
    module.add_argument("--spec", type=Path)
    module.add_argument("--dry-run", action="store_true")

    dashboard = sub.add_parser("make:dashboard", help="Add a dashboard page with real, scoped resource counts.")
    dashboard.add_argument("name")
    dashboard.add_argument("--resources", required=True, help="Comma-separated resource keys.")
    dashboard.add_argument("--title")
    dashboard.add_argument("--dry-run", action="store_true")

    sub.add_parser("list:components", help="List the app's named React component exports.")
    return cli


def main(argv: list[str] | None = None, *, repository: Path | None = None) -> int:
    cli = parser(repository)
    args = cli.parse_args(argv)
    try:
        if args.task == "new" and repository is not None:
            new_app(repository, args)
            return 0
        if repository is not None and getattr(args, "app", None) is None:
            raise StarterError("Pass --app PATH or run tools/starter.py inside a generated application.")
        app = get_app(getattr(args, "app", APP_ROOT).expanduser().resolve())
        if args.task == "doctor":
            doctor(app, args.deep)
        elif args.task == "verify":
            verify(app, args.browsers, args.audit)
        elif args.task == "make:resource":
            make_resource(app, args)
        elif args.task == "make:module":
            make_module(app, args)
        elif args.task == "make:dashboard":
            make_dashboard(app, args)
        elif args.task == "list:components":
            list_components(app)
        return 0
    except subprocess.CalledProcessError as error:
        print(f"ERROR Command failed with status {error.returncode}: {' '.join(error.cmd)}", file=sys.stderr)
        return error.returncode or 1
    except (StarterError, OSError, ValueError, KeyError) as error:
        print(f"ERROR {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
