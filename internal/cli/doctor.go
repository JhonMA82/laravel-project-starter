package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/JhonMA82/laravel-project-starter/internal/doctor"
	"github.com/JhonMA82/laravel-project-starter/internal/envmgr"
)

func newDoctorCommand() *cobra.Command {
	var (
		target   string
		backend  string
		database string
		fix      bool
		dryRun   bool
		yes      bool
		deep     bool
		docker   bool
	)
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Inspect the selected toolchain and a generated application",
		RunE: func(cmd *cobra.Command, args []string) error {
			report := doctor.Inspect(doctor.Options{Target: target, Backend: backend, Database: database, Deep: deep, NeedDocker: docker})
			var actions []envmgr.Action
			if fix {
				if dryRun || jsonMode || nonInteractiveMode {
					if !yes && !dryRun && !isInteractive() {
						return exit(exitUsage, errors.New("doctor --fix needs an explicit --yes or an interactive terminal"))
					}
				}
				consent := func(requirement envmgr.Requirement) bool {
					if yes {
						return true
					}
					if !isInteractive() || jsonMode {
						return false
					}
					return confirm(fmt.Sprintf("Install %s (%s)?", requirement.Tool, requirement.Reason))
				}
				var err error
				var environment envmgr.Report
				actions, environment, err = doctor.Fix(report.Plan, envmgr.FixOptions{
					DryRun:  dryRun,
					Consent: consent,
				})
				if err != nil {
					return err
				}
				if dryRun {
					report.OK = true
				} else {
					report = doctor.Inspect(doctor.Options{Target: target, Backend: backend, Database: database, Deep: deep, NeedDocker: docker})
					report.OK = environment.OK
				}
			}
			if jsonMode && !report.OK {
				return exit(exitFailure, fmt.Errorf("doctor found missing requirements"))
			}
			if jsonMode {
				emit("lps doctor", map[string]any{"report": report, "actions": actions, "dryRun": dryRun})
			} else {
				printDoctor(report)
				for _, action := range actions {
					fmt.Printf("fix: %-14s %s\n", action.Tool, action.Detail)
				}
			}
			if !report.OK {
				return exit(exitFailure, fmt.Errorf("doctor found missing requirements"))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", "", "inspect a generated application directory")
	cmd.Flags().StringVar(&backend, "backend", "", "require the toolchain for go or rust only")
	cmd.Flags().StringVar(&database, "database", "", "database the application uses")
	cmd.Flags().BoolVar(&fix, "fix", false, "install missing requirements after authorization and re-check")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "with --fix, show the actions without changing the machine")
	cmd.Flags().BoolVar(&yes, "yes", false, "authorize the user-space toolchain installs")
	cmd.Flags().BoolVar(&deep, "deep", false, "run deeper database connectivity checks")
	cmd.Flags().BoolVar(&docker, "docker", false, "require Docker")
	return cmd
}

func printDoctor(report doctor.Report) {
	fmt.Printf("Platform: %s\n", report.Platform)
	if report.Backend != "" {
		fmt.Printf("Backend:  %s\n", report.Backend)
	}
	fmt.Println()
	for _, check := range report.Tools {
		status := "ok"
		if !check.OK {
			status = "missing"
			if check.Found {
				status = "unsupported"
			}
		}
		required := ""
		if check.Required {
			required = " (required)"
		}
		fmt.Printf("%-20s %-12s %s%s\n", check.Name, status, check.Version, required)
		if !check.OK && check.Detail != "" {
			fmt.Printf("  %s\n", check.Detail)
		}
		if !check.OK && check.Fix != "" {
			fmt.Printf("  fix: %s\n", check.Fix)
		}
	}
	if report.Target != nil {
		fmt.Printf("\nTarget: %s (%s, %s, %s)\n", report.Target.Path, report.Target.Backend, report.Target.Template, report.Target.Profile)
		for _, check := range report.Target.Checks {
			status := "ok"
			if !check.OK {
				status = "missing"
			}
			fmt.Printf("  %-24s %s\n", check.Name, status)
		}
	}
	for _, warning := range report.Warnings {
		fmt.Printf("\nwarning: %s\n", warning)
	}
}

// runInTarget is shared by setup and verify.
func runInTarget(dir, name string, args ...string) error {
	command := exec.Command(name, args...)
	command.Dir = dir
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin
	return command.Run()
}
