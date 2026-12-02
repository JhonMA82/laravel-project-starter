use std::collections::{BTreeMap, BTreeSet};
use std::fmt::Write;

use laravel::db::{self, AnyRow, AnyTransaction, Builder, Value as Binding, col, sqlx::AssertSqlSafe};
use laravel::inertia::{self, Page, props};
use laravel::numeric::Decimal;
use laravel::prelude::*;
use laravel::time::{Timestamp, civil::Date};
use laravel::validation::InvalidInput;
use serde::Serialize;
use serde_json::{Map, Value, json};

use super::{
    access, audit,
    tenancy::{self, Scope},
};
use crate::models::User;

#[derive(Clone, Copy)]
pub enum Kind {
    String,
    Text,
    Email,
    Integer,
    Decimal,
    Boolean,
    Date,
    DateTime,
    Uuid,
    Enum(&'static [&'static str]),
    Json,
    Relation(&'static str),
}

#[derive(Clone, Copy)]
pub struct Field {
    pub name: &'static str,
    pub label: &'static str,
    pub kind: Kind,
    pub required: bool,
    pub searchable: bool,
    pub filterable: bool,
    pub sortable: bool,
    pub unique: bool,
}

pub struct Resource {
    pub key: &'static str,
    pub label: &'static str,
    pub table: &'static str,
    pub base_path: &'static str,
    pub fields: &'static [Field],
    pub tenant_scoped: bool,
    pub auditable: bool,
}

#[derive(Serialize)]
struct ResourceView {
    key: &'static str,
    label: &'static str,
    path: &'static str,
    fields: Vec<Value>,
    can_create: bool,
    can_update: bool,
    can_delete: bool,
    can_export: bool,
}

impl Resource {
    pub fn permission(&self, action: &str) -> String {
        format!("{}.{}", self.key, action)
    }

    pub async fn authorize(&self, request: &Request, user: &User, action: &str) -> laravel::Result<Scope> {
        let scope = if self.tenant_scoped {
            tenancy::authorize(user, request.session()?).await?
        } else {
            Scope::global()
        };
        access::require(user, scope, &self.permission(action)).await?;
        Ok(scope)
    }

    async fn view(&self, user: &User, scope: Scope) -> laravel::Result<ResourceView> {
        Ok(ResourceView {
            key: self.key,
            label: self.label,
            path: self.base_path,
            fields: self.fields.iter().map(Field::description).collect(),
            can_create: access::allows(user, scope, &self.permission("create")).await?,
            can_update: access::allows(user, scope, &self.permission("update")).await?,
            can_delete: access::allows(user, scope, &self.permission("delete")).await?,
            can_export: access::allows(user, scope, &self.permission("export")).await?,
        })
    }

    pub async fn record(&self, scope: Scope, id: i64) -> laravel::Result<Value> {
        let query = scope.query(self.table).filter(col("id").eq(id)).limit(1);
        read(self, &query).await?.pop().or_abort(404)
    }
}

impl Field {
    fn description(&self) -> Value {
        let (kind, options) = match self.kind {
            Kind::String => ("string", &[][..]),
            Kind::Email => ("email", &[][..]),
            Kind::Text => ("text", &[][..]),
            Kind::Integer => ("integer", &[][..]),
            Kind::Decimal => ("decimal", &[][..]),
            Kind::Boolean => ("boolean", &[][..]),
            Kind::Date => ("date", &[][..]),
            Kind::DateTime => ("datetime", &[][..]),
            Kind::Uuid => ("uuid", &[][..]),
            Kind::Enum(values) => ("enum", values),
            Kind::Json => ("json", &[][..]),
            Kind::Relation(_) => ("relation", &[][..]),
        };
        json!({
            "name": self.name, "label": self.label, "kind": kind, "options": options,
            "required": self.required, "filterable": self.filterable, "sortable": self.sortable,
        })
    }

    fn decode(&self, row: &AnyRow) -> laravel::Result<Value> {
        let name = self.name;
        Ok(match self.kind {
            Kind::Integer | Kind::Relation(_) => json!(row.try_get::<Option<i64>>(name)?.map(|v| v.to_string())),
            Kind::Boolean => json!(row.try_get::<Option<bool>>(name)?),
            Kind::Decimal => json!(row.try_get::<Option<Decimal>>(name)?.map(|v| v.to_string())),
            _ => json!(row.try_get::<Option<String>>(name)?),
        })
    }

    fn parse(&self, input: &Value) -> Result<Binding<'static>, &'static str> {
        let text = input.as_str().map(str::trim);
        let absent = input.is_null() || text == Some("");
        if absent && self.required {
            return Err("This field is required.");
        }
        if absent {
            return Ok(match self.kind {
                Kind::Integer | Kind::Relation(_) => Option::<i64>::None.into(),
                Kind::Boolean => Option::<bool>::None.into(),
                Kind::Decimal => Option::<Decimal>::None.into(),
                _ => Option::<String>::None.into(),
            });
        }
        match self.kind {
            Kind::String | Kind::Email | Kind::Text => {
                let text = text.ok_or("Enter text.")?;
                let limit = if matches!(self.kind, Kind::Text) { 16_000 } else { 255 };
                if text.len() > limit || text.contains('\0') {
                    return Err("The text is invalid or too long.");
                }
                if matches!(self.kind, Kind::Email) {
                    let valid = text.split_once('@').is_some_and(|(local, host)| {
                        !local.is_empty()
                            && host.contains('.')
                            && !host.contains('@')
                            && !text.chars().any(char::is_whitespace)
                    });
                    if !valid {
                        return Err("Enter a valid email address.");
                    }
                }
                Ok(text.to_owned().into())
            }
            Kind::Integer | Kind::Relation(_) => {
                let value = input.as_i64().or_else(|| text.and_then(|value| value.parse().ok()));
                let value = value.ok_or("Enter a whole number.")?;
                if matches!(self.kind, Kind::Relation(_)) && value < 1 {
                    return Err("Enter a valid record ID.");
                }
                Ok(value.into())
            }
            Kind::Decimal => {
                let text = text.ok_or("Enter a decimal number.")?;
                let digits = text.trim_start_matches(['+', '-']);
                let (whole, fraction) = digits.split_once('.').unwrap_or((digits, ""));
                if whole.is_empty()
                    || whole.len() > 14
                    || fraction.len() > 4
                    || !whole.bytes().chain(fraction.bytes()).all(|byte| byte.is_ascii_digit())
                {
                    return Err("Use up to 14 digits before the decimal point and 4 after it.");
                }
                text.parse::<Decimal>()
                    .map(Into::into)
                    .map_err(|_| "Enter a decimal number.")
            }
            Kind::Boolean => input
                .as_bool()
                .or(match text {
                    Some("true" | "1") => Some(true),
                    Some("false" | "0") => Some(false),
                    _ => None,
                })
                .map(Into::into)
                .ok_or("Choose yes or no."),
            Kind::Date => {
                let text = text.ok_or("Enter a date.")?;
                if text.len() != 10 {
                    return Err("Use the date format YYYY-MM-DD.");
                }
                text.parse::<Date>()
                    .map(|date| date.to_string().into())
                    .map_err(|_| "Enter a valid calendar date.")
            }
            Kind::DateTime => text
                .ok_or("Include a time zone offset.")?
                .parse::<Timestamp>()
                .map(|date| date.strftime("%Y-%m-%dT%H:%M:%S%.3fZ").to_string().into())
                .map_err(|_| "Enter a date and time with a time zone offset."),
            Kind::Uuid => uuid::Uuid::parse_str(text.ok_or("Enter a UUID.")?)
                .map(|id| id.hyphenated().to_string().into())
                .map_err(|_| "Enter a UUID."),
            Kind::Enum(options) => text
                .filter(|text| options.contains(text))
                .map(|text| text.to_owned().into())
                .ok_or("Choose one of the available options."),
            Kind::Json => {
                let text = if let Some(text) = text {
                    serde_json::from_str::<Value>(text)
                        .map_err(|_| "Enter valid JSON.")?
                        .to_string()
                } else {
                    input.to_string()
                };
                if text.len() > 16_000 {
                    return Err("JSON is too long.");
                }
                Ok(text.into())
            }
        }
    }
}

fn approved_identifier(identifier: &str) -> bool {
    let mut bytes = identifier.bytes();
    bytes.next().is_some_and(|byte| byte.is_ascii_lowercase())
        && bytes.all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || byte == b'_')
}

pub fn register(route: &mut Router, resource: &'static Resource) {
    assert!(approved_identifier(resource.table));
    assert!(resource.fields.iter().all(|field| {
        approved_identifier(field.name)
            && !matches!(field.name, "id" | "scope_id" | "created_at" | "updated_at")
            && match field.kind {
                Kind::Relation(table) => approved_identifier(table),
                _ => true,
            }
    }));
    let path = resource.base_path;
    route.middleware(laravel::auth::Authenticate).group(|route| {
        route.get(path, move |user: Authenticated<User>, request: Request| async move {
            index(resource, &user, &request).await
        });
        route.get(&format!("{path}/create"), move |user: Authenticated<User>, request: Request| async move {
            form(resource, &user, &request, None).await
        });
        route.get(
            &format!("{path}/export"),
            move |user: Authenticated<User>, request: Request| async move { export(resource, &user, &request).await },
        );
        route.post(path, move |user: Authenticated<User>, request: Request| async move {
            save(resource, &user, &request, None).await
        });
        route.post(
            &format!("{path}/bulk-delete"),
            move |user: Authenticated<User>, request: Request| async move {
                let ids: Vec<i64> = body(&request)?
                    .get("ids")
                    .cloned()
                    .and_then(|value| serde_json::from_value(value).ok())
                    .or_abort(422)?;
                if ids.is_empty() || ids.len() > 100 || ids.iter().any(|id| *id < 1) {
                    return Err(laravel::abort(422));
                }
                remove(resource, &user, &request, ids.into_iter().collect()).await
            },
        );
        route.get(
            &format!("{path}/{{id}}"),
            move |user: Authenticated<User>, request: Request| async move {
                show(resource, &user, &request, request.route_as("id")?).await
            },
        );
        route.get(
            &format!("{path}/{{id}}/edit"),
            move |user: Authenticated<User>, request: Request| async move {
                form(resource, &user, &request, Some(request.route_as("id")?)).await
            },
        );
        route.put(
            &format!("{path}/{{id}}"),
            move |user: Authenticated<User>, request: Request| async move {
                save(resource, &user, &request, Some(request.route_as("id")?)).await
            },
        );
        route.delete(
            &format!("{path}/{{id}}"),
            move |user: Authenticated<User>, request: Request| async move {
                remove(resource, &user, &request, BTreeSet::from([request.route_as("id")?])).await
            },
        );
    });
}

async fn read(resource: &Resource, query: &Builder) -> laravel::Result<Vec<Value>> {
    let sql = query.to_sql()?;
    let connection = db::default_connection()?;
    let mut query = connection.query(AssertSqlSafe(sql.text().to_owned()));
    for value in sql.bindings() {
        query = query.bind(value.clone());
    }
    let mut records = Vec::new();
    for row in query.select().await? {
        let mut record = Map::new();
        record.insert("id".into(), json!(row.try_get::<i64>("id")?));
        for field in resource.fields {
            record.insert(field.name.to_owned(), field.decode(&row)?);
        }
        records.push(Value::Object(record));
    }
    Ok(records)
}

fn scoped_list(resource: &Resource, scope: Scope, request: &Request) -> (Builder, BTreeMap<String, String>) {
    let mut params: BTreeMap<_, _> = form_urlencoded::parse(request.uri().query().unwrap_or_default().as_bytes())
        .into_owned()
        .collect();
    let mut query = scope.query(resource.table);
    if let Some(search) = params.get("q").filter(|value| !value.is_empty() && value.len() <= 120) {
        let conditions = resource
            .fields
            .iter()
            .filter(|field| {
                field.searchable
                    && matches!(
                        field.kind,
                        Kind::String | Kind::Text | Kind::Email | Kind::Enum(_) | Kind::Uuid
                    )
            })
            .map(|field| col(field.name).contains(search));
        if let Some(condition) = conditions.reduce(|left, right| left | right) {
            query = query.filter(condition);
        }
    } else {
        params.remove("q");
    }

    for field in resource.fields.iter().filter(|field| field.filterable) {
        let key = format!("filter_{}", field.name);
        if let Some(value) = params
            .get(&key)
            .filter(|value| !value.is_empty())
            .and_then(|value| field.parse(&Value::String(value.clone())).ok())
        {
            query = query.filter(col(field.name).eq(value));
        } else {
            params.remove(&key);
        }
    }

    if let Some(field) = params.get("sort").and_then(|name| {
        resource
            .fields
            .iter()
            .find(|field| field.sortable && field.name == name)
    }) {
        let column = col(field.name);
        query = query.order_by(
            if params.get("direction").is_some_and(|direction| direction == "desc") {
                column.desc()
            } else {
                column.asc()
            },
        );
    } else {
        params.remove("sort");
        params.remove("direction");
    }
    query = query.order_by(col("id").desc());
    (query, params)
}

async fn index(resource: &Resource, user: &User, request: &Request) -> laravel::Result<Page> {
    let scope = resource.authorize(request, user, "read").await?;
    let (query, params) = scoped_list(resource, scope, request);
    let total = query.count().await?;
    let per_page = 20;
    let page_count = total.div_ceil(per_page).max(1);
    let page = params
        .get("page")
        .and_then(|value| value.parse::<u64>().ok())
        .unwrap_or(1)
        .clamp(1, page_count);
    let rows = read(resource, &query.offset((page - 1) * per_page).limit(per_page)).await?;
    Ok(inertia::render(
        "Starter/ResourceIndex",
        props! {
            resource => resource.view(user, scope).await?,
            rows => rows,
            filters => params,
            pagination => json!({"page": page, "page_count": page_count, "per_page": per_page, "total": total}),
        },
    ))
}

async fn form(resource: &Resource, user: &User, request: &Request, id: Option<i64>) -> laravel::Result<Page> {
    let scope = resource
        .authorize(request, user, if id.is_some() { "update" } else { "create" })
        .await?;
    let record = if let Some(id) = id {
        Some(resource.record(scope, id).await?)
    } else {
        None
    };
    Ok(inertia::render(
        "Starter/ResourceForm",
        props! {
            resource => resource.view(user, scope).await?,
            record => record,
        },
    ))
}

async fn show(resource: &Resource, user: &User, request: &Request, id: i64) -> laravel::Result<Page> {
    let scope = resource.authorize(request, user, "read").await?;
    let record = resource.record(scope, id).await?;
    #[cfg(feature = "customers")]
    if resource.key == "customers" {
        return super::customers::detail(user, scope, id, record).await;
    }
    Ok(inertia::render(
        "Starter/ResourceShow",
        props! {
            resource => resource.view(user, scope).await?,
            record => record,
        },
    ))
}

fn body(request: &Request) -> laravel::Result<Map<String, Value>> {
    let bytes = request.content().or_abort(400)?;
    if bytes.len() > 256_000 {
        return Err(laravel::abort(413));
    }
    serde_json::from_slice(bytes).map_err(|_| laravel::abort(400))
}

fn columns(resource: &Resource, input: &Map<String, Value>) -> laravel::Result<Vec<(&'static str, Binding<'static>)>> {
    let mut errors = InvalidInput::new();
    let mut values = Vec::with_capacity(resource.fields.len());
    for field in resource.fields {
        match field.parse(input.get(field.name).unwrap_or(&Value::Null)) {
            Ok(value) => values.push((field.name, value)),
            Err(message) => {
                errors.add(field.name, message);
            }
        }
    }
    if errors.is_empty() {
        Ok(values)
    } else {
        Err(errors.into())
    }
}

fn parameter(index: usize) -> String {
    // PostgreSQL and SQLite both accept numbered dollar parameters.
    format!("${index}")
}

async fn save(resource: &Resource, user: &User, request: &Request, id: Option<i64>) -> laravel::Result<Redirect> {
    let action = if id.is_some() { "update" } else { "create" };
    let scope = resource.authorize(request, user, action).await?;
    let input = body(request)?;
    let values = columns(resource, &input)?;
    let changed = json!({ "fields": values.iter().map(|(name, _)| *name).collect::<Vec<_>>() });
    let written = db::transaction(async |tx| {
        for field in resource.fields {
            if let Kind::Relation(table) = field.kind {
                let value = &values
                    .iter()
                    .find(|(name, _)| *name == field.name)
                    .expect("descriptor field")
                    .1;
                if !input
                    .get(field.name)
                    .is_none_or(|value| value.is_null() || value.as_str().is_some_and(|s| s.trim().is_empty()))
                {
                    let sql = format!("SELECT id FROM \"{table}\" WHERE scope_id = $1 AND id = $2");
                    let linked = tx
                        .query(AssertSqlSafe(sql))
                        .bind(scope.key())
                        .bind(value.clone())
                        .select_one()
                        .await?;
                    if linked.is_none() {
                        return Err(InvalidInput::new()
                            .with(field.name, "The linked record is unavailable.")
                            .into());
                    }
                }
            }
        }
        #[cfg(feature = "customers")]
        if resource.key == "customers" && id.is_none() {
            tenancy::reserve(tx, scope, tenancy::Meter::Customers, 1).await?;
        }
        let id = write(tx, resource, scope, id, &values).await?;
        if resource.auditable {
            audit::record(tx, scope, user.id, action, resource.key, &id.to_string(), changed).await?;
        }
        #[cfg(feature = "customers")]
        if resource.key == "customers" && action == "create" {
            super::customers::notify_created(scope, user.id, id).await?;
        }
        Ok(id)
    })
    .await?;
    Ok(Redirect::to(format!("{}/{}", resource.base_path, written)))
}

async fn write(
    tx: &mut AnyTransaction<'_>,
    resource: &Resource,
    scope: Scope,
    id: Option<i64>,
    values: &[(&str, Binding<'static>)],
) -> laravel::Result<i64> {
    let table = resource.table;
    let changed_at = laravel::now();
    let index = values.len() + 1;
    let mut query = if let Some(id) = id {
        let assignments = values
            .iter()
            .enumerate()
            .map(|(i, (name, _))| format!("\"{name}\" = {}", parameter(i + 1)))
            .collect::<Vec<_>>()
            .join(", ");
        let sql = format!(
            "UPDATE \"{table}\" SET {assignments}, updated_at = {} WHERE scope_id = {} AND id = {} RETURNING id",
            parameter(index),
            parameter(index + 1),
            parameter(index + 2)
        );
        let mut query = tx.query(AssertSqlSafe(sql));
        for (_, value) in values {
            query = query.bind(value.clone());
        }
        query.bind(changed_at).bind(scope.key()).bind(id)
    } else {
        let names = values
            .iter()
            .map(|(name, _)| format!("\"{name}\""))
            .collect::<Vec<_>>()
            .join(", ");
        let placeholders = (1..=index + 2).map(parameter).collect::<Vec<_>>().join(", ");
        let sql = format!(
            "INSERT INTO \"{table}\" ({names}, scope_id, created_at, updated_at) VALUES ({placeholders}) RETURNING id"
        );
        let mut query = tx.query(AssertSqlSafe(sql));
        for (_, value) in values {
            query = query.bind(value.clone());
        }
        query.bind(scope.key()).bind(changed_at.clone()).bind(changed_at)
    };
    query = query.use_write_connection();
    let result = query.select_one().await;
    if let Err(error) = &result {
        if db::is_unique_violation(error) {
            let mut errors = InvalidInput::new();
            for field in resource.fields.iter().filter(|field| field.unique) {
                errors.add(field.name, "Check that the value is unique.");
            }
            return Err(errors.into());
        }
        if db::is_foreign_key_violation(error) {
            return Err(laravel::abort(409));
        }
    }
    result?.or_abort(404)?.try_get("id")
}

async fn remove(resource: &Resource, user: &User, request: &Request, ids: BTreeSet<i64>) -> laravel::Result<Redirect> {
    let scope = resource.authorize(request, user, "delete").await?;
    db::transaction(async |tx| {
        let sql = format!("DELETE FROM \"{}\" WHERE scope_id = $1 AND id = $2", resource.table);
        for id in ids {
            #[cfg(feature = "customers")]
            if resource.key == "customers" {
                super::customers::ensure_deletable(tx, scope, id).await?;
            }
            let affected = tx
                .query(AssertSqlSafe(sql.clone()))
                .bind(scope.key())
                .bind(id)
                .delete()
                .await;
            if affected.as_ref().is_err_and(db::is_foreign_key_violation) {
                return Err(laravel::abort(409));
            }
            if affected? != 1 {
                return Err(laravel::abort(404));
            }
            #[cfg(feature = "customers")]
            if resource.key == "customers" {
                tenancy::release(tx, scope, tenancy::Meter::Customers, 1).await?;
            }
            if resource.auditable {
                audit::record(tx, scope, user.id, "delete", resource.key, &id.to_string(), json!({})).await?;
            }
        }
        Ok(())
    })
    .await?;
    Ok(Redirect::to(resource.base_path))
}

fn csv_field(csv: &mut String, text: &str) {
    let neutralize = text.trim_start().starts_with(['=', '+', '-', '@']) || text.starts_with(['\t', '\r', '\n']);
    csv.push('"');
    if neutralize {
        csv.push('\'');
    }
    for character in text.chars() {
        if character == '"' {
            csv.push('"');
        }
        csv.push(character);
    }
    csv.push('"');
}

async fn export(resource: &Resource, user: &User, request: &Request) -> laravel::Result<Response> {
    let scope = resource.authorize(request, user, "export").await?;
    let (query, _) = scoped_list(resource, scope, request);
    let records = read(resource, &query.limit(2_001)).await?;
    if records.len() > 2_000 {
        return Err(laravel::abort_with(
            422,
            "Narrow the filters to export at most 2,000 rows.",
        ));
    }
    let mut csv = String::from("ID");
    for field in resource.fields {
        csv.push(',');
        csv_field(&mut csv, field.label);
    }
    csv.push_str("\r\n");
    for record in &records {
        let _ = write!(csv, "{}", record["id"]);
        for field in resource.fields {
            csv.push(',');
            let value = &record[field.name];
            if let Some(text) = value.as_str() {
                csv_field(&mut csv, text);
            } else if !value.is_null() {
                csv_field(&mut csv, &value.to_string());
            }
        }
        csv.push_str("\r\n");
    }
    if resource.auditable {
        db::transaction(async |tx| {
            audit::record(
                tx,
                scope,
                user.id,
                "export",
                resource.key,
                "list",
                json!({"rows": records.len()}),
            )
            .await
        })
        .await?;
    }
    Ok(csv
        .into_response()
        .with_header("content-type", "text/csv; charset=utf-8")
        .with_header("cache-control", "no-store")
        .with_header(
            "content-disposition",
            format!("attachment; filename=\"{}.csv\"", resource.key),
        ))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn csv_prevents_formulas_and_preserves_double_quotes() {
        let mut output = String::new();
        csv_field(&mut output, "  =\"X\"\n");
        assert_eq!(output, "\"'  =\"\"X\"\"\n\"");
    }

    #[test]
    fn only_compiled_identifier_characters_are_permitted() {
        assert!(approved_identifier("orders_2"));
        assert!(!approved_identifier("2_orders"));
        assert!(!approved_identifier("x.z"));
        assert!(!approved_identifier("x;"));
    }
}
