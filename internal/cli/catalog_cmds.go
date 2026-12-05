package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/doctor"
	"github.com/JhonMA82/laravel-project-starter/internal/version"
)

func newTemplatesCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "templates", Short: "Inspect the built-in templates"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List templates and their supported backends/profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.Load(assets.FS)
			if err != nil {
				return err
			}
			emit("lps templates list", cat.Templates)
			if !jsonMode {
				for _, template := range cat.Templates {
					fmt.Printf("%-14s %-8s %s\n", template.ID, template.Version, template.Description)
					fmt.Printf("               backends: %v  profiles: %v\n", template.Backends, template.Profiles)
				}
			}
			return nil
		},
	})
	return cmd
}

func newCapabilitiesCommand() *cobra.Command {
	var backend string
	cmd := &cobra.Command{Use: "capabilities", Short: "Inspect capability and compatibility data"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List capabilities, profiles and compatibility rows",
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.Load(assets.FS)
			if err != nil {
				return err
			}
			caps := cat.Capabilities
			if backend != "" {
				filtered := caps[:0]
				for _, capability := range caps {
					if containsString(capability.Backends, backend) {
						filtered = append(filtered, capability)
					}
				}
				caps = filtered
			}
			payload := map[string]any{
				"capabilities":  caps,
				"profiles":      cat.Profiles,
				"compatibility": cat.Combinations,
			}
			emit("lps capabilities list", payload)
			if !jsonMode {
				fmt.Println("Capabilities:")
				for _, capability := range caps {
					fmt.Printf("  %-16s %-10s %s\n", capability.ID, capability.Status, capability.Name)
				}
				fmt.Println("\nProfiles:")
				for _, profile := range cat.Profiles {
					fmt.Printf("  %-12s %s\n", profile.ID, profile.Name)
				}
			}
			return nil
		},
	}
	list.Flags().StringVar(&backend, "backend", "", "filter by backend (laravel-go or laravel-rust)")
	cmd.AddCommand(list, newCapabilitiesAddCommand())
	return cmd
}

func newVersionsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "versions",
		Short: "Show the creator, framework and toolchain versions",
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.Load(assets.FS)
			if err != nil {
				return err
			}
			report := doctor.Inspect(doctor.Options{})
			payload := map[string]any{
				"lps":        version.Version,
				"commit":     version.Commit,
				"built":      version.Date,
				"frameworks": cat.Frameworks,
				"templates":  cat.Templates,
				"tools":      report.Tools,
			}
			emit("lps versions", payload)
			if !jsonMode {
				fmt.Printf("lps %s (%s, %s)\n\n", version.Version, version.Commit, version.Date)
				fmt.Println("Frameworks:")
				for _, framework := range cat.Frameworks {
					fmt.Printf("  %-14s %-8s %s\n", framework.ID, framework.Version, framework.Docs)
				}
				fmt.Println("\nToolchain:")
				for _, tool := range report.Tools {
					status := "ok"
					if !tool.OK {
						status = "missing"
					}
					fmt.Printf("  %-10s %-8s %s\n", tool.Name, status, tool.Version)
				}
			}
			return nil
		},
	}
}

func containsString(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
