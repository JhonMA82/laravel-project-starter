package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/JhonMA82/laravel-project-starter/internal/doctor"
)

func newDoctorCommand() *cobra.Command {
	var (
		target string
		fix    bool
		deep   bool
		docker bool
	)
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Inspect the toolchain and a generated application",
		RunE: func(cmd *cobra.Command, args []string) error {
			report := doctor.Inspect(doctor.Options{Target: target, Deep: deep, NeedDocker: docker})
			emit("lps doctor", report)
			if jsonMode {
				if !report.OK {
					return exit(exitFailure, fmt.Errorf("doctor found missing requirements"))
				}
				return nil
			}
			fmt.Printf("Platform: %s\n\n", report.Platform)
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
				fmt.Printf("%-10s %-12s %s%s\n", check.Name, status, check.Version, required)
				if !check.OK && check.Detail != "" {
					fmt.Printf("           %s\n", check.Detail)
				}
				if fix && !check.OK && check.Fix != "" {
					fmt.Printf("           fix: %s\n", check.Fix)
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
			if fix {
				return applySafeFixes(report, false)
			}
			if !report.OK {
				return exit(exitFailure, fmt.Errorf("doctor found missing requirements"))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", "", "inspect a generated application directory")
	cmd.Flags().BoolVar(&fix, "fix", false, "apply safe fixes and print the commands that need authorization")
	cmd.Flags().BoolVar(&deep, "deep", false, "run deeper database connectivity checks")
	cmd.Flags().BoolVar(&docker, "docker", false, "require Docker")
	return cmd
}

// applySafeFixes only touches files inside the generated target. Toolchain
// installs are printed for explicit authorization instead of being executed
// silently.
func applySafeFixes(report doctor.Report, yes bool) error {
	if report.Target == nil {
		return nil
	}
	if !report.Target.Env {
		fmt.Println("fix: .env is missing; run lps setup --target", report.Target.Path)
	}
	if !report.Target.NodeDeps {
		fmt.Println("fix: frontend dependencies are missing; run npm ci in", report.Target.Path)
	}
	_ = yes
	return nil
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
