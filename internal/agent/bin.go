package agent

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/SkalaSkalolaz/llama-runner/internal/runner"
)

// binSearchDirs lists install locations that a non-login shell — or any
// process started from an IDE/desktop session — often has no PATH entry for.
// Agent installers append PATH to a shell rc file, so the session that ran the
// installer (and every child of it) still cannot see the binary.
func binSearchDirs(home string) []string {
	return []string{
		filepath.Join(home, ".opencode", "bin"),
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".bun", "bin"),
		filepath.Join(home, ".npm-global", "bin"),
	}
}

func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true // permission bits are meaningless there
	}
	return fi.Mode().Perm()&0o111 != 0
}

// ResolveBinary turns the configured agent binary into an absolute executable
// path: expand ~, take an absolute path as-is, then PATH, then the well-known
// install directories. Both the interactive launch and the headless step go
// through here, so doctor and the real run can no longer disagree.
func ResolveBinary(name, home string, r runner.CommandRunner) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", i18n.Errorv(i18n.MsgErrAgentBinEmpty)
	}
	cand := config.ExpandHome(name, home)
	if filepath.IsAbs(cand) {
		if isExecutable(cand) {
			return cand, nil
		}
		return "", i18n.Errorv(i18n.MsgAgentNotFound, name, cand)
	}
	if p, err := r.LookPath(cand); err == nil && p != "" {
		return p, nil
	}
	dirs := binSearchDirs(home)
	for _, dir := range dirs {
		if p := filepath.Join(dir, cand); isExecutable(p) {
			return p, nil
		}
	}
	return "", i18n.Errorv(i18n.MsgAgentNotFound, name, strings.Join(dirs, ", "))
}
