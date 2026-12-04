// Package catalog loads the embedded catalog and resolves a generation request
// into a validated, deterministic plan input.
package catalog

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Request is one user's generation intent.
type Request struct {
	Name            string `json:"name"`
	Identifier      string `json:"identifier"`
	Target          string `json:"target,omitempty"`
	Backend         string `json:"backend"`
	Template        string `json:"template"`
	Database        string `json:"database"`
	Profile         string `json:"profile"`
	Tenancy         *bool  `json:"tenancy,omitempty"`
	Locale          string `json:"locale,omitempty"`
	Theme           string `json:"theme,omitempty"`
	Storage         string `json:"storage,omitempty"`
	Customers       bool   `json:"customers,omitempty"`
	Examples        bool   `json:"examples,omitempty"`
	Docker          bool   `json:"docker,omitempty"`
	DryRun          bool   `json:"dryRun,omitempty"`
	Yes             bool   `json:"yes,omitempty"`
	JSON            bool   `json:"json,omitempty"`
	AllowUnverified bool   `json:"allowUnverified,omitempty"`
}

// Framework describes one supported Laravel implementation.
type Framework struct {
	ID           string `yaml:"id" json:"id"`
	Name         string `yaml:"name" json:"name"`
	Language     string `yaml:"language" json:"language"`
	Version      string `yaml:"version" json:"version"`
	MinToolchain string `yaml:"min_toolchain" json:"minToolchain"`
	Docs         string `yaml:"docs" json:"docs"`
	Source       string `yaml:"source" json:"source"`
	License      string `yaml:"license" json:"license"`
	Status       string `yaml:"status" json:"status"`
	Verified     bool   `yaml:"verified" json:"verified"`
	Note         string `yaml:"note,omitempty" json:"note,omitempty"`
}

// Database describes one supported database.
type Database struct {
	ID         string   `yaml:"id" json:"id"`
	Name       string   `yaml:"name" json:"name"`
	DefaultFor []string `yaml:"default_for" json:"defaultFor"`
	Status     string   `yaml:"status" json:"status"`
	Note       string   `yaml:"note,omitempty" json:"note,omitempty"`
	Server     string   `yaml:"server,omitempty" json:"server,omitempty"`
}

// Template describes one visual/composition template.
type Template struct {
	ID          string   `yaml:"id" json:"id"`
	Name        string   `yaml:"name" json:"name"`
	Version     string   `yaml:"version" json:"version"`
	Description string   `yaml:"description" json:"description"`
	Backends    []string `yaml:"backends" json:"backends"`
	Profiles    []string `yaml:"profiles" json:"profiles"`
	Tree        string   `yaml:"tree" json:"tree"`
	Status      string   `yaml:"status" json:"status"`
	License     string   `yaml:"license,omitempty" json:"license,omitempty"`
	Provenance  string   `yaml:"provenance,omitempty" json:"provenance,omitempty"`
}

// Profile is a capability recipe.
type Profile struct {
	ID           string   `yaml:"id" json:"id"`
	Name         string   `yaml:"name" json:"name"`
	Description  string   `yaml:"description" json:"description"`
	Tenancy      bool     `yaml:"tenancy" json:"tenancy"`
	Capabilities []string `yaml:"capabilities" json:"capabilities"`
}

// Capability is one functional capability.
type Capability struct {
	ID          string   `yaml:"id" json:"id"`
	Name        string   `yaml:"name" json:"name"`
	Description string   `yaml:"description" json:"description"`
	Backends    []string `yaml:"backends" json:"backends"`
	Status      string   `yaml:"status" json:"status"`
	Security    string   `yaml:"security,omitempty" json:"security,omitempty"`
}

// Combination is one verified or unverified catalog row.
type Combination struct {
	Backend   string   `yaml:"backend" json:"backend"`
	Template  string   `yaml:"template" json:"template"`
	Profiles  []string `yaml:"profiles" json:"profiles"`
	Databases []string `yaml:"databases" json:"databases"`
	Status    string   `yaml:"status" json:"status"`
	Evidence  string   `yaml:"evidence" json:"evidence"`
}

// Catalog is the embedded, versioned source of truth.
type Catalog struct {
	Frameworks    []Framework    `json:"frameworks"`
	Databases     []Database     `json:"databases"`
	Templates     []Template     `json:"templates"`
	Profiles      []Profile      `json:"profiles"`
	Capabilities  []Capability   `json:"capabilities"`
	Combinations  []Combination  `json:"combinations"`
	Regions       map[string]any `json:"-"`
	loadedFromDir string
}

type frameworksFile struct {
	Frameworks []Framework `yaml:"frameworks"`
}
type databasesFile struct {
	Databases []Database `yaml:"databases"`
}
type templatesFile struct {
	Templates []Template `yaml:"templates"`
}
type profilesFile struct {
	Profiles []Profile `yaml:"profiles"`
}
type capabilitiesFile struct {
	Capabilities []Capability `yaml:"capabilities"`
}
type compatibilityFile struct {
	Combinations []Combination `yaml:"combinations"`
}

// Load reads the catalog from fsys rooted at the repository root.
func Load(fsys fs.FS) (*Catalog, error) {
	c := &Catalog{}
	if err := decode(fsys, "catalog/frameworks.yaml", &frameworksFile{}, func(v any) {
		c.Frameworks = v.(*frameworksFile).Frameworks
	}); err != nil {
		return nil, err
	}
	if err := decode(fsys, "catalog/databases.yaml", &databasesFile{}, func(v any) {
		c.Databases = v.(*databasesFile).Databases
	}); err != nil {
		return nil, err
	}
	if err := decode(fsys, "catalog/templates.yaml", &templatesFile{}, func(v any) {
		c.Templates = v.(*templatesFile).Templates
	}); err != nil {
		return nil, err
	}
	if err := decode(fsys, "catalog/profiles.yaml", &profilesFile{}, func(v any) {
		c.Profiles = v.(*profilesFile).Profiles
	}); err != nil {
		return nil, err
	}
	if err := decode(fsys, "catalog/capabilities.yaml", &capabilitiesFile{}, func(v any) {
		c.Capabilities = v.(*capabilitiesFile).Capabilities
	}); err != nil {
		return nil, err
	}
	if err := decode(fsys, "catalog/compatibility.yaml", &compatibilityFile{}, func(v any) {
		c.Combinations = v.(*compatibilityFile).Combinations
	}); err != nil {
		return nil, err
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func decode(fsys fs.FS, name string, target any, assign func(any)) error {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("catalog: read %s: %w", name, err)
	}
	if err := yaml.Unmarshal(data, target); err != nil {
		return fmt.Errorf("catalog: parse %s: %w", name, err)
	}
	assign(target)
	return nil
}

func (c *Catalog) validate() error {
	ids := func(label string, values []string) error {
		seen := map[string]bool{}
		for _, value := range values {
			if value == "" {
				return fmt.Errorf("catalog: empty %s id", label)
			}
			if seen[value] {
				return fmt.Errorf("catalog: duplicate %s id %q", label, value)
			}
			seen[value] = true
		}
		return nil
	}
	var fw, db, tp, pf, cp []string
	for _, v := range c.Frameworks {
		fw = append(fw, v.ID)
	}
	for _, v := range c.Databases {
		db = append(db, v.ID)
	}
	for _, v := range c.Templates {
		tp = append(tp, v.ID)
		for _, backend := range v.Backends {
			if !contains(fw, backend) {
				return fmt.Errorf("catalog: template %q references unknown backend %q", v.ID, backend)
			}
		}
	}
	for _, v := range c.Profiles {
		pf = append(pf, v.ID)
		for _, capability := range v.Capabilities {
			if !contains(capabilityIDs(c.Capabilities), capability) {
				return fmt.Errorf("catalog: profile %q references unknown capability %q", v.ID, capability)
			}
		}
	}
	for _, v := range c.Capabilities {
		cp = append(cp, v.ID)
	}
	for _, err := range []error{ids("framework", fw), ids("database", db), ids("template", tp), ids("profile", pf), ids("capability", cp)} {
		if err != nil {
			return err
		}
	}
	for _, combo := range c.Combinations {
		if !contains(fw, combo.Backend) {
			return fmt.Errorf("catalog: compatibility references unknown backend %q", combo.Backend)
		}
		if !contains(tp, combo.Template) {
			return fmt.Errorf("catalog: compatibility references unknown template %q", combo.Template)
		}
		for _, profile := range combo.Profiles {
			if !contains(pf, profile) {
				return fmt.Errorf("catalog: compatibility references unknown profile %q", profile)
			}
		}
		for _, database := range combo.Databases {
			if !contains(db, database) {
				return fmt.Errorf("catalog: compatibility references unknown database %q", database)
			}
		}
	}
	return nil
}

func capabilityIDs(caps []Capability) []string {
	out := make([]string, 0, len(caps))
	for _, c := range caps {
		out = append(out, c.ID)
	}
	return out
}

// Framework returns a framework by id.
func (c *Catalog) Framework(id string) (Framework, bool) {
	for _, v := range c.Frameworks {
		if v.ID == id {
			return v, true
		}
	}
	return Framework{}, false
}

// Template returns a template by id.
func (c *Catalog) Template(id string) (Template, bool) {
	for _, v := range c.Templates {
		if v.ID == id {
			return v, true
		}
	}
	return Template{}, false
}

// Profile returns a profile by id.
func (c *Catalog) Profile(id string) (Profile, bool) {
	for _, v := range c.Profiles {
		if v.ID == id {
			return v, true
		}
	}
	return Profile{}, false
}

// Database returns a database by id.
func (c *Catalog) Database(id string) (Database, bool) {
	for _, v := range c.Databases {
		if v.ID == id {
			return v, true
		}
	}
	return Database{}, false
}

// Capability returns a capability by id.
func (c *Catalog) Capability(id string) (Capability, bool) {
	for _, v := range c.Capabilities {
		if v.ID == id {
			return v, true
		}
	}
	return Capability{}, false
}

// Resolution is a validated request plus everything derived from the catalog.
type Resolution struct {
	Request       Request     `json:"request"`
	Framework     Framework   `json:"framework"`
	Database      Database    `json:"database"`
	Template      Template    `json:"template"`
	Profile       Profile     `json:"profile"`
	Capabilities  []string    `json:"capabilities"`
	Tenancy       bool        `json:"tenancy"`
	Tree          string      `json:"tree"`
	Warnings      []string    `json:"warnings,omitempty"`
	Compatibility Combination `json:"compatibility"`
}

// Error is a typed resolution failure. Code is stable for CLI exit mapping.
type Error struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Hint    string   `json:"hint,omitempty"`
	Details []string `json:"details,omitempty"`
}

func (e *Error) Error() string { return e.Message }

var slugPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

var reservedWindows = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// Normalize fills defaults and validates the request. It does not touch the
// filesystem.
func (c *Catalog) Normalize(req Request) (Request, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Backend = strings.TrimSpace(req.Backend)
	req.Template = strings.TrimSpace(req.Template)
	req.Profile = strings.TrimSpace(req.Profile)
	req.Database = strings.TrimSpace(req.Database)

	if req.Name == "" {
		return req, &Error{Code: "invalid_request", Message: "the application name is required", Hint: "pass --name \"My Application\""}
	}
	if len(req.Name) > 100 || strings.ContainsAny(req.Name, "\"\\$") || hasControl(req.Name) {
		return req, &Error{Code: "invalid_request", Message: "the application name must contain 1–100 visible characters without quotes, backslashes or dollar signs"}
	}
	if req.Identifier == "" {
		req.Identifier = slugify(req.Name)
	}
	if !slugPattern.MatchString(req.Identifier) || len(req.Identifier) > 48 || reservedWindows[req.Identifier] {
		return req, &Error{Code: "invalid_request", Message: fmt.Sprintf("invalid identifier %q", req.Identifier), Hint: "use 1–48 lowercase kebab-case ASCII characters"}
	}
	if req.Backend == "" {
		return req, &Error{Code: "invalid_request", Message: "the backend is required", Hint: "pass --backend go or --backend rust"}
	}
	switch req.Backend {
	case "go", "laravel-go":
		req.Backend = "laravel-go"
	case "rust", "laravel-rust":
		req.Backend = "laravel-rust"
	default:
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("unknown backend %q", req.Backend), Hint: "supported backends: go, rust"}
	}
	framework, ok := c.Framework(req.Backend)
	if !ok {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("backend %q is not in the catalog", req.Backend)}
	}
	if req.Profile == "" {
		if req.Template == "clean" {
			req.Profile = "clean"
		} else {
			req.Profile = "admin"
		}
	}
	profile, ok := c.Profile(req.Profile)
	if !ok {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("unknown profile %q", req.Profile), Hint: "profiles: clean, admin, saas, enterprise"}
	}
	if req.Template == "" {
		if req.Profile == "clean" {
			req.Template = "clean"
		} else {
			req.Template = "studio-admin"
		}
	}
	template, ok := c.Template(req.Template)
	if !ok {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("unknown template %q", req.Template), Hint: "templates: clean, studio-admin"}
	}
	if !contains(template.Backends, req.Backend) {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("template %q is not available for %s", template.ID, framework.Name)}
	}
	if !contains(template.Profiles, req.Profile) {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("profile %q is not available with template %q", req.Profile, template.ID), Hint: "use --template clean with --profile clean, or studio-admin with admin, saas or enterprise"}
	}
	if req.Database == "" {
		req.Database = defaultDatabase(c, req.Backend, req.Template, req.Profile)
	}
	database, ok := c.Database(req.Database)
	if !ok {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("unknown database %q", req.Database), Hint: "databases: sqlite, postgres, mysql"}
	}
	tenancy := profile.Tenancy
	if req.Tenancy != nil {
		tenancy = *req.Tenancy
	}
	if req.Profile == "saas" && !tenancy {
		return req, &Error{Code: "unsupported", Message: "the SaaS profile requires tenancy", Hint: "remove --no-tenancy or use the enterprise profile"}
	}
	if req.Profile == "admin" && tenancy {
		return req, &Error{Code: "unsupported", Message: "the Admin profile is single-organization", Hint: "use the SaaS or enterprise profile to enable tenancy"}
	}
	if req.Profile == "clean" && (tenancy || req.Customers || req.Examples) {
		return req, &Error{Code: "unsupported", Message: "the clean template has no optional administrative capabilities"}
	}
	if req.Locale == "" {
		req.Locale = "en"
	}
	if !contains([]string{"en", "es-MX"}, req.Locale) {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("unsupported locale %q", req.Locale), Hint: "locales: en, es-MX"}
	}
	if req.Theme == "" {
		req.Theme = "system"
	}
	if !contains([]string{"light", "dark", "system"}, req.Theme) {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("unsupported theme %q", req.Theme)}
	}
	if req.Storage == "" {
		req.Storage = "local"
	}
	if !contains([]string{"local", "s3"}, req.Storage) {
		return req, &Error{Code: "unsupported", Message: fmt.Sprintf("unsupported storage %q", req.Storage)}
	}
	if database.Status == "unverified" && !req.AllowUnverified {
		return req, &Error{
			Code:    "unverified",
			Message: fmt.Sprintf("%s is not verified for this configuration", database.Name),
			Hint:    "pass --allow-unverified to generate it with an explicit warning, or use sqlite/postgres",
			Details: []string{database.Note},
		}
	}
	combo, ok := c.combination(req.Backend, req.Template, req.Profile, req.Database)
	if !ok {
		return req, &Error{Code: "unsupported", Message: "this backend/template/profile/database combination is not in the compatibility matrix", Hint: "run lps capabilities list --json for the supported combinations"}
	}
	if combo.Status != "verified" && !req.AllowUnverified {
		return req, &Error{
			Code:    "unverified",
			Message: fmt.Sprintf("the %s + %s + %s + %s combination is %s", req.Backend, req.Template, req.Profile, req.Database, combo.Status),
			Hint:    "pass --allow-unverified to generate it with an explicit warning",
			Details: []string{combo.Evidence},
		}
	}
	warnings := []string{}
	if combo.Status != "verified" {
		warnings = append(warnings, fmt.Sprintf("%s + %s + %s + %s is %s: %s", req.Backend, req.Template, req.Profile, req.Database, combo.Status, combo.Evidence))
	}
	return Request{
		Name: req.Name, Identifier: req.Identifier, Target: req.Target,
		Backend: req.Backend, Template: req.Template, Database: req.Database,
		Profile: req.Profile, Tenancy: &tenancy, Locale: req.Locale,
		Theme: req.Theme, Storage: req.Storage, Customers: req.Customers,
		Examples: req.Examples, Docker: req.Docker, DryRun: req.DryRun,
		Yes: req.Yes, JSON: req.JSON, AllowUnverified: req.AllowUnverified,
	}, nil
}

func (c *Catalog) combination(backend, template, profile, database string) (Combination, bool) {
	for _, combo := range c.Combinations {
		if combo.Backend == backend && combo.Template == template &&
			contains(combo.Profiles, profile) && contains(combo.Databases, database) {
			return combo, true
		}
	}
	return Combination{}, false
}

func defaultDatabase(c *Catalog, backend, template, profile string) string {
	// Prefer a database whose exact combination is verified for this request.
	for _, combo := range c.Combinations {
		if combo.Backend == backend && combo.Template == template &&
			contains(combo.Profiles, profile) && combo.Status == "verified" && len(combo.Databases) > 0 {
			return combo.Databases[0]
		}
	}
	for _, combo := range c.Combinations {
		if combo.Backend == backend && combo.Template == template &&
			contains(combo.Profiles, profile) && len(combo.Databases) > 0 {
			return combo.Databases[0]
		}
	}
	for _, db := range c.Databases {
		if db.Status == "verified" && contains(db.DefaultFor, profile) {
			return db.ID
		}
	}
	return "sqlite"
}

// Resolve normalizes and resolves a request into a stable resolution.
func (c *Catalog) Resolve(req Request) (Resolution, error) {
	normalized, err := c.Normalize(req)
	if err != nil {
		return Resolution{}, err
	}
	framework, _ := c.Framework(normalized.Backend)
	template, _ := c.Template(normalized.Template)
	profile, _ := c.Profile(normalized.Profile)
	database, _ := c.Database(normalized.Database)
	combo, _ := c.combination(normalized.Backend, normalized.Template, normalized.Profile, normalized.Database)
	caps := make([]string, len(profile.Capabilities))
	copy(caps, profile.Capabilities)
	sort.Strings(caps)
	tree := template.Tree
	return Resolution{
		Request: normalized, Framework: framework, Database: database,
		Template: template, Profile: profile, Capabilities: caps,
		Tenancy: *normalized.Tenancy, Tree: tree, Compatibility: combo,
	}, nil
}

// TemplateRoot returns the embedded root for a backend and template tree.
func TemplateRoot(backend, tree string) string {
	short := "rust"
	if backend == "laravel-go" {
		short = "_go"
	}
	return path.Join("templates", short, tree)
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

func hasControl(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func slugify(value string) string {
	value = strings.ToLower(value)
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// ErrUnsupported reports whether err is a typed catalog failure.
func ErrUnsupported(err error) bool {
	var e *Error
	return errors.As(err, &e)
}
