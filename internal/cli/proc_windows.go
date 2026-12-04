//go:build windows

package cli

import "os/exec"

func setProcessGroup(command *exec.Cmd) {}

func terminateProcessGroup(command *exec.Cmd) {
	if command.Process != nil {
		_ = command.Process.Kill()
	}
}
