// Package envmgr plans, inspects and installs only the toolchains a generated
// application needs. It never installs the other backend's language.
package envmgr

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
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/JhonMA82/laravel-project-starter/internal/oslock"
)

// Requirement is one tool the install plan needs.
type Requirement struct {
	Tool       string `json:"tool"`
	Reason     string `json:"reason"`
	MinVersion string `json:"minVersion,omitempty"`
	Required   bool   `json:"required"`
	Installer  string `json:"installer"` // go, rustup, node, docker, git, manual
}

// Plan is derived from the selected backend, database and services.
type Plan struct {
	Requirements []Requirement `json:"requirements"`
	// Dir is the project directory used to resolve tools, so a pinned
	// rust-toolchain.toml is observed instead of the caller's cwd.
	Dir string `json:"-"`
}

// PlanFor derives requirements from a generated application's manifest fields.
func PlanFor(backend, database string, docker, frontend bool) Plan {
	requirements := []Requirement{}
	switch backend {
	case "laravel-go":
		requirements = append(requirements, Requirement{Tool: "go", Reason: "compile and test Laravel Go", MinVersion: "1.27", Required: true, Installer: "go"})
	case "laravel-rust":
		requirements = append(requirements, Requirement{Tool: "rustc", Reason: "compile Laravel Rust", MinVersion: "1.99", Required: true, Installer: "rustup"})
		requirements = append(requirements, Requirement{Tool: "cargo", Reason: "build, test and migrate the Rust application", MinVersion: "1.99", Required: true, Installer: "rustup"})
		requirements = append(requirements, Requirement{Tool: "rustfmt", Reason: "format generated Rust code", Required: true, Installer: "rustup"})
		requirements = append(requirements, Requirement{Tool: "cargo-clippy", Reason: "lint the Rust application", Required: true, Installer: "rustup"})
	}
	if frontend {
		requirements = append(requirements, Requirement{Tool: "node", Reason: "build the Inertia frontend", MinVersion: "22.18", Required: true, Installer: "node"})
		requirements = append(requirements, Requirement{Tool: "npm", Reason: "install and build the Inertia frontend", MinVersion: "10", Required: true, Installer: "node"})
	}
	if database == "postgres" || database == "mysql" {
		if docker {
			requirements = append(requirements, Requirement{Tool: "docker", Reason: "run the isolated database service", Required: true, Installer: "docker"})
		}
	}
	return Plan{Requirements: requirements}
}

// Check is one observable requirement result.
type Check struct {
	Tool      string `json:"tool"`
	Required  bool   `json:"required"`
	Found     bool   `json:"found"`
	OK        bool   `json:"ok"`
	Version   string `json:"version,omitempty"`
	Detail    string `json:"detail,omitempty"`
	Fix       string `json:"fix,omitempty"`
	Installer string `json:"installer,omitempty"`
}

// Report is the result of Inspect.
type Report struct {
	OK       bool    `json:"ok"`
	Platform string  `json:"platform"`
	Checks   []Check `json:"checks"`
}

var versionPattern = regexp.MustCompile(`(\d+)\.(\d+)`)

// Inspect checks each requirement without mutating anything.
func Inspect(plan Plan) Report {
	report := Report{Platform: runtime.GOOS + "/" + runtime.GOARCH, Checks: []Check{}}
	for _, requirement := range plan.Requirements {
		report.Checks = append(report.Checks, inspect(requirement, plan.Dir))
	}
	report.OK = true
	for _, check := range report.Checks {
		if check.Required && !check.OK {
			report.OK = false
		}
	}
	return report
}

func inspect(requirement Requirement, dir string) Check {
	check := Check{Tool: requirement.Tool, Required: requirement.Required, Installer: requirement.Installer}
	command := requirement.Tool
	args := []string{"--version"}
	switch requirement.Tool {
	case "go":
		args = []string{"version"}
	case "cargo-clippy":
		command, args = "cargo", []string{"clippy", "--version"}
	case "rustfmt":
		command, args = "rustfmt", []string{"--version"}
	case "docker":
		args = []string{"--version"}
	}
	path, err := exec.LookPath(command)
	if err != nil {
		check.Detail = "not found on PATH"
		check.Fix = fixFor(requirement)
		return check
	}
	check.Found = true
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, path, args...)
	process.Dir = dir
	// Inspect must not let a rustup shim auto-install a pinned toolchain.
	process.Env = append(os.Environ(), "RUSTUP_AUTO_INSTALL=0")
	output, err := process.CombinedOutput()
	if err != nil {
		check.Detail = strings.TrimSpace(string(output))
		if check.Detail == "" {
			check.Detail = err.Error()
		}
		return check
	}
	check.Version = strings.TrimSpace(firstLine(string(output)))
	if requirement.MinVersion != "" {
		if !versionAtLeast(requirement.Version(command, check.Version), requirement.MinVersion) {
			check.Detail = fmt.Sprintf("requires %s %s or newer", requirement.Tool, requirement.MinVersion)
			check.Fix = fixFor(requirement)
			return check
		}
	}
	check.OK = true
	return check
}

// Version extracts the version field used by a check.
func (r Requirement) Version(command, output string) string {
	if command == "cargo" && strings.Contains(output, "clippy") {
		if match := versionPattern.FindStringSubmatch(output); len(match) == 3 {
			return match[1] + "." + match[2]
		}
	}
	if match := versionPattern.FindStringSubmatch(output); len(match) == 3 {
		return match[1] + "." + match[2]
	}
	return ""
}

func firstLine(value string) string {
	if index := strings.IndexByte(value, '\n'); index >= 0 {
		return value[:index]
	}
	return value
}

func fixFor(requirement Requirement) string {
	switch requirement.Installer {
	case "go":
		return "run lps doctor --fix --yes (installs the official Go toolchain)"
	case "rustup":
		return "run lps doctor --fix --yes (installs Rustup and the pinned toolchain)"
	case "node":
		return "install Node 22.18+, 24.11+ or 26+ from https://nodejs.org"
	case "docker":
		return "start Docker or pass an existing database DSN"
	default:
		return "install " + requirement.Tool
	}
}

func versionAtLeast(current, minimum string) bool {
	currentParts := strings.Split(current, ".")
	minimumParts := strings.Split(minimum, ".")
	if len(currentParts) == 0 || currentParts[0] == "" {
		return false
	}
	for index := range len(minimumParts) {
		currentValue := 0
		if index < len(currentParts) {
			currentValue, _ = strconv.Atoi(currentParts[index])
		}
		minimumValue, _ := strconv.Atoi(minimumParts[index])
		if currentValue != minimumValue {
			return currentValue > minimumValue
		}
	}
	return true
}

// Downloader fetches an HTTPS artifact.
type Downloader interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// HTTPDownloader is the production downloader.
type HTTPDownloader struct{ Client *http.Client }

func (d HTTPDownloader) Get(ctx context.Context, url string) ([]byte, error) {
	client := d.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Minute}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "laravel-project-starter/1")
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", url, response.StatusCode)
	}
	return io.ReadAll(io.LimitReader(response.Body, 256<<20))
}

// Runner executes an installer binary. Tests inject a fake.
type Runner interface {
	Run(ctx context.Context, env []string, name string, args ...string) error
}

// ExecRunner runs the real process.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, env []string, name string, args ...string) error {
	command := exec.CommandContext(ctx, name, args...)
	command.Env = append(os.Environ(), env...)
	command.Stdout = os.Stderr
	command.Stderr = os.Stderr
	return command.Run()
}

// FixOptions controls installation.
type FixOptions struct {
	Dir              string
	DryRun           bool
	Consent          func(Requirement) bool
	Home             string
	GOOS             string
	GOARCH           string
	GoVersion        string
	RustVersion      string
	NodeVersion      string
	GoMetaURL        string
	GoDownloadBase   string
	RustBase         string
	NodeDownloadBase string
	NodeChecksumsURL string
	Downloader       Downloader
	Runner           Runner
}

// Action is one installation attempt.
type Action struct {
	Tool   string `json:"tool"`
	Detail string `json:"detail"`
	OK     bool   `json:"ok"`
}

// Fix installs missing requirements that have a user-space installer. It
// returns the actions attempted; a missing manual requirement is reported and
// leaves the report not OK.
func Fix(ctx context.Context, plan Plan, options FixOptions) ([]Action, Report, error) {
	if options.Home == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, Report{}, err
		}
		options.Home = home
	}
	if options.GOOS == "" {
		options.GOOS = runtime.GOOS
	}
	if options.GOARCH == "" {
		options.GOARCH = runtime.GOARCH
	}
	if options.Downloader == nil {
		options.Downloader = HTTPDownloader{}
	}
	if options.Runner == nil {
		options.Runner = ExecRunner{}
	}
	if options.Consent == nil {
		options.Consent = func(Requirement) bool { return false }
	}
	if options.GoVersion == "" {
		options.GoVersion = "1.27.4"
	}
	if options.RustVersion == "" {
		options.RustVersion = "1.99.0"
	}
	if options.GoMetaURL == "" {
		options.GoMetaURL = "https://go.dev/dl/?mode=json"
	}
	if options.GoDownloadBase == "" {
		options.GoDownloadBase = "https://go.dev/dl/"
	}
	if options.RustBase == "" {
		options.RustBase = "https://static.rust-lang.org/rustup/dist/"
	}
	if options.NodeVersion == "" {
		options.NodeVersion = "24.11.0"
	}
	if options.NodeDownloadBase == "" {
		options.NodeDownloadBase = "https://nodejs.org/dist/v" + options.NodeVersion + "/"
	}
	if options.NodeChecksumsURL == "" {
		options.NodeChecksumsURL = options.NodeDownloadBase + "SHASUMS256.txt"
	}
	actions := []Action{}
	for _, requirement := range plan.Requirements {
		check := inspect(requirement, options.Dir)
		if check.OK {
			continue
		}
		action := Action{Tool: requirement.Tool, Detail: "left unchanged"}
		switch requirement.Installer {
		case "go", "rustup", "node":
			if !options.Consent(requirement) {
				action.Detail = "not authorized; " + fixFor(requirement)
				actions = append(actions, action)
				continue
			}
			if options.DryRun {
				action.Detail = "would install " + requirement.Tool + " " + options.GoVersion
				if requirement.Installer == "rustup" {
					action.Detail = "would install Rustup and Rust " + options.RustVersion
				}
				if requirement.Installer == "node" {
					action.Detail = "would install Node " + options.NodeVersion
				}
				actions = append(actions, action)
				continue
			}
			var err error
			switch requirement.Installer {
			case "go":
				err = InstallGo(ctx, options, requirement.Tool == "go")
			case "rustup":
				err = InstallRust(ctx, options, requirement.Tool)
			case "node":
				err = InstallNode(ctx, options, true)
			}
			action.OK = err == nil
			if err != nil {
				action.Detail = err.Error()
			} else {
				action.Detail = "installed"
			}
		case "docker":
			action.Detail = "automatic installation is not supported; " + fixFor(requirement)
		default:
			action.Detail = fixFor(requirement)
		}
		actions = append(actions, action)
	}
	return actions, Inspect(plan), nil
}

// InstallGo downloads the official archive, verifies its SHA256 and extracts it
// under the user's data directory. It never needs an administrator password.
func InstallGo(ctx context.Context, options FixOptions, updatePath bool) error {
	if options.Downloader == nil {
		options.Downloader = HTTPDownloader{}
	}
	meta, err := options.Downloader.Get(ctx, options.GoMetaURL)
	if err != nil {
		return err
	}
	var releases []struct {
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
		Files   []struct {
			Filename string `json:"filename"`
			OS       string `json:"os"`
			Arch     string `json:"arch"`
			SHA256   string `json:"sha256"`
		} `json:"files"`
	}
	if err := json.Unmarshal(meta, &releases); err != nil {
		return fmt.Errorf("invalid Go release metadata: %w", err)
	}
	want := "go" + options.GoVersion
	archiveName := fmt.Sprintf("%s.%s-%s.tar.gz", want, options.GOOS, options.GOARCH)
	if options.GOOS == "windows" {
		archiveName = fmt.Sprintf("%s.%s-%s.zip", want, options.GOOS, options.GOARCH)
	}
	checksum := ""
	for _, release := range releases {
		if release.Version != want {
			continue
		}
		for _, file := range release.Files {
			if file.Filename == archiveName {
				checksum = file.SHA256
			}
		}
	}
	if checksum == "" {
		return fmt.Errorf("Go %s has no official archive %s", options.GoVersion, archiveName)
	}
	data, err := options.Downloader.Get(ctx, options.GoDownloadBase+archiveName)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), checksum) {
		return errors.New("Go archive checksum mismatch")
	}
	target := filepath.Join(options.Home, ".local", "share", "lps", "toolchains", "go", options.GoVersion)
	bin := filepath.Join(target, "go", "bin")
	release, err := toolchainLock(options.Home, "go-"+options.GoVersion)
	if err != nil {
		return err
	}
	defer release()
	if toolchainBinary(bin, "go") {
		if err := recordToolPath(options.Home, bin); err != nil {
			return err
		}
		if updatePath {
			os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
		return nil
	}
	if err := publishDirectory(target, func(staging string) error {
		if strings.HasSuffix(archiveName, ".zip") {
			return extractZip(data, staging)
		}
		return extractTarGz(data, staging)
	}); err != nil {
		return err
	}
	if err := recordToolPath(options.Home, bin); err != nil {
		return err
	}
	if updatePath {
		os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	return nil
}

func extractTarGz(data []byte, destination string) error {
	gzipReader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("open gzip archive: %w", err)
	}
	defer gzipReader.Close()
	reader := tar.NewReader(gzipReader)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar header: %w", err)
		}
		clean := path.Clean(header.Name)
		if strings.HasPrefix(clean, "..") || path.IsAbs(clean) {
			return fmt.Errorf("archive path escapes the destination: %s", header.Name)
		}
		name := filepath.Join(destination, filepath.FromSlash(clean))
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(name, 0o755); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				return err
			}
			resolved := filepath.Clean(filepath.Join(filepath.Dir(name), filepath.FromSlash(header.Linkname)))
			root := filepath.Clean(destination)
			if resolved != root && !strings.HasPrefix(resolved, root+string(os.PathSeparator)) {
				return fmt.Errorf("symlink escapes the destination: %s", header.Name)
			}
			if err := os.Symlink(header.Linkname, name); err != nil && !errors.Is(err, os.ErrExist) {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				return err
			}
			file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode)&0o777)
			if err != nil {
				return err
			}
			if _, err := io.Copy(file, reader); err != nil {
				file.Close()
				return fmt.Errorf("extract %s: %w", header.Name, err)
			}
			file.Close()
		}
	}
}

func extractZip(data []byte, destination string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, file := range reader.File {
		clean := path.Clean(file.Name)
		if strings.HasPrefix(clean, "..") || path.IsAbs(clean) {
			return fmt.Errorf("archive path escapes the destination: %s", file.Name)
		}
		name := filepath.Join(destination, filepath.FromSlash(clean))
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(name, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		source, err := file.Open()
		if err != nil {
			return err
		}
		target, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, file.Mode().Perm())
		if err != nil {
			source.Close()
			return err
		}
		_, copyErr := io.Copy(target, source)
		source.Close()
		target.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

// InstallRust verifies Rustup when it must install it, then installs the
// pinned toolchain and components with the official commands. An existing
// Rustup is reused, the global default toolchain is left untouched and
// rustup-init does not edit shell profiles.
func InstallRust(ctx context.Context, options FixOptions, component string) error {
	if options.Downloader == nil {
		options.Downloader = HTTPDownloader{}
	}
	if options.Runner == nil {
		options.Runner = ExecRunner{}
	}
	cargoHome := os.Getenv("CARGO_HOME")
	if cargoHome == "" {
		cargoHome = filepath.Join(options.Home, ".cargo")
	}
	rustupHome := os.Getenv("RUSTUP_HOME")
	if rustupHome == "" {
		rustupHome = filepath.Join(options.Home, ".rustup")
	}
	env := []string{"CARGO_HOME=" + cargoHome, "RUSTUP_HOME=" + rustupHome}
	release, err := toolchainLock(options.Home, "rust-"+options.RustVersion)
	if err != nil {
		return err
	}
	defer release()
	rustup := existingRustup(cargoHome)
	if rustup == "" {
		triple := rustupTriple(options.GOOS, options.GOARCH)
		if triple == "" {
			return fmt.Errorf("Rustup has no official binary for %s/%s", options.GOOS, options.GOARCH)
		}
		name := "rustup-init"
		if options.GOOS == "windows" {
			name += ".exe"
		}
		base := options.RustBase + triple + "/" + name
		checksumData, err := options.Downloader.Get(ctx, base+".sha256")
		if err != nil {
			return err
		}
		expected := strings.Fields(string(checksumData))
		if len(expected) == 0 {
			return errors.New("Rustup checksum file is empty")
		}
		data, err := options.Downloader.Get(ctx, base)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), expected[0]) {
			return errors.New("Rustup binary checksum mismatch")
		}
		directory := filepath.Join(options.Home, ".local", "share", "lps", "toolchains", "rustup")
		installer := filepath.Join(directory, name)
		if err := writeExecutableAtomic(installer, data, 0o755); err != nil {
			return err
		}
		if err := options.Runner.Run(ctx, env, installer, "-y", "--profile", "minimal", "--default-toolchain", "none", "--no-modify-path"); err != nil {
			return fmt.Errorf("rustup-init: %w", err)
		}
		rustup = filepath.Join(cargoHome, "bin", "rustup")
		if options.GOOS == "windows" {
			rustup += ".exe"
		}
		if _, err := os.Stat(rustup); err != nil {
			return fmt.Errorf("Rustup was installed but %s is missing: %w", rustup, err)
		}
	}
	if err := options.Runner.Run(ctx, env, rustup, "toolchain", "install", options.RustVersion,
		"--profile", "minimal", "--component", "rustfmt", "--component", "clippy", "--no-self-update"); err != nil {
		return fmt.Errorf("install the pinned Rust toolchain: %w", err)
	}
	bin := filepath.Join(cargoHome, "bin")
	if err := recordToolPath(options.Home, bin); err != nil {
		return err
	}
	os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	_ = component
	return nil
}

func existingRustup(cargoHome string) string {
	candidate := filepath.Join(cargoHome, "bin", "rustup")
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	if path, err := exec.LookPath("rustup"); err == nil {
		return path
	}
	return ""
}

func rustupTriple(goos, goarch string) string {
	switch goos + "/" + goarch {
	case "linux/amd64":
		return "x86_64-unknown-linux-gnu"
	case "linux/arm64":
		return "aarch64-unknown-linux-gnu"
	case "darwin/amd64":
		return "x86_64-apple-darwin"
	case "darwin/arm64":
		return "aarch64-apple-darwin"
	case "windows/amd64":
		return "x86_64-pc-windows-msvc"
	}
	return ""
}

// InstallNode downloads the official Node archive, verifies its published
// SHA-256 and extracts it under the user's data directory.
func InstallNode(ctx context.Context, options FixOptions, updatePath bool) error {
	if options.Downloader == nil {
		options.Downloader = HTTPDownloader{}
	}
	if options.NodeVersion == "" {
		options.NodeVersion = "24.11.0"
	}
	if options.NodeDownloadBase == "" {
		options.NodeDownloadBase = "https://nodejs.org/dist/v" + options.NodeVersion + "/"
	}
	if options.NodeChecksumsURL == "" {
		options.NodeChecksumsURL = strings.TrimRight(options.NodeDownloadBase, "/") + "/SHASUMS256.txt"
	}
	osName, arch, ok := nodePlatform(options.GOOS, options.GOARCH)
	if !ok {
		return fmt.Errorf("Node has no official archive for %s/%s", options.GOOS, options.GOARCH)
	}
	name := fmt.Sprintf("node-v%s-%s-%s", options.NodeVersion, osName, arch)
	archiveName := name + ".tar.gz"
	if options.GOOS == "windows" {
		archiveName = name + ".zip"
	}
	checksums, err := options.Downloader.Get(ctx, options.NodeChecksumsURL)
	if err != nil {
		return err
	}
	expected := ""
	for _, line := range strings.Split(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == archiveName {
			expected = fields[0]
		}
	}
	if expected == "" {
		return fmt.Errorf("Node %s checksums have no entry for %s", options.NodeVersion, archiveName)
	}
	data, err := options.Downloader.Get(ctx, strings.TrimRight(options.NodeDownloadBase, "/")+"/"+archiveName)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), expected) {
		return errors.New("Node archive checksum mismatch")
	}
	target := filepath.Join(options.Home, ".local", "share", "lps", "toolchains", "node", options.NodeVersion)
	bin := filepath.Join(target, name, "bin")
	if options.GOOS == "windows" {
		bin = filepath.Join(target, name)
	}
	release, err := toolchainLock(options.Home, "node-"+options.NodeVersion)
	if err != nil {
		return err
	}
	defer release()
	if toolchainBinary(bin, "node") {
		if err := recordToolPath(options.Home, bin); err != nil {
			return err
		}
		if updatePath {
			os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
		return nil
	}
	if err := publishDirectory(target, func(staging string) error {
		if strings.HasSuffix(archiveName, ".zip") {
			return extractZip(data, staging)
		}
		return extractTarGz(data, staging)
	}); err != nil {
		return err
	}
	if err := recordToolPath(options.Home, bin); err != nil {
		return err
	}
	if updatePath {
		os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	return nil
}

func nodePlatform(goos, goarch string) (string, string, bool) {
	osName := map[string]string{"linux": "linux", "darwin": "darwin", "windows": "win"}[goos]
	arch := map[string]string{"amd64": "x64", "arm64": "arm64", "386": "x86"}[goarch]
	if osName == "" || arch == "" {
		return "", "", false
	}
	return osName, arch, true
}

// recordToolPath remembers a managed toolchain's bin directory for later
// invocations, without editing the user's shell profile.
func recordToolPath(home, bin string) error {
	root := filepath.Join(home, ".local", "share", "lps", "toolchains")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	release, err := oslock.AcquireBlocking(filepath.Join(root, ".paths.lock"))
	if err != nil {
		return err
	}
	defer release()
	path := filepath.Join(root, "paths.txt")
	existing, _ := os.ReadFile(path)
	for _, line := range strings.Split(string(existing), "\n") {
		if strings.TrimSpace(line) == bin {
			return nil
		}
	}
	data := strings.TrimRight(string(existing), "\n")
	if data != "" {
		data += "\n"
	}
	data += bin + "\n"
	return writeFileAtomic(path, []byte(data), 0o644)
}

func toolchainLock(home, name string) (func(), error) {
	dir := filepath.Join(home, ".local", "share", "lps", "toolchains", ".locks")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return oslock.AcquireBlocking(filepath.Join(dir, name+".lock"))
}

func toolchainBinary(bin, name string) bool {
	for _, candidate := range []string{name, name + ".exe"} {
		if info, err := os.Stat(filepath.Join(bin, candidate)); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".lps-*.tmp")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if err := temp.Chmod(perm); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// AddManagedPaths prepends the toolchains installed by LPS to PATH. It runs in
// the LPS process, so a new shell does not need a profile edit.
func AddManagedPaths() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return addManagedPaths(home)
}

func addManagedPaths(home string) error {
	root := filepath.Join(home, ".local", "share", "lps", "toolchains")
	data, err := os.ReadFile(filepath.Join(root, "paths.txt"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	current := filepath.SplitList(os.Getenv("PATH"))
	seen := map[string]bool{}
	for _, dir := range current {
		seen[dir] = true
	}
	prepend := []string{}
	for _, line := range strings.Split(string(data), "\n") {
		dir := strings.TrimSpace(line)
		if dir == "" || seen[dir] {
			continue
		}
		info, statErr := os.Stat(dir)
		if statErr != nil || !info.IsDir() {
			continue
		}
		prepend = append(prepend, dir)
		seen[dir] = true
	}
	if len(prepend) == 0 {
		return nil
	}
	os.Setenv("PATH", strings.Join(append(prepend, current...), string(os.PathListSeparator)))
	return nil
}

// publishDirectory extracts into a staging directory and swaps it into place
// only after a successful extraction, so a failed download never destroys a
// working toolchain.
func publishDirectory(target string, extract func(staging string) error) error {
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(parent, ".lps-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := extract(staging); err != nil {
		return err
	}
	backup := ""
	if _, err := os.Stat(target); err == nil {
		backup = fmt.Sprintf("%s.old-%d", target, time.Now().UnixNano())
		if err := os.Rename(target, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(staging, target); err != nil {
		if backup != "" {
			_ = os.Rename(backup, target)
		}
		return err
	}
	if backup != "" {
		_ = os.RemoveAll(backup)
	}
	return nil
}

// writeExecutableAtomic publishes a verified binary with a same-directory
// rename, so an interrupted write cannot leave a partial executable in place.
func writeExecutableAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".lps-*.tmp")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
