use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("starter_documents", |table| {
            table.string("id").length(36).primary();
            table.big_integer("scope_id");
            table.big_integer("uploader_id");
            table.string("target_type").nullable();
            table.string("target_id").nullable();
            table.string("filename");
            table.string("mime");
            table.big_integer("size_bytes");
            table.string("disk");
            table.string("object_key");
            table.string("status");
            table.string("sha256").nullable();
            table.timestamps();
            table
                .index(["scope_id", "target_type", "target_id", "created_at"])
                .name("starter_documents_scope_index");
            table.index(["status", "updated_at"]);
        })
        .await
}
