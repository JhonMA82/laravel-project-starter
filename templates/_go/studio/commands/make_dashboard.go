package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

// MakeDashboard creates an additional Studio Admin dashboard backed by live
// counts from the tables the caller names.
type MakeDashboard struct {
	Tables       string
	TenantColumn string
	Force        bool
	DryRun       bool
}

type dashboardTable struct {
	Name   string
	Column string
	Global bool
}

func (*MakeDashboard) Name() string { return "starter:make-dashboard" }
func (*MakeDashboard) Description() string {
	return "Create a Studio Admin dashboard with live counts from real tables"
}

func (*MakeDashboard) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Description: "PascalCase dashboard name", Required: true}}
}

func (c *MakeDashboard) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.Tables, "tables", "", "comma-separated tables, e.g. users,starter_documents:organization_id,roles:global")
	flags.StringVar(&c.TenantColumn, "tenant-column", "", "default tenant column for entries without an explicit :column, e.g. organization_id")
	flags.BoolVar(&c.Force, "force", false, "overwrite existing files")
	flags.BoolVar(&c.DryRun, "dry-run", false, "show the files and patches without writing")
}

func (c *MakeDashboard) Run(_ context.Context, out *console.Console) error {
	if len(out.Args) == 0 {
		return fmt.Errorf("usage: laravel starter:make-dashboard <Name> --tables users,starter_documents:organization_id")
	}
	name := out.Args[0]
	if !pageNamePattern.MatchString(name) {
		return fmt.Errorf("dashboard name must be PascalCase ASCII, e.g. Operations")
	}
	tenantColumn := strings.TrimSpace(strings.ToLower(c.TenantColumn))
	if tenantColumn != "" && !resourceKeyPattern.MatchString(tenantColumn) {
		return fmt.Errorf("tenant column must be lowercase snake_case")
	}
	tables, err := parseTables(c.Tables, tenantColumn)
	if err != nil {
		return err
	}
	root := config.Root()
	if err := checkPageAnchors(root); err != nil {
		return err
	}
	profile, err := appProfile(root)
	if err != nil {
		return err
	}
	tenantAware := profile == "saas" || profile == "enterprise"
	if tenantAware {
		for _, table := range tables {
			if table.Column == "" && !table.Global {
				return fmt.Errorf("profile %q is tenant-aware: scope %q with %s:<column> or mark it %s:global so counts do not leak other tenants", profile, table.Name, table.Name, table.Name)
			}
		}
	}
	slug := kebab(name)
	permission := "dashboards." + slug + ".view"
	basePath := "/dashboards/" + slug
	handler := "starter/" + snake(name) + "_dashboard.go"
	page := "resources/js/pages/Starter/" + name + "Dashboard.tsx"
	test := "tests/feature/" + snake(name) + "_dashboard_test.go"
	files := []struct {
		path    string
		content string
	}{
		{handler, dashboardHandlerSource(name, tables)},
		{page, dashboardPageSource(name)},
		{test, dashboardTestSource(name, basePath, tables, tenantAware)},
	}
	routeLine := fmt.Sprintf("\t\troute.Get(%q, starter.Show%sDashboard)", basePath, name)
	handlerRef := "starter.Show" + name + "Dashboard)"
	if err := checkRouteInsert(root, routeLine, handlerRef, []string{basePath}); err != nil {
		return err
	}
	for _, file := range files {
		absolute := filepath.Join(root, filepath.FromSlash(file.path))
		if _, statErr := os.Stat(absolute); statErr == nil && !c.Force {
			return fmt.Errorf("%s already exists; pass --force to overwrite", file.path)
		}
	}
	for _, file := range files {
		absolute := filepath.Join(root, filepath.FromSlash(file.path))
		if !c.DryRun {
			if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(absolute, []byte(file.content), 0o644); err != nil {
				return err
			}
		}
		out.Line("create " + file.path)
	}
	if err := ensureRoutes(root, routeLine, handlerRef, []string{basePath}, c.DryRun, out); err != nil {
		return err
	}
	navBlock := fmt.Sprintf("if has(%q) {\n\t\titems = append(items, map[string]string{\"label\": %q, \"href\": %q, \"icon\": \"dashboard\"})\n\t}\n\t%s", permission, name, basePath, pagesNavAnchor)
	if err := ensureNav(root, navBlock, basePath, c.DryRun, out); err != nil {
		return err
	}
	if err := registerGeneratedPermission(root, permission, c.DryRun, out); err != nil {
		return err
	}
	if c.DryRun {
		out.Info("dry run: no files were written")
	} else {
		out.Success("Dashboard " + name + " created at " + basePath)
		out.Info("Run npm run build (or npm run dev) to include the page in the Vite manifest.")
	}
	return nil
}

// parseTables accepts table, table:column and table:global entries. An entry
// without a scope takes the default column when one is configured.
func parseTables(value, defaultColumn string) ([]dashboardTable, error) {
	parts := strings.Split(value, ",")
	tables := make([]dashboardTable, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		entry := strings.TrimSpace(part)
		if entry == "" {
			continue
		}
		name, scope, hasScope := strings.Cut(entry, ":")
		name = strings.TrimSpace(strings.ToLower(name))
		if !resourceKeyPattern.MatchString(name) || seen[name] {
			return nil, fmt.Errorf("invalid or duplicate table %q", name)
		}
		seen[name] = true
		table := dashboardTable{Name: name, Column: defaultColumn}
		if hasScope {
			scope = strings.TrimSpace(strings.ToLower(scope))
			switch {
			case scope == "global":
				table.Column, table.Global = "", true
			case resourceKeyPattern.MatchString(scope):
				table.Column, table.Global = scope, false
			default:
				return nil, fmt.Errorf("table %q has an invalid scope %q (use :global or a column name)", name, scope)
			}
		}
		tables = append(tables, table)
	}
	if len(tables) == 0 {
		return nil, fmt.Errorf("at least one table is required in --tables")
	}
	return tables, nil
}

func appProfile(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "starter.json"))
	if err != nil {
		return "", fmt.Errorf("cannot read starter.json: %w", err)
	}
	var manifest struct {
		Profile string `json:"profile"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", fmt.Errorf("starter.json is not valid JSON: %w", err)
	}
	return strings.ToLower(strings.TrimSpace(manifest.Profile)), nil
}

func dashboardHandlerSource(name string, tables []dashboardTable) string {
	var b strings.Builder
	fmt.Fprintf(&b, `package starter

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

const %sDashboardPermission = %q

// Show%sDashboard renders live counts from the dashboard's tables.
func Show%sDashboard(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := Require(r, user.ID, %sDashboardPermission); err != nil {
		return web.Fail(err)
	}
	metrics := make([]map[string]any, 0, %d)
`, snake(name), "dashboards."+kebab(name)+".view", name, name, snake(name), len(tables))
	for _, table := range tables {
		query := fmt.Sprintf("db.Table(%q)", table.Name)
		if table.Column != "" {
			query += fmt.Sprintf(".Where(%q, \"=\", TenantID(r))", table.Column)
		}
		fmt.Fprintf(&b, `	count%s, err := %s.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	metrics = append(metrics, map[string]any{"label": %q, "value": count%s})
`, pascal(table.Name), query, humanize(table.Name), pascal(table.Name))
	}
	fmt.Fprintf(&b, `	return inertia.Render("Starter/%sDashboard", inertia.Props{"metrics": metrics})
}
`, name)
	return b.String()
}

func dashboardPageSource(name string) string {
	return fmt.Sprintf(`import { DashboardGrid, PageContainer, PageHeader, StatsCard } from '@/components/enterprise';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

type Metric = { label: string; value: number; href?: string };

export default function %sDashboard({ metrics = [] }: { metrics?: Metric[] }) {
    const { t } = useI18n();
    return (
        <AppShell title="%s">
            <PageContainer>
                <PageHeader title={t('%s')} description={t('Live counts from its source tables.')} />
                <DashboardGrid>
                    {metrics.map((metric) => (
                        <StatsCard key={metric.label} {...metric} label={t(metric.label)} />
                    ))}
                </DashboardGrid>
            </PageContainer>
        </AppShell>
    );
}
`, name, name, name)
}

func dashboardTestSource(name, basePath string, tables []dashboardTable, tenantAware bool) string {
	label := humanize(tables[0].Name)
	scope := ""
	tenantLine := ""
	if tables[0].Column != "" {
		tenant := "starter.TenantID(client.Context())"
		if tenantAware {
			tenant = "tenantID"
			tenantLine = "\ttenantID := response.Prop[int64](\"_starter.tenant.id\")\n"
		}
		scope = fmt.Sprintf(`.Where(%q, "=", %s)`, tables[0].Column, tenant)
	}
	return fmt.Sprintf(`package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/starter"
	"app/tests"
)

func Test%sDashboardWorks(t *testing.T) {
	client := tests.New(t)
	if err := starter.EnsureAdmin(client.Context(), "Admin", "dashboard@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %%v", err)
	}
	var admin models.User
	if err := db.Table("users").Where("email", "=", "dashboard@example.com").FirstInto(client.Context(), &admin); err != nil {
		t.Fatalf("admin: %%v", err)
	}
	client.Get(%q).AssertRedirect("/login")
	response := client.ActingAs(&admin).Get(%q)
	response.AssertOK().AssertInertia("Starter/%sDashboard")
	metrics := response.Prop[[]map[string]any]("metrics")
	if len(metrics) != %d {
		t.Fatalf("metrics = %%d, want %d", len(metrics))
	}
%s	want, err := db.Table(%q)%s.Count(client.Context())
	if err != nil {
		t.Fatalf("count: %%v", err)
	}
	if metrics[0]["value"] != float64(want) {
		t.Fatalf("first metric = %%v, want %%d", metrics[0]["value"], want)
	}
	if metrics[0]["label"] != %q {
		t.Fatalf("first metric label = %%v, want %%v", metrics[0]["label"], %q)
	}
	viewer := createUser(t, client, "dashboard-viewer@example.com")
	client.ActingAs(&viewer).Get(%q).AssertForbidden()
}
`, name, basePath, basePath, name, len(tables), len(tables), tenantLine, tables[0].Name, scope, label, label, basePath)
}

func humanize(value string) string {
	words := strings.Split(value, "_")
	for index, word := range words {
		if word == "" {
			continue
		}
		words[index] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}
