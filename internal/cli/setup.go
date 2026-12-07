package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
	"github.com/JhonMA82/laravel-project-starter/internal/envmgr"
	"github.com/JhonMA82/laravel-project-starter/internal/install"
)

type installFlags struct {
	skipInstall bool
	skipMigrate bool
	skipBuild   bool
	skipVerify  bool
	skipAdmin   bool
	force       bool
	noStart     bool
	start       bool
	yes         bool
}

func newSetupCommand() *cobra.Command {
	var (
		target string
		flags  installFlags
	)
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Install dependencies, provision the database, migrate, build and verify",
		RunE: func(cmd *cobra.Command, args []string) error {
			if target == "" {
				target = "."
			}
			dir, manifest, err := readTarget(target)
			if err != nil {
				return err
			}
			if jsonMode && (flags.start || (!flags.noStart && isInteractive())) {
				return exit(exitUsage, errors.New("--json cannot start the interactive development server; pass --no-start"))
			}
			result, err := performInstall(cmd.Context(), dir, manifest, flags)
			if err != nil {
				return exit(exitFailure, err)
			}
			emit("lps setup", result)
			if !jsonMode {
				printInstallResult(result)
				if !flags.noStart && isInteractive() && confirm("Start and open the application now?") {
					return runDev(cmd.Context(), dir, 8000, false, 3*time.Minute)
				}
				fmt.Printf("\nSetup complete. Start it with: lps dev --target %s\n", dir)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", ".", "generated application directory")
	cmd.Flags().BoolVar(&flags.skipInstall, "skip-install", false, "skip dependency installation")
	cmd.Flags().BoolVar(&flags.skipMigrate, "skip-migrate", false, "skip database provisioning and migrations")
	cmd.Flags().BoolVar(&flags.skipBuild, "skip-build", false, "skip the production build")
	cmd.Flags().BoolVar(&flags.skipVerify, "skip-verify", false, "skip the generated test and type checks")
	cmd.Flags().BoolVar(&flags.skipAdmin, "skip-admin", false, "skip the first-administrator stage")
	cmd.Flags().BoolVar(&flags.force, "force", false, "rerun stages already completed")
	cmd.Flags().BoolVar(&flags.noStart, "no-start", false, "never start the development server")
	cmd.Flags().BoolVar(&flags.start, "start", false, "start the development server after setup (non-interactive)")
	return cmd
}

func performInstall(ctx context.Context, dir string, manifest compose.Manifest, flags installFlags) (install.Result, error) {
	options := install.Options{
		Dir:       dir,
		Manifest:  manifest,
		Docker:    manifest.Database != "sqlite",
		Install:   !flags.skipInstall,
		Migrate:   !flags.skipMigrate,
		Build:     !flags.skipBuild,
		Verify:    !flags.skipVerify,
		Force:     flags.force,
		SkipAdmin: flags.skipAdmin,
		Progress: func(stage, detail string) {
			progressf("  %-12s %s\n", stage, detail)
		},
		Admin: install.AdminOptions{NonInteractive: nonInteractiveMode || jsonMode},
		Yes:   flags.yes,
	}
	if !flags.skipInstall || !flags.skipBuild || !flags.skipVerify {
		options.Preflight = install.EnsureToolchains
	}
	if isInteractive() && !jsonMode && !nonInteractiveMode && !flags.yes {
		options.Consent = promptRequirement
	}
	if isInteractive() && !jsonMode && !nonInteractiveMode && !flags.yes && manifest.Profile != "clean" {
		options.Admin.Prompt = promptAdmin
	}
	return install.Run(ctx, options)
}

func printInstallResult(result install.Result) {
	fmt.Println()
	for _, stage := range result.Stages {
		fmt.Printf("  %-12s %s\n", stage.Name, stage.Status)
	}
	fmt.Printf("\nState: %s\n", result.State)
}

func progressf(format string, args ...any) {
	writer := os.Stdout
	if jsonMode {
		writer = os.Stderr
	}
	fmt.Fprintf(writer, format, args...)
}

func promptAdmin() (string, string, string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Administrator name: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		return "", "", "", err
	}
	fmt.Print("Administrator email: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		return "", "", "", err
	}
	if !strings.Contains(strings.TrimSpace(email), "@") {
		return "", "", "", errors.New("enter a valid administrator email")
	}
	fmt.Print("Administrator password (hidden, 16+ characters): ")
	first, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", "", "", err
	}
	fmt.Print("Repeat the password: ")
	second, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", "", "", err
	}
	if string(first) != string(second) {
		return "", "", "", errors.New("the passwords do not match")
	}
	if len(first) < 16 {
		return "", "", "", errors.New("the password must be at least 16 characters")
	}
	return strings.TrimSpace(name), strings.TrimSpace(email), string(first), nil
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

func promptRequirement(requirement envmgr.Requirement) bool {
	fmt.Printf("Install %s (%s)? [Y/n] ", requirement.Tool, requirement.Reason)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "" || line == "y" || line == "yes"
}
