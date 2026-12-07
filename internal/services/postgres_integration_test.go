package services

import (
	"context"
	"os"
	"testing"
)

// These tests require a real PostgreSQL server and are skipped otherwise. They
// are not a substitute for the managed-container gate: they prove the runtime
// probe against an externally provisioned database.

func TestVerifyPostgresAgainstRealDatabase(t *testing.T) {
	dsn := os.Getenv("LPS_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LPS_TEST_POSTGRES_DSN is not set")
	}
	report, err := VerifyPostgres(context.Background(), dsn, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Problems) > 0 {
		t.Fatalf("runtime role is not safe: %v", report.Problems)
	}
	if report.User == "" || report.Superuser || report.BypassRLS || report.CreateRole || report.CreateDB {
		t.Fatalf("unexpected runtime attributes: %#v", report)
	}
	found := false
	for _, table := range report.Tables {
		if table.Name == "starter_documents" {
			found = true
			if !table.RLS || !table.Force || table.Owner == report.User {
				t.Fatalf("document table is not protected: %#v", table)
			}
		}
	}
	if !found {
		t.Fatalf("starter_documents was not inspected: %#v", report.Tables)
	}
}

func TestVerifyPostgresRejectsElevatedRuntime(t *testing.T) {
	dsn := os.Getenv("LPS_TEST_POSTGRES_ELEVATED_DSN")
	if dsn == "" {
		t.Skip("LPS_TEST_POSTGRES_ELEVATED_DSN is not set")
	}
	report, err := VerifyPostgres(context.Background(), dsn, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Problems) == 0 {
		t.Fatalf("a privileged runtime role was accepted: %#v", report)
	}
}
