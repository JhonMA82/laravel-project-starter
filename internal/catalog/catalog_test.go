package catalog_test

import (
	"errors"
	"slices"
	"testing"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
)

func load(t *testing.T) *catalog.Catalog {
	t.Helper()
	cat, err := catalog.Load(assets.FS)
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}

func TestCatalogLoadsAndResolvesDefaults(t *testing.T) {
	cat := load(t)
	res, err := cat.Resolve(catalog.Request{Name: "My Admin"})
	if err == nil {
		t.Fatal("expected a missing backend error")
	}
	res, err = cat.Resolve(catalog.Request{Name: "My Admin", Backend: "rust"})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if res.Request.Identifier != "my-admin" {
		t.Fatalf("identifier = %q", res.Request.Identifier)
	}
	if res.Request.Template != "studio-admin" || res.Request.Profile != "admin" {
		t.Fatalf("defaults = %q/%q", res.Request.Template, res.Request.Profile)
	}
	if res.Request.Database != "sqlite" {
		t.Fatalf("database = %q", res.Request.Database)
	}
}

func TestDefaultDatabasePrefersAVerifiedCombination(t *testing.T) {
	cat := load(t)
	res, err := cat.Resolve(catalog.Request{Name: "Demo", Backend: "rust", Template: "studio-admin", Profile: "saas"})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if res.Request.Database != "sqlite" {
		t.Fatalf("saas default database = %q, want sqlite", res.Request.Database)
	}
}

func TestUnsupportedProfileAndTemplateAreRefused(t *testing.T) {
	cat := load(t)
	_, err := cat.Resolve(catalog.Request{Name: "Demo", Backend: "go", Template: "clean", Profile: "admin"})
	if err == nil {
		t.Fatal("expected clean+admin to be refused")
	}
	var typed *catalog.Error
	if !errors.As(err, &typed) || typed.Code != "unsupported" {
		t.Fatalf("error = %#v", err)
	}
}

func TestSaaSRequiresTenancy(t *testing.T) {
	cat := load(t)
	no := false
	_, err := cat.Resolve(catalog.Request{
		Name: "Demo", Backend: "rust", Template: "studio-admin", Profile: "saas", Tenancy: &no,
	})
	if err == nil {
		t.Fatal("expected saas without tenancy to be refused")
	}
}

func TestUnverifiedCombinationNeedsExplicitOptIn(t *testing.T) {
	cat := load(t)
	// Every real combination is verified now; mark one unverified in this
	// copy so the opt-in gate stays covered.
	found := false
	for i := range cat.Combinations {
		combo := &cat.Combinations[i]
		if combo.Backend == "laravel-go" && combo.Template == "studio-admin" &&
			slices.Contains(combo.Profiles, "enterprise") && slices.Contains(combo.Databases, "postgres") {
			combo.Status = "unverified"
			found = true
		}
	}
	if !found {
		t.Fatal("catalog has no Go enterprise PostgreSQL combination to exercise the gate")
	}
	_, err := cat.Resolve(catalog.Request{
		Name: "Demo", Backend: "go", Template: "studio-admin", Profile: "enterprise", Database: "postgres",
	})
	if err == nil {
		t.Fatal("expected the unverified combination to be refused")
	}
	_, err = cat.Resolve(catalog.Request{
		Name: "Demo", Backend: "go", Template: "studio-admin", Profile: "enterprise", Database: "postgres",
		AllowUnverified: true,
	})
	if err != nil {
		t.Fatalf("expected opt-in to resolve: %v", err)
	}
}

func TestGoSaaSResolvesAsVerified(t *testing.T) {
	cat := load(t)
	res, err := cat.Resolve(catalog.Request{
		Name: "Demo", Backend: "go", Template: "studio-admin", Profile: "saas", Database: "sqlite",
	})
	if err != nil {
		t.Fatalf("go saas: %v", err)
	}
	if res.Compatibility.Status != "verified" {
		t.Fatalf("status = %q", res.Compatibility.Status)
	}
}

func TestInvalidIdentifiersAreRefused(t *testing.T) {
	cat := load(t)
	for _, identifier := range []string{"Con", "two words", "-leading", "UPPER"} {
		if _, err := cat.Resolve(catalog.Request{Name: "Demo", Backend: "go", Identifier: identifier}); err == nil {
			t.Fatalf("expected %q to be refused", identifier)
		}
	}
}
