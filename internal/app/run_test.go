package app

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// testVersion is the version string injected into Run by tests: Run receives
// it as data (the executable owns the real value), so assertions never depend
// on a package-level global.
const testVersion = "1.5.3-test"

func TestRun_Version(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var out, errb bytes.Buffer
	code := Run([]string{"-version"}, &out, &errb, fakeRunner{}, testVersion)
	if code != 0 {
		t.Errorf("code = %d", code)
	}
	if strings.TrimSpace(out.String()) != testVersion {
		t.Errorf("out = %q, want %q", out.String(), testVersion)
	}
}

type presetCapturingRunner struct{ preset *[]byte }

func (r presetCapturingRunner) Command(name string, args ...string) *exec.Cmd {
	for i, a := range args {
		if a == "--models-preset" && i+1 < len(args) {
			*r.preset, _ = os.ReadFile(args[i+1])
		}
	}
	return exec.Command("sh", "-c", "exit 0")
}
func (r presetCapturingRunner) LookPath(file string) (string, error) { return file, nil }

func TestRun_CLIModelImplicitProfileReachesPreset(t *testing.T) {
	home := serverHomeWithConfig(t, `{"profiles": {"coder": {"alias": "coder"}}}`)
	var out, errb bytes.Buffer
	var preset []byte
	code := Run([]string{"-config", filepath.Join(home, "config.json"), "-server",
		"-model", "~/GGUF/gpt-oss-20b-Q5_K_M.gguf"},
		&out, &errb, presetCapturingRunner{preset: &preset}, "1.5.3-test")
	if code != 0 {
		t.Fatalf("Run = %d (stderr=%s)", code, errb.String())
	}
	if !strings.Contains(string(preset), "[gpt-oss-20b-Q5_K_M]") {
		t.Errorf("implicit -model profile missing from preset:\n%s", preset)
	}
}

// TestRun_RouterMode_ModelsDirPrecedence covers defect D8: in router mode a
// user-supplied -models-dir must take precedence over the generated preset.
// With -models-dir the launched command carries --models-dir and NOT
// --models-preset (and no temp preset file is created); without it the preset
// path is used and --models-dir is absent.
func TestRun_RouterMode_ModelsDirPrecedence(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	// A root model lets every profile (including the implicit root entry)
	// resolve a model path, so routerpreset.Generate succeeds in the
	// no-ModelsDir case below.
	const cfgJSON = `{"model": "~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf", "profiles": {"coder": {"alias": "qwen3.8-coder"}}}`

	// --- with -models-dir: --models-dir present, --models-preset absent ---
	home := serverHomeWithConfig(t, cfgJSON)
	modelsDir := filepath.Join(home, "models")
	if err := os.MkdirAll(modelsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	log := &argLog{}
	code := Run([]string{"-config", filepath.Join(home, "config.json"), "-server",
		"-models-dir", modelsDir},
		&out, &errb, recordingRunner{log: log}, testVersion)
	if code != 0 {
		t.Fatalf("Run = %d, want 0 (stderr=%s)", code, errb.String())
	}
	if len(log.commands) == 0 {
		t.Fatalf("no llama-server command recorded (stderr=%s)", errb.String())
	}
	joined := strings.Join(log.commands[0], " ")
	if !strings.Contains(joined, "--models-dir "+modelsDir) {
		t.Errorf("--models-dir %q missing from: %s", modelsDir, joined)
	}
	if strings.Contains(joined, "--models-preset") {
		t.Errorf("--models-preset must NOT be present when -models-dir is set: %s", joined)
	}

	// --- without -models-dir: --models-preset present, --models-dir absent ---
	home2 := serverHomeWithConfig(t, cfgJSON)
	var out2, errb2 bytes.Buffer
	log2 := &argLog{}
	code2 := Run([]string{"-config", filepath.Join(home2, "config.json"), "-server"},
		&out2, &errb2, recordingRunner{log: log2}, testVersion)
	if code2 != 0 {
		t.Fatalf("Run = %d, want 0 (stderr=%s)", code2, errb2.String())
	}
	if len(log2.commands) == 0 {
		t.Fatalf("no llama-server command recorded (stderr=%s)", errb2.String())
	}
	joined2 := strings.Join(log2.commands[0], " ")
	if !strings.Contains(joined2, "--models-preset") {
		t.Errorf("--models-preset missing from: %s", joined2)
	}
	if strings.Contains(joined2, "--models-dir") {
		t.Errorf("--models-dir must NOT be present without -models-dir: %s", joined2)
	}
}

// TestRun_RouterMode_ModelsDirMissing covers the validation path: a
// -models-dir that does not name an existing directory fails with code 2 and a
// localized message, before any process is launched.
func TestRun_RouterMode_ModelsDirMissing(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	home := serverHomeWithConfig(t,
		`{"model": "~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf", "profiles": {"coder": {"alias": "qwen3.8-coder"}}}`)
	missing := filepath.Join(home, "no-such-dir")
	var out, errb bytes.Buffer
	log := &argLog{}
	code := Run([]string{"-config", filepath.Join(home, "config.json"), "-server",
		"-models-dir", missing},
		&out, &errb, recordingRunner{log: log}, testVersion)
	if code != 2 {
		t.Errorf("Run = %d, want 2 (stderr=%s)", code, errb.String())
	}
	if !strings.Contains(errb.String(), "каталог моделей") {
		t.Errorf("expected localized models-dir error, stderr=%q", errb.String())
	}
	if len(log.commands) != 0 {
		t.Errorf("no process must be launched for an invalid -models-dir, got %v", log.commands)
	}
}

func TestRun_Help(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var out, errb bytes.Buffer
	code := Run([]string{"-h"}, &out, &errb, fakeRunner{}, testVersion)
	if code != 0 {
		t.Errorf("code = %d", code)
	}
	if !strings.Contains(errb.String(), "llama-runner") {
		t.Errorf("usage not printed to stderr: %q", errb.String())
	}
}

func TestRun_BadPort(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LC_ALL", "ru_RU.UTF-8") // сообщение об ошибке локализовано
	var out, errb bytes.Buffer
	code := Run([]string{"-port", "abc"}, &out, &errb, fakeRunner{}, testVersion)
	if code != 2 {
		t.Errorf("code = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "некорректный -port") {
		t.Errorf("err = %q", errb.String())
	}
}

func TestRun_UpdateFlag_PassesThrough(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	runner := fakeRunner{}
	var out, errb bytes.Buffer
	code := Run([]string{"-update", "-llama-src", dir}, &out, &errb, runner, testVersion)
	if code != 0 {
		t.Errorf("code = %d, stderr = %q", code, errb.String())
	}
	if !strings.Contains(out.String(), "успешно обновлён") {
		t.Errorf("out = %q", out.String())
	}
}

func TestRun_VerboseDoesNotLeakKey(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	// Проверяем два этапа: (a) -key виден только в cfg, (b) в -v-выводе
	// при валидации/запуске до старта процессов ключа нет.
	//
	// Полный Run() без модели не запустится — поэтому проверяем именно
	// валидацию: с -openai без ключа и с ключом из env ошибки разные,
	// но сам ключ в выводе не появляется ни в одном случае.

	var out, errb bytes.Buffer

	// -openai есть, -key нет, env нет → ошибка про отсутствующий ключ
	Run([]string{"-openai", "https://api.example.com/v1",
		"-model-openai", "m"}, &out, &errb, fakeRunner{}, testVersion)
	if strings.Contains(out.String(), "секрет") || strings.Contains(errb.String(), "секрет") {
		t.Errorf("секрет просочился в вывод")
	}

	// -key задан — тоже не должен попасть в вывод
	out.Reset()
	errb.Reset()
	Run([]string{"-openai", "https://api.example.com/v1", "-key", "sk-very-secret-123",
		"-model-openai", "m"}, &out, &errb, fakeRunner{}, testVersion)
	if strings.Contains(out.String(), "sk-very-secret-123") ||
		strings.Contains(errb.String(), "sk-very-secret-123") {
		t.Errorf("ключ просочился в stdout/stderr: out=%q err=%q", out.String(), errb.String())
	}
}

func TestRun_ModelAliasAddedToCatalog(t *testing.T) {
	// -model X.gguf where X is not a declared profile must still be
	// switch-to-able (Custom 1 = switch-to:X). Otherwise the user could
	// swap away and be unable to swap back.
	home := serverHomeWithConfig(t, `{"profiles": {"coder": {"alias": "coder"}}}`)

	var out, errb bytes.Buffer
	log := &argLog{}
	code := Run(
		[]string{"-config", filepath.Join(home, "config.json"), "-server",
			"-model", "~/GGUF/gpt-oss-20b-Q5_K_M.gguf"},
		&out, &errb, recordingRunner{log: log}, "1.5.3-test")
	if code != 0 {
		t.Fatalf("Run = %d, want 0 (stderr=%s)", code, errb.String())
	}
	// Behavioural assertion: the run succeeded with the derived alias.
	// The catalog-completeness itself is exercised by proxy tests; here
	// we only prove -server is not broken by the new catalog entry.
	_ = log
}

// TestComputeServerExitCode covers the -server exit-code mapping (defect
// D11.rc): a server killed by a signal WE sent is a graceful shutdown (0),
// an unexpected signal death is 1, a real exit code passes through, and nil
// is 0. The signal-death and exit-code cases use real processes because
// *exec.ExitError cannot be constructed with a chosen code.
func TestComputeServerExitCode(t *testing.T) {
	// signalDeath runs a process and kills it, returning the resulting
	// *exec.ExitError whose ExitCode() == -1 (terminated by a signal).
	signalDeath := func() error {
		cmd := exec.Command("sleep", "30")
		if err := cmd.Start(); err != nil {
			t.Fatalf("start: %v", err)
		}
		if err := cmd.Process.Kill(); err != nil {
			t.Fatalf("kill: %v", err)
		}
		return cmd.Wait()
	}
	exit3 := func() error { return exec.Command("sh", "-c", "exit 3").Run() }

	tests := []struct {
		name     string
		makeErr  func() error
		signaled bool
		want     int
	}{
		{"nil → 0", func() error { return nil }, false, 0},
		{"nil+signaled → 0", func() error { return nil }, true, 0},
		{"exit 3 → 3", exit3, false, 3},
		{"exit 3+signaled → 3", exit3, true, 3},
		{"signal-death+signaled → 0", signalDeath, true, 0},
		{"signal-death без сигнала → 1", signalDeath, false, 1},
		{"non-ExitError → 1", func() error { return errors.New("boom") }, false, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.makeErr()
			if got := computeServerExitCode(err, tt.signaled); got != tt.want {
				t.Errorf("computeServerExitCode(%v, signaled=%v) = %d, want %d",
					err, tt.signaled, got, tt.want)
			}
		})
	}
}
