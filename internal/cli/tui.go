package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"golang.org/x/term"

	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
)

var errTUICancelled = errors.New("generation cancelled")

type tuiState struct {
	backend        string
	name           string
	identifier     string
	target         string
	template       string
	database       string
	profile        string
	docker         bool
	examples       bool
	confirmed      bool
	resolvedTarget string
}

func newTUIState(opts *newOptions) tuiState {
	state := tuiState{
		backend:    opts.backend,
		name:       opts.name,
		identifier: opts.identifier,
		target:     opts.target,
		template:   opts.template,
		database:   opts.database,
		profile:    opts.profile,
		docker:     opts.docker,
		examples:   opts.examples,
	}
	if state.backend == "" {
		state.backend = "go"
	}
	if state.template == "" {
		state.template = "studio-admin"
	}
	if state.profile == "" {
		if state.template == "clean" {
			state.profile = "clean"
		} else {
			state.profile = "admin"
		}
	}
	if state.database == "" {
		state.database = "sqlite"
	}
	state.confirmed = true
	return state
}

func (s *tuiState) apply(opts *newOptions) {
	opts.backend = s.backend
	opts.name = strings.TrimSpace(s.name)
	opts.identifier = s.identifier
	opts.target = strings.TrimSpace(s.target)
	opts.template = s.template
	opts.database = s.database
	opts.profile = s.profile
	opts.docker = s.docker
	opts.examples = s.examples
	opts.yes = true
}

func tuiBackend(id string) string {
	switch id {
	case "go", "laravel-go":
		return "laravel-go"
	case "rust", "laravel-rust":
		return "laravel-rust"
	default:
		return id
	}
}

func tuiTemplateOptions(cat *catalog.Catalog, state *tuiState) []huh.Option[string] {
	backend := tuiBackend(state.backend)
	options := make([]huh.Option[string], 0, len(cat.Templates))
	for _, template := range cat.Templates {
		if !slices.Contains(template.Backends, backend) {
			continue
		}
		label := template.Name
		if template.Status != "verified" {
			label += " (" + template.Status + ")"
		}
		options = append(options, huh.NewOption(label, template.ID))
	}
	return options
}

func tuiAllTemplateOptions(cat *catalog.Catalog) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(cat.Templates))
	for _, template := range cat.Templates {
		options = append(options, huh.NewOption(template.Name, template.ID))
	}
	return options
}

func tuiAllProfileOptions(cat *catalog.Catalog) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(cat.Profiles))
	for _, profile := range cat.Profiles {
		options = append(options, huh.NewOption(profile.Name, profile.ID))
	}
	return options
}

func tuiProfileOptions(cat *catalog.Catalog, state *tuiState) []huh.Option[string] {
	template, ok := cat.Template(state.template)
	if !ok {
		return nil
	}
	options := make([]huh.Option[string], 0, len(template.Profiles))
	for _, id := range template.Profiles {
		profile, ok := cat.Profile(id)
		if !ok {
			continue
		}
		label := profile.Name
		if profile.Tenancy {
			label += " · tenancy"
		}
		options = append(options, huh.NewOption(label, profile.ID))
	}
	return options
}

func tuiDatabaseOptions(cat *catalog.Catalog) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(cat.Databases))
	for _, database := range cat.Databases {
		if database.Status != "verified" {
			continue
		}
		options = append(options, huh.NewOption(database.Name, database.ID))
	}
	return options
}

func tuiReview(cat *catalog.Catalog, state *tuiState) string {
	framework, _ := cat.Framework(tuiBackend(state.backend))
	template, _ := cat.Template(state.template)
	profile, _ := cat.Profile(state.profile)
	database, _ := cat.Database(state.database)
	target := state.resolvedTarget
	if target == "" {
		target = strings.TrimSpace(state.target)
		if target == "" {
			target = state.identifier
		}
		if target == "" {
			target = state.name
		}
	}
	extras := ""
	if state.docker {
		extras = "\nOptions: Docker"
	}
	return fmt.Sprintf(
		"%s\n\n%s · %s · %s · %s\nTarget: %s%s",
		"From domain to production.",
		framework.Name, template.Name, profile.Name, database.Name, target, extras,
	)
}

func (s *tuiState) normalize(cat *catalog.Catalog) {
	if s.template == "" {
		s.template = "studio-admin"
	}
	profiles := tuiProfileOptions(cat, s)
	if len(profiles) > 0 {
		valid := false
		for _, option := range profiles {
			if option.Value == s.profile {
				valid = true
				break
			}
		}
		if !valid {
			s.profile = profiles[0].Value
		}
	}
}

func (s *tuiState) prepare(cat *catalog.Catalog) error {
	s.normalize(cat)
	normalized, err := cat.Normalize(catalog.Request{
		Name:       strings.TrimSpace(s.name),
		Identifier: s.identifier,
		Target:     strings.TrimSpace(s.target),
		Backend:    s.backend,
		Template:   s.template,
		Database:   s.database,
		Profile:    s.profile,
		Docker:     s.docker,
		Examples:   s.examples,
	})
	if err != nil {
		return err
	}
	s.backend = normalized.Backend
	s.template = normalized.Template
	s.database = normalized.Database
	s.profile = normalized.Profile
	s.identifier = normalized.Identifier
	s.resolvedTarget = normalized.Target
	if s.resolvedTarget == "" {
		s.resolvedTarget = normalized.Identifier
	}
	return nil
}

const (
	tuiMinWidth  = 50
	tuiMinHeight = 12
)

func tuiForm(groups []*huh.Group, accessible, dark bool) *huh.Form {
	theme := huh.ThemeFunc(func(bool) *huh.Styles { return huh.ThemeCharm(dark) })
	if os.Getenv("NO_COLOR") != "" {
		theme = huh.ThemeFunc(func(bool) *huh.Styles { return huh.ThemeBase(false) })
	}
	form := huh.NewForm(groups...).WithShowHelp(true).WithTheme(theme)
	if os.Getenv("NO_COLOR") != "" {
		form = form.WithProgramOptions(tea.WithColorProfile(colorprofile.ASCII))
	}
	if os.Getenv("LPS_ACCESSIBLE") != "" {
		form = form.WithAccessible(true)
	}
	return form
}

func runTUIForm(form *huh.Form) error {
	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return errTUICancelled
		}
		return err
	}
	return nil
}

func tuiWizard(opts *newOptions, cat *catalog.Catalog) error {
	accessible := os.Getenv("LPS_ACCESSIBLE") != "" || os.Getenv("TERM") == "dumb"
	if !accessible {
		if width, height, err := term.GetSize(int(os.Stdin.Fd())); err == nil && width > 0 && height > 0 && (width < tuiMinWidth || height < tuiMinHeight) {
			return fmt.Errorf("terminal too small: need %dx%d (current %dx%d)", tuiMinWidth, tuiMinHeight, width, height)
		}
	}
	state := newTUIState(opts)
	var groups []*huh.Group

	project := make([]huh.Field, 0, 4)
	project = append(project, huh.NewNote().
		Title("Laravel Project Starter").
		Description("From domain to production. Smart defaults, compatible options and one confirmation. Ctrl+C cancels."))
	if opts.backend == "" {
		project = append(project, huh.NewSelect[string]().
			Title("Framework").
			Description("Choose the native Laravel backend.").
			Options(
				huh.NewOption("Laravel Go", "go"),
				huh.NewOption("Laravel Rust", "rust"),
			).
			Value(&state.backend))
	}
	if opts.name == "" {
		project = append(project, huh.NewInput().
			Title("Application name").
			Placeholder("inventory").
			Validate(func(value string) error {
				if strings.TrimSpace(value) == "" {
					return errors.New("a name is required")
				}
				return nil
			}).
			Value(&state.name))
	}
	if opts.target == "" {
		project = append(project, huh.NewInput().
			Title("Destination").
			Description("Leave blank to use the application identifier.").
			Placeholder("generated directory").
			Value(&state.target))
	}
	groups = append(groups, huh.NewGroup(project...).
		Title("Project").
		Description("The basics. Smart defaults are already selected."))

	stack := make([]huh.Field, 0, 3)
	if opts.template == "" {
		templateField := huh.NewSelect[string]().
			Title("Template").
			Description("Clean is official Laravel only; Studio Admin adds the administrative foundation.").
			Value(&state.template)
		if accessible {
			templateField.Options(tuiAllTemplateOptions(cat)...)
		} else {
			templateField.OptionsFunc(func() []huh.Option[string] {
				if options := tuiTemplateOptions(cat, &state); len(options) > 0 {
					return options
				}
				return tuiAllTemplateOptions(cat)
			}, &state)
		}
		stack = append(stack, templateField)
	}
	if opts.database == "" {
		stack = append(stack, huh.NewSelect[string]().
			Title("Database").
			Description("SQLite is the verified zero-service default.").
			Options(tuiDatabaseOptions(cat)...).
			Value(&state.database))
	}
	if opts.profile == "" {
		profileField := huh.NewSelect[string]().
			Title("Profile").
			Description("The profile decides which capabilities are installed.").
			Value(&state.profile)
		if accessible {
			profileField.Options(tuiAllProfileOptions(cat)...)
		} else {
			profileField.OptionsFunc(func() []huh.Option[string] {
				if options := tuiProfileOptions(cat, &state); len(options) > 0 {
					return options
				}
				return tuiAllProfileOptions(cat)
			}, &state)
		}
		stack = append(stack, profileField)
	}
	if len(stack) > 0 {
		groups = append(groups, huh.NewGroup(stack...).
			Title("Stack").
			Description("Only compatible templates and profiles are offered."))
	}

	if len(groups) > 0 {
		groups = append(groups, huh.NewGroup(
			huh.NewConfirm().
				Title("Docker").
				Description("Include Dockerfiles and Compose services.").
				Value(&state.docker),
		).Title("Advanced").
			Description("Optional extras. Press Enter to keep the defaults."))
	}

	dark := false
	if !accessible {
		switch os.Getenv("LPS_THEME") {
		case "dark":
			dark = true
		case "light":
			dark = false
		default:
			dark = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
		}
	}
	if err := runTUIForm(tuiForm(groups, accessible, dark)); err != nil {
		return err
	}
	if err := state.prepare(cat); err != nil {
		return err
	}

	review := huh.NewNote().
		Title("Review").
		Description(tuiReview(cat, &state))
	confirm := huh.NewConfirm().
		Title("Create this application?").
		Affirmative("Create").
		Negative("Cancel").
		Value(&state.confirmed)
	reviewForm := tuiForm([]*huh.Group{
		huh.NewGroup(review, confirm).
			Title("Confirm").
			Description("Enter creates the application. Ctrl+C cancels."),
	}, accessible, dark)
	if err := runTUIForm(reviewForm); err != nil {
		return err
	}
	if !state.confirmed {
		return errTUICancelled
	}
	state.apply(opts)
	return nil
}
