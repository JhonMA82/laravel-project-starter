package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/console"
)

const (
	componentsRouteAnchor = `route.Get("/components", starter.ShowComponents)`
	pagesNavAnchor        = "// starter:pages"
)

// checkPageAnchors fails before any file is written when the route or
// navigation anchor has been customized away.
func checkPageAnchors(root string) error {
	routeText, err := os.ReadFile(filepath.Join(root, "routes", "web.go"))
	if err != nil {
		return err
	}
	if !strings.Contains(string(routeText), componentsRouteAnchor) {
		return fmt.Errorf("routes/web.go is missing the components route anchor")
	}
	navText, err := os.ReadFile(filepath.Join(root, "starter", "starter.go"))
	if err != nil {
		return err
	}
	if !strings.Contains(string(navText), pagesNavAnchor) {
		return fmt.Errorf("starter/starter.go is missing the %s marker", pagesNavAnchor)
	}
	return nil
}

// checkRouteInsert fails when the block is already present (idempotent), a
// handler is routed elsewhere, or the path is taken, so callers can preflight
// before writing any file.
func checkRouteInsert(root, block, handlerRef string, paths []string) error {
	data, err := os.ReadFile(filepath.Join(root, "routes", "web.go"))
	if err != nil {
		return err
	}
	content := string(data)
	if strings.Contains(content, strings.TrimSpace(block)) {
		return nil
	}
	if handlerRef != "" && strings.Contains(content, handlerRef) {
		return fmt.Errorf("%s is already routed; choose another name", handlerRef)
	}
	for _, path := range paths {
		if strings.Contains(content, fmt.Sprintf("route.Get(%q", path)) {
			return fmt.Errorf("routes/web.go already registers %s", path)
		}
	}
	if !strings.Contains(content, componentsRouteAnchor) {
		return fmt.Errorf("routes/web.go is missing the components route anchor")
	}
	return nil
}

// ensureRoutes inserts block after the components route anchor, after the
// same preflight checkRouteInsert runs.
func ensureRoutes(root, block, handlerRef string, paths []string, dryRun bool, out *console.Console) error {
	if err := checkRouteInsert(root, block, handlerRef, paths); err != nil {
		return err
	}
	routePath := filepath.Join(root, "routes", "web.go")
	data, err := os.ReadFile(routePath)
	if err != nil {
		return err
	}
	if strings.Contains(string(data), strings.TrimSpace(block)) {
		return nil
	}
	if !dryRun {
		updated := strings.Replace(string(data), componentsRouteAnchor, componentsRouteAnchor+"\n"+block, 1)
		if err := os.WriteFile(routePath, []byte(updated), 0o644); err != nil {
			return err
		}
	}
	out.Line("patch routes/web.go")
	return nil
}

// ensureNav inserts block in place of the pages marker; block must end by
// re-adding the marker so later generators keep finding it.
func ensureNav(root, block, href string, dryRun bool, out *console.Console) error {
	navPath := filepath.Join(root, "starter", "starter.go")
	data, err := os.ReadFile(navPath)
	if err != nil {
		return err
	}
	content := string(data)
	if strings.Contains(content, `"href": "`+href+`"`) {
		return nil
	}
	if !strings.Contains(content, pagesNavAnchor) {
		return fmt.Errorf("starter/starter.go is missing the %s marker", pagesNavAnchor)
	}
	if !dryRun {
		updated := strings.Replace(content, pagesNavAnchor, block, 1)
		if err := os.WriteFile(navPath, []byte(updated), 0o644); err != nil {
			return err
		}
	}
	out.Line("patch starter/starter.go")
	return nil
}

// registerGeneratedPermission appends a permission to starter/generated_permissions.go,
// creating the file when a previous generator has not done so yet.
func registerGeneratedPermission(root, permission string, dryRun bool, out *console.Console) error {
	path := filepath.Join(root, "starter", "generated_permissions.go")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		content := fmt.Sprintf(`package starter

var GeneratedPermissions = []string{
	"%s",
}

func init() {
	AllowedPermissions = append(AllowedPermissions, GeneratedPermissions...)
}
`, permission)
		if !dryRun {
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				return err
			}
		}
		out.Line("create starter/generated_permissions.go")
		return nil
	}
	if err != nil {
		return err
	}
	text := string(data)
	if strings.Contains(text, `"`+permission+`"`) {
		return nil
	}
	if strings.Contains(text, "[]string{}") {
		text = strings.Replace(text, "[]string{}", "[]string{\n\t\""+permission+"\",\n}", 1)
	} else {
		anchor := "var GeneratedPermissions = []string{"
		index := strings.Index(text, anchor)
		if index < 0 {
			return fmt.Errorf("starter/generated_permissions.go is missing its slice")
		}
		insert := index + len(anchor)
		text = text[:insert] + "\n\t\"" + permission + "\"," + text[insert:]
	}
	if !dryRun {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return err
		}
	}
	out.Line("patch starter/generated_permissions.go")
	return nil
}
