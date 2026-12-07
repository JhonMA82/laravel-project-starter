package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/compose"
	"github.com/JhonMA82/laravel-project-starter/internal/version"
)

type newOptions struct {
	name            string
	identifier      string
	target          string
	backend         string
	template        string
	profile         string
	database        string
	locale          string
	theme           string
	storage         string
	tenancy         bool
	noTenancy       bool
	customers       bool
	noCustomers     bool
	examples        bool
	docker          bool
	dryRun          bool
	yes             bool
	allowUnverified bool
	composeOnly     bool
	install         installFlags
}

func newNewCommand() *cobra.Command {
	opts := &newOptions{}
	cmd := &cobra.Command{
		Use:   "new [name]",
		Short: "Create a Laravel Go or Laravel Rust application",
		Long:  "Create a standalone application from a pinned official skeleton plus the selected template, profile and capabilities.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				opts.name = args[0]
			}
			return runNew(cmd, opts)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&opts.identifier, "identifier", "", "project identifier (lowercase kebab-case)")
	flags.StringVar(&opts.target, "target", "", "destination directory (defaults to the identifier)")
	flags.StringVar(&opts.backend, "backend", "", "backend: go or rust")
	flags.StringVar(&opts.template, "template", "", "template: clean or studio-admin")
	flags.StringVar(&opts.profile, "profile", "", "profile: clean, admin, saas or enterprise")
	flags.StringVar(&opts.database, "database", "", "database: sqlite, postgres or mysql")
	flags.StringVar(&opts.locale, "locale", "", "locale: en or es-MX")
	flags.StringVar(&opts.theme, "theme", "", "theme: light, dark or system")
	flags.StringVar(&opts.storage, "storage", "", "storage: local or s3")
	flags.BoolVar(&opts.tenancy, "tenancy", false, "enable shared-database tenancy")
	flags.BoolVar(&opts.noTenancy, "no-tenancy", false, "disable shared-database tenancy")
	flags.BoolVar(&opts.customers, "customers", false, "include the customers module")
	flags.BoolVar(&opts.noCustomers, "no-customers", false, "exclude the customers module")
	flags.BoolVar(&opts.examples, "examples", false, "include the Studio example gallery")
	flags.BoolVar(&opts.docker, "docker", false, "include Dockerfiles and Compose services")
	flags.BoolVar(&opts.dryRun, "dry-run", false, "print the plan and write nothing")
	flags.BoolVar(&opts.yes, "yes", false, "accept the plan without an interactive confirmation")
	flags.BoolVar(&opts.allowUnverified, "allow-unverified", false, "allow a combination the catalog marks unverified")
	flags.BoolVar(&opts.composeOnly, "compose-only", false, "write the files only; not a complete installation")
	flags.BoolVar(&opts.install.skipInstall, "skip-install", false, "skip dependency installation")
	flags.BoolVar(&opts.install.skipMigrate, "skip-migrate", false, "skip database provisioning and migrations")
	flags.BoolVar(&opts.install.skipBuild, "skip-build", false, "skip the production build")
	flags.BoolVar(&opts.install.skipVerify, "skip-verify", false, "skip the generated test and type checks")
	flags.BoolVar(&opts.install.force, "force", false, "rerun install stages already completed")
	flags.BoolVar(&opts.install.noStart, "no-start", false, "never start the development server")
	flags.BoolVar(&opts.install.start, "start", false, "start the development server when the install ends")
	return cmd
}

func runNew(cmd *cobra.Command, opts *newOptions) error {
	if opts == nil {
		opts = &newOptions{}
	}
	if nonInteractiveMode {
		opts.yes = true
	}
	cat, err := catalog.Load(assets.FS)
	if err != nil {
		return err
	}
	if isInteractive() && !jsonMode && !opts.yes {
		if opts.name == "" || opts.backend == "" || opts.template == "" || opts.profile == "" {
			if err := tuiWizard(opts, cat); err != nil {
				if errors.Is(err, errTUICancelled) {
					return exit(exitFailure, err)
				}
				return exit(exitUsage, err)
			}
		}
	}
	if opts.name == "" {
		return exit(exitUsage, errors.New("the application name is required"))
	}
	req := catalog.Request{
		Name: opts.name, Identifier: opts.identifier, Target: opts.target,
		Backend: opts.backend, Template: opts.template, Database: opts.database,
		Profile: opts.profile, Locale: opts.locale, Theme: opts.theme,
		Storage: opts.storage, Customers: opts.customers, Examples: opts.examples,
		Docker: opts.docker, DryRun: opts.dryRun, Yes: opts.yes, JSON: jsonMode,
		AllowUnverified: opts.allowUnverified,
	}
	if cmd.Flags().Changed("tenancy") && cmd.Flags().Changed("no-tenancy") {
		return exit(exitUsage, errors.New("--tenancy and --no-tenancy are mutually exclusive"))
	}
	if opts.tenancy || opts.noTenancy {
		value := opts.tenancy && !opts.noTenancy
		req.Tenancy = &value
	}
	if cmd.Flags().Changed("customers") && cmd.Flags().Changed("no-customers") {
		return exit(exitUsage, errors.New("--customers and --no-customers are mutually exclusive"))
	}
	if opts.noCustomers {
		req.Customers = false
	}
	res, err := cat.Resolve(req)
	if err != nil {
		return err
	}
	plan, err := compose.Build(res, version.Version)
	if err != nil {
		return err
	}
	if opts.dryRun {
		emit("lps new", plan)
		if !jsonMode {
			printPlan(plan)
		}
		return nil
	}
	if !opts.yes && !jsonMode {
		if !isInteractive() {
			return exit(exitUsage, errors.New("non-interactive generation requires --yes"))
		}
		if !confirm(fmt.Sprintf("Create %s in %s?", res.Framework.Name, plan.Target)) {
			return exit(exitFailure, errors.New("generation cancelled"))
		}
	}
	result, err := compose.Apply(plan)
	if err != nil {
		return err
	}
	if opts.composeOnly {
		emit("lps new", map[string]any{"compose": result, "composeOnly": true})
		if !jsonMode {
			printCreateSummary(res, result)
			fmt.Println("\nCompose-only mode wrote the files but did not install, migrate, build or verify.")
			fmt.Printf("Run `lps setup --target %s` for a complete installation.\n", result.Target)
		}
		return nil
	}
	if jsonMode && opts.install.start {
		return exit(exitUsage, errors.New("--json cannot start the development server; remove --start"))
	}
	opts.install.yes = opts.yes
	installation, err := performInstall(cmd.Context(), result.Target, plan.Manifest, opts.install)
	if err != nil {
		return err
	}
	emit("lps new", map[string]any{"compose": result, "install": installation})
	if !jsonMode {
		printCreateSummary(res, result)
		printInstallResult(installation)
		if opts.install.start || (!opts.install.noStart && isInteractive() && confirm("Start and open the application now?")) {
			return runDev(cmd.Context(), result.Target, 8000, false, 3*time.Minute)
		}
		fmt.Printf("\nStart it with: lps dev --target %s\n", result.Target)
	}
	return nil
}

func printCreateSummary(res catalog.Resolution, result *compose.Result) {
	fmt.Printf("\nCreated %s application in %s\n", res.Framework.Name, result.Target)
	fmt.Printf("  backend:  %s %s\n", res.Framework.Name, res.Framework.Version)
	fmt.Printf("  template: %s %s\n", res.Template.Name, res.Template.Version)
	fmt.Printf("  profile:  %s\n", res.Profile.Name)
	fmt.Printf("  database: %s\n", res.Database.Name)
}

func printPlan(plan *compose.Plan) {
	fmt.Printf("Application %s\n", plan.Target)
	fmt.Printf("  backend:  %s %s\n", plan.Resolution.Framework.Name, plan.Resolution.Framework.Version)
	fmt.Printf("  template: %s %s\n", plan.Resolution.Template.Name, plan.Resolution.Template.Version)
	fmt.Printf("  profile:  %s\n", plan.Resolution.Profile.Name)
	fmt.Printf("  database: %s\n", plan.Resolution.Database.Name)
	fmt.Printf("  files:    %d\n\n", len(plan.Files)+2)
	for _, file := range compose.DryRunFiles(plan) {
		fmt.Printf("  create %s\n", file)
	}
	for _, warning := range plan.Warnings {
		fmt.Printf("\nwarning: %s\n", warning)
	}
}

func confirm(question string) bool {
	fmt.Printf("%s [Y/n]: ", question)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "" || line == "y" || line == "yes"
}
