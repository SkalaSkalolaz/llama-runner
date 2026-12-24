//go:build windows

package app

import (
	"os/exec"
	"syscall"

	"github.com/SkalaSkalolaz/llama-runner/internal/proc"
)

// setProcAttr delegates to proc: process groups are a Unix concept, so the
// Windows implementation there is a no-op.
func setProcAttr(cmd *exec.Cmd) {
	proc.SetProcessGroup(cmd)
}

// signalChild delivers sig to cmd directly. Windows has no process groups,
// and os.Process.Signal implements only os.Kill as TerminateProcess; SIGINT
// and SIGTERM are ignored. The escalation ladder still ends in SIGKILL.
func signalChild(cmd *exec.Cmd, sig syscall.Signal) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Signal(sig)
}
