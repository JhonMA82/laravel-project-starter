package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
)

// Envelope is the stable machine-readable result of every command.
type Envelope struct {
	Status      string         `json:"status"`
	Command     string         `json:"command"`
	Version     string         `json:"version,omitempty"`
	Plan        any            `json:"plan,omitempty"`
	Result      any            `json:"result,omitempty"`
	Diagnostics any            `json:"diagnostics,omitempty"`
	Warnings    []string       `json:"warnings,omitempty"`
	Error       *EnvelopeError `json:"error,omitempty"`
}

// EnvelopeError carries a stable code and an actionable hint.
type EnvelopeError struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Hint    string   `json:"hint,omitempty"`
	Details []string `json:"details,omitempty"`
}

// ExitError maps a failure to a process exit code.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string { return e.Err.Error() }
func (e *ExitError) Unwrap() error { return e.Err }

func exit(code int, err error) error {
	return &ExitError{Code: code, Err: err}
}

const (
	exitOK          = 0
	exitFailure     = 1
	exitUsage       = 2
	exitUnsupported = 3
	exitVerify      = 4
)

// jsonMode and nonInteractiveMode are set by the root command's persistent
// flags. Commands read them instead of opening a prompt.
var (
	jsonMode           bool
	nonInteractiveMode bool
)

func emit(command string, payload any) {
	if jsonMode {
		envelope := Envelope{Status: "ok", Command: command}
		switch value := payload.(type) {
		case Envelope:
			envelope = value
			envelope.Command = command
			envelope.Status = "ok"
		case *catalog.Error:
			envelope.Status = "error"
			envelope.Error = &EnvelopeError{Code: value.Code, Message: value.Message, Hint: value.Hint, Details: value.Details}
		default:
			envelope.Result = value
		}
		writeJSON(envelope)
		return
	}
}

func emitError(command string, err error) {
	if jsonMode {
		envelope := Envelope{Status: "error", Command: command}
		var catalogErr *catalog.Error
		if errors.As(err, &catalogErr) {
			envelope.Error = &EnvelopeError{Code: catalogErr.Code, Message: catalogErr.Message, Hint: catalogErr.Hint, Details: catalogErr.Details}
		} else {
			envelope.Error = &EnvelopeError{Code: "failed", Message: err.Error()}
		}
		writeJSON(envelope)
		return
	}
	fmt.Fprintln(os.Stderr, "error:", err)
}

func writeJSON(value any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
}

func human(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format, args...)
}

// detailWriter lets commands keep stdout clean in JSON mode.
func detailWriter() io.Writer {
	if jsonMode {
		return io.Discard
	}
	return os.Stdout
}
