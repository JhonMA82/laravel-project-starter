package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/upgrade"
)

func newCapabilitiesAddCommand() *cobra.Command {
	var (
		target           string
		dryRun           bool
		yes              bool
		storageInventory string
	)
	cmd := &cobra.Command{
		Use:   "add <capability>...",
		Short: "Add catalogued capabilities to a generated Studio Admin application",
		Long:  "Enable an already-homologated capability set on a generated Studio Admin application. The command plans the configuration, Rust features and forward migration changes, refuses unknown or incompatible capabilities and never rewrites domain code.",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if target == "" {
				target = "."
			}
			if nonInteractiveMode {
				yes = true
			}
			cat, err := catalog.Load(assets.FS)
			if err != nil {
				return err
			}
			plan, err := upgrade.BuildWithOptions(cat, target, args, upgrade.BuildOptions{Context: cmd.Context(), StorageInventory: storageInventory})
			if err != nil {
				return err
			}
			if len(plan.Changes) == 0 {
				emit("lps capabilities add", plan)
				if !jsonMode {
					printCapabilityPlan(plan)
					fmt.Println("\nNo changes: every requested capability is already enabled.")
				}
				return nil
			}
			if dryRun {
				emit("lps capabilities add", plan)
				if !jsonMode {
					printCapabilityPlan(plan)
				}
				return nil
			}
			if !jsonMode {
				printCapabilityPlan(plan)
			}
			if !yes {
				if jsonMode || !isInteractive() {
					return exit(exitUsage, errors.New("capability changes require --yes in non-interactive mode"))
				}
				if !confirm(fmt.Sprintf("Enable %v in %s?", plan.Added, plan.Target)) {
					return exit(exitFailure, errors.New("capability upgrade cancelled"))
				}
			}
			result, err := plan.Apply()
			if err != nil {
				return err
			}
			emit("lps capabilities add", result)
			if !jsonMode {
				fmt.Printf("\nApplied. %s is now on the %s profile.\n", plan.Target, plan.TargetProfile)
				fmt.Println("\nNext steps:")
				fmt.Printf("  lps setup --target %s --skip-install\n", plan.Target)
				fmt.Println("  lps verify --target " + plan.Target)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", ".", "generated application directory")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan and write nothing")
	cmd.Flags().BoolVar(&yes, "yes", false, "apply the plan without an interactive confirmation")
	cmd.Flags().StringVar(&storageInventory, "storage-inventory", "", "reviewed read-only S3 inventory covering unowned objects and missing document records")
	return cmd
}

func printCapabilityPlan(plan *upgrade.Plan) {
	fmt.Printf("Target %s\n", plan.Target)
	fmt.Printf("  backend: %s\n", plan.Backend)
	fmt.Printf("  profile: %s", plan.CurrentProfile)
	if plan.TargetProfile != plan.CurrentProfile {
		fmt.Printf(" -> %s", plan.TargetProfile)
	}
	fmt.Println()
	if len(plan.Added) > 0 {
		fmt.Printf("  enable:  %v\n", plan.Added)
	}
	if len(plan.Already) > 0 {
		fmt.Printf("  already: %v\n", plan.Already)
	}
	if len(plan.Changes) > 0 {
		fmt.Println("\nChanges:")
		for _, change := range plan.Changes {
			fmt.Printf("  %-7s %s\n", change.Action, change.Path)
		}
	}
	for _, warning := range plan.Warnings {
		fmt.Printf("\nwarning: %s\n", warning)
	}
}
