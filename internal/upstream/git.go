package upstream

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// GitError is an actionable git failure.
type GitError struct{ Message string }

func (e *GitError) Error() string { return e.Message }

func gitError(format string, args ...any) error {
	return &GitError{Message: fmt.Sprintf(format, args...)}
}

func runGit(timeout time.Duration, args ...string) ([]byte, []byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	command := exec.CommandContext(ctx, "git", args...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return stdout.Bytes(), stderr.Bytes(), gitError("git command timed out after %s: %s", timeout, strings.Join(args, " "))
	}
	if err != nil {
		if _, ok := err.(*exec.Error); ok {
			return nil, nil, gitError("git is not installed; install Git and retry")
		}
	}
	return stdout.Bytes(), stderr.Bytes(), err
}

func okGit(timeout time.Duration, args ...string) ([]byte, error) {
	stdout, stderr, err := runGit(timeout, args...)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail == "" {
			detail = strings.TrimSpace(string(stdout))
		}
		if detail == "" {
			detail = err.Error()
		}
		return nil, gitError("git %s failed: %s", strings.Join(args, " "), detail)
	}
	return stdout, nil
}

// LsRemote returns the remote commit advertised for a branch or tag.
func LsRemote(repo, ref, track string, timeout time.Duration) (string, error) {
	prefix := "refs/heads/"
	if track == "tag" {
		prefix = "refs/tags/"
	}
	stdout, stderr, err := runGit(timeout, "ls-remote", repo, prefix+ref)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail == "" {
			detail = "network error"
		}
		return "", gitError("cannot reach %s (%s)", repo, detail)
	}
	for _, line := range strings.Split(string(stdout), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == prefix+ref {
			return fields[0], nil
		}
	}
	return "", gitError("%s does not advertise %s", repo, prefix+ref)
}

// GitCache is a bare repository per source, fetched on demand.
type GitCache struct {
	Source    Source
	Directory string
}

// NewCache returns the cache for one source under the repository's cache dir.
func NewCache(root string, source Source) *GitCache {
	return &GitCache{Source: source, Directory: filepath.Join(root, ".starter-cache", "upstream", source.ID+".git")}
}

func (c *GitCache) ensureRepo() error {
	if info, err := os.Stat(c.Directory); err == nil && info.IsDir() {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.Directory), 0o755); err != nil {
		return err
	}
	if _, err := okGit(60*time.Second, "init", "--bare", "--quiet", c.Directory); err != nil {
		return err
	}
	_, err := okGit(60*time.Second, "-C", c.Directory, "remote", "add", "origin", c.Source.Repo)
	return err
}

// HasCommit reports whether the cache already contains a commit.
func (c *GitCache) HasCommit(commit string) bool {
	if commit == "" {
		return false
	}
	if info, err := os.Stat(c.Directory); err != nil || !info.IsDir() {
		return false
	}
	_, _, err := runGit(30*time.Second, "-C", c.Directory, "cat-file", "-e", commit+"^{commit}")
	return err == nil
}

func (c *GitCache) fetch(candidate string, timeout time.Duration) {
	_, _, _ = runGit(timeout, "-C", c.Directory, "fetch", "--depth=1", "--no-tags", "origin", candidate)
}

// EnsureCommit fetches a commit, trying the tracked ref and finally full history.
func (c *GitCache) EnsureCommit(commit string) error {
	if commit == "" {
		return gitError("source %s has no resolved commit", c.Source.ID)
	}
	if c.HasCommit(commit) {
		return nil
	}
	if err := c.ensureRepo(); err != nil {
		return err
	}
	attempts := []string{commit}
	for _, candidate := range []string{c.Source.Fetch, c.Source.Ref} {
		if candidate != "" && candidate != attempts[len(attempts)-1] {
			attempts = append(attempts, candidate)
		}
	}
	for _, candidate := range attempts {
		c.fetch(candidate, 180*time.Second)
		if c.HasCommit(commit) {
			return nil
		}
	}
	fetchRef := c.Source.Fetch
	if fetchRef == "" {
		fetchRef = c.Source.Ref
	}
	_, _, _ = runGit(600*time.Second, "-C", c.Directory, "fetch", "--unshallow", "--no-tags", "origin", fetchRef)
	if c.HasCommit(commit) {
		return nil
	}
	_, _, _ = runGit(600*time.Second, "-C", c.Directory, "fetch", "--no-tags", "origin", fetchRef)
	if c.HasCommit(commit) {
		return nil
	}
	return gitError("source %s: commit %s is not reachable from %s (%s)", c.Source.ID, commit, c.Source.Repo, fetchRef)
}

func (c *GitCache) treeType(commit, path string) string {
	if err := c.EnsureCommit(commit); err != nil {
		return ""
	}
	stdout, _, err := runGit(60*time.Second, "-C", c.Directory, "cat-file", "-t", commit+":"+path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(stdout))
}

// ListFiles lists blobs at an immutable commit under a file or tree path.
func (c *GitCache) ListFiles(commit, path string) ([]string, error) {
	kind := c.treeType(commit, path)
	if kind == "" {
		return nil, nil
	}
	if kind == "blob" {
		return []string{path}, nil
	}
	if kind != "tree" {
		return nil, nil
	}
	stdout, err := okGit(120*time.Second, "-C", c.Directory, "ls-tree", "-r", "-z", "--full-tree", commit, "--", path)
	if err != nil {
		return nil, err
	}
	files := []string{}
	for _, record := range bytes.Split(stdout, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		meta, name, found := bytes.Cut(record, []byte{'\t'})
		if !found {
			continue
		}
		fields := bytes.Fields(meta)
		if len(fields) >= 3 && string(fields[1]) == "blob" {
			files = append(files, string(name))
		}
	}
	return files, nil
}

// ReadFiles reads blobs in one `git cat-file --batch` call. Bytes are never decoded.
func (c *GitCache) ReadFiles(commit string, paths []string) (map[string][]byte, error) {
	unique := map[string]bool{}
	ordered := []string{}
	for _, path := range paths {
		if !unique[path] {
			unique[path] = true
			ordered = append(ordered, path)
		}
	}
	if len(ordered) == 0 {
		return map[string][]byte{}, nil
	}
	if err := c.EnsureCommit(commit); err != nil {
		return nil, err
	}
	var request bytes.Buffer
	for _, path := range ordered {
		request.WriteString(commit + ":" + path + "\n")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "git", "-C", c.Directory, "cat-file", "--batch")
	command.Stdin = &request
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return nil, gitError("git cat-file failed for %s: %s", c.Source.ID, strings.TrimSpace(stderr.String()))
	}
	return parseBatch(stdout.Bytes(), ordered)
}

func parseBatch(output []byte, requested []string) (map[string][]byte, error) {
	files := map[string][]byte{}
	index := 0
	for _, path := range requested {
		end := bytes.IndexByte(output[index:], '\n')
		if end == -1 {
			return nil, gitError("truncated git cat-file output")
		}
		header := bytes.Fields(output[index : index+end])
		index += end + 1
		if len(header) == 0 || string(header[0]) == "missing" {
			return nil, gitError("git object missing for %s", path)
		}
		if len(header) < 3 || string(header[1]) != "blob" {
			return nil, gitError("unexpected git object for %s", path)
		}
		size, err := strconv.Atoi(string(header[2]))
		if err != nil || index+size > len(output) {
			return nil, gitError("invalid git object size for %s", path)
		}
		files[path] = output[index : index+size]
		index += size + 1
	}
	return files, nil
}
