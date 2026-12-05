package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/JhonMA82/laravel-project-starter/internal/legacy"
)

func newLegacyCheckCommand() *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   "legacy-check",
		Short: "Fail when operational Python, PHP/Composer or the old starter identity reappears",
		RunE: func(cmd *cobra.Command, args []string) error {
			report, err := legacy.Check(root)
			if err != nil {
				return err
			}
			emit("lps legacy-check", report)
			if !jsonMode {
				fmt.Print(legacy.Human(report))
			}
			if !report.OK {
				return exit(exitVerify, errors.New("legacy removal gate failed"))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "repository root")
	return cmd
}
