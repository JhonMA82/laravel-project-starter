package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

func newDevCommand() *cobra.Command {
	var (
		target    string
		port      int
		noBrowser bool
		timeout   time.Duration
	)
	cmd := &cobra.Command{
		Use:   "dev",
		Short: "Start a generated application and open it when ready",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDev(cmd.Context(), target, port, noBrowser, timeout)
		},
	}
	cmd.Flags().StringVar(&target, "target", ".", "generated application directory")
	cmd.Flags().IntVar(&port, "port", 8000, "HTTP port")
	cmd.Flags().BoolVar(&noBrowser, "no-browser", false, "do not open the browser")
	cmd.Flags().DurationVar(&timeout, "timeout", 3*time.Minute, "readiness timeout")
	return cmd
}

// runDev starts the generated application, waits for its real health check and
// only then opens the browser. It owns only the process group it starts.
func runDev(parent context.Context, target string, port int, noBrowser bool, timeout time.Duration) error {
	if target == "" {
		target = "."
	}
	dir, _, err := readTarget(target)
	if err != nil {
		return err
	}
	if !fileExists(filepath.Join(dir, ".env")) {
		return exit(exitFailure, errors.New(".env is missing; run lps setup --target "+dir))
	}
	if fileExists(filepath.Join(dir, "package.json")) && !fileExists(filepath.Join(dir, "node_modules", ".bin", "concurrently")) {
		return exit(exitFailure, fmt.Errorf("frontend dependencies are missing in %s; run `lps setup --target %s` or `npm ci` in that directory before `lps dev`", dir, dir))
	}
	if port == 0 {
		port = 8000
	}
	if !portFree(port) {
		next, err := nextFreePort(port)
		if err != nil {
			return exit(exitFailure, fmt.Errorf("port %d is busy and no alternative is available", port))
		}
		fmt.Printf("port %d is busy; using %d\n", port, next)
		port = next
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	// Windows cannot deliver SIGINT to a native process tree. Automation can
	// request the same graceful path by creating this file; LPS owns the
	// shutdown of the process group it started.
	stopFile := filepath.Join(dir, ".lps", "dev.stop")
	_ = os.MkdirAll(filepath.Dir(stopFile), 0o755)
	_ = os.Remove(stopFile)
	defer os.Remove(stopFile)
	command := exec.CommandContext(ctx, "npm", "run", "dev")
	command.Dir = dir
	// Both frameworks listen on SERVER_PORT; PORT only matters on Laravel
	// Cloud. Pin the host too, so the readiness URL and the listener agree.
	command.Env = append(os.Environ(),
		"PORT="+strconv.Itoa(port),
		"SERVER_PORT="+strconv.Itoa(port),
		"SERVER_HOST=127.0.0.1",
		"APP_URL=http://127.0.0.1:"+strconv.Itoa(port),
		"LARAVEL_BYPASS_ENV_CHECK=1")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin
	setProcessGroup(command)
	if err := command.Start(); err != nil {
		return exit(exitFailure, fmt.Errorf("start npm run dev: %w", err))
	}
	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()

	ready := false
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for !ready {
		select {
		case err := <-exited:
			return exit(exitFailure, fmt.Errorf("the development server exited before becoming ready: %w", err))
		case <-ctx.Done():
			terminateProcessGroup(command)
			_ = waitExit(exited, 10*time.Second)
			return exit(exitFailure, errors.New("startup cancelled before the application became ready"))
		case <-ticker.C:
			if fileExists(stopFile) {
				terminateProcessGroup(command)
				_ = waitExit(exited, 10*time.Second)
				return exit(exitFailure, errors.New("startup cancelled before the application became ready"))
			}
		default:
		}
		if time.Now().After(deadline) {
			break
		}
		if health(ctx, port) {
			ready = true
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if ready {
		fmt.Printf("\nApplication ready at http://127.0.0.1:%d\n", port)
		if !noBrowser {
			if err := openApplication(fmt.Sprintf("http://127.0.0.1:%d", port)); err != nil {
				fmt.Printf("could not open the browser: %v\nOpen http://127.0.0.1:%d manually.\n", err, port)
			}
		}
	} else {
		cancel()
		terminateProcessGroup(command)
		if !waitExit(exited, 10*time.Second) {
			return exit(exitFailure, fmt.Errorf("the application did not answer the health check within %s, and the development server did not stop", timeout))
		}
		return exit(exitFailure, fmt.Errorf("the application did not answer the health check within %s; the development server was stopped", timeout))
	}
	for {
		select {
		case <-ctx.Done():
			// An intentional stop after readiness is a successful shutdown.
			terminateProcessGroup(command)
			if !waitExit(exited, 10*time.Second) {
				return exit(exitFailure, errors.New("the development server did not stop"))
			}
			return nil
		case <-exited:
			return exit(exitFailure, fmt.Errorf("the development server stopped unexpectedly"))
		case <-ticker.C:
			if fileExists(stopFile) {
				terminateProcessGroup(command)
				if !waitExit(exited, 10*time.Second) {
					return exit(exitFailure, errors.New("the development server did not stop"))
				}
				return nil
			}
		}
	}
}

func health(ctx context.Context, port int) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/up", port), nil)
	if err != nil {
		return false
	}
	response, err := client.Do(request)
	if err != nil {
		return false
	}
	defer response.Body.Close()
	return response.StatusCode >= 200 && response.StatusCode < 400
}

func portFree(port int) bool {
	listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		return false
	}
	_ = listener.Close()
	return true
}

func nextFreePort(start int) (int, error) {
	for port := start + 1; port < start+50; port++ {
		if portFree(port) {
			return port, nil
		}
	}
	return 0, errors.New("no free port")
}

// openApplication is swapped by tests to observe when the launcher runs.
var openApplication = openBrowser

func openBrowser(url string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		command = exec.Command("open", url)
	default:
		path, err := exec.LookPath("xdg-open")
		if err != nil {
			return fmt.Errorf("xdg-open is not installed")
		}
		command = exec.Command(path, url)
	}
	if err := command.Start(); err != nil {
		return err
	}
	return command.Wait()
}

// waitExit bounds process cleanup so a wedged child never hangs the CLI.
func waitExit(exited <-chan error, timeout time.Duration) bool {
	select {
	case <-exited:
		return true
	case <-time.After(timeout):
		return false
	}
}
