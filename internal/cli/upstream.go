package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/JhonMA82/laravel-project-starter/internal/upstream"
)

func newUpstreamCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "upstream",
		Short: "Maintain incorporated upstream sources (Go, no Python)",
		Long:  "Status, version checks, three-way diffs, reviewed synchronization and evidence reports for the sources declared in upstream/*.toml.",
	}
	root.AddCommand(
		newUpstreamStatusCommand(),
		newUpstreamCheckCommand(),
		newUpstreamPlanCommand("diff", "Show the file-level diff for the selected sources", true),
		newUpstreamPlanCommand("plan", "Show the grouped synchronization plan", false),
		newUpstreamSyncCommand(),
		newUpstreamVerifyCommand(),
		newUpstreamReportCommand(),
	)
	return root
}

type upstreamOptions struct {
	root    string
	sources []string
	target  string
	timeout int
	strict  bool
	apply   bool
	group   string
	output  string
}

func (o *upstreamOptions) load() (*upstream.Repository, error) {
	return upstream.Load(o.root)
}

func addUpstreamSourceFlags(cmd *cobra.Command, opts *upstreamOptions) {
	cmd.Flags().StringVar(&opts.root, "root", ".", "repository root")
	cmd.Flags().StringArrayVar(&opts.sources, "source", nil, "limit to a source id (repeatable)")
}

func newUpstreamStatusCommand() *cobra.Command {
	opts := &upstreamOptions{}
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show the lock, provenance and local mapped differences",
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := opts.load()
			if err != nil {
				return err
			}
			states, err := repo.Status(opts.sources)
			if err != nil {
				return err
			}
			emit("lps upstream status", map[string]any{"sources": states})
			if !jsonMode {
				printSourceStates(states)
			}
			return nil
		},
	}
	addUpstreamSourceFlags(cmd, opts)
	return cmd
}

func newUpstreamCheckCommand() *cobra.Command {
	opts := &upstreamOptions{timeout: 45}
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Query remotes and registries for newer source revisions",
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := opts.load()
			if err != nil {
				return err
			}
			states, err := repo.Check(opts.sources, time.Duration(opts.timeout)*time.Second)
			if err != nil {
				return err
			}
			emit("lps upstream check", map[string]any{"sources": states})
			if !jsonMode {
				printSourceStates(states)
			}
			if opts.strict {
				for _, state := range states {
					if state.Status == "update" || state.Status == "error" || state.Status == "incompatible" {
						return exit(exitVerify, errors.New("upstream check found pending or failed sources"))
					}
				}
			}
			return nil
		},
	}
	addUpstreamSourceFlags(cmd, opts)
	cmd.Flags().IntVar(&opts.timeout, "timeout", 45, "network timeout in seconds")
	cmd.Flags().BoolVar(&opts.strict, "strict", false, "fail when a source has an update or error")
	return cmd
}

func newUpstreamPlanCommand(name, short string, onlyItems bool) *cobra.Command {
	opts := &upstreamOptions{timeout: 45}
	cmd := &cobra.Command{
		Use:   name,
		Short: short,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := opts.load()
			if err != nil {
				return err
			}
			resolution, err := repo.Plan(opts.sources, opts.target, time.Duration(opts.timeout)*time.Second)
			if err != nil {
				return err
			}
			emit("lps upstream "+name, map[string]any{
				"plan":    resolution.Plan.Grouped(),
				"targets": resolution.Targets,
				"states":  resolution.States,
			})
			if !jsonMode {
				if onlyItems {
					for _, item := range resolution.Plan.Items {
						suffix := ""
						if item.Local != "" {
							suffix = " -> " + item.Local
						}
						fmt.Printf("[%s] %s%s: %s\n", item.Status, item.Source, suffix, item.Reason)
					}
				} else {
					printPlanGroups(resolution.Plan)
				}
			}
			if opts.strict && (len(resolution.Plan.Conflicts()) > 0 || len(resolution.Plan.Blocked()) > 0) {
				return exit(exitVerify, errors.New("upstream plan contains conflicts or blocked sources"))
			}
			return nil
		},
	}
	addUpstreamSourceFlags(cmd, opts)
	cmd.Flags().StringVar(&opts.target, "target", "", "override the target revision for git sources")
	cmd.Flags().IntVar(&opts.timeout, "timeout", 45, "network timeout in seconds")
	cmd.Flags().BoolVar(&opts.strict, "strict", false, "fail on conflicts or blocked sources")
	return cmd
}

func newUpstreamSyncCommand() *cobra.Command {
	opts := &upstreamOptions{timeout: 45}
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Apply the reviewed safe changes (dry-run unless --apply)",
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := opts.load()
			if err != nil {
				return err
			}
			resolution, err := repo.Plan(opts.sources, opts.target, time.Duration(opts.timeout)*time.Second)
			if err != nil {
				return err
			}
			result, err := repo.Apply(resolution, !opts.apply)
			if err != nil {
				return err
			}
			advanced := false
			if opts.apply {
				advanced, err = repo.AdvanceLock(resolution)
				if err != nil {
					return err
				}
			}
			result.LockAdvanced = advanced
			emit("lps upstream sync", map[string]any{"result": result, "applied": opts.apply})
			if !jsonMode {
				mode := "dry run"
				if opts.apply {
					mode = "applied"
				}
				fmt.Printf("%s: %d write(s), %d removal(s), %d conflict(s), %d blocked\n",
					mode, len(result.Written), len(result.Removed), len(result.Conflicts), len(result.Blocked))
				for _, path := range result.Written {
					fmt.Println("  write", path)
				}
				for _, path := range result.Removed {
					fmt.Println("  remove", path)
				}
				if advanced {
					fmt.Println("lock advanced")
				}
			}
			if len(result.Conflicts) > 0 || len(result.Blocked) > 0 {
				return exit(exitVerify, errors.New("upstream sync left conflicts or blocked sources"))
			}
			return nil
		},
	}
	addUpstreamSourceFlags(cmd, opts)
	cmd.Flags().StringVar(&opts.target, "target", "", "override the target revision for git sources")
	cmd.Flags().IntVar(&opts.timeout, "timeout", 45, "network timeout in seconds")
	cmd.Flags().BoolVar(&opts.apply, "apply", false, "write the safe changes and advance the lock")
	return cmd
}

func newUpstreamVerifyCommand() *cobra.Command {
	opts := &upstreamOptions{timeout: 900}
	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Run the quality gates declared in upstream/policies.toml",
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := opts.load()
			if err != nil {
				return err
			}
			results := repo.Verify(opts.group, time.Duration(opts.timeout)*time.Second)
			emit("lps upstream verify", map[string]any{"verification": results})
			if !jsonMode {
				for _, result := range results {
					if result.ReturnCode == 0 {
						fmt.Printf("ok   %s\n", result.Name)
					} else {
						fmt.Printf("fail %s (%d)\n%s\n", result.Name, result.ReturnCode, result.Output)
					}
				}
			}
			for _, result := range results {
				if result.ReturnCode != 0 {
					return exit(exitVerify, errors.New("an upstream verification gate failed"))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&opts.root, "root", ".", "repository root")
	cmd.Flags().StringVar(&opts.group, "group", "", "only run commands of this group")
	cmd.Flags().IntVar(&opts.timeout, "timeout", 900, "per-command timeout in seconds")
	return cmd
}

func newUpstreamReportCommand() *cobra.Command {
	opts := &upstreamOptions{timeout: 45}
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Write the upstream status and plan as a Markdown report",
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := opts.load()
			if err != nil {
				return err
			}
			states, err := repo.Status(opts.sources)
			if err != nil {
				return err
			}
			resolution, err := repo.Plan(opts.sources, opts.target, time.Duration(opts.timeout)*time.Second)
			if err != nil {
				return err
			}
			output := opts.output
			if output == "" {
				output = filepath.Join(opts.root, "upstream", "reports", time.Now().UTC().Format("20060102T150405Z")+".md")
			}
			content := upstream.MarkdownReport(states, resolution, nil)
			if err := upstream.WriteReport(output, content); err != nil {
				return err
			}
			emit("lps upstream report", map[string]any{"path": output, "sources": states})
			if !jsonMode {
				fmt.Println("wrote", output)
			}
			return nil
		},
	}
	addUpstreamSourceFlags(cmd, opts)
	cmd.Flags().StringVar(&opts.target, "target", "", "override the target revision for git sources")
	cmd.Flags().IntVar(&opts.timeout, "timeout", 45, "network timeout in seconds")
	cmd.Flags().StringVar(&opts.output, "output", "", "report path (defaults to upstream/reports/<timestamp>.md)")
	return cmd
}

func printSourceStates(states []upstream.SourceState) {
	fmt.Printf("%-22s %-4s %-10s %-12s %-12s %s\n", "SOURCE", "CAT", "KIND", "LOCKED", "CURRENT", "STATUS")
	for _, state := range states {
		locked, current := state.Locked, state.Current
		if locked == "" {
			locked = "—"
		}
		if current == "" {
			current = "—"
		}
		fmt.Printf("%-22s %-4s %-10s %-12s %-12s %s\n", state.Source.ID, state.Source.Category, state.Source.Kind, locked, current, state.Status)
		if state.Detail != "" {
			fmt.Printf("  %s\n", state.Detail)
		}
	}
}

func printPlanGroups(plan upstream.Plan) {
	groups := plan.Grouped()
	for _, name := range []string{"safe", "preserve", "conflict", "blocked", "manual", "reference", "own", "generated"} {
		fmt.Printf("%s: %d\n", name, len(groups[name]))
		for _, item := range groups[name] {
			suffix := ""
			if item.Local != "" {
				suffix = " -> " + item.Local
			}
			fmt.Printf("  [%s] %s%s: %s\n", item.Status, item.Source, suffix, item.Reason)
		}
	}
}
