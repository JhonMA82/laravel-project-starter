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
		report.Checks = append(report.Checks, inspect(requirement))
	}
	report.OK = true
	for _, check := range report.Checks {
		if check.Required && !check.OK {
			report.OK = false
		}
	}
	return report
}

func inspect(requirement Requirement) Check {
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
	DryRun         bool
	Consent        func(Requirement) bool
	Home           string
	GOOS           string
	GOARCH         string
	GoVersion      string
	RustVersion    string
	GoMetaURL      string
	GoDownloadBase string
	RustBase       string
	Downloader     Downloader
	Runner         Runner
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
	actions := []Action{}
	for _, requirement := range plan.Requirements {
		check := inspect(requirement)
		if check.OK {
			continue
		}
		action := Action{Tool: requirement.Tool, Detail: "left unchanged"}
		switch requirement.Installer {
		case "go", "rustup":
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
				actions = append(actions, action)
				continue
			}
			var err error
			if requirement.Installer == "go" {
				err = InstallGo(ctx, options, requirement.Tool == "go")
			} else {
				err = InstallRust(ctx, options, requirement.Tool)
			}
			action.OK = err == nil
			if err != nil {
				action.Detail = err.Error()
			} else {
				action.Detail = "installed"
			}
		case "node", "docker":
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
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	if strings.HasSuffix(archiveName, ".zip") {
		if err := extractZip(data, target); err != nil {
			return err
		}
	} else if err := extractTarGz(data, target); err != nil {
		return err
	}
	if updatePath {
		bin := filepath.Join(target, "go", "bin")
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

// InstallRust installs Rustup after verifying its published SHA256 and then
// installs the pinned toolchain and components into the user's home.
func InstallRust(ctx context.Context, options FixOptions, component string) error {
	if options.Downloader == nil {
		options.Downloader = HTTPDownloader{}
	}
	if options.Runner == nil {
		options.Runner = ExecRunner{}
	}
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
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	installer := filepath.Join(directory, name)
	if err := os.WriteFile(installer, data, 0o755); err != nil {
		return err
	}
	cargoHome := filepath.Join(options.Home, ".cargo")
	rustupHome := filepath.Join(options.Home, ".rustup")
	env := []string{"CARGO_HOME=" + cargoHome, "RUSTUP_HOME=" + rustupHome}
	if err := options.Runner.Run(ctx, env, installer, "-y", "--profile", "minimal", "--default-toolchain", options.RustVersion, "--component", "rustfmt", "--component", "clippy"); err != nil {
		return fmt.Errorf("rustup-init: %w", err)
	}
	os.Setenv("PATH", filepath.Join(cargoHome, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	_ = component
	return nil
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
