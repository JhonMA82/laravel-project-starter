package compose

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// applyPatch applies one typed mutation. Every patch is intentionally narrow:
// it fails when its anchor is missing or appears more than once, so a template
// drift surfaces as an error instead of a silently corrupted file.
func applyPatch(dir string, patch Patch, plan *Plan) error {
	name := filepath.Join(dir, filepath.FromSlash(patch.Path))
	data, err := os.ReadFile(name)
	if err != nil {
		return fmt.Errorf("compose: patch %s: %w", patch.Path, err)
	}
	text := string(data)
	switch patch.Kind {
	case "env":
		// writeEnv handles .env and .env.example after every patch.
		return nil
	case "cargo":
		text, err = patchCargo(text, patch.Values["name"], patch.Values["features"], plan.Resolution.Request.Database)
	case "cargo-lock":
		text, err = patchCargoLock(text, patch.Values["name"])
	case "package-json":
		text, err = patchJSONName(text, patch.Values["name"], false)
	case "package-lock":
		text, err = patchJSONName(text, patch.Values["name"], true)
	case "go-driver":
		text, err = patchGoDriver(text, patch.Values["database"])
	default:
		return fmt.Errorf("compose: unknown patch kind %q", patch.Kind)
	}
	if err != nil {
		return fmt.Errorf("compose: patch %s: %w", patch.Path, err)
	}
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		return err
	}
	return nil
}

var (
	cargoName    = regexp.MustCompile(`(?m)^name = "[^"]+"$`)
	cargoDefault = regexp.MustCompile(`(?m)^default = \[[^\]]*\]$`)
	cargoLaravel = regexp.MustCompile(`(?m)^laravel-rust = \{ version = "[^"]+", features = \[[^\]]*\] \}$`)
	lockPackage  = regexp.MustCompile(`(?m)^name = "(rust-admin-starter|laravel-rust-skeleton)"$`)
	jsonName     = regexp.MustCompile(`(?m)^(\s*)"name": "[^"]*"`)
)

func patchCargo(text, name, features, database string) (string, error) {
	names := cargoName.FindAllStringIndex(text, -1)
	if len(names) == 0 {
		return "", fmt.Errorf("expected a package name line, found none")
	}
	// Only the first name line belongs to [package]; [lib] name must stay "app".
	first := names[0]
	text = text[:first[0]] + `name = "` + name + `"` + text[first[1]:]
	if count := len(cargoDefault.FindAllStringIndex(text, -1)); count > 1 {
		return "", fmt.Errorf("expected at most one default features line, found %d", count)
	}
	if features != "" && len(cargoDefault.FindAllStringIndex(text, -1)) == 0 {
		// The clean skeleton has no [features] section; append one.
		text = strings.TrimRight(text, "\n") + "\n\n[features]\ndefault = " + features + "\n"
	} else if features != "" {
		text = cargoDefault.ReplaceAllString(text, "default = "+features)
	}
	if database != "" {
		match := cargoLaravel.FindString(text)
		if match == "" {
			return "", fmt.Errorf("expected a laravel-rust dependency line")
		}
		driver := "database-postgres"
		switch database {
		case "sqlite":
			driver = "database-sqlite"
		case "mysql":
			driver = "database-mysql"
		}
		if !strings.Contains(match, `"`+driver+`"`) {
			hasPostgres := strings.Contains(match, `"database-postgres"`)
			hasSQLite := strings.Contains(match, `"database-sqlite"`)
			switch {
			case driver == "mysql" && hasPostgres && hasSQLite:
				updated := strings.Replace(match, "]", `, "database-mysql"]`, 1)
				text = strings.Replace(text, match, updated, 1)
			case hasPostgres && hasSQLite:
				// Both supported drivers are already compiled (Studio tree).
			default:
				updated := regexp.MustCompile(`database-(postgres|sqlite|mysql)`).ReplaceAllString(match, driver)
				text = strings.Replace(text, match, updated, 1)
			}
		}
	}
	return text, nil
}

func patchCargoLock(text, name string) (string, error) {
	matches := lockPackage.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return "", fmt.Errorf("template package name not found in Cargo.lock")
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("template package name found more than once in Cargo.lock")
	}
	return lockPackage.ReplaceAllString(text, `name = "`+name+`"`), nil
}

func patchJSONName(text, name string, lock bool) (string, error) {
	if lock {
		var value map[string]any
		if err := json.Unmarshal([]byte(text), &value); err != nil {
			return "", err
		}
		value["name"] = name
		if packages, ok := value["packages"].(map[string]any); ok {
			if root, ok := packages[""].(map[string]any); ok {
				root["name"] = name
			}
		}
		out, err := json.MarshalIndent(value, "", "    ")
		if err != nil {
			return "", err
		}
		return string(out) + "\n", nil
	}
	if len(jsonName.FindAllStringIndex(text, -1)) == 0 {
		if !strings.HasPrefix(strings.TrimSpace(text), "{") {
			return "", fmt.Errorf("package.json is not a JSON object")
		}
		index := strings.Index(text, "{")
		return text[:index+1] + "\n    \"name\": \"" + name + "\"," + text[index+1:], nil
	}
	replaced := false
	out := jsonName.ReplaceAllStringFunc(text, func(line string) string {
		if replaced {
			return line
		}
		replaced = true
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		return indent + `"name": "` + name + `"`
	})
	return out, nil
}

func patchGoDriver(text, database string) (string, error) {
	driver := "postgres"
	switch database {
	case "sqlite":
		driver = "sqlite"
	case "mysql":
		driver = "mysql"
	case "postgres":
		return text, nil
	default:
		return "", fmt.Errorf("unknown database %q", database)
	}
	importLine := `"go.laravel.com/db/` + driver + `"`
	if driver != "postgres" {
		if !strings.Contains(text, `"go.laravel.com/db/postgres"`) {
			return "", fmt.Errorf("postgres driver import not found")
		}
		text = strings.Replace(text, `"go.laravel.com/db/postgres"`, importLine, 1)
	}
	if !strings.Contains(text, "postgres.Driver") {
		return "", fmt.Errorf("postgres.Driver not found")
	}
	text = strings.Replace(text, "postgres.Driver", driver+".Driver", 1)
	return text, nil
}
