// Package upstream maintains incorporated upstream sources: status, version
// checks, three-way comparison, reviewed synchronization and evidence reports.
// It replaces the former Python maintenance CLI.
package upstream

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// Source is one declared upstream dependency or reference.
type Source struct {
	ID             string   `toml:"id" json:"id"`
	Category       string   `toml:"category" json:"category"`
	Kind           string   `toml:"kind" json:"kind"`
	Repo           string   `toml:"repo" json:"repo,omitempty"`
	Track          string   `toml:"track" json:"track,omitempty"`
	Ref            string   `toml:"ref" json:"ref,omitempty"`
	Fetch          string   `toml:"fetch" json:"fetch,omitempty"`
	Package        string   `toml:"package" json:"package,omitempty"`
	Version        string   `toml:"version" json:"version,omitempty"`
	License        string   `toml:"license" json:"license,omitempty"`
	LicensePath    string   `toml:"license_path" json:"licensePath,omitempty"`
	Strategy       string   `toml:"strategy" json:"strategy,omitempty"`
	Note           string   `toml:"note" json:"note,omitempty"`
	CompatibleWith string   `toml:"compatible_with" json:"compatibleWith,omitempty"`
	Tests          []string `toml:"tests" json:"tests,omitempty"`
	Registry       string   `toml:"registry" json:"registry,omitempty"`
}

// Mapping maps one upstream path to a local path.
type Mapping struct {
	Source   string `toml:"source" json:"source"`
	Upstream string `toml:"upstream" json:"upstream"`
	Local    string `toml:"local" json:"local"`
	Kind     string `toml:"kind" json:"kind"`
	Mode     string `toml:"mode" json:"mode"`
}

// LockEntry records the accepted revision and provenance of a source.
type LockEntry struct {
	Ref           string `toml:"ref" json:"ref,omitempty"`
	Resolved      string `toml:"resolved" json:"resolved,omitempty"`
	Version       string `toml:"version" json:"version,omitempty"`
	LicenseSHA256 string `toml:"license_sha256" json:"licenseSha256,omitempty"`
	RecordedAt    string `toml:"recorded_at" json:"recordedAt,omitempty"`
	CheckedAt     string `toml:"checked_at" json:"checkedAt,omitempty"`
}

// Lock is the accepted set of upstream revisions.
type Lock struct {
	Version int                  `toml:"version" json:"version"`
	Sources map[string]LockEntry `toml:"source" json:"sources"`
}

type syncPolicies struct {
	ProtectedKinds       []string `toml:"protected_kinds"`
	BlockOnLicenseChange bool     `toml:"block_on_license_change"`
	AdvanceLockOnPartial bool     `toml:"advance_lock_on_partial"`
}

type policiesFile struct {
	Sync   syncPolicies    `toml:"sync"`
	Verify []VerifyCommand `toml:"verify"`
}

// VerifyCommand is one executable quality gate from policies.toml.
type VerifyCommand struct {
	Name    string   `toml:"name" json:"name"`
	Group   string   `toml:"group" json:"group"`
	Command []string `toml:"command" json:"command"`
	Cwd     string   `toml:"cwd" json:"cwd"`
}

// ConfigError is an actionable manifest problem.
type ConfigError struct{ Message string }

func (e *ConfigError) Error() string { return e.Message }

func configError(format string, args ...any) error {
	return &ConfigError{Message: fmt.Sprintf(format, args...)}
}

// Repository is the loaded upstream configuration plus its lock.
type Repository struct {
	Root     string
	Sources  map[string]Source
	Order    []string
	Mappings []Mapping
	Policies policiesFile
	Lock     Lock
}

// Load reads upstream/*.toml from root.
func Load(root string) (*Repository, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	repo := &Repository{Root: absolute, Sources: map[string]Source{}, Lock: Lock{Version: 1, Sources: map[string]LockEntry{}}}

	var sourcesFile struct {
		Source []Source `toml:"source"`
	}
	if err := readTOML(filepath.Join(absolute, "upstream", "sources.toml"), &sourcesFile); err != nil {
		return nil, err
	}
	for _, source := range sourcesFile.Source {
		if err := source.validate(); err != nil {
			return nil, err
		}
		if _, exists := repo.Sources[source.ID]; exists {
			return nil, configError("duplicate source id %q", source.ID)
		}
		if source.Strategy == "" {
			source.Strategy = "three-way"
		}
		if source.Track == "" {
			source.Track = "branch"
		}
		repo.Sources[source.ID] = source
		repo.Order = append(repo.Order, source.ID)
	}
	if len(repo.Sources) == 0 {
		return nil, configError("upstream/sources.toml declares no [[source]] entries")
	}

	var mappingsFile struct {
		Mapping []Mapping `toml:"mapping"`
	}
	if err := readTOML(filepath.Join(absolute, "upstream", "mappings.toml"), &mappingsFile); err != nil {
		return nil, err
	}
	for _, mapping := range mappingsFile.Mapping {
		mapping.Upstream = strings.Trim(mapping.Upstream, "/")
		mapping.Local = strings.Trim(mapping.Local, "/")
		if mapping.Mode == "" {
			mapping.Mode = "file"
		}
		if err := mapping.validate(repo.Sources); err != nil {
			return nil, err
		}
		repo.Mappings = append(repo.Mappings, mapping)
	}

	var policies policiesFile
	if err := readTOML(filepath.Join(absolute, "upstream", "policies.toml"), &policies); err != nil {
		return nil, err
	}
	if policies.Sync.ProtectedKinds == nil {
		policies.Sync.ProtectedKinds = []string{"own", "generated"}
	}
	repo.Policies = policies

	lockPath := filepath.Join(absolute, "upstream", "upstream.lock")
	if _, err := os.Stat(lockPath); err == nil {
		if err := readTOML(lockPath, &repo.Lock); err != nil {
			return nil, err
		}
		if repo.Lock.Version == 0 {
			repo.Lock.Version = 1
		}
		if repo.Lock.Sources == nil {
			repo.Lock.Sources = map[string]LockEntry{}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return repo, nil
}

func readTOML(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return configError("missing %s: %v", relative(path), err)
	}
	if err := toml.Unmarshal(data, target); err != nil {
		return configError("invalid TOML in %s: %v", relative(path), err)
	}
	return nil
}

func relative(path string) string {
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, path); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
	}
	return path
}

func (s Source) validate() error {
	if s.ID == "" {
		return configError("source entry has no id")
	}
	switch s.Category {
	case "A", "B", "C":
	default:
		return configError("source %s: category must be A, B or C", s.ID)
	}
	switch s.Kind {
	case "git", "crate", "npm", "go", "reference":
	default:
		return configError("source %s: unsupported kind %q", s.ID, s.Kind)
	}
	if s.Kind == "git" && (s.Repo == "" || s.Ref == "") {
		return configError("source %s: git sources need repo and ref", s.ID)
	}
	if (s.Kind == "crate" || s.Kind == "npm" || s.Kind == "go") && s.Package == "" {
		return configError("source %s: %s sources need package", s.ID, s.Kind)
	}
	if (s.Kind == "crate" || s.Kind == "go") && s.Version == "" {
		return configError("source %s: %s sources need version", s.ID, s.Kind)
	}
	return nil
}

func (m Mapping) validate(sources map[string]Source) error {
	if _, ok := sources[m.Source]; !ok {
		return configError("mapping references unknown source %q", m.Source)
	}
	switch m.Kind {
	case "exact", "adapted", "own", "generated", "license":
	default:
		return configError("mapping %s:%s: unsupported kind %q", m.Source, m.Upstream, m.Kind)
	}
	if m.Mode != "file" && m.Mode != "tree" {
		return configError("mapping %s:%s: mode must be file or tree", m.Source, m.Upstream)
	}
	for label, value := range map[string]string{"upstream": m.Upstream, "local": m.Local} {
		if value == "" || strings.HasPrefix(value, "/") || hasParent(value) {
			return configError("mapping %s: unsafe %s path %q", m.Source, label, value)
		}
	}
	return nil
}

func hasParent(value string) bool {
	for _, part := range strings.Split(value, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

// SaveLock writes the lock atomically in a stable order.
func (r *Repository) SaveLock() error {
	var builder strings.Builder
	fmt.Fprintf(&builder, "version = %d\n\n", r.Lock.Version)
	ids := make([]string, 0, len(r.Lock.Sources))
	for id := range r.Lock.Sources {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprintf(&builder, "[source.%s]\n", id)
		entry := r.Lock.Sources[id]
		for _, field := range []struct{ key, value string }{
			{"ref", entry.Ref}, {"resolved", entry.Resolved}, {"version", entry.Version},
			{"license_sha256", entry.LicenseSHA256}, {"recorded_at", entry.RecordedAt}, {"checked_at", entry.CheckedAt},
		} {
			if field.value != "" {
				fmt.Fprintf(&builder, "%s = %s\n", field.key, tomlString(field.value))
			}
		}
		builder.WriteString("\n")
	}
	path := filepath.Join(r.Root, "upstream", "upstream.lock")
	temp := path + ".tmp"
	if err := os.WriteFile(temp, []byte(builder.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func tomlString(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

// NowISO returns the UTC timestamp used in the lock.
func NowISO() string {
	return time.Now().UTC().Truncate(time.Second).Format("2006-01-02T15:04:05Z")
}

// SafeJoin resolves a repository-relative path and refuses traversal or
// symlinked intermediate components.
func SafeJoin(root, relative string) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if filepath.IsAbs(relative) || hasParent(filepath.ToSlash(relative)) {
		return "", configError("refusing path outside the repository: %s", relative)
	}
	current := root
	for _, part := range strings.Split(filepath.ToSlash(relative), "/") {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		if info, err := os.Lstat(current); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", configError("refusing to traverse symlink %s", current)
		}
	}
	rel, err := filepath.Rel(root, current)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", configError("refusing path outside the repository: %s", relative)
	}
	return current, nil
}

// orderedIDs returns selected source ids in declaration order.
func (r *Repository) orderedIDs(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return r.Order, nil
	}
	requested := map[string]bool{}
	for _, id := range ids {
		if _, ok := r.Sources[id]; !ok {
			return nil, configError("unknown source %q", id)
		}
		requested[id] = true
	}
	out := []string{}
	for _, id := range r.Order {
		if requested[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

// policyBool reads a boolean policy without a zero-value ambiguity.
func (r *Repository) protectedKinds() map[string]bool {
	values := r.Policies.Sync.ProtectedKinds
	if len(values) == 0 {
		values = []string{"own", "generated"}
	}
	out := map[string]bool{}
	for _, value := range values {
		out[value] = true
	}
	return out
}

func (r *Repository) blockOnLicenseChange() bool {
	// The TOML default is true; treat an explicitly written false as false.
	// go-toml leaves it false when absent, so consult the raw key.
	data, err := os.ReadFile(filepath.Join(r.Root, "upstream", "policies.toml"))
	if err != nil {
		return true
	}
	text := string(data)
	return !strings.Contains(text, "block_on_license_change = false")
}

func (r *Repository) advanceLockOnPartial() bool {
	if !r.Policies.Sync.AdvanceLockOnPartial {
		return false
	}
	return r.Policies.Sync.AdvanceLockOnPartial
}

func (r *Repository) lockValue(source Source) string {
	entry, ok := r.Lock.Sources[source.ID]
	if ok {
		if entry.Resolved != "" {
			return entry.Resolved
		}
		if entry.Version != "" {
			return entry.Version
		}
	}
	if source.Version != "" {
		return source.Version
	}
	return source.Ref
}

func (r *Repository) frameworkVersion() string {
	for _, id := range []string{"laravel-framework", "laravel-rust"} {
		if source, ok := r.Sources[id]; ok {
			if value := r.lockValue(source); value != "" {
				return value
			}
		}
	}
	return ""
}

func atoiOr0(value string) int {
	parsed, _ := strconv.Atoi(value)
	return parsed
}
