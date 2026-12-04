package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

var pageNamePattern = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

// MakePage creates a Studio Admin page, its Inertia component, its route and
// its navigation entry.
type MakePage struct {
	Force  bool
	DryRun bool
}

func (*MakePage) Name() string { return "starter:make-page" }
func (*MakePage) Description() string {
	return "Create a Studio Admin page, route and navigation entry"
}

func (*MakePage) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Description: "PascalCase page name", Required: true}}
}

func (c *MakePage) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.Force, "force", false, "overwrite existing files")
	flags.BoolVar(&c.DryRun, "dry-run", false, "show the files and patches without writing")
}

func (c *MakePage) Run(ctx context.Context, out *console.Console) error {
	if len(out.Args) == 0 {
		return fmt.Errorf("usage: laravel starter:make-page <Name> [--dry-run] [--force]")
	}
	name := out.Args[0]
	if !pageNamePattern.MatchString(name) {
		return fmt.Errorf("page name must be PascalCase ASCII, e.g. Reports")
	}
	root := config.Root()
	slug := kebab(name)
	handler := "starter/" + strings.ToLower(name) + ".go"
	page := "resources/js/pages/Starter/" + name + ".tsx"
	handlerSource := fmt.Sprintf(`package starter

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Show%s renders the generated page.
func Show%s(r *web.Request) *web.Response {
	return inertia.Render("Starter/%s", inertia.Props{})
}
`, name, name, name)
	pageSource := fmt.Sprintf(`import { EmptyState, PageContainer, PageHeader } from '@/components/enterprise';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function %s() {
    const { t } = useI18n();
    return (
        <AppShell title="%s">
            <PageContainer>
                <PageHeader title={t('%s')} />
                <EmptyState title={t('%s')} description={t('This page is ready for your feature.')} />
            </PageContainer>
        </AppShell>
    );
}
`, name, name, name, name)
	files := []struct {
		path    string
		content string
	}{
		{handler, handlerSource},
		{page, pageSource},
	}
	for _, file := range files {
		absolute := filepath.Join(root, filepath.FromSlash(file.path))
		if !c.DryRun {
			if _, err := os.Stat(absolute); err == nil && !c.Force {
				return fmt.Errorf("%s already exists; pass --force to overwrite", file.path)
			}
			if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(absolute, []byte(file.content), 0o644); err != nil {
				return err
			}
		}
		out.Line("create " + file.path)
	}
	routePath := filepath.Join(root, "routes", "web.go")
	routeText, err := os.ReadFile(routePath)
	if err != nil {
		return err
	}
	routeMarker := `route.Get("/components", starter.ShowComponents)`
	routeLine := fmt.Sprintf(`		route.Get("/%s", starter.Show%s)`, slug, name)
	if !strings.Contains(string(routeText), "starter.Show"+name) {
		if !strings.Contains(string(routeText), routeMarker) {
			return fmt.Errorf("routes/web.go is missing the components route anchor")
		}
		if !c.DryRun {
			updated := strings.Replace(string(routeText), routeMarker, routeMarker+"\n"+routeLine, 1)
			if err := os.WriteFile(routePath, []byte(updated), 0o644); err != nil {
				return err
			}
		}
		out.Line("patch routes/web.go")
	}
	navPath := filepath.Join(root, "starter", "starter.go")
	navText, err := os.ReadFile(navPath)
	if err != nil {
		return err
	}
	navLine := fmt.Sprintf(`	items = append(items, map[string]string{"label": "%s", "href": "/%s", "icon": "settings"})`, name, slug)
	if !strings.Contains(string(navText), `"/`+slug+`"`) {
		if !strings.Contains(string(navText), "// starter:pages") {
			return fmt.Errorf("starter/starter.go is missing the // starter:pages marker")
		}
		if !c.DryRun {
			updated := strings.Replace(string(navText), "// starter:pages", "// starter:pages\n"+navLine, 1)
			if err := os.WriteFile(navPath, []byte(updated), 0o644); err != nil {
				return err
			}
		}
		out.Line("patch starter/starter.go")
	}
	if c.DryRun {
		out.Info("dry run: no files were written")
	} else {
		out.Success("Page " + name + " created at /" + slug)
		out.Info("Run npm run build (or npm run dev) to include the page in the Vite manifest.")
	}
	return nil
}

func kebab(value string) string {
	var b strings.Builder
	for index, r := range value {
		if r >= 'A' && r <= 'Z' {
			if index > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
