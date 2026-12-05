package upstream

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Snapshot is the mapped upstream tree at one commit.
type Snapshot struct {
	Commit string
	Files  map[string][]byte
}

// Comparison is the file-level result of comparing base, target and local.
type Comparison struct {
	Items          []Item
	Changes        map[string][]byte // nil means delete
	LicenseChanged bool
	LicenseSHA256  string
}

func localPath(mapping Mapping, upstream string) string {
	if mapping.Mode == "tree" {
		prefix := strings.TrimSuffix(mapping.Upstream, "/") + "/"
		relative := upstream
		if strings.HasPrefix(upstream, prefix) {
			relative = strings.TrimPrefix(upstream, prefix)
		}
		return strings.TrimSuffix(mapping.Local, "/") + "/" + relative
	}
	return mapping.Local
}

func readLocal(path string) ([]byte, error) {
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, configError("refusing to sync through symlink %s", path)
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return data, err
}

func licenseDigest(files map[string][]byte, path string) string {
	content, ok := files[path]
	if !ok {
		return ""
	}
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func buildSnapshot(cache *GitCache, commit string, mappings []Mapping) (Snapshot, error) {
	snapshot := Snapshot{Commit: commit, Files: map[string][]byte{}}
	paths := []string{}
	for _, mapping := range mappings {
		files, err := cache.ListFiles(commit, mapping.Upstream)
		if err != nil {
			return snapshot, err
		}
		paths = append(paths, files...)
	}
	contents, err := cache.ReadFiles(commit, paths)
	if err != nil {
		return snapshot, err
	}
	for path, content := range contents {
		snapshot.Files[path] = content
	}
	return snapshot, nil
}

func classify(mapping Mapping, base, target, local []byte, protected map[string]bool, blockLicense bool) (string, string, bool) {
	if protected[mapping.Kind] {
		return mapping.Kind, "starter-owned path; never synchronized", true
	}
	if mapping.Kind == "license" {
		if base == nil && target == nil {
			return "", "", false
		}
		if !bytes.Equal(base, target) {
			if blockLicense {
				return StatusBlocked, "upstream license changed; review before accepting", false
			}
			return StatusManual, "upstream license changed; review before accepting", false
		}
		return "", "", false
	}
	if bytes.Equal(base, target) {
		if base != nil && local == nil {
			return StatusOwn, "upstream file not incorporated locally", true
		}
		if local != nil && bytes.Equal(local, base) {
			return "", "", false
		}
		return StatusPreserve, "local adaptation; upstream unchanged", true
	}
	if target == nil {
		if local == nil {
			return "", "", false
		}
		if bytes.Equal(local, base) {
			return StatusRemoved, "file removed upstream and untouched locally", true
		}
		return StatusConflict, "file removed upstream but adapted locally", true
	}
	if base == nil {
		if local == nil {
			return StatusAdded, "file added upstream", true
		}
		if bytes.Equal(local, target) {
			return "", "", false
		}
		return StatusConflict, "upstream added a file that already exists locally with other content", true
	}
	if local == nil {
		return StatusPreserve, "deleted locally while upstream changed; not resurrected", true
	}
	if bytes.Equal(local, target) {
		return "", "", false
	}
	if bytes.Equal(local, base) {
		return StatusModified, "upstream changed; local copy was untouched", true
	}
	if mapping.Kind == "adapted" {
		return StatusAdapted, "upstream changed; local adaptation preserved for review", true
	}
	return StatusConflict, "both upstream and local changed differently", true
}

func prefixSet(files map[string][]byte, mapping Mapping) map[string]bool {
	out := map[string]bool{}
	prefix := strings.TrimSuffix(mapping.Upstream, "/") + "/"
	for path := range files {
		if mapping.Mode == "file" {
			if path == mapping.Upstream {
				out[path] = true
			}
			continue
		}
		if path == mapping.Upstream || strings.HasPrefix(path, prefix) {
			out[path] = true
		}
	}
	return out
}

// CompareSource builds the three-way comparison for one source.
func CompareSource(repo *Repository, source Source, mappings []Mapping, cache *GitCache, baseCommit, targetCommit string) (Comparison, error) {
	comparison := Comparison{Items: []Item{}, Changes: map[string][]byte{}}
	base := Snapshot{Commit: "", Files: map[string][]byte{}}
	var err error
	if baseCommit != "" {
		base, err = buildSnapshot(cache, baseCommit, mappings)
		if err != nil {
			return comparison, err
		}
	}
	target, err := buildSnapshot(cache, targetCommit, mappings)
	if err != nil {
		return comparison, err
	}
	protected := repo.protectedKinds()
	blockLicense := repo.blockOnLicenseChange()

	for _, mapping := range mappings {
		basePaths := prefixSet(base.Files, mapping)
		targetPaths := prefixSet(target.Files, mapping)
		paths := map[string]bool{}
		for path := range basePaths {
			paths[path] = true
		}
		for path := range targetPaths {
			paths[path] = true
		}
		ordered := make([]string, 0, len(paths))
		for path := range paths {
			ordered = append(ordered, path)
		}
		sort.Strings(ordered)
		for _, upstreamPath := range ordered {
			relative := localPath(mapping, upstreamPath)
			absolute, err := SafeJoin(repo.Root, relative)
			if err != nil {
				comparison.Items = append(comparison.Items, Item{source.ID, StatusConflict, upstreamPath, relative, mapping.Kind, err.Error(), targetCommit})
				continue
			}
			local, err := readLocal(absolute)
			if err != nil {
				comparison.Items = append(comparison.Items, Item{source.ID, StatusConflict, upstreamPath, relative, mapping.Kind, err.Error(), targetCommit})
				continue
			}
			status, reason, keep := classify(mapping, base.Files[upstreamPath], target.Files[upstreamPath], local, protected, blockLicense)
			if !keep || status == "" {
				continue
			}
			comparison.Items = append(comparison.Items, Item{source.ID, status, upstreamPath, relative, mapping.Kind, reason, targetCommit})
			if status == StatusAdded || status == StatusModified {
				if content, ok := target.Files[upstreamPath]; ok {
					comparison.Changes[relative] = content
				}
			} else if status == StatusRemoved {
				comparison.Changes[relative] = nil
			}
		}
		if mapping.Mode == "tree" && mapping.Kind != "own" && mapping.Kind != "generated" {
			localDir, err := SafeJoin(repo.Root, mapping.Local)
			if err != nil {
				comparison.Items = append(comparison.Items, Item{source.ID, StatusConflict, mapping.Upstream, mapping.Local, mapping.Kind, err.Error(), targetCommit})
				continue
			}
			info, err := os.Stat(localDir)
			if err != nil || !info.IsDir() {
				continue
			}
			_ = filepath.WalkDir(localDir, func(name string, entry os.DirEntry, walkErr error) error {
				if walkErr != nil || entry.IsDir() {
					return nil
				}
				relative, err := filepath.Rel(localDir, name)
				if err != nil {
					return nil
				}
				relative = filepath.ToSlash(relative)
				upstreamPath := strings.TrimSuffix(mapping.Upstream, "/") + "/" + relative
				if _, ok := base.Files[upstreamPath]; ok {
					return nil
				}
				if _, ok := target.Files[upstreamPath]; ok {
					return nil
				}
				comparison.Items = append(comparison.Items, Item{
					source.ID, StatusOwn, upstreamPath, strings.TrimSuffix(mapping.Local, "/") + "/" + relative,
					"own", "local file not present upstream; preserved", targetCommit,
				})
				return nil
			})
		}
	}
	for _, item := range comparison.Items {
		if item.Status == StatusBlocked && item.Kind == "license" {
			comparison.LicenseChanged = true
		}
	}
	if source.LicensePath != "" {
		comparison.LicenseSHA256 = licenseDigest(target.Files, source.LicensePath)
	}
	if comparison.LicenseSHA256 == "" {
		for _, mapping := range mappings {
			if mapping.Kind == "license" {
				comparison.LicenseSHA256 = licenseDigest(target.Files, mapping.Upstream)
				break
			}
		}
	}
	return comparison, nil
}
