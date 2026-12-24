//go:build !windows

package proc

import (
	"os/exec"
	"syscall"
)

// SetProcessGroup puts the child in its own process group so a timeout can
// take its own children down with it. Used for headless agent steps; the
// interactive TUI must NOT get a group (SIGTTIN, see app.shutdown).
func SetProcessGroup(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// KillProcessGroup kills the whole group when the child was started with
// SetProcessGroup, and the process itself otherwise.
func KillProcessGroup(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if cmd.SysProcAttr != nil && cmd.SysProcAttr.Setpgid {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		return
	}
	_ = cmd.Process.Kill()
}
