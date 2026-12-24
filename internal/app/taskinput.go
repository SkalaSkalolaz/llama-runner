package app

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

const taskInputCap = 1 << 20 // 1 MiB

// resolveTaskInput turns -task/-task-file into the literal task text the
// planner sees. A -task value that names an existing regular file is read
// as a file; "-" reads stdin; anything else stays literal (backward compat).
func resolveTaskInput(cfg *config.Config, home string, stdin io.Reader, stdout, stderr io.Writer) int {
	path, fromFile := "", false
	switch {
	case cfg.TaskFile != "":
		path, fromFile = config.ExpandHome(cfg.TaskFile, home), true
	case cfg.Task == "-":
		data, err := io.ReadAll(io.LimitReader(stdin, taskInputCap+1))
		if err != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrTaskFileRead, "-", err))
			return 2
		}
		return finishTask(cfg, data, "-", false, stdout, stderr)
	case looksLikeTaskPath(cfg.Task):
		p := config.ExpandHome(cfg.Task, home)
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			path, fromFile = p, true
		}
	}
	if !fromFile {
		return 0
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrTaskFileRead, path, err))
		return 2
	}
	return finishTask(cfg, data, path, cfg.Verbose, stdout, stderr)
}

func finishTask(cfg *config.Config, data []byte, path string, verbose bool, stdout, stderr io.Writer) int {
	if len(data) > taskInputCap {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrTaskFileBig, path))
		return 2
	}
	if bytes.IndexByte(data[:min(512, len(data))], 0) >= 0 {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrTaskFileRead, path, "binary content"))
		return 2
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrTaskFileEmpty, path))
		return 2
	}
	cfg.Task, cfg.TaskFile = text, path
	if verbose {
		fmt.Fprint(stdout, i18n.TF(i18n.MsgTaskFromFile, path, len(data)))
	}
	return 0
}

func looksLikeTaskPath(s string) bool {
	return s != "" && len(s) < 4096 && !strings.ContainsAny(s, "\n\r")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
