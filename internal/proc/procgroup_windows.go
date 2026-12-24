//go:build windows

package proc

import "os/exec"

// SetProcessGroup is a no-op on Windows: process groups are a Unix concept.
func SetProcessGroup(cmd *exec.Cmd) {}

// KillProcessGroup terminates the process itself.
func KillProcessGroup(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}
