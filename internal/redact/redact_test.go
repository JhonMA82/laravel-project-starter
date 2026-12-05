package redact_test

import (
	"strings"
	"testing"

	"github.com/JhonMA82/laravel-project-starter/internal/redact"
)

func TestDSNRedactsPasswordAndQuerySecrets(t *testing.T) {
	cases := []string{
		"postgres://app_user:s3cret@127.0.0.1:5432/app_db?sslmode=disable",
		"mysql://app_user:s3cret@127.0.0.1:3306/app_db?password=s3cret&token=abc",
		"sqlite://database/database.sqlite?mode=rwc&secret=s3cret",
	}
	for _, value := range cases {
		got := redact.DSN(value)
		if strings.Contains(got, "s3cret") || strings.Contains(got, "abc") {
			t.Fatalf("DSN leaked a secret: %s", got)
		}
		if !strings.Contains(got, "REDACTED") && !strings.Contains(got, "127.0.0.1") {
			t.Fatalf("DSN lost too much: %s", got)
		}
	}
}
