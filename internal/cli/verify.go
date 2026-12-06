package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

func newVerifyCommand() *cobra.Command {
	var target string
	var fast bool
	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Run the backend and frontend checks of a generated application",
		RunE: func(cmd *cobra.Command, args []string) error {
			if target == "" {
				target = "."
			}
			dir, manifest, err := readTarget(target)
			if err != nil {
				return err
			}
			commands := verifyCommands(manifest.Backend, fast)
			results := []map[string]any{}
			failed := false
			for _, args := range commands {
				fmt.Printf("$ %s\n", strings.Join(args, " "))
				output, err := runCapture(dir, args[0], args[1:]...)
				status := "ok"
				if err != nil {
					status = "failed"
					failed = true
				}
				results = append(results, map[string]any{
					"command": strings.Join(args, " "),
					"status":  status,
					"output":  tail(output, 4000),
				})
				if err != nil && !jsonMode {
					if detail := strings.TrimSpace(tail(output, 8000)); detail != "" {
						fmt.Fprintln(os.Stderr, detail)
					}
				}
				if err != nil && !fast {
					break
				}
			}
			emit("lps verify", map[string]any{"target": dir, "results": results, "ok": !failed})
			if failed {
				return exit(exitVerify, fmt.Errorf("verification failed"))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", ".", "generated application directory")
	cmd.Flags().BoolVar(&fast, "fast", false, "run only the fast checks")
	return cmd
}

func verifyCommands(backend string, fast bool) [][]string {
	commands := [][]string{}
	if backend == "laravel-go" {
		commands = append(commands, []string{"go", "build", "./..."})
		commands = append(commands, []string{"go", "vet", "./..."})
		if !fast {
			commands = append(commands, []string{"go", "test", "./..."})
		}
	} else {
		commands = append(commands, []string{"cargo", "fmt", "--check"})
		commands = append(commands, []string{"cargo", "clippy", "--locked", "--all-targets", "--", "-D", "warnings"})
		commands = append(commands, []string{"cargo", "test", "--locked"})
	}
	commands = append(commands, []string{"npm", "run", "types:check"})
	if !fast {
		commands = append(commands, []string{"npm", "run", "build"})
	}
	return commands
}

func runCapture(dir, name string, args ...string) (string, error) {
	command := exec.Command(name, args...)
	command.Dir = dir
	command.Env = os.Environ()
	output, err := command.CombinedOutput()
	return string(output), err
}

func tail(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[len(value)-limit:]
}
