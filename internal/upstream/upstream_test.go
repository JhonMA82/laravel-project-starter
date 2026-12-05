package upstream

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.test", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.test")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (root, upstreamRepo, base, target string, source Source, mapping Mapping) {
	t.Helper()
	root = t.TempDir()
	upstreamRepo = filepath.Join(root, "upstream-git")
	write(t, filepath.Join(upstreamRepo, "src", "same.txt"), "same")
	write(t, filepath.Join(upstreamRepo, "src", "modified.txt"), "base")
	write(t, filepath.Join(upstreamRepo, "src", "conflict.txt"), "base")
	write(t, filepath.Join(upstreamRepo, "src", "removed.txt"), "gone")
	write(t, filepath.Join(upstreamRepo, "LICENSE"), "MIT")
	git(t, upstreamRepo, "init", "-q", "-b", "main")
	git(t, upstreamRepo, "add", ".")
	git(t, upstreamRepo, "commit", "-q", "-m", "base")
	base = git(t, upstreamRepo, "rev-parse", "HEAD")
	write(t, filepath.Join(upstreamRepo, "src", "modified.txt"), "target")
	write(t, filepath.Join(upstreamRepo, "src", "conflict.txt"), "upstream change")
	write(t, filepath.Join(upstreamRepo, "src", "added.txt"), "added")
	if err := os.Remove(filepath.Join(upstreamRepo, "src", "removed.txt")); err != nil {
		t.Fatal(err)
	}
	git(t, upstreamRepo, "add", "-A")
	git(t, upstreamRepo, "commit", "-q", "-m", "target")
	target = git(t, upstreamRepo, "rev-parse", "HEAD")

	source = Source{ID: "fixture", Category: "B", Kind: "git", Repo: upstreamRepo, Track: "branch", Ref: "main", LicensePath: "LICENSE", Strategy: "three-way"}
	mapping = Mapping{Source: "fixture", Upstream: "src", Local: "app", Kind: "exact", Mode: "tree"}
	write(t, filepath.Join(root, "app", "same.txt"), "same")
	write(t, filepath.Join(root, "app", "modified.txt"), "base")
	write(t, filepath.Join(root, "app", "conflict.txt"), "local change")
	write(t, filepath.Join(root, "app", "removed.txt"), "gone")
	write(t, filepath.Join(root, "app", "own.txt"), "mine")
	write(t, filepath.Join(root, "upstream", "policies.toml"), "[sync]\nprotected_kinds = [\"own\", \"generated\"]\n")
	write(t, filepath.Join(root, "LICENSE"), "MIT")
	return
}

func TestThreeWayComparisonAndSync(t *testing.T) {
	root, _, base, target, source, mapping := fixture(t)
	repo := &Repository{
		Root: root, Sources: map[string]Source{source.ID: source}, Order: []string{source.ID},
		Mappings: []Mapping{mapping}, Policies: policiesFile{Sync: syncPolicies{ProtectedKinds: []string{"own", "generated"}}},
		Lock: Lock{Version: 1, Sources: map[string]LockEntry{}},
	}
	cache := NewCache(root, source)
	licenseMapping := Mapping{Source: "fixture", Upstream: "LICENSE", Local: "LICENSE", Kind: "license", Mode: "file"}
	comparison, err := CompareSource(repo, source, []Mapping{mapping, licenseMapping}, cache, base, target)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	statuses := map[string]string{}
	for _, item := range comparison.Items {
		statuses[filepath.Base(item.Local)] = item.Status
	}
	want := map[string]string{
		"modified.txt": StatusModified,
		"conflict.txt": StatusConflict,
		"added.txt":    StatusAdded,
		"removed.txt":  StatusRemoved,
		"own.txt":      StatusOwn,
	}
	for name, status := range want {
		if statuses[name] != status {
			t.Fatalf("%s status = %q, want %q (all: %#v)", name, statuses[name], status, statuses)
		}
	}
	if string(comparison.Changes["app/modified.txt"]) != "target" {
		t.Fatal("modified change content missing")
	}
	if _, ok := comparison.Changes["app/conflict.txt"]; ok {
		t.Fatal("conflict must not be writable")
	}
	if comparison.LicenseSHA256 == "" {
		t.Fatal("license digest missing")
	}

	resolution := &Resolution{
		Plan:    Plan{Items: comparison.Items},
		Changes: comparison.Changes,
		States:  map[string]SourceState{}, Targets: map[string]string{}, Comparisons: map[string]Comparison{},
	}
	result, err := repo.Apply(resolution, false)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(result.Written) != 2 {
		t.Fatalf("written = %#v", result.Written)
	}
	content, err := os.ReadFile(filepath.Join(root, "app", "modified.txt"))
	if err != nil || string(content) != "target" {
		t.Fatalf("modified.txt = %q, %v", content, err)
	}
	if _, err := os.Stat(filepath.Join(root, "app", "conflict.txt")); err != nil {
		t.Fatal("conflict file must stay")
	}
	if _, err := os.Stat(filepath.Join(root, "app", "removed.txt")); !os.IsNotExist(err) {
		t.Fatal("removed.txt should be removed")
	}
	if _, err := os.Stat(filepath.Join(root, "app", "own.txt")); err != nil {
		t.Fatal("own.txt must be preserved")
	}
}

func TestApplyRollsBackOnWriteFailure(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "before")
	write(t, filepath.Join(root, "blocked"), "a file")
	repo := &Repository{Root: root}
	resolution := &Resolution{
		Plan: Plan{Items: []Item{
			{Source: "x", Status: StatusModified, Local: "a.txt"},
			{Source: "x", Status: StatusModified, Local: "blocked/child.txt"},
		}},
		Changes: map[string][]byte{"a.txt": []byte("after"), "blocked/child.txt": []byte("fail")},
	}
	if _, err := repo.Apply(resolution, false); err == nil {
		t.Fatal("expected the file-in-the-way write to fail")
	} else {
		t.Logf("apply error: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil || string(content) != "before" {
		t.Fatalf("rollback failed: %q, %v", content, err)
	}
}

func TestLoadRejectsTraversalAndUnknownSource(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "upstream", "sources.toml"), `[[source]]
id = "x"
category = "B"
kind = "git"
repo = "https://example.test/x"
ref = "main"
`)
	write(t, filepath.Join(root, "upstream", "mappings.toml"), `[[mapping]]
source = "x"
upstream = "../escape"
local = "app"
kind = "exact"
`)
	write(t, filepath.Join(root, "upstream", "policies.toml"), "[sync]\n")
	if _, err := Load(root); err == nil {
		t.Fatal("expected unsafe mapping to fail")
	}
}

func TestSemverConstraintsAndRegistryPaths(t *testing.T) {
	if !Satisfies("0.1.4", ">=0.1.4") || !Satisfies("0.1.4", "=0.1.4") || Satisfies("0.2.0", "=0.1.4") {
		t.Fatal("semver constraints are wrong")
	}
	if CrateIndexPath("a") != "1/a" || CrateIndexPath("ab") != "2/ab" || CrateIndexPath("abc") != "3/a/abc" || CrateIndexPath("laravel") != "la/ra/laravel" {
		t.Fatal("crate index paths are wrong")
	}
	if !lessSemver(semverKey("0.2.0"), semverKey("0.10.0")) {
		t.Fatal("numeric semver ordering is wrong")
	}
}

func TestLockRoundTrip(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "upstream", "sources.toml"), `[[source]]
id = "x"
category = "B"
kind = "git"
repo = "https://example.test/x"
ref = "main"
`)
	write(t, filepath.Join(root, "upstream", "mappings.toml"), "")
	write(t, filepath.Join(root, "upstream", "policies.toml"), "[sync]\n")
	repo, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	repo.Lock.Sources["x"] = LockEntry{Ref: "main", Resolved: "abc", RecordedAt: "2026-01-01T00:00:00Z"}
	if err := repo.SaveLock(); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Lock.Sources["x"].Resolved != "abc" {
		t.Fatalf("lock = %#v", loaded.Lock)
	}
}
