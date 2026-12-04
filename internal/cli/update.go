package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/version"
)

type frameworkUpdate struct {
	ID      string `json:"id"`
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Status  string `json:"status"`
	Source  string `json:"source"`
	Error   string `json:"error,omitempty"`
}

func newUpdateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check the catalog against published upstream versions",
		Long:  "Check upstream releases and report whether the pinned framework versions are current. This command never rewrites generated applications.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := catalog.Load(assets.FS)
			if err != nil {
				return err
			}
			reports := []frameworkUpdate{}
			for _, framework := range cat.Frameworks {
				report := frameworkUpdate{ID: framework.ID, Current: framework.Version, Source: framework.Source}
				latest, err := latestTag(framework.Source)
				if err != nil {
					report.Status = "unknown"
					report.Error = err.Error()
				} else {
					report.Latest = latest
					if sameVersion(latest, framework.Version) {
						report.Status = "current"
					} else {
						report.Status = "update-available"
					}
				}
				reports = append(reports, report)
			}
			payload := map[string]any{
				"lps":        version.Version,
				"frameworks": reports,
				"note":       "A newer upstream version requires the upstream audit and generated-app verification before it moves the catalog.",
			}
			emit("lps update", payload)
			if !jsonMode {
				fmt.Printf("lps %s\n\n", version.Version)
				for _, report := range reports {
					if report.Error != "" {
						fmt.Printf("%-14s unknown (%s)\n", report.ID, report.Error)
						continue
					}
					fmt.Printf("%-14s pinned %-8s latest %-8s %s\n", report.ID, report.Current, report.Latest, report.Status)
				}
				fmt.Println("\nA newer upstream is not adopted automatically: run the upstream audit and verification first.")
			}
			return nil
		},
	}
	return cmd
}

func latestTag(source string) (string, error) {
	client := &http.Client{Timeout: 12 * time.Second}
	endpoint := strings.TrimRight(source, "/")
	if strings.HasPrefix(endpoint, "https://github.com/") {
		endpoint = "https://api.github.com/repos/" + strings.TrimPrefix(endpoint, "https://github.com/")
	}
	request, err := http.NewRequest(http.MethodGet, endpoint+"/tags?per_page=1", nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "lps-update-check")
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub returned %s", response.Status)
	}
	var tags []struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(response.Body).Decode(&tags); err != nil {
		return "", err
	}
	if len(tags) == 0 {
		return "", fmt.Errorf("no tags published")
	}
	return tags[0].Name, nil
}

func sameVersion(tag, version string) bool {
	tag = strings.TrimPrefix(tag, "v")
	version = strings.TrimPrefix(version, "v")
	return tag == version || strings.HasPrefix(tag, version+".")
}
