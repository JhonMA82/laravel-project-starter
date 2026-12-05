package upstream

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// VerifyResult is one executed policy command.
type VerifyResult struct {
	Name       string   `json:"name"`
	Command    []string `json:"command"`
	ReturnCode int      `json:"returnCode"`
	Output     string   `json:"output"`
}

// Verify runs the policy commands matching group (empty means all).
func (r *Repository) Verify(group string, timeout time.Duration) []VerifyResult {
	results := []VerifyResult{}
	for _, entry := range r.Policies.Verify {
		if group != "" && entry.Group != group {
			continue
		}
		name := entry.Name
		if name == "" {
			name = "verify"
		}
		command := append([]string{}, entry.Command...)
		if len(command) == 0 {
			results = append(results, VerifyResult{Name: name, Command: command, ReturnCode: 1, Output: "empty command"})
			continue
		}
		if runtime.GOOS == "windows" && command[0] == "npm" {
			command[0] = "npm.cmd"
		}
		cwd := entry.Cwd
		if cwd == "" {
			cwd = "."
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		process := exec.CommandContext(ctx, command[0], command[1:]...)
		process.Dir = filepath.Join(r.Root, cwd)
		var output bytes.Buffer
		process.Stdout = &output
		process.Stderr = &output
		err := process.Run()
		result := VerifyResult{Name: name, Command: command, Output: tail(output.String(), 8000)}
		if ctx.Err() == context.DeadlineExceeded {
			result.ReturnCode = 124
			result.Output = fmt.Sprintf("timed out after %s\n%s", timeout, result.Output)
		} else if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				result.ReturnCode = exitError.ExitCode()
			} else {
				result.ReturnCode = 127
				result.Output = "command not found: " + command[0] + "\n" + result.Output
			}
		}
		cancel()
		results = append(results, result)
	}
	return results
}

func tail(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[len(value)-limit:]
}

// MarkdownReport renders a human report.
func MarkdownReport(states []SourceState, resolution *Resolution, verification []VerifyResult) string {
	var builder strings.Builder
	builder.WriteString("# Upstream report\n\n## Sources\n\n")
	builder.WriteString("| Source | Category | Kind | Locked | Current | Status |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, state := range states {
		fmt.Fprintf(&builder, "| %s | %s | %s | `%s` | `%s` | %s |\n",
			state.Source.ID, state.Source.Category, state.Source.Kind, orDash(state.Locked), orDash(state.Current), state.Status)
	}
	if resolution != nil {
		builder.WriteString("\n## Plan\n\n")
		groups := resolution.Plan.Grouped()
		for _, name := range []string{"safe", "preserve", "conflict", "blocked", "manual", "reference", "own", "generated"} {
			fmt.Fprintf(&builder, "### %s (%d)\n\n", name, len(groups[name]))
			if len(groups[name]) == 0 {
				builder.WriteString("_None._\n\n")
				continue
			}
			builder.WriteString("| Source | Status | Local path | Reason |\n| --- | --- | --- | --- |\n")
			for _, item := range groups[name] {
				fmt.Fprintf(&builder, "| %s | %s | `%s` | %s |\n", item.Source, item.Status, orDash(item.Local), item.Reason)
			}
			builder.WriteString("\n")
		}
	}
	if verification != nil {
		builder.WriteString("## Verification\n\n| Check | Result |\n| --- | --- |\n")
		for _, result := range verification {
			outcome := "pass"
			if result.ReturnCode != 0 {
				outcome = fmt.Sprintf("fail (%d)", result.ReturnCode)
			}
			fmt.Fprintf(&builder, "| %s | %s |\n", result.Name, outcome)
		}
		builder.WriteString("\n")
	}
	return builder.String()
}

func orDash(value string) string {
	if value == "" {
		return "—"
	}
	return value
}

// WriteReport writes a report atomically.
func WriteReport(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, []byte(content), 0o644); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
