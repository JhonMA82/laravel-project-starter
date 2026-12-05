package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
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
			return runDev(target, port, noBrowser, timeout)
		},
	}
	cmd.Flags().StringVar(&target, "target", ".", "generated application directory")
	cmd.Flags().IntVar(&port, "port", 8000, "HTTP port")
	cmd.Flags().BoolVar(&noBrowser, "no-browser", false, "do not open the browser")
	cmd.Flags().DurationVar(&timeout, "timeout", 90*time.Second, "readiness timeout")
	return cmd
}

// runDev starts the generated application, waits for its real health check and
// only then opens the browser. It owns only the process group it starts.
func runDev(target string, port int, noBrowser bool, timeout time.Duration) error {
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
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	command := exec.CommandContext(ctx, "npm", "run", "dev")
	command.Dir = dir
	command.Env = append(os.Environ(), "PORT="+strconv.Itoa(port), "APP_URL=http://127.0.0.1:"+strconv.Itoa(port), "LARAVEL_BYPASS_ENV_CHECK=1")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin
	setProcessGroup(command)
	if err := command.Start(); err != nil {
		return exit(exitFailure, fmt.Errorf("start npm run dev: %w", err))
	}
	ready := waitForHealth(ctx, port, timeout)
	if ready {
		fmt.Printf("\nApplication ready at http://127.0.0.1:%d\n", port)
		if !noBrowser {
			openBrowser(fmt.Sprintf("http://127.0.0.1:%d", port))
		}
	} else if ctx.Err() == nil {
		fmt.Println("warning: the application did not answer /up before the timeout; the browser was not opened")
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case <-stop:
		cancel()
		terminateProcessGroup(command)
		_ = command.Wait()
	case <-ctx.Done():
		terminateProcessGroup(command)
		_ = command.Wait()
	}
	return nil
}

func waitForHealth(ctx context.Context, port int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	url := fmt.Sprintf("http://127.0.0.1:%d/up", port)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return false
		default:
		}
		response, err := client.Get(url)
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode >= 200 && response.StatusCode < 400 {
				return true
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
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

func openBrowser(url string) {
	var command *exec.Cmd
	switch {
	case fileExists("/usr/bin/xdg-open"):
		command = exec.Command("xdg-open", url)
	case fileExists("/usr/bin/open"):
		command = exec.Command("open", url)
	default:
		fmt.Printf("open %s in your browser\n", url)
		return
	}
	if err := command.Start(); err != nil {
		fmt.Printf("open %s in your browser\n", url)
	}
}
