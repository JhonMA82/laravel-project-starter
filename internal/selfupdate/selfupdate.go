// Package selfupdate checks and installs a verified lps release. It never
// updates a generated application and never bypasses a package manager.
package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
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
	"strings"
	"time"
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
}

// Client fetches release metadata and assets.
type Client struct {
	HTTP    *http.Client
	APIBase string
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

// Check compares current with the latest release and selects an asset.
func Check(ctx context.Context, client Client, current, goos, goarch string) (Info, error) {
	info := Info{Current: current, Status: "unknown"}
	release, err := client.Latest(ctx)
	if err != nil {
		info.Error = err.Error()
		return info, nil
	}
	info.Latest = strings.TrimPrefix(release.Tag, "v")
	if sameSemver(current, info.Latest) {
		info.Status = "current"
		return info, nil
	}
	asset := AssetName(info.Latest, goos, goarch)
	for _, candidate := range release.Assets {
		if candidate.Name == asset {
			info.Asset = candidate.Name
			info.Status = "update-available"
			return info, nil
		}
	}
	info.Status = "unknown"
	info.Error = "no release asset for " + asset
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

func sameSemver(a, b string) bool {
	return strings.TrimPrefix(a, "v") == strings.TrimPrefix(b, "v")
}

// Apply downloads, verifies and installs the release over executable.
func Apply(ctx context.Context, client Client, info Info, executable string, dryRun bool) error {
	if info.Status != "update-available" {
		return fmt.Errorf("no update available (status %s)", info.Status)
	}
	release, err := client.Latest(ctx)
	if err != nil {
		return err
	}
	var archiveAsset, checksumAsset *Asset
	for index := range release.Assets {
		switch release.Assets[index].Name {
		case info.Asset:
			archiveAsset = &release.Assets[index]
		case "checksums.txt":
			checksumAsset = &release.Assets[index]
		}
	}
	if archiveAsset == nil {
		return fmt.Errorf("release %s has no asset %s", release.Tag, info.Asset)
	}
	if checksumAsset == nil {
		return errors.New("release has no checksums.txt; refusing an unverified update")
	}
	checksums, err := client.download(ctx, checksumAsset.URL)
	if err != nil {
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
	archive, err := client.download(ctx, archiveAsset.URL)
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

func (c Client) download(ctx context.Context, url string) ([]byte, error) {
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
	return io.ReadAll(io.LimitReader(response.Body, 256<<20))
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
