package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
)

func newProfilesCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "profiles", Short: "Inspect functional profiles"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List functional profiles and their capabilities",
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.Load(assets.FS)
			if err != nil {
				return err
			}
			emit("lps profiles list", cat.Profiles)
			if !jsonMode {
				for _, profile := range cat.Profiles {
					tenancy := ""
					if profile.Tenancy {
						tenancy = " tenancy"
					}
					fmt.Printf("%-12s %s%s\n", profile.ID, profile.Name, tenancy)
					fmt.Printf("             capabilities: %v\n", profile.Capabilities)
				}
			}
			return nil
		},
	})
	return cmd
}
