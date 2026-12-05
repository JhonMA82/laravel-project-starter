package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

// MakeModule creates a Studio Admin module landing page with its route,
// navigation entry, permission and feature test. Resources generated with
// --module <module> then live under the same prefix.
type MakeModule struct {
	Force  bool
	DryRun bool
}

func (*MakeModule) Name() string { return "starter:make-module" }
func (*MakeModule) Description() string {
	return "Create a Studio Admin module landing page, route, permission and navigation entry"
}

func (*MakeModule) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Description: "PascalCase module name", Required: true}}
}

func (c *MakeModule) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.Force, "force", false, "overwrite existing files")
	flags.BoolVar(&c.DryRun, "dry-run", false, "show the files and patches without writing")
}

func (c *MakeModule) Run(_ context.Context, out *console.Console) error {
	if len(out.Args) == 0 {
		return fmt.Errorf("usage: laravel starter:make-module <Name> [--dry-run] [--force]")
	}
	name := out.Args[0]
	if !pageNamePattern.MatchString(name) {
		return fmt.Errorf("module name must be PascalCase ASCII, e.g. Procurement")
	}
	root := config.Root()
	if err := checkPageAnchors(root); err != nil {
		return err
	}
	module := snake(name)
	permission := "modules." + module + ".view"
	basePath := "/" + module
	handler := "starter/" + module + ".go"
	page := "resources/js/pages/Starter/" + name + ".tsx"
	test := "tests/feature/" + module + "_module_test.go"
	handlerSource := fmt.Sprintf(`package starter

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

const %sPermission = %q

// Show%s renders the %s module landing page.
func Show%s(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := Require(r, user.ID, %sPermission); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/%s", inertia.Props{"module": %q})
}
`, module, permission, name, name, name, module, name, module)
	pageSource := fmt.Sprintf(`import { EmptyState, PageContainer, PageHeader } from '@/components/enterprise';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function %s() {
    const { t } = useI18n();
    return (
        <AppShell title="%s">
            <PageContainer>
                <PageHeader title={t('%s')} description={t('Module resources are grouped under this section.')} />
                <EmptyState
                    title={t('No pages in this module yet')}
                    description={t('Generate one with: go run . starter:make-resource Supplier --module %s')}
                />
            </PageContainer>
        </AppShell>
    );
}
`, name, name, name, module)
	testSource := fmt.Sprintf(`package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/starter"
	"app/tests"
)

func Test%sModuleWorks(t *testing.T) {
	client := tests.New(t)
	if err := starter.EnsureAdmin(client.Context(), "Admin", "module@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %%v", err)
	}
	var admin models.User
	if err := db.Table("users").Where("email", "=", "module@example.com").FirstInto(client.Context(), &admin); err != nil {
		t.Fatalf("admin: %%v", err)
	}
	client.Get(%q).AssertRedirect("/login")
	client.ActingAs(&admin).Get(%q).AssertOK().AssertInertia("Starter/%s").AssertProp("module", %q)
	viewer := createUser(t, client, "module-viewer@example.com")
	client.ActingAs(&viewer).Get(%q).AssertForbidden()
}
`, name, basePath, basePath, name, module, basePath)
	files := []struct {
		path    string
		content string
	}{
		{handler, handlerSource},
		{page, pageSource},
		{test, testSource},
	}
	routeLine := fmt.Sprintf("\t\troute.Get(%q, starter.Show%s)", basePath, name)
	if err := checkRouteInsert(root, routeLine, "starter.Show"+name+")", []string{basePath}); err != nil {
		return err
	}
	for _, file := range files {
		absolute := filepath.Join(root, filepath.FromSlash(file.path))
		if _, err := os.Stat(absolute); err == nil && !c.Force {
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
	if err := ensureRoutes(root, routeLine, "starter.Show"+name+")", []string{basePath}, c.DryRun, out); err != nil {
		return err
	}
	navBlock := fmt.Sprintf("if has(%q) {\n\t\titems = append(items, map[string]string{\"label\": %q, \"href\": %q, \"icon\": \"settings\"})\n\t}\n\t%s", permission, name, basePath, pagesNavAnchor)
	if err := ensureNav(root, navBlock, basePath, c.DryRun, out); err != nil {
		return err
	}
	if err := registerGeneratedPermission(root, permission, c.DryRun, out); err != nil {
		return err
	}
	if c.DryRun {
		out.Info("dry run: no files were written")
	} else {
		out.Success("Module " + name + " created at " + basePath)
		out.Info("Run npm run build (or npm run dev) to include the page in the Vite manifest.")
	}
	return nil
}
