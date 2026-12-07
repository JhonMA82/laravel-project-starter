// Package upgrade adds catalogued capabilities to an existing generated
// application. It never regenerates the project and never overwrites domain
// code: it only rewrites the configuration, the manifest and the narrowly
// scoped files a capability needs.
package upgrade

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/compose"
)

const (
	tenancyMigrationPath = "database/migrations/0006_01_01_000000_add_tenancy_tables.rs"
	upgradeLockName      = ".lps-upgrade.lock"
)

// Change is one file the upgrade will rewrite or create. The before and after
// bytes are kept for the preflight comparison and are not serialized.
type Change struct {
	Path   string `json:"path"`
	Action string `json:"action"`
	Mode   uint32 `json:"mode"`
	before []byte
	after  []byte
}

// Plan is a reviewable capability upgrade. Building it reads the target; it
// never writes.
type Plan struct {
	Target         string   `json:"target"`
	Backend        string   `json:"backend"`
	Template       string   `json:"template"`
	Database       string   `json:"database"`
	CurrentProfile string   `json:"currentProfile"`
	TargetProfile  string   `json:"targetProfile"`
	Requested      []string `json:"requested"`
	Added          []string `json:"added,omitempty"`
	Already        []string `json:"already,omitempty"`
	Changes        []Change `json:"changes"`
	Warnings       []string `json:"warnings,omitempty"`

	manifest       compose.Manifest
	manifestBefore []byte
}

// Result reports what an applied plan changed.
type Result struct {
	Target  string   `json:"target"`
	Profile string   `json:"profile"`
	Applied bool     `json:"applied"`
	Changes []string `json:"changes,omitempty"`
}

// BuildOptions carries reviewed preflight inputs.
type BuildOptions struct {
	// Context is the caller's cancellation context; the S3 inventory command
	// runs as a child of it.
	Context context.Context
	// StorageInventory is a read-only JSON listing of S3 objects without an
	// owner. When empty, the generated app is asked to inventory its own disk.
	StorageInventory string
}

// Build reads a generated application and produces the plan that enables the
// requested capabilities. A capability already provided by the current profile
// is reported as already enabled; an unknown, backend-incompatible or
// Clean-template request is refused.
func Build(cat *catalog.Catalog, dir string, requested []string) (*Plan, error) {
	return BuildWithOptions(cat, dir, requested, BuildOptions{})
}

// BuildWithOptions is Build with explicit reviewed preflight inputs.
func BuildWithOptions(cat *catalog.Catalog, dir string, requested []string, options BuildOptions) (*Plan, error) {
	if options.Context == nil {
		options.Context = context.Background()
	}
	target, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	manifestPath := filepath.Join(target, "starter.json")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, &catalog.Error{
			Code:    "unsupported",
			Message: fmt.Sprintf("%s is not a generated application", target),
			Hint:    "run lps capabilities add inside a directory created by lps new",
		}
	}
	var manifest compose.Manifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, &catalog.Error{
			Code:    "invalid_request",
			Message: "starter.json is not valid JSON",
			Details: []string{err.Error()},
		}
	}
	if manifest.Template != "studio-admin" {
		return nil, &catalog.Error{
			Code:    "unsupported",
			Message: fmt.Sprintf("the %q template has no administrative capability foundation", manifest.Template),
			Hint:    "generate a Studio Admin application to add administrative capabilities",
		}
	}
	if _, ok := cat.Framework(manifest.Backend); !ok {
		return nil, &catalog.Error{
			Code:    "unsupported",
			Message: fmt.Sprintf("the manifest names an unknown backend %q", manifest.Backend),
		}
	}
	currentIndex := profileIndex(cat.Profiles, manifest.Profile)
	if currentIndex < 0 {
		return nil, &catalog.Error{
			Code:    "unsupported",
			Message: fmt.Sprintf("the manifest names an unknown profile %q", manifest.Profile),
		}
	}

	requested = normalize(requested)
	if len(requested) == 0 {
		return nil, &catalog.Error{Code: "invalid_request", Message: "name at least one capability"}
	}
	plan := &Plan{
		Target: target, Backend: manifest.Backend, Template: manifest.Template,
		Database: manifest.Database, CurrentProfile: manifest.Profile,
		TargetProfile: manifest.Profile, Requested: requested,
		Changes: []Change{}, manifest: manifest, manifestBefore: manifestBytes,
	}

	targetIndex := currentIndex
	for _, id := range requested {
		capability, ok := cat.Capability(id)
		if !ok {
			return nil, &catalog.Error{
				Code:    "unsupported",
				Message: fmt.Sprintf("unknown capability %q", id),
				Hint:    "run lps capabilities list to see the catalogued capabilities",
			}
		}
		if !contains(capability.Backends, manifest.Backend) {
			return nil, &catalog.Error{
				Code:    "unsupported",
				Message: fmt.Sprintf("capability %q is not available for %s", id, manifest.Backend),
			}
		}
		if contains(manifest.Capabilities, id) {
			plan.Already = append(plan.Already, id)
			continue
		}
		index := capabilityProfileIndex(cat.Profiles, id)
		if index < 0 {
			return nil, &catalog.Error{
				Code:    "unsupported",
				Message: fmt.Sprintf("capability %q is not part of any Studio Admin profile", id),
				Hint:    "the Clean template has no administrative capabilities; generate a Studio Admin application",
			}
		}
		if index > targetIndex {
			targetIndex = index
		}
	}

	targetProfile := cat.Profiles[targetIndex]
	plan.TargetProfile = targetProfile.ID
	for _, capability := range manifest.Capabilities {
		if !contains(targetProfile.Capabilities, capability) {
			return nil, &catalog.Error{
				Code:    "unsupported",
				Message: fmt.Sprintf("the installed capability set contains %q, which profile %q does not provide", capability, targetProfile.ID),
				Hint:    "this manifest cannot be upgraded automatically",
			}
		}
	}
	for _, id := range requested {
		if !contains(targetProfile.Capabilities, id) {
			return nil, &catalog.Error{
				Code:    "unsupported",
				Message: fmt.Sprintf("capability %q is not provided by profile %q", id, targetProfile.ID),
			}
		}
	}

	if plan.TargetProfile == plan.CurrentProfile {
		plan.Added = nil
		for _, capability := range targetProfile.Capabilities {
			if !contains(manifest.Capabilities, capability) {
				plan.Added = append(plan.Added, capability)
			}
		}
		if len(plan.Added) == 0 {
			return plan, nil
		}
	} else {
		for _, capability := range targetProfile.Capabilities {
			if !contains(manifest.Capabilities, capability) {
				plan.Added = append(plan.Added, capability)
			}
		}
	}
	sort.Strings(plan.Added)
	sort.Strings(plan.Already)

	combo, ok := combination(cat, manifest.Backend, manifest.Template, targetProfile.ID, manifest.Database)
	if !ok {
		return nil, &catalog.Error{
			Code:    "unsupported",
			Message: fmt.Sprintf("no compatibility row covers %s + %s + %s", manifest.Backend, targetProfile.ID, manifest.Database),
			Hint:    "run lps capabilities list --json to inspect the matrix",
		}
	}
	if combo.Status != "verified" {
		plan.Warnings = append(plan.Warnings, fmt.Sprintf(
			"the target combination %s + %s + %s is %s: %s",
			manifest.Backend, targetProfile.ID, manifest.Database, combo.Status, combo.Evidence,
		))
	}
	if targetProfile.Tenancy && !manifest.Tenancy {
		inventory, err := dataInspector(options.Context, target, manifest, options.StorageInventory)
		if err != nil {
			return nil, &catalog.Error{
				Code:    "conflict",
				Message: "cannot verify existing rows before enabling tenancy",
				Details: []string{err.Error()},
				Hint:    "start the application database and keep the credentials in .env reachable, then rerun",
			}
		}
		if inventory.Total > 0 {
			details := make([]string, 0, len(inventory.Tables))
			for _, table := range inventory.Tables {
				details = append(details, fmt.Sprintf("%s: %d", table.Table, table.Count))
			}
			item, verb := "items", "remain"
			if inventory.Total == 1 {
				item, verb = "item", "remains"
			}
			return nil, &catalog.Error{
				Code:    "conflict",
				Message: fmt.Sprintf("tenancy cannot be enabled while %d unowned %s %s", inventory.Total, item, verb),
				Details: details,
				Hint:    "assign ownership with a reviewed forward data migration (organization_id or scope_id plus stored file paths), then rerun lps capabilities add tenancy",
			}
		}
		plan.Warnings = append(plan.Warnings, "tenancy preflight found no rows without an organization")
	}

	envPath := filepath.Join(target, ".env")
	envBytes, err := os.ReadFile(envPath)
	if err != nil {
		return nil, &catalog.Error{
			Code:    "conflict",
			Message: ".env is missing from the generated application",
			Hint:    "run lps setup --target " + target,
		}
	}
	envValues := map[string]string{
		"STARTER_PROFILE": targetProfile.ID,
		"STARTER_TENANCY": boolString(targetProfile.Tenancy),
	}
	plan.addChange(".env", 0o600, envBytes, []byte(compose.SetEnv(string(envBytes), envValues)))
	examplePath := filepath.Join(target, ".env.example")
	if exampleBytes, err := os.ReadFile(examplePath); err == nil {
		plan.addChange(".env.example", 0o644, exampleBytes, []byte(compose.SetEnv(string(exampleBytes), envValues)))
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	if manifest.Backend == "laravel-rust" {
		cargoPath := filepath.Join(target, "Cargo.toml")
		cargoBytes, err := os.ReadFile(cargoPath)
		if err != nil {
			return nil, &catalog.Error{
				Code:    "conflict",
				Message: "Cargo.toml is missing from the generated Rust application",
				Hint:    "regenerate the project or restore Cargo.toml",
			}
		}
		updated, err := patchCargoFeatures(string(cargoBytes), targetProfile)
		if err != nil {
			return nil, err
		}
		plan.addChange("Cargo.toml", 0o644, cargoBytes, []byte(updated))

		if targetProfile.Tenancy && !manifest.Tenancy {
			migration := filepath.Join(target, filepath.FromSlash(tenancyMigrationPath))
			if _, err := os.Stat(migration); errors.Is(err, os.ErrNotExist) {
				data, err := fs.ReadFile(assets.FS, "upgrades/rust/add_tenancy_tables.rs")
				if err != nil {
					return nil, fmt.Errorf("upgrade: read tenancy migration: %w", err)
				}
				plan.addChange(tenancyMigrationPath, 0o644, nil, data)
			} else if err != nil {
				return nil, err
			}
		}
	}

	plan.manifest = manifest
	plan.manifest.Profile = targetProfile.ID
	plan.manifest.Capabilities = append([]string(nil), targetProfile.Capabilities...)
	sort.Strings(plan.manifest.Capabilities)
	plan.manifest.Tenancy = targetProfile.Tenancy
	if plan.manifest.ManagedFiles == nil {
		plan.manifest.ManagedFiles = map[string]string{}
	}
	for _, change := range plan.Changes {
		if change.Path == ".env" {
			continue
		}
		sum := sha256.Sum256(change.after)
		plan.manifest.ManagedFiles[change.Path] = hex.EncodeToString(sum[:])
	}
	updatedManifest, err := json.MarshalIndent(plan.manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	updatedManifest = append(updatedManifest, '\n')
	plan.addChange("starter.json", 0o644, manifestBytes, updatedManifest)
	return plan, nil
}

// Apply writes the plan. Every file is preflighted against the content that
// was read when the plan was built; a concurrent edit aborts before writing.
// If a later write fails, the files already written are restored.
func (p *Plan) Apply() (*Result, error) {
	result := &Result{Target: p.Target, Profile: p.TargetProfile, Changes: []string{}}
	if len(p.Changes) == 0 {
		return result, nil
	}
	lockPath := filepath.Join(p.Target, upgradeLockName)
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, &catalog.Error{
			Code:    "conflict",
			Message: "another capability upgrade is running in this application",
			Hint:    "wait for it to finish or remove " + upgradeLockName + " if no lps process is running",
		}
	}
	_ = lock.Close()
	defer func() { _ = os.Remove(lockPath) }()

	written := []Change{}
	rollback := func() {
		for i := len(written) - 1; i >= 0; i-- {
			change := written[i]
			name := filepath.Join(p.Target, filepath.FromSlash(change.Path))
			if change.Action == "create" {
				_ = os.Remove(name)
				continue
			}
			_ = os.WriteFile(name, change.before, os.FileMode(change.Mode))
		}
	}
	for _, change := range p.Changes {
		name := filepath.Join(p.Target, filepath.FromSlash(change.Path))
		current, err := os.ReadFile(name)
		switch change.Action {
		case "create":
			if err == nil {
				rollback()
				return nil, conflict(change.Path, "already exists")
			}
			if !errors.Is(err, os.ErrNotExist) {
				rollback()
				return nil, err
			}
		case "modify":
			if err != nil {
				rollback()
				return nil, conflict(change.Path, "disappeared after the plan was built")
			}
			if !bytes.Equal(current, change.before) {
				rollback()
				return nil, conflict(change.Path, "changed after the plan was built")
			}
		default:
			rollback()
			return nil, fmt.Errorf("upgrade: unknown change action %q", change.Action)
		}
		temporary := name + ".lps-tmp"
		if err := os.WriteFile(temporary, change.after, os.FileMode(change.Mode)); err != nil {
			rollback()
			return nil, err
		}
		if err := os.Rename(temporary, name); err != nil {
			_ = os.Remove(temporary)
			rollback()
			return nil, err
		}
		written = append(written, change)
		result.Changes = append(result.Changes, change.Path)
	}
	result.Applied = true
	return result, nil
}

func (p *Plan) addChange(path string, mode uint32, before, after []byte) {
	if bytes.Equal(before, after) && before != nil {
		return
	}
	action := "modify"
	if before == nil {
		action = "create"
	}
	p.Changes = append(p.Changes, Change{
		Path: path, Action: action, Mode: mode, before: before, after: after,
	})
}

func profileIndex(profiles []catalog.Profile, id string) int {
	for index, profile := range profiles {
		if profile.ID == id {
			return index
		}
	}
	return -1
}

func capabilityProfileIndex(profiles []catalog.Profile, id string) int {
	for index, profile := range profiles {
		if contains(profile.Capabilities, id) {
			return index
		}
	}
	return -1
}

func combination(cat *catalog.Catalog, backend, template, profile, database string) (catalog.Combination, bool) {
	for _, combo := range cat.Combinations {
		if combo.Backend == backend && combo.Template == template &&
			contains(combo.Profiles, profile) && contains(combo.Databases, database) {
			return combo, true
		}
	}
	return catalog.Combination{}, false
}

func normalize(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func conflict(path, reason string) error {
	return &catalog.Error{
		Code:    "conflict",
		Message: fmt.Sprintf("%s %s; no files were changed", path, reason),
		Hint:    "review the file and rerun lps capabilities add",
	}
}

var (
	cargoDefaultLine  = regexp.MustCompile(`(?m)^default = \[([^\]]*)\]$`)
	cargoFeatureValue = regexp.MustCompile(`"([^"]+)"`)
)

// patchCargoFeatures enables the features a profile needs while preserving
// every feature already present in the application.
func patchCargoFeatures(text string, profile catalog.Profile) (string, error) {
	lines := cargoDefaultLine.FindAllStringSubmatchIndex(text, -1)
	if len(lines) != 1 {
		return "", &catalog.Error{
			Code:    "conflict",
			Message: fmt.Sprintf("expected exactly one [features] default line in Cargo.toml, found %d", len(lines)),
			Hint:    "restore the generated Cargo.toml feature line and rerun the upgrade",
		}
	}
	line := lines[0]
	matches := cargoFeatureValue.FindAllStringSubmatch(text[line[2]:line[3]], -1)
	existing := make([]string, 0, len(matches))
	for _, match := range matches {
		existing = append(existing, match[1])
	}
	required := []string{}
	if profile.Tenancy {
		required = append(required, "tenancy")
	}
	if profile.ID == "enterprise" {
		required = append(required, "enterprise")
	}
	merged := mergeFeatures(existing, required)
	if len(merged) == len(existing) {
		same := true
		for index := range merged {
			if merged[index] != existing[index] {
				same = false
				break
			}
		}
		if same {
			return text, nil
		}
	}
	quoted := make([]string, len(merged))
	for index, feature := range merged {
		quoted[index] = `"` + feature + `"`
	}
	replacement := "default = [" + strings.Join(quoted, ", ") + "]"
	return text[:line[0]] + replacement + text[line[1]:], nil
}

func mergeFeatures(existing, required []string) []string {
	seen := map[string]bool{}
	for _, feature := range append(append([]string{}, existing...), required...) {
		seen[feature] = true
	}
	canonical := []string{"tenancy", "enterprise", "customers", "studio-examples", "s3"}
	out := make([]string, 0, len(seen))
	for _, feature := range canonical {
		if seen[feature] {
			out = append(out, feature)
			delete(seen, feature)
		}
	}
	extras := make([]string, 0, len(seen))
	for feature := range seen {
		extras = append(extras, feature)
	}
	sort.Strings(extras)
	return append(out, extras...)
}
