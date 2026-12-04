package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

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
	return cmd
}

func runNew(cmd *cobra.Command, opts *newOptions) error {
	if opts == nil {
		opts = &newOptions{}
	}
	cat, err := catalog.Load(assets.FS)
	if err != nil {
		return err
	}
	if isInteractive() && !jsonMode {
		if opts.name == "" || opts.backend == "" || opts.template == "" || opts.profile == "" {
			if err := wizard(opts, cat); err != nil {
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
	emit("lps new", result)
	if !jsonMode {
		fmt.Printf("\nCreated %s application in %s\n", res.Framework.Name, result.Target)
		fmt.Printf("  backend:  %s %s\n", res.Framework.Name, res.Framework.Version)
		fmt.Printf("  template: %s %s\n", res.Template.Name, res.Template.Version)
		fmt.Printf("  profile:  %s\n", res.Profile.Name)
		fmt.Printf("  database: %s\n\n", res.Database.Name)
		fmt.Println("Next steps:")
		fmt.Printf("  cd %s\n", result.Target)
		fmt.Println("  lps doctor --target .")
		fmt.Println("  lps setup --target .")
		fmt.Println("  lps dev --target .")
	}
	return nil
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

func wizard(opts *newOptions, cat *catalog.Catalog) error {
	in := bufio.NewReader(os.Stdin)
	fmt.Println("Laravel Project Starter")
	fmt.Println("From domain to production.")
	fmt.Println()
	if opts.name == "" {
		opts.name = prompt(in, "Application name", "")
	}
	if opts.backend == "" {
		opts.backend = choose(in, "Backend", []string{"go", "rust"}, "go")
	}
	if opts.backend == "go" {
		opts.backend = "laravel-go"
	} else {
		opts.backend = "laravel-rust"
	}
	if opts.template == "" {
		opts.template = choose(in, "Template", []string{"studio-admin", "clean"}, "studio-admin")
	}
	if opts.profile == "" {
		if opts.template == "clean" {
			opts.profile = "clean"
		} else {
			opts.profile = choose(in, "Profile", []string{"admin", "saas", "enterprise"}, "admin")
		}
	}
	if opts.database == "" {
		// SQLite is the verified default in this release for every profile.
		// PostgreSQL remains selectable and reports its unverified status.
		opts.database = choose(in, "Database", []string{"sqlite", "postgres"}, "sqlite")
	}
	if opts.locale == "" {
		opts.locale = choose(in, "Locale", []string{"en", "es-MX"}, "en")
	}
	if opts.theme == "" {
		opts.theme = choose(in, "Theme", []string{"system", "light", "dark"}, "system")
	}
	fmt.Println()
	fmt.Printf("  %s · %s · %s · %s · %s\n", opts.name, opts.backend, opts.template, opts.profile, opts.database)
	return nil
}

func prompt(in *bufio.Reader, label, fallback string) string {
	for {
		if fallback != "" {
			fmt.Printf("%s [%s]: ", label, fallback)
		} else {
			fmt.Printf("%s: ", label)
		}
		line, err := in.ReadString('\n')
		if err != nil && line == "" {
			return fallback
		}
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
		if fallback != "" {
			return fallback
		}
		fmt.Println("  a value is required")
	}
}

func choose(in *bufio.Reader, label string, options []string, fallback string) string {
	for {
		fmt.Printf("%s (%s) [%s]: ", label, strings.Join(options, "/"), fallback)
		line, err := in.ReadString('\n')
		if err != nil && line == "" {
			return fallback
		}
		line = strings.TrimSpace(line)
		if line == "" {
			return fallback
		}
		for _, option := range options {
			if strings.EqualFold(line, option) {
				return option
			}
		}
		fmt.Printf("  choose one of: %s\n", strings.Join(options, ", "))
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
