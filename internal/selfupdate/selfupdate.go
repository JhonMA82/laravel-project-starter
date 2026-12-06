// Package selfupdate checks and installs a verified lps release. It never
// updates a generated application and never bypasses a package manager.
package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/JhonMA82/laravel-project-starter/internal/releasesign"
)

// Asset is one release artifact.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// Release is the latest published release.
type Release struct {
	Tag    string  `json:"tag_name"`
	Assets []Asset `json:"assets"`
}

// Info compares the current binary with the latest release.
type Info struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Status  string `json:"status"` // current, update-available, unknown
	Asset   string `json:"asset,omitempty"`
	Error   string `json:"error,omitempty"`

	Tag          string `json:"-"`
	AssetURL     string `json:"-"`
	ChecksumsURL string `json:"-"`
	SignatureURL string `json:"-"`
}

// Client fetches release metadata and assets.
type Client struct {
	HTTP        *http.Client
	APIBase     string
	TrustedKeys []string
}

func (c Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 5 * time.Minute}
}

func (c Client) apiBase() string {
	if c.APIBase != "" {
		return strings.TrimRight(c.APIBase, "/")
	}
	return "https://api.github.com/repos/JhonMA82/laravel-project-starter"
}

// Latest returns the latest release metadata.
func (c Client) Latest(ctx context.Context) (Release, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiBase()+"/releases/latest", nil)
	if err != nil {
		return Release{}, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "lps-self-update")
	response, err := c.http().Do(request)
	if err != nil {
		return Release{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("release API returned %s", response.Status)
	}
	var release Release
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&release); err != nil {
		return Release{}, err
	}
	if release.Tag == "" {
		return Release{}, errors.New("release API returned no tag")
	}
	return release, nil
}

// Check compares current with the latest release and selects a signed asset.
func Check(ctx context.Context, client Client, current, goos, goarch string) (Info, error) {
	info := Info{Current: current, Status: "unknown"}
	release, err := client.Latest(ctx)
	if err != nil {
		info.Error = err.Error()
		return info, nil
	}
	info.Latest = strings.TrimPrefix(release.Tag, "v")
	order, ok := compareSemver(current, info.Latest)
	if !ok {
		info.Error = fmt.Sprintf("cannot compare versions %q and %q", current, info.Latest)
		return info, nil
	}
	if order >= 0 {
		info.Status = "current"
		return info, nil
	}
	name := AssetName(info.Latest, goos, goarch)
	var archive, checksums, signature *Asset
	for index := range release.Assets {
		switch release.Assets[index].Name {
		case name:
			archive = &release.Assets[index]
		case "checksums.txt":
			checksums = &release.Assets[index]
		case "checksums.txt.sig":
			signature = &release.Assets[index]
		}
	}
	if archive == nil {
		info.Error = "no release asset for " + name
		return info, nil
	}
	if checksums == nil || signature == nil {
		info.Error = "release has no signed checksums.txt; refusing it"
		return info, nil
	}
	info.Asset = archive.Name
	info.Tag = release.Tag
	info.AssetURL = archive.URL
	info.ChecksumsURL = checksums.URL
	info.SignatureURL = signature.URL
	info.Status = "update-available"
	return info, nil
}

// AssetName is the release artifact for a platform.
func AssetName(version, goos, goarch string) string {
	extension := ".tar.gz"
	if goos == "windows" {
		extension = ".zip"
	}
	return fmt.Sprintf("lps_%s_%s_%s%s", strings.TrimPrefix(version, "v"), goos, goarch, extension)
}

func compareSemver(a, b string) (int, bool) {
	parse := func(value string) ([]int, []string, bool) {
		value = strings.TrimPrefix(value, "v")
		if before, _, ok := strings.Cut(value, "+"); ok {
			value = before
		}
		core := value
		var pre []string
		if before, after, ok := strings.Cut(value, "-"); ok {
			core = before
			pre = strings.Split(after, ".")
			for _, identifier := range pre {
				if identifier == "" {
					return nil, nil, false
				}
			}
		}
		parts := strings.Split(core, ".")
		if len(parts) != 3 {
			return nil, nil, false
		}
		numbers := make([]int, 3)
		for index, part := range parts {
			if part == "" || (len(part) > 1 && part[0] == '0') {
				return nil, nil, false
			}
			for _, character := range part {
				if character < '0' || character > '9' {
					return nil, nil, false
				}
			}
			number, err := strconv.Atoi(part)
			if err != nil {
				return nil, nil, false
			}
			numbers[index] = number
		}
		return numbers, pre, true
	}
	left, leftPre, ok := parse(a)
	if !ok {
		return 0, false
	}
	right, rightPre, ok := parse(b)
	if !ok {
		return 0, false
	}
	for index := range left {
		if left[index] != right[index] {
			if left[index] < right[index] {
				return -1, true
			}
			return 1, true
		}
	}
	switch {
	case len(leftPre) == 0 && len(rightPre) == 0:
		return 0, true
	case len(leftPre) == 0:
		return 1, true
	case len(rightPre) == 0:
		return -1, true
	}
	for index := 0; index < len(leftPre) && index < len(rightPre); index++ {
		leftID, rightID := leftPre[index], rightPre[index]
		leftNumber, leftErr := strconv.Atoi(leftID)
		rightNumber, rightErr := strconv.Atoi(rightID)
		switch {
		case leftErr == nil && rightErr == nil:
			if leftNumber != rightNumber {
				if leftNumber < rightNumber {
					return -1, true
				}
				return 1, true
			}
		case leftErr == nil:
			return -1, true
		case rightErr == nil:
			return 1, true
		default:
			if leftID != rightID {
				if leftID < rightID {
					return -1, true
				}
				return 1, true
			}
		}
	}
	if len(leftPre) != len(rightPre) {
		if len(leftPre) < len(rightPre) {
			return -1, true
		}
		return 1, true
	}
	return 0, true
}

// Apply downloads, verifies and installs the release over executable. The
// checked release is pinned: Apply never re-fetches "latest".
func Apply(ctx context.Context, client Client, info Info, executable string, dryRun bool) error {
	if info.Status != "update-available" {
		return fmt.Errorf("no update available (status %s)", info.Status)
	}
	if order, ok := compareSemver(info.Current, info.Latest); !ok || order >= 0 {
		return fmt.Errorf("refusing to replace %s with %s", info.Current, info.Latest)
	}
	if info.AssetURL == "" || info.ChecksumsURL == "" || info.SignatureURL == "" {
		return errors.New("update check did not pin the release; rerun lps update")
	}
	keys, err := trustedKeys(client.TrustedKeys)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return errors.New("this lps build has no release trust anchor; refusing an unsigned update")
	}
	checksums, err := client.downloadLimit(ctx, info.ChecksumsURL, 1<<20)
	if err != nil {
		return err
	}
	signature, err := client.downloadLimit(ctx, info.SignatureURL, 8<<10)
	if err != nil {
		return err
	}
	if err := releasesign.Verify(keys, checksums, strings.TrimSpace(string(signature))); err != nil {
		return err
	}
	expected := ""
	for _, line := range strings.Split(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == info.Asset {
			expected = fields[0]
		}
	}
	if expected == "" {
		return fmt.Errorf("checksums.txt has no entry for %s", info.Asset)
	}
	archive, err := client.downloadLimit(ctx, info.AssetURL, 256<<20)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(archive)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), expected) {
		return errors.New("release checksum mismatch")
	}
	binaryName := "lps"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}
	var binary []byte
	if strings.HasSuffix(info.Asset, ".zip") {
		binary, err = binaryFromZip(archive, binaryName)
	} else {
		binary, err = binaryFromTarGz(archive, binaryName)
	}
	if err != nil {
		return err
	}
	if dryRun {
		return nil
	}
	if managed(executable) {
		return fmt.Errorf("%s is managed by a package manager or a read-only store; update it with that tool", executable)
	}
	return replaceExecutable(executable, binary)
}

func trustedKeys(encoded []string) ([]ed25519.PublicKey, error) {
	keys := make([]ed25519.PublicKey, 0, len(encoded))
	for _, value := range encoded {
		key, err := releasesign.DecodePublic(strings.TrimSpace(value))
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, nil
}

func (c Client) downloadLimit(ctx context.Context, url string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "lps-self-update")
	response, err := c.http().Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: HTTP %d", url, response.StatusCode)
	}
	return io.ReadAll(io.LimitReader(response.Body, limit))
}

func binaryFromTarGz(data []byte, name string) ([]byte, error) {
	gzipReader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gzipReader.Close()
	reader := tar.NewReader(gzipReader)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%s not found in the release archive", name)
		}
		if err != nil {
			return nil, err
		}
		clean := path.Clean(header.Name)
		if clean == name || path.Base(clean) == name {
			return io.ReadAll(io.LimitReader(reader, 256<<20))
		}
	}
}

func binaryFromZip(data []byte, name string) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, file := range reader.File {
		if path.Base(file.Name) != name {
			continue
		}
		source, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer source.Close()
		return io.ReadAll(io.LimitReader(source, 256<<20))
	}
	return nil, fmt.Errorf("%s not found in the release archive", name)
}

func managed(executable string) bool {
	if os.Getenv("LPS_MANAGED") != "" {
		return true
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		resolved = executable
	}
	for _, prefix := range []string{"/nix/store/", "/usr/bin/", "/usr/local/bin/", "/opt/homebrew/"} {
		if strings.HasPrefix(filepath.ToSlash(resolved), prefix) {
			return true
		}
	}
	return false
}

func replaceExecutable(executable string, binary []byte) error {
	directory := filepath.Dir(executable)
	temp, err := os.CreateTemp(directory, ".lps-update-")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err := temp.Write(binary); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Chmod(0o755); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		old := executable + ".old"
		_ = os.Remove(old)
		if err := os.Rename(executable, old); err != nil {
			return err
		}
		if err := os.Rename(name, executable); err != nil {
			_ = os.Rename(old, executable)
			return err
		}
		return nil
	}
	return os.Rename(name, executable)
}
