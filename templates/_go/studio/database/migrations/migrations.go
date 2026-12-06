package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0002_01_01_000000_create_starter_tables", Run: createStarterTables},
	{Name: "0003_01_01_000000_add_tenancy", Run: addTenancy},
	{Name: "0004_01_01_000000_add_enterprise", Run: addEnterprise},
	{Name: "0005_01_01_000000_add_outgoing_webhooks", Run: addOutgoingWebhooks},
	{Name: "0006_01_01_000000_add_postgres_row_level_security", Run: addPostgresRowLevelSecurity},
	{Name: "0007_01_01_000000_extend_enterprise_row_level_security", Run: addEnterprisePostgresRowLevelSecurity},
}
