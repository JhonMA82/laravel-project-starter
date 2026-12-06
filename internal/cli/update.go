package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/JhonMA82/laravel-project-starter/internal/selfupdate"
	"github.com/JhonMA82/laravel-project-starter/internal/version"
)

func newUpdateCommand() *cobra.Command {
	var (
		checkOnly bool
		dryRun    bool
		yes       bool
		apiBase   string
	)
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check for and install a verified lps release",
		Long: "Update the lps executable from a signed release checklist: semver comparison, " +
			"OS/arch asset, Ed25519 checksums.txt signature, checksum verification and atomic replacement. It never updates generated applications. " +
			"Use `lps upstream check` for framework and package releases.",
		RunE: func(cmd *cobra.Command, args []string) error {
			client := selfupdate.Client{APIBase: apiBase, TrustedKeys: version.ReleaseKeys()}
			info, err := selfupdate.Check(context.Background(), client, version.Version, runtimeGOOS(), runtimeGOARCH())
			if err != nil {
				return err
			}
			if checkOnly || info.Status != "update-available" {
				emit("lps update", map[string]any{"check": info, "updated": false})
				if !jsonMode {
					fmt.Printf("lps %s\n", info.Current)
					switch info.Status {
					case "current":
						fmt.Println("already up to date")
					case "update-available":
						fmt.Printf("update available: %s (asset %s)\n", info.Latest, info.Asset)
						fmt.Println("run `lps update --yes` to install it")
					default:
						fmt.Printf("cannot check updates: %s\n", info.Error)
					}
				}
				return nil
			}
			if !yes && !isInteractive() && !jsonMode {
				return exit(exitUsage, errors.New("non-interactive update requires --yes"))
			}
			if !yes && isInteractive() && !jsonMode {
				if !confirm(fmt.Sprintf("Install lps %s over %s?", info.Latest, version.Version)) {
					return exit(exitFailure, errors.New("update cancelled"))
				}
			}
			executable, err := os.Executable()
			if err != nil {
				return err
			}
			if err := selfupdate.Apply(context.Background(), client, info, executable, dryRun); err != nil {
				return err
			}
			emit("lps update", map[string]any{"check": info, "updated": !dryRun, "dryRun": dryRun, "executable": executable})
			if !jsonMode {
				if dryRun {
					fmt.Printf("would install lps %s over %s\n", info.Latest, version.Version)
				} else {
					fmt.Printf("installed lps %s; restart the command to use it\n", info.Latest)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&checkOnly, "check", false, "only check for a newer release")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "download and verify but do not replace the executable")
	cmd.Flags().BoolVar(&yes, "yes", false, "install without an interactive confirmation")
	cmd.Flags().StringVar(&apiBase, "api-base", "", "release API base (mirrors; the signature is still required)")
	return cmd
}
