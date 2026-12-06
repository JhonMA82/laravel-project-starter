//! Native code generators owned by the generated application.
//!
//! They replace the former Python scaffold. Every command works offline, inside
//! the application, without Go, Python or access to the starter repository.

use std::collections::BTreeMap;
use std::fmt::Write as _;
use std::fs;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::time::{SystemTime, UNIX_EPOCH};

use laravel::console::clap;
use laravel::console::clap::Parser;
use laravel::console::command;
use serde_json::{Map, Value, json};

const CATALOG: &str = "tools/starter-catalog.json";
const REGISTRY: &str = "src/starter/generated/mod.rs";
const GENERATED: &str = "src/starter/generated";
const LOCK: &str = ".starter-generate.lock";

type Result<T> = std::result::Result<T, String>;

#[derive(Clone, Copy, PartialEq)]
enum Kind {
    String,
    Text,
    Email,
    Integer,
    Decimal,
    Boolean,
    Date,
    DateTime,
    Uuid,
    Enum,
    Json,
    Relation,
}

struct Field {
    name: String,
    kind: Kind,
    label: String,
    required: bool,
    searchable: bool,
    filterable: bool,
    sortable: bool,
    unique: bool,
    values: Vec<String>,
    table: String,
}

struct Resource {
    name: String,
    module: String,
    label: String,
    singular: String,
    plural: String,
    tenant_scoped: bool,
    auditable: bool,
    tests: bool,
    fields: Vec<Field>,
}

impl Resource {
    fn scope(&self) -> String {
        self.module.replace('-', "_")
    }
    fn table(&self) -> String {
        format!("{}_{}", self.scope(), self.plural.replace('-', "_"))
    }
    fn base_path(&self) -> String {
        format!("/{}/{}", self.module, self.plural)
    }
    fn key(&self) -> String {
        format!("{}.{}", self.module, self.plural)
    }
    fn entry(&self) -> Value {
        json!({
            "name": self.name, "module": self.module, "key": self.key(),
            "table": self.table(), "path": format!("{}/{}.rs", self.module, self.singular),
            "label": self.label, "tenant_scoped": self.tenant_scoped,
        })
    }
}

impl Field {
    fn rust_kind(&self) -> String {
        match self.kind {
            Kind::Enum => {
                let values = self
                    .values
                    .iter()
                    .map(|value| rust_string(value))
                    .collect::<Vec<_>>()
                    .join(", ");
                format!("Kind::Enum(&[{}])", values)
            }
            Kind::Relation => format!("Kind::Relation({})", rust_string(&self.table)),
            other => format!("Kind::{}", kind_name(other)),
        }
    }
    fn rust_type(&self) -> String {
        let base = match self.kind {
            Kind::Integer | Kind::Relation => "i64",
            Kind::Decimal => "Decimal",
            Kind::Boolean => "bool",
            _ => "String",
        };
        if self.required {
            base.to_owned()
        } else {
            format!("Option<{base}>")
        }
    }
    fn ts_type(&self) -> String {
        let base = match self.kind {
            Kind::Integer | Kind::Relation => "number",
            Kind::Decimal => "string",
            Kind::Boolean => "boolean",
            Kind::Enum => {
                return self
                    .values
                    .iter()
                    .map(|value| ts_string(value))
                    .collect::<Vec<_>>()
                    .join(" | ");
            }
            Kind::Json => "unknown",
            _ => "string",
        };
        if self.required {
            base.to_owned()
        } else {
            format!("{base} | null")
        }
    }
}

fn kind_name(kind: Kind) -> &'static str {
    match kind {
        Kind::String => "String",
        Kind::Text => "Text",
        Kind::Email => "Email",
        Kind::Integer => "Integer",
        Kind::Decimal => "Decimal",
        Kind::Boolean => "Boolean",
        Kind::Date => "Date",
        Kind::DateTime => "DateTime",
        Kind::Uuid => "Uuid",
        Kind::Enum => "Enum",
        Kind::Json => "Json",
        Kind::Relation => "Relation",
    }
}

fn rust_string(value: &str) -> String {
    serde_json::to_string(value).unwrap_or_else(|_| "\"\"".to_owned())
}

fn ts_string(value: &str) -> String {
    let quoted = rust_string(value);
    if value.matches('\'').count() > value.matches('"').count() {
        return quoted;
    }
    format!(
        "'{}'",
        quoted[1..quoted.len() - 1].replace("\\\"", "\"").replace('\'', "\\'")
    )
}

fn slug(value: &str, subject: &str) -> Result<String> {
    let reserved = [
        "con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9", "lpt1",
        "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9",
    ];
    let valid = !value.is_empty()
        && value.len() <= 48
        && value.bytes().next().is_some_and(|byte| byte.is_ascii_lowercase())
        && value
            .bytes()
            .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || byte == b'-')
        && !value.ends_with('-')
        && !value.starts_with('-')
        && !value.contains("--")
        && !reserved.contains(&value);
    if valid {
        Ok(value.to_owned())
    } else {
        Err(format!("{subject} must be 1–48 lowercase kebab-case characters"))
    }
}

fn label(value: &str, subject: &str) -> Result<String> {
    if value.is_empty() || value.len() > 100 || value.chars().any(char::is_control) {
        return Err(format!("{subject} must be 1–100 visible characters"));
    }
    Ok(value.to_owned())
}

fn pascal_words(name: &str) -> String {
    let mut words = String::new();
    let chars: Vec<char> = name.chars().collect();
    for (index, char) in chars.iter().enumerate() {
        if index > 0 && char.is_uppercase() {
            let previous = chars[index - 1];
            let next_lower = chars.get(index + 1).is_some_and(|next| next.is_lowercase());
            if previous.is_lowercase() || previous.is_ascii_digit() || (previous.is_uppercase() && next_lower) {
                words.push(' ');
            }
        }
        words.push(*char);
    }
    words
}

fn pluralize(slug: &str) -> String {
    let lower = slug.to_ascii_lowercase();
    if lower.len() > 1 && lower.ends_with('y') && !"aeiou".contains(lower.chars().nth(lower.len() - 2).unwrap_or(' ')) {
        return format!("{}ies", &slug[..slug.len() - 1]);
    }
    if lower.ends_with("ch")
        || lower.ends_with("sh")
        || lower.ends_with('s')
        || lower.ends_with('x')
        || lower.ends_with('z')
    {
        return format!("{slug}es");
    }
    format!("{slug}s")
}

fn snake(name: &str) -> String {
    pascal_words(name).replace(' ', "-").to_ascii_lowercase()
}

// Minimal civil-date conversion so migration names need no chrono dependency.
fn timestamp() -> String {
    let seconds = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|value| value.as_secs())
        .unwrap_or(0) as i64;
    let days = seconds.div_euclid(86_400);
    let rem = seconds.rem_euclid(86_400);
    let (year, month, day) = civil_from_days(days);
    format!(
        "{year:04}_{month:02}_{day:02}_{:02}{:02}{:02}",
        rem / 3600,
        (rem % 3600) / 60,
        rem % 60
    )
}

fn civil_from_days(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = if z >= 0 { z } else { z - 146_096 } / 146_097;
    let doe = z - era * 146_097;
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let year = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let day = doy - (153 * mp + 2) / 5 + 1;
    let month = if mp < 10 { mp + 3 } else { mp - 9 };
    (year + i64::from(month <= 2), month, day)
}

fn read_catalog(root: &Path) -> Result<Value> {
    let text = fs::read_to_string(root.join(CATALOG)).map_err(|error| format!("cannot read {CATALOG}: {error}"))?;
    let catalog: Value = serde_json::from_str(&text).map_err(|error| format!("invalid {CATALOG}: {error}"))?;
    if !catalog.is_object() {
        return Err(format!("{CATALOG} is not a JSON object"));
    }
    Ok(catalog)
}

fn object<'a>(catalog: &'a Value, key: &str) -> Result<&'a Map<String, Value>> {
    catalog
        .get(key)
        .and_then(Value::as_object)
        .ok_or_else(|| format!("{CATALOG} is missing the {key} object"))
}

fn registry_id(path: &str) -> String {
    let mut hash: u64 = 0xcbf29ce484222325;
    for byte in path.bytes() {
        hash ^= u64::from(byte);
        hash = hash.wrapping_mul(0x100000001b3);
    }
    let slug = path.trim_end_matches(".rs").replace(['/', '-'], "_");
    format!("generated_{slug}_{hash:08x}")
}

fn registry(catalog: &Value) -> Result<String> {
    let mut out = String::from(
        "// This index is maintained by the native starter generators.\nuse laravel::prelude::Router;\n\nuse crate::starter::resources::Resource;\n",
    );
    let resources = object(catalog, "resources")?;
    let dashboards = object(catalog, "dashboards")?;
    let modules = object(catalog, "modules")?;
    let _ = modules;
    let pages = catalog.get("pages").and_then(Value::as_object);
    let mut entries: Vec<(&Value, bool)> = resources.values().map(|entry| (entry, true)).collect();
    entries.extend(dashboards.values().map(|entry| (entry, false)));
    for (entry, has_resource) in &entries {
        let path = entry
            .get("path")
            .and_then(Value::as_str)
            .ok_or("catalog entry has no path")?;
        let id = registry_id(path);
        writeln!(out, "\n#[path = {}]\npub mod {id};", rust_string(path)).unwrap();
        let _ = has_resource;
    }
    if let Some(pages) = pages {
        for entry in pages.values() {
            let path = entry
                .get("path")
                .and_then(Value::as_str)
                .ok_or("page entry has no path")?;
            let id = registry_id(path);
            writeln!(out, "\n#[path = {}]\npub mod {id};", rust_string(path)).unwrap();
        }
    }
    out.push_str("\nstatic RESOURCES: &[&Resource] = &[\n");
    for entry in resources.values() {
        let id = registry_id(entry.get("path").and_then(Value::as_str).unwrap_or(""));
        writeln!(out, "    &{id}::RESOURCE,").unwrap();
    }
    out.push_str("];\n\npub fn resources() -> &'static [&'static Resource] {\n    RESOURCES\n}\n\n");
    let mut routes = String::new();
    for (entry, _) in &entries {
        let id = registry_id(entry.get("path").and_then(Value::as_str).unwrap_or(""));
        writeln!(routes, "    {id}::routes(router);").unwrap();
    }
    if let Some(pages) = pages {
        for entry in pages.values() {
            let id = registry_id(entry.get("path").and_then(Value::as_str).unwrap_or(""));
            writeln!(routes, "    {id}::routes(router);").unwrap();
        }
    }
    if routes.is_empty() {
        out.push_str("pub fn routes(_router: &mut Router) {}\n");
    } else {
        out.push_str("pub fn routes(router: &mut Router) {\n");
        out.push_str(&routes);
        out.push_str("}\n");
    }
    Ok(out)
}

fn migration(resource: &Resource) -> String {
    let mut out = String::from(
        "use laravel::db::AnyTransaction;\n\npub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {\n    tx.schema()\n        .create(",
    );
    out.push_str(&rust_string(&resource.table()));
    out.push_str(", |table| {\n            table.id();\n            table.big_integer(\"scope_id\");\n");
    for field in &resource.fields {
        let method = match field.kind {
            Kind::String => format!("string({})", rust_string(&field.name)),
            Kind::Text => format!("text({})", rust_string(&field.name)),
            Kind::Email => format!("string({})", rust_string(&field.name)),
            Kind::Integer => format!("big_integer({})", rust_string(&field.name)),
            Kind::Decimal => format!("decimal({}, 18, 4)", rust_string(&field.name)),
            Kind::Boolean => format!("boolean({})", rust_string(&field.name)),
            Kind::Date | Kind::DateTime | Kind::Uuid | Kind::Enum | Kind::Json => {
                format!("text({})", rust_string(&field.name))
            }
            Kind::Relation => format!("big_integer({})", rust_string(&field.name)),
        };
        let nullable = if field.required { "" } else { ".nullable()" };
        writeln!(out, "            table.{method}{nullable};").unwrap();
    }
    out.push_str("            table.timestamps();\n");
    writeln!(
        out,
        "            table.unique([\"scope_id\", \"id\"]).name({});",
        rust_string(&sql_index(&resource.table(), "scope_id_id", "u"))
    )
    .unwrap();
    for field in &resource.fields {
        if field.unique || field.filterable || field.sortable || field.kind == Kind::Relation {
            let method = if field.unique { "unique" } else { "index" };
            let prefix = if field.unique { "u" } else { "i" };
            writeln!(
                out,
                "            table.{method}([\"scope_id\", {}]).name({});",
                rust_string(&field.name),
                rust_string(&sql_index(&resource.table(), &field.name, prefix))
            )
            .unwrap();
        }
        if field.kind == Kind::Relation {
            writeln!(out, "            table.foreign([\"scope_id\", {}])\n                .references({}, [\"scope_id\", \"id\"])\n                .name({})\n                .restrict_on_delete();", rust_string(&field.name), rust_string(&field.table), rust_string(&sql_index(&resource.table(), &field.name, "f"))).unwrap();
        }
    }
    out.push_str("        })\n        .await?;\n    crate::starter::tenancy::protect_postgres(tx, ");
    out.push_str(&rust_string(&resource.table()));
    out.push_str(").await\n}\n");
    out
}

fn sql_index(table: &str, field: &str, prefix: &str) -> String {
    let name = format!("{prefix}_{table}_{field}");
    if name.len() <= 60 {
        return name;
    }
    format!("{}_{}", &name[..47], stable_hash(&name))
}

fn stable_hash(value: &str) -> String {
    let mut hash: u64 = 0xcbf29ce484222325;
    for byte in value.bytes() {
        hash ^= u64::from(byte);
        hash = hash.wrapping_mul(0x100000001b3);
    }
    format!("{hash:012x}")[..12].to_owned()
}

fn resource_rust(resource: &Resource) -> String {
    let mut out =
        String::from("use laravel::model::model;\nuse laravel::prelude::Router;\nuse laravel::time::Timestamp;\n");
    if resource.fields.iter().any(|field| field.kind == Kind::Decimal) {
        out.push_str("use laravel::numeric::Decimal;\n");
    }
    out.push_str("\nuse crate::starter::resources::{Field, Kind, Resource, register};\n\n");
    writeln!(out, "#[model(table = {})]", rust_string(&resource.table())).unwrap();
    writeln!(
        out,
        "pub struct {} {{\n    pub id: i64,\n    pub scope_id: i64,",
        resource.name
    )
    .unwrap();
    for field in &resource.fields {
        writeln!(out, "    pub {}: {},", field.name, field.rust_type()).unwrap();
    }
    out.push_str("    pub created_at: Timestamp,\n    pub updated_at: Timestamp,\n}\n\n");
    out.push_str("pub static RESOURCE: Resource = Resource {\n");
    writeln!(out, "    key: {},", rust_string(&resource.key())).unwrap();
    writeln!(out, "    label: {},", rust_string(&resource.label)).unwrap();
    writeln!(out, "    table: {},", rust_string(&resource.table())).unwrap();
    writeln!(out, "    base_path: {},", rust_string(&resource.base_path())).unwrap();
    writeln!(out, "    tenant_scoped: {},", resource.tenant_scoped).unwrap();
    writeln!(out, "    auditable: {},", resource.auditable).unwrap();
    out.push_str("    fields: &[\n");
    for field in &resource.fields {
        writeln!(out, "        Field {{\n            name: {},\n            label: {},\n            kind: {},\n            required: {},\n            searchable: {},\n            filterable: {},\n            sortable: {},\n            unique: {},\n        }},",
            rust_string(&field.name), rust_string(&field.label), field.rust_kind(),
            field.required, field.searchable, field.filterable, field.sortable, field.unique).unwrap();
    }
    out.push_str("    ],\n};\n\npub fn routes(router: &mut Router) {\n    register(router, &RESOURCE);\n}\n");
    out
}

fn ts_contract(resource: &Resource) -> String {
    let mut out = String::from("// Generated from the same field specification as the Rust resource.\n");
    writeln!(out, "\nexport interface {}Fields {{", resource.name).unwrap();
    for field in &resource.fields {
        writeln!(out, "    {}: {};", field.name, field.ts_type()).unwrap();
    }
    writeln!(
        out,
        "}}\n\nexport interface {}Row extends {}Fields {{\n    id: number;\n}}\n",
        resource.name, resource.name
    )
    .unwrap();
    out
}

fn resource_test(resource: &Resource) -> String {
    let columns = resource
        .fields
        .iter()
        .map(|field| rust_string(&field.name))
        .collect::<Vec<_>>()
        .join(", ");
    format!(
        "use app::models::User;\nuse laravel::db;\nuse laravel::model::create;\nuse laravel::testing::prelude::*;\n\n#[laravel::test]\nasync fn resource_migration_and_route_are_available(app: Application) -> laravel::Result<()> {{\n    assert!(db::default_connection()?.schema().has_columns({}, [{}]).await?);\n    app.get({})\n        .header(\"Accept\", \"application/json\")\n        .await\n        .assert_status(401);\n    Ok(())\n}}\n\n#[laravel::test]\nasync fn unprivileged_user_cannot_list_resource(app: Application) -> laravel::Result<()> {{\n    let user = create!(User {{\n        name: \"Unprivileged {} user\",\n        email: \"unprivileged-{}@example.test\",\n        email_verified_at: laravel::now(),\n        password: \"generated-test-fixture\",\n    }})\n    .await?;\n\n    app.get({})\n        .acting_as(&user)\n        .await\n        .assert_status(403);\n    Ok(())\n}}\n",
        rust_string(&resource.table()),
        columns,
        rust_string(&resource.base_path()),
        resource.name,
        resource.singular,
        rust_string(&resource.base_path())
    )
}

fn dashboard_rust(slug: &str, _component: &str, keys: &[String]) -> String {
    let list = keys.iter().map(|key| rust_string(key)).collect::<Vec<_>>().join(", ");
    format!(
        "use laravel::inertia::{{self, Page, props}};\nuse laravel::prelude::*;\nuse serde_json::json;\n\nuse crate::models::User;\nuse crate::starter::generated;\n\nconst RESOURCE_KEYS: &[&str] = &[{}];\n\npub fn routes(route: &mut Router) {{\n    route.get({}, show);\n}}\n\nasync fn show(user: Authenticated<User>, request: Request) -> laravel::Result<Page> {{\n    let mut metrics = Vec::new();\n    for resource in generated::resources().iter().filter(|r| RESOURCE_KEYS.contains(&r.key)) {{\n        let scope = match resource.authorize(&request, &user, \"read\").await {{\n            Ok(scope) => scope,\n            Err(error) if error.status() == 403 => continue,\n            Err(error) => return Err(error),\n        }};\n        metrics.push(json!({{\n            \"label\": resource.label,\n            \"value\": scope.query(resource.table).count().await?,\n            \"href\": resource.base_path,\n        }}));\n    }}\n    if metrics.is_empty() {{\n        return Err(laravel::abort(403));\n    }}\n    Ok(inertia::render(\"Starter/Generated/{}\", props! {{ metrics => metrics }}))\n}}\n",
        list,
        rust_string(&format!("/dashboards/{slug}")),
        dashboard_component(slug)
    )
}

fn dashboard_component(slug: &str) -> String {
    format!(
        "Dashboard{}",
        slug.split('-')
            .map(|part| {
                let mut chars = part.chars();
                chars
                    .next()
                    .map(|first| first.to_uppercase().collect::<String>() + chars.as_str())
                    .unwrap_or_default()
            })
            .collect::<String>()
    )
}

fn dashboard_tsx(component: &str, title: &str) -> String {
    format!(
        "import {{ DashboardGrid, PageContainer, PageHeader, StatsCard }} from '@/components/enterprise';\nimport AppShell from '@/layouts/app-shell';\n\ntype Metric = {{ label: string; value: number; href: string }};\n\nexport default function {component}({{ metrics }}: {{ metrics: Metric[] }}) {{\n    const title = {};\n\n    return (\n        <AppShell title={{title}}>\n            <PageContainer>\n                <PageHeader title={{title}} />\n                <DashboardGrid>\n                    {{metrics.map((metric) => (\n                        <StatsCard key={{metric.href}} {{...metric}} />\n                    ))}}\n                </DashboardGrid>\n            </PageContainer>\n        </AppShell>\n    );\n}}\n",
        ts_string(title)
    )
}

fn page_rust(slug: &str, component: &str, title: &str) -> String {
    format!(
        "use laravel::inertia::{{self, Page, props}};\nuse laravel::prelude::*;\n\npub fn routes(route: &mut Router) {{\n    route.get({}, show);\n}}\n\nasync fn show(_user: Authenticated<crate::models::User>) -> laravel::Result<Page> {{\n    Ok(inertia::render(\"Starter/Generated/{}\", props! {{ title => {} }}))\n}}\n",
        rust_string(&format!("/reports/{slug}")),
        component,
        rust_string(title)
    )
}

fn page_tsx(component: &str, title: &str) -> String {
    format!(
        "import {{ PageContainer, PageHeader }} from '@/components/enterprise';\nimport AppShell from '@/layouts/app-shell';\n\nexport default function {component}() {{\n    const title = {};\n\n    return (\n        <AppShell title={{title}}>\n            <PageContainer>\n                <PageHeader title={{title}} />\n            </PageContainer>\n        </AppShell>\n    );\n}}\n",
        ts_string(title)
    )
}

struct Plan {
    files: BTreeMap<PathBuf, String>,
    catalog: Value,
}

impl Plan {
    fn new(catalog: Value) -> Self {
        Self {
            files: BTreeMap::new(),
            catalog,
        }
    }
    fn add(&mut self, path: &str, content: String) -> Result<()> {
        let path = PathBuf::from(path);
        if self.files.contains_key(&path) || path.exists() {
            return Err(format!("{} already exists", path.display()));
        }
        self.files.insert(path, content);
        Ok(())
    }
}

fn apply(root: &Path, mut plan: Plan, dry_run: bool) -> Result<()> {
    plan.catalog["pages"] = plan.catalog.get("pages").cloned().unwrap_or_else(|| json!({}));
    let registry = registry(&plan.catalog)?;
    let catalog_text = serde_json::to_string_pretty(&plan.catalog).unwrap_or_default() + "\n";
    if dry_run {
        for path in plan.files.keys() {
            println!("create {}", path.display());
        }
        println!("update {REGISTRY}");
        println!("update {CATALOG}");
        return Ok(());
    }
    let lock = root.join(LOCK);
    let handle = fs::OpenOptions::new()
        .create_new(true)
        .write(true)
        .open(&lock)
        .map_err(|_| format!("another generator is running ({} exists)", lock.display()))?;
    drop(handle);
    let result = (|| -> Result<()> {
        let previous_registry = fs::read_to_string(root.join(REGISTRY)).unwrap_or_default();
        let previous_catalog = fs::read_to_string(root.join(CATALOG)).unwrap_or_default();
        let mut created: Vec<PathBuf> = Vec::new();
        for (path, content) in &plan.files {
            let destination = root.join(path);
            if let Some(parent) = destination.parent() {
                fs::create_dir_all(parent).map_err(|error| error.to_string())?;
            }
            atomic_write(&destination, content)?;
            created.push(destination);
        }
        let outcome = (|| -> Result<()> {
            atomic_write(&root.join(REGISTRY), &registry)?;
            atomic_write(&root.join(CATALOG), &catalog_text)?;
            if let Some(formatter) = which("rustfmt") {
                for path in plan
                    .files
                    .keys()
                    .filter(|path| path.extension().is_some_and(|ext| ext == "rs"))
                {
                    let _ = Command::new(&formatter)
                        .args(["--edition", "2024"])
                        .arg(root.join(path))
                        .status();
                }
                let _ = Command::new(&formatter)
                    .args(["--edition", "2024"])
                    .arg(root.join(REGISTRY))
                    .status();
            }
            Ok(())
        })();
        if outcome.is_err() {
            let _ = atomic_write(&root.join(REGISTRY), &previous_registry);
            let _ = atomic_write(&root.join(CATALOG), &previous_catalog);
            for path in created {
                let _ = fs::remove_file(path);
            }
        }
        outcome
    })();
    let _ = fs::remove_file(&lock);
    result
}

fn which(name: &str) -> Option<String> {
    std::env::var_os("PATH").and_then(|paths| {
        std::env::split_paths(&paths)
            .map(|dir| dir.join(name))
            .find(|candidate| candidate.is_file())
            .map(|path| path.to_string_lossy().into_owned())
    })
}

fn atomic_write(path: &Path, content: &str) -> Result<()> {
    let parent = path
        .parent()
        .ok_or_else(|| format!("{} has no parent", path.display()))?;
    fs::create_dir_all(parent).map_err(|error| error.to_string())?;
    let temp = parent.join(format!(
        ".{}.tmp",
        path.file_name().and_then(|name| name.to_str()).unwrap_or("file")
    ));
    fs::write(&temp, content).map_err(|error| error.to_string())?;
    let mode = fs::metadata(path).map(|meta| meta.permissions()).ok();
    if let Some(permissions) = mode {
        let _ = fs::set_permissions(&temp, permissions);
    }
    fs::rename(&temp, path).map_err(|error| format!("cannot publish {}: {error}", path.display()))
}

fn parse_fields(specification: &str) -> Result<Vec<Field>> {
    let mut fields = Vec::new();
    for expression in specification.split(',') {
        let expression = expression.trim();
        let (name, rest) = expression
            .split_once(':')
            .ok_or_else(|| format!("invalid field {expression:?}; use name:type"))?;
        if !valid_field_name(name) || fields.iter().any(|field: &Field| field.name == name) {
            return Err(format!("invalid or repeated field name {name:?}"));
        }
        let optional = rest.ends_with('?');
        let rest = rest.trim_end_matches('?');
        let (kind_name, argument) = match rest.split_once('(') {
            Some((kind, tail)) => (kind, Some(tail.trim_end_matches(')'))),
            None => (rest, None),
        };
        let kind = match kind_name {
            "string" => Kind::String,
            "text" => Kind::Text,
            "email" => Kind::Email,
            "integer" | "int" => Kind::Integer,
            "decimal" => Kind::Decimal,
            "boolean" | "bool" => Kind::Boolean,
            "date" => Kind::Date,
            "datetime" => Kind::DateTime,
            "uuid" => Kind::Uuid,
            "enum" => Kind::Enum,
            "json" => Kind::Json,
            "relation" => Kind::Relation,
            other => return Err(format!("unsupported field type {other:?}")),
        };
        let (values, table) = match kind {
            Kind::Enum => {
                let values = argument
                    .ok_or("enum fields need values, e.g. enum(active|inactive)")?
                    .split('|')
                    .map(|value| slug(value.trim(), "enum value"))
                    .collect::<Result<Vec<_>>>()?;
                if values.is_empty() {
                    return Err("enum needs at least one value".to_owned());
                }
                (values, String::new())
            }
            Kind::Relation => (
                Vec::new(),
                argument
                    .ok_or("relation fields need a table, e.g. relation(suppliers)")?
                    .to_owned(),
            ),
            _ if argument.is_some() => return Err(format!("type {kind_name} does not accept an argument")),
            _ => (Vec::new(), String::new()),
        };
        fields.push(Field {
            name: name.to_owned(),
            kind,
            label: name.replace('_', " ").to_ascii_capitalize_ascii(),
            required: !optional,
            searchable: false,
            filterable: false,
            sortable: false,
            unique: false,
            values,
            table,
        });
    }
    if fields.is_empty() {
        return Err("at least one field is required".to_owned());
    }
    if fields.len() > 32 {
        return Err("at most 32 fields are supported".to_owned());
    }
    Ok(fields)
}

trait CapitalizeAscii {
    fn to_ascii_capitalize_ascii(&self) -> String;
}
impl CapitalizeAscii for String {
    fn to_ascii_capitalize_ascii(&self) -> String {
        let mut chars = self.chars();
        match chars.next() {
            Some(first) => first.to_uppercase().collect::<String>() + chars.as_str(),
            None => String::new(),
        }
    }
}

fn valid_field_name(name: &str) -> bool {
    let reserved = ["id", "scope_id", "created_at", "updated_at"];
    !name.is_empty()
        && name.len() <= 30
        && !reserved.contains(&name)
        && name.bytes().next().is_some_and(|byte| byte.is_ascii_lowercase())
        && name
            .bytes()
            .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || byte == b'_')
}

fn resource_from(
    name: &str,
    module: &str,
    fields: Vec<Field>,
    audit: bool,
    tenant: bool,
    tests: bool,
) -> Result<Resource> {
    if name.is_empty()
        || name.len() > 35
        || !name.bytes().next().is_some_and(|byte| byte.is_ascii_uppercase())
        || !name.bytes().all(|byte| byte.is_ascii_alphanumeric())
    {
        return Err("resource name must use ASCII PascalCase, e.g. SupplierContact".to_owned());
    }
    let module = slug(module, "module")?;
    let singular = snake(name);
    let plural = pluralize(&singular);
    let label = plural.replace('-', " ").to_ascii_capitalize_ascii();
    if format!("{module}_{plural}").len() > 50 {
        return Err("module and plural are too long for portable SQL table names".to_owned());
    }
    Ok(Resource {
        name: name.to_owned(),
        module,
        label,
        singular,
        plural,
        tenant_scoped: tenant,
        auditable: audit,
        tests,
        fields,
    })
}

fn tenancy_enabled(root: &Path) -> bool {
    fs::read_to_string(root.join("Cargo.toml"))
        .map(|text| {
            let mut in_features = false;
            for line in text.lines() {
                let line = line.trim();
                if line.starts_with('[') {
                    in_features = line == "[features]";
                    continue;
                }
                if in_features && line.starts_with("default") && line.contains("tenancy") {
                    return true;
                }
            }
            false
        })
        .unwrap_or(false)
}

fn module_plan(catalog: &Value, module: &str, label: &str) -> Result<Plan> {
    if object(catalog, "modules")?.contains_key(module) {
        return Err(format!(
            "module {module} already exists; add resources with starter:make-resource"
        ));
    }
    let mut plan = Plan::new(catalog.clone());
    plan.catalog["modules"][module] = json!({ "label": label });
    plan.add(&format!("docs/modules/{module}.md"), format!("# {label}\n\nGenerated resource descriptors for this module live in `src/starter/generated/{module}`.\n\nThe application registers each resource through Laravel Rust routes and uses the shared Inertia pages.\n\nFor a new resource in this module:\n\n```sh\ncargo run -- starter:make-resource Record --module {module} --fields name:string\ncargo run -- migrate\n```\n"))?;
    Ok(plan)
}

/// Create a module and its generated-resource directory.
#[derive(Parser)]
#[command(name = "starter:make-module", about = "Create a module directory and catalog entry")]
pub struct MakeModule {
    /// Module identifier (lowercase kebab-case)
    pub name: String,
    /// Human label for the module
    #[arg(long)]
    pub label: Option<String>,
    /// Print the plan without writing
    #[arg(long)]
    pub dry_run: bool,
}

#[command]
impl MakeModule {
    async fn handle(self) -> laravel::Result<()> {
        let module = slug(&self.name, "module").map_err(std::io::Error::other)?;
        let label = self
            .label
            .unwrap_or_else(|| module.replace('-', " "))
            .to_ascii_capitalize_ascii();
        run_module(&module, &label, self.dry_run).map_err(std::io::Error::other)?;
        Ok(())
    }
}

fn run_module(module: &str, module_label: &str, dry_run: bool) -> Result<()> {
    let root = std::env::current_dir().map_err(|error| error.to_string())?;
    let catalog = read_catalog(&root)?;
    let plan = module_plan(&catalog, module, &label(module_label, "module label")?)?;
    apply(&root, plan, dry_run)
}

/// Generate a resource: model, migration, CRUD registration, navigation and test.
#[derive(Parser)]
#[command(name = "starter:make-resource", about = "Generate a Studio Admin resource")]
pub struct MakeResource {
    /// Singular PascalCase resource name
    pub name: String,
    /// Comma-separated name:type fields
    #[arg(long, default_value = "name:string")]
    pub fields: String,
    /// Module identifier (default admin)
    #[arg(long)]
    pub module: Option<String>,
    /// Mark the resource as auditable
    #[arg(long)]
    pub audit: bool,
    /// Scope rows to the active organization
    #[arg(long)]
    pub tenant: bool,
    /// Skip the generated feature test
    #[arg(long)]
    pub no_tests: bool,
    /// Print the plan without writing
    #[arg(long)]
    pub dry_run: bool,
}

#[command]
impl MakeResource {
    async fn handle(self) -> laravel::Result<()> {
        run_resource(
            &self.name,
            &self.fields,
            self.module.as_deref().unwrap_or("admin"),
            self.audit,
            self.tenant,
            !self.no_tests,
            self.dry_run,
        )
        .map_err(std::io::Error::other)?;
        Ok(())
    }
}

fn run_resource(
    name: &str,
    fields: &str,
    module: &str,
    audit: bool,
    tenant: bool,
    tests: bool,
    dry_run: bool,
) -> Result<()> {
    let root = std::env::current_dir().map_err(|error| error.to_string())?;
    let catalog = read_catalog(&root)?;
    let available = tenancy_enabled(&root);
    if tenant && !available {
        return Err("tenant-scoped resources require an application generated with tenancy".to_owned());
    }
    let resource = resource_from(name, module, parse_fields(fields)?, audit, tenant, tests)?;
    let resources = object(&catalog, "resources")?;
    if resources.contains_key(&resource.key()) {
        return Err(format!("resource {} already exists", resource.key()));
    }
    for entry in resources.values() {
        if entry.get("table").and_then(Value::as_str) == Some(resource.table().as_str()) {
            return Err(format!("table {} is already registered", resource.table()));
        }
    }
    for field in &resource.fields {
        if field.kind == Kind::Relation
            && !resources
                .values()
                .any(|entry| entry.get("table").and_then(Value::as_str) == Some(field.table.as_str()))
        {
            return Err(format!(
                "generate related table {} before {}",
                field.table,
                resource.key()
            ));
        }
    }
    let mut plan = Plan::new(catalog.clone());
    let timestamp = timestamp();
    plan.add(
        &format!("database/migrations/{timestamp}_create_{}_table.rs", resource.table()),
        migration(&resource),
    )?;
    plan.add(
        &format!("{GENERATED}/{}/{}.rs", resource.module, resource.singular),
        resource_rust(&resource),
    )?;
    plan.add(
        &format!(
            "resources/js/types/generated/{}/{}.ts",
            resource.module, resource.singular
        ),
        ts_contract(&resource),
    )?;
    if resource.tests {
        plan.add(
            &format!("tests/generated_{}.rs", resource.table()),
            resource_test(&resource),
        )?;
    }
    plan.catalog["resources"][&resource.key()] = resource.entry();
    apply(&root, plan, dry_run)?;
    if !dry_run {
        println!("Resource {} generated at {}", resource.key(), resource.base_path());
    }
    Ok(())
}

/// Add a dashboard with real, scoped resource counts.
#[derive(Parser)]
#[command(
    name = "starter:make-dashboard",
    about = "Add a dashboard page with scoped resource counts"
)]
pub struct MakeDashboard {
    /// Dashboard identifier (lowercase kebab-case)
    pub name: String,
    /// Visible dashboard title
    #[arg(long)]
    pub title: Option<String>,
    /// Comma-separated resource keys
    #[arg(long)]
    pub resources: String,
    /// Print the plan without writing
    #[arg(long)]
    pub dry_run: bool,
}

#[command]
impl MakeDashboard {
    async fn handle(self) -> laravel::Result<()> {
        run_dashboard(
            &self.name,
            self.title.as_deref().unwrap_or(""),
            &self.resources,
            self.dry_run,
        )
        .map_err(std::io::Error::other)?;
        Ok(())
    }
}

fn run_dashboard(name: &str, title: &str, keys: &str, dry_run: bool) -> Result<()> {
    let root = std::env::current_dir().map_err(|error| error.to_string())?;
    let catalog = read_catalog(&root)?;
    let slug_value = slug(name, "dashboard identifier")?;
    if object(&catalog, "dashboards")?.contains_key(&slug_value) {
        return Err(format!("dashboard {slug_value} already exists"));
    }
    let resources = object(&catalog, "resources")?;
    let selected = keys
        .split(',')
        .map(str::trim)
        .filter(|key| !key.is_empty())
        .map(str::to_owned)
        .collect::<Vec<_>>();
    if selected.is_empty() {
        return Err("at least one --resources key is required".to_owned());
    }
    for key in &selected {
        if !resources.contains_key(key) {
            return Err(format!("unknown resource key {key}"));
        }
    }
    let component = dashboard_component(&slug_value);
    let fallback = slug_value.replace('-', " ");
    let label_text = label(if title.is_empty() { &fallback } else { title }, "dashboard title")?;
    let path = format!("dashboards/{slug_value}.rs");
    let mut plan = Plan::new(catalog.clone());
    plan.add(
        &format!("{GENERATED}/{path}"),
        dashboard_rust(&slug_value, &component, &selected),
    )?;
    plan.add(
        &format!("resources/js/pages/Starter/Generated/{component}.tsx"),
        dashboard_tsx(&component, &label_text),
    )?;
    plan.catalog["dashboards"][&slug_value] = json!({
        "label": label_text, "path": path, "href": format!("/dashboards/{slug_value}"), "resources": selected,
    });
    apply(&root, plan, dry_run)?;
    if !dry_run {
        println!("Dashboard route: /dashboards/{slug_value}");
    }
    Ok(())
}

/// Add a plain Inertia page with a protected route.
#[derive(Parser)]
#[command(name = "starter:make-page", about = "Add an Inertia page and protected route")]
pub struct MakePage {
    /// Page identifier (lowercase kebab-case)
    pub name: String,
    /// Visible page title
    #[arg(long)]
    pub title: Option<String>,
    /// Print the plan without writing
    #[arg(long)]
    pub dry_run: bool,
}

#[command]
impl MakePage {
    async fn handle(self) -> laravel::Result<()> {
        run_page(&self.name, self.title.as_deref().unwrap_or(""), self.dry_run).map_err(std::io::Error::other)?;
        Ok(())
    }
}

fn run_page(name: &str, title: &str, dry_run: bool) -> Result<()> {
    let root = std::env::current_dir().map_err(|error| error.to_string())?;
    let mut catalog = read_catalog(&root)?;
    if catalog.get("pages").is_none() {
        catalog["pages"] = json!({});
    }
    let slug_value = slug(name, "page identifier")?;
    if catalog["pages"]
        .as_object()
        .is_some_and(|pages| pages.contains_key(&slug_value))
    {
        return Err(format!("page {slug_value} already exists"));
    }
    let component = dashboard_component(&slug_value);
    let fallback = slug_value.replace('-', " ");
    let label_text = label(if title.is_empty() { &fallback } else { title }, "page title")?;
    let path = format!("pages/{slug_value}.rs");
    let mut plan = Plan::new(catalog);
    plan.add(
        &format!("{GENERATED}/{path}"),
        page_rust(&slug_value, &component, &label_text),
    )?;
    plan.add(
        &format!("resources/js/pages/Starter/Generated/{component}.tsx"),
        page_tsx(&component, &label_text),
    )?;
    plan.catalog["pages"][&slug_value] = json!({
        "label": label_text, "path": path, "href": format!("/reports/{slug_value}"),
    });
    apply(&root, plan, dry_run)?;
    if !dry_run {
        println!("Page route: /reports/{slug_value}");
    }
    Ok(())
}
