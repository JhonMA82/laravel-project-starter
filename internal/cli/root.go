// Package cli implements the lps command surface.
package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/envmgr"
	"github.com/JhonMA82/laravel-project-starter/internal/version"
)

// Execute runs the process CLI and returns its exit code.
func Execute() int { return ExecuteArgs(os.Args[1:]) }

// ExecuteArgs runs the CLI with explicit arguments and returns the exit code.
// Tests use it to exercise the same error envelopes as the binary.
func ExecuteArgs(args []string) int {
	root := NewRoot()
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		var exitErr *ExitError
		if errors.As(err, &exitErr) {
			emitError(root.CommandPath(), exitErr.Err)
			return exitErr.Code
		}
		var catalogErr *catalog.Error
		if errors.As(err, &catalogErr) {
			emitError(root.CommandPath(), catalogErr)
			switch catalogErr.Code {
			case "unsupported":
				return exitUnsupported
			case "invalid_request":
				return exitUsage
			}
		}
		emitError(root.CommandPath(), err)
		return exitFailure
	}
	return exitOK
}

// NewRoot builds the command tree. It is exported for tests.
func NewRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "lps",
		Short:         "Create Laravel Go and Laravel Rust applications",
		Long:          "Laravel Project Starter creates standalone Laravel Go and Laravel Rust applications with a real administrative foundation, agent skills and reproducible verification.",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			_ = envmgr.AddManagedPaths()
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return exit(exitUsage, fmt.Errorf("unknown command %q", args[0]))
			}
			if !isInteractive() || jsonMode {
				return cmd.Help()
			}
			return runNew(cmd, nil)
		},
	}
	root.PersistentFlags().BoolVar(&jsonMode, "json", false, "emit a stable machine-readable JSON envelope")
	root.PersistentFlags().BoolVar(&nonInteractiveMode, "non-interactive", false, "never prompt; require explicit values and --yes for changes")
	root.PersistentFlags().BoolP("verbose", "v", false, "show detailed diagnostics")

	root.AddCommand(
		newNewCommand(),
		newDoctorCommand(),
		newSetupCommand(),
		newUpdateCommand(),
		newVersionsCommand(),
		newTemplatesCommand(),
		newProfilesCommand(),
		newCapabilitiesCommand(),
		newDevCommand(),
		newVerifyCommand(),
		newUpstreamCommand(),
		newLegacyCheckCommand(),
	)
	return root
}

func isInteractive() bool {
	if nonInteractiveMode || os.Getenv("LPS_NO_INTERACTIVE") != "" {
		return false
	}
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
