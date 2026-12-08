use std::collections::HashSet;
use std::time::{SystemTime, UNIX_EPOCH};

use futures_util::StreamExt;
use laravel::console::{Console, command};
use laravel::db;
use laravel::storage;
use serde::Serialize;

/// List private-storage objects without a document row. Read-only; used by
/// `lps capabilities add tenancy` before switching a project with S3 storage.
#[command("starter:storage:inventory")]
async fn storage_inventory(_console: &mut Console) -> laravel::Result<()> {
    let disk_name = std::env::var("FILESYSTEM_DISK").unwrap_or_else(|_| "local".to_owned());
    if disk_name != "s3" {
        return Err(std::io::Error::other(format!(
            "starter:storage:inventory only inspects the s3 disk; the configured disk is {disk_name}"
        ))
        .into());
    }
    let disk = storage::default_disk()?;
    let mut stream = disk.all_files("");
    let mut keys = Vec::new();
    while let Some(item) = stream.next().await {
        keys.push(item?);
    }
    keys.sort();
    let owned = db::transaction(async |tx| {
        db::query!(tx, "select object_key from starter_documents")
            .select_as::<String>()
            .await
    })
    .await?;
    let owned_set: HashSet<&str> = owned.iter().map(String::as_str).collect();
    let present: HashSet<&str> = keys.iter().map(String::as_str).collect();
    let unowned: Vec<InventoryObject> = keys
        .iter()
        .filter(|key| !owned_set.contains(key.as_str()))
        .map(|key| InventoryObject { key: key.clone() })
        .collect();
    let missing: Vec<String> = owned
        .iter()
        .filter(|path| !present.contains(path.as_str()))
        .cloned()
        .collect();
    drop(present);
    let generated_at_unix = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|elapsed| elapsed.as_secs() as i64)
        .unwrap_or(0);
    let output = InventoryOutput {
        disk: disk_name,
        prefix: String::new(),
        complete: true,
        generated_at_unix,
        objects: keys,
        unowned,
        missing,
    };
    println!("{}", serde_json::to_string(&output)?);
    Ok(())
}

#[derive(Serialize)]
struct InventoryObject {
    key: String,
}

#[derive(Serialize)]
struct InventoryOutput {
    disk: String,
    prefix: String,
    complete: bool,
    generated_at_unix: i64,
    objects: Vec<String>,
    unowned: Vec<InventoryObject>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    missing: Vec<String>,
}
