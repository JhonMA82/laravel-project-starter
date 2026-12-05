package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
)

func newSetupCommand() *cobra.Command {
	var (
		target      string
		skipInstall bool
		skipMigrate bool
		skipBuild   bool
		noStart     bool
	)
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Install dependencies, migrate and build a generated application",
		RunE: func(cmd *cobra.Command, args []string) error {
			if target == "" {
				target = "."
			}
			dir, manifest, err := readTarget(target)
			if err != nil {
				return err
			}
			steps := []string{}
			if !skipInstall {
				if fileExists(filepath.Join(dir, "package-lock.json")) {
					steps = append(steps, "npm ci")
				} else if fileExists(filepath.Join(dir, "package.json")) {
					steps = append(steps, "npm install")
				}
				if manifest.Backend == "laravel-go" {
					steps = append(steps, "go mod tidy")
				} else {
					steps = append(steps, "cargo fetch")
				}
			}
			if !skipMigrate {
				if manifest.Backend == "laravel-go" {
					steps = append(steps, "go run . migrate")
				} else {
					steps = append(steps, "cargo run --locked -- migrate")
				}
				if os.Getenv("STARTER_ADMIN_EMAIL") != "" && os.Getenv("STARTER_ADMIN_PASSWORD") != "" {
					if manifest.Backend == "laravel-go" {
						steps = append(steps, "go run . starter:admin")
					} else {
						steps = append(steps, "cargo run --locked -- starter:admin")
					}
				}
			}
			if !skipBuild {
				steps = append(steps, "npm run build")
				if manifest.Backend == "laravel-go" {
					steps = append(steps, "go build ./...")
				} else {
					steps = append(steps, "cargo build")
				}
			}
			if jsonMode {
				emit("lps setup", map[string]any{"target": dir, "steps": steps})
			}
			for _, step := range steps {
				fmt.Printf("$ %s\n", step)
				if err := runShellStep(dir, step); err != nil {
					return exit(exitFailure, fmt.Errorf("%s: %w", step, err))
				}
			}
			if !jsonMode {
				if !noStart && isInteractive() && confirm("Start and open the application now?") {
					return runDev(dir, 8000, false, 90*time.Second)
				}
				fmt.Println("\nSetup complete.")
				fmt.Printf("Start it with: lps dev --target %s\n", dir)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", ".", "generated application directory")
	cmd.Flags().BoolVar(&skipInstall, "skip-install", false, "skip dependency installation")
	cmd.Flags().BoolVar(&skipMigrate, "skip-migrate", false, "skip database migrations")
	cmd.Flags().BoolVar(&skipBuild, "skip-build", false, "skip the production build")
	cmd.Flags().BoolVar(&noStart, "no-start", false, "do not ask to start the application after setup")
	return cmd
}

func readTarget(dir string) (string, compose.Manifest, error) {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return "", compose.Manifest{}, err
	}
	data, err := os.ReadFile(filepath.Join(absolute, "starter.json"))
	if err != nil {
		return "", compose.Manifest{}, fmt.Errorf("%s is not a generated application: %w", absolute, err)
	}
	var manifest compose.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", manifest, fmt.Errorf("invalid starter.json: %w", err)
	}
	return absolute, manifest, nil
}

func fileExists(name string) bool {
	info, err := os.Stat(name)
	return err == nil && !info.IsDir()
}

func runShellStep(dir, step string) error {
	parts := splitCommand(step)
	if len(parts) == 0 {
		return errors.New("empty command")
	}
	return runInTarget(dir, parts[0], parts[1:]...)
}

func splitCommand(step string) []string {
	out := []string{}
	current := ""
	quoted := false
	for _, r := range step {
		switch {
		case r == '"':
			quoted = !quoted
		case r == ' ' && !quoted:
			if current != "" {
				out = append(out, current)
				current = ""
			}
		default:
			current += string(r)
		}
	}
	if current != "" {
		out = append(out, current)
	}
	return out
}
