package upstream

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	crateIndex = "https://index.crates.io"
	npmIndex   = "https://registry.npmjs.org"
	userAgent  = "laravel-project-starter-upstream/1"
)

// RegistryError is a failed crates.io or npm lookup.
type RegistryError struct{ Message string }

func (e *RegistryError) Error() string { return e.Message }

func registryError(format string, args ...any) error {
	return &RegistryError{Message: fmt.Sprintf(format, args...)}
}

var httpClient = &http.Client{Timeout: 45 * time.Second}

func fetch(url string) ([]byte, error) {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, registryError("cannot build request for %s: %v", url, err)
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")
	response, err := httpClient.Do(request)
	if err != nil {
		return nil, registryError("cannot reach %s: %v", url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, registryError("cannot reach %s: HTTP %d", url, response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if err != nil {
		return nil, registryError("cannot read %s: %v", url, err)
	}
	return data, nil
}

// CrateIndexPath is the sparse-index path for a crate name.
func CrateIndexPath(name string) string {
	lower := strings.ToLower(name)
	switch len(lower) {
	case 1:
		return "1/" + lower
	case 2:
		return "2/" + lower
	case 3:
		return "3/" + lower[:1] + "/" + lower
	}
	return lower[:2] + "/" + lower[2:4] + "/" + lower
}

// LatestCrate returns the newest non-yanked version in the sparse index.
func LatestCrate(packageName string) (string, error) {
	url := crateIndex + "/" + CrateIndexPath(packageName)
	data, err := fetch(url)
	if err != nil {
		return "", err
	}
	versions := []string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var record struct {
			Version string `json:"vers"`
			Yanked  bool   `json:"yanked"`
		}
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			return "", registryError("invalid crates index response for %s", packageName)
		}
		if !record.Yanked && record.Version != "" {
			versions = append(versions, record.Version)
		}
	}
	if len(versions) == 0 {
		return "", registryError("crates index lists no published version for %s", packageName)
	}
	sort.SliceStable(versions, func(i, j int) bool { return lessSemver(semverKey(versions[i]), semverKey(versions[j])) })
	return versions[len(versions)-1], nil
}

// LatestGoModule returns the latest version from the Go module proxy.
func LatestGoModule(module string) (string, error) {
	escaped, err := escapeGoModule(module)
	if err != nil {
		return "", err
	}
	url := "https://proxy.golang.org/" + escaped + "/@latest"
	data, err := fetch(url)
	if err != nil {
		return "", err
	}
	var record struct {
		Version string `json:"Version"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return "", registryError("invalid Go proxy response for %s", module)
	}
	if record.Version == "" {
		return "", registryError("Go proxy response for %s has no version", module)
	}
	return strings.TrimPrefix(record.Version, "v"), nil
}

// escapeGoModule applies the proxy's uppercase escaping.
func escapeGoModule(module string) (string, error) {
	if strings.ContainsAny(module, " \\") {
		return "", registryError("invalid Go module path %q", module)
	}
	var builder strings.Builder
	for _, char := range module {
		switch {
		case char >= 'A' && char <= 'Z':
			builder.WriteByte('!')
			builder.WriteRune(char + ('a' - 'A'))
		case char == ' ':
			return "", registryError("invalid Go module path %q", module)
		default:
			builder.WriteRune(char)
		}
	}
	return builder.String(), nil
}

// LatestNPM returns the version of the latest tag.
func LatestNPM(packageName string) (string, error) {
	url := npmIndex + "/" + strings.ReplaceAll(packageName, "/", "%2F") + "/latest"
	data, err := fetch(url)
	if err != nil {
		return "", err
	}
	var record struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return "", registryError("invalid npm response for %s", packageName)
	}
	if record.Version == "" {
		return "", registryError("npm response for %s has no version", packageName)
	}
	return record.Version, nil
}

var versionParts = regexp.MustCompile(`[.+-]`)

// semverKey sorts releases above prereleases and compares numeric parts.
func semverKey(version string) [6]int {
	core, prerelease, found := strings.Cut(version, "-")
	numbers := []int{0, 0, 0}
	for index, part := range strings.Split(core, ".") {
		if index > 2 {
			break
		}
		value, _ := strconv.Atoi(part)
		numbers[index] = value
	}
	key := [6]int{numbers[0], numbers[1], numbers[2], 0, 0, 0}
	if !found {
		key[3] = 1
	} else if parts := versionParts.Split(prerelease, -1); len(parts) > 0 {
		// Compare the first prerelease token numerically when possible.
		value, _ := strconv.Atoi(parts[0])
		key[4] = value
		if strings.HasPrefix(parts[0], "alpha") {
			key[5] = -2
		} else if strings.HasPrefix(parts[0], "beta") {
			key[5] = -1
		}
	}
	return key
}

func lessSemver(a, b [6]int) bool {
	for index := range a {
		if a[index] != b[index] {
			return a[index] < b[index]
		}
	}
	return false
}

var constraintPattern = regexp.MustCompile(`^\s*(==|=|>=|<=|>|<|\^)?\s*([0-9][0-9A-Za-z.\-+]*)\s*$`)

// Satisfies checks one simple version constraint.
func Satisfies(version, constraint string) bool {
	match := constraintPattern.FindStringSubmatch(constraint)
	if match == nil {
		return false
	}
	operator := match[1]
	if operator == "" {
		operator = "="
	}
	expected := match[2]
	if operator == "=" || operator == "==" {
		return version == expected
	}
	currentKey, expectedKey := semverKey(version), semverKey(expected)
	compare := func(a, b [6]int) int {
		for i := range a {
			if a[i] < b[i] {
				return -1
			}
			if a[i] > b[i] {
				return 1
			}
		}
		return 0
	}
	switch operator {
	case ">=":
		return compare(currentKey, expectedKey) >= 0
	case "<=":
		return compare(currentKey, expectedKey) <= 0
	case ">":
		return compare(currentKey, expectedKey) > 0
	case "<":
		return compare(currentKey, expectedKey) < 0
	case "^":
		return currentKey[0] == expectedKey[0] && currentKey[1] == expectedKey[1] && compare(currentKey, expectedKey) >= 0
	}
	return false
}
