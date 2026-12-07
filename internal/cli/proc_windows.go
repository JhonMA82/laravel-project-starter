//go:build windows

package cli

import (
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

func setProcessGroup(command *exec.Cmd) {
	if command.SysProcAttr == nil {
		command.SysProcAttr = &syscall.SysProcAttr{}
	}
	command.SysProcAttr.CreationFlags |= windows.CREATE_NEW_PROCESS_GROUP
}

// terminateProcessGroup kills the whole tree. Windows does not deliver SIGINT
// to a native process group from Go, so the development runner uses taskkill
// with /T; the direct process is a last-resort fallback.
func terminateProcessGroup(command *exec.Cmd) {
	if command.Process == nil {
		return
	}
	pid := strconv.Itoa(command.Process.Pid)
	_ = exec.Command("taskkill", "/PID", pid, "/T", "/F").Run()
	time.Sleep(200 * time.Millisecond)
	_ = command.Process.Kill()
}
