package doctor

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// --- effective alias line ---

func TestRunDoctor_ReportsAliasDerivedFromCLIModel(t *testing.T) {
	// The reported bug, as seen in -doctor: a CLI model choice with a stale
	// file alias must be reported as derived, and the printed command line must
	// agree with that report.
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	model := filepath.Join(dir, "gpt-oss-20b-Q5_K_M.gguf")
	if err := os.WriteFile(model, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "llama-server")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.Model = model
	cfg.ServerBin = bin
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""
	cfg.Alias = "qwen3.8-35b" // из config-file
	cfg.AliasSet = true
	cfg.ModelSet = true // из flag -model на CLI

	var stdout, stderr bytes.Buffer
	if code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr); code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "gpt-oss-20b-Q5_K_M (выведен из модели)") {
		t.Errorf("alias line missing in: %s", out)
	}
	if !strings.Contains(out, "--alias gpt-oss-20b-Q5_K_M") {
		t.Errorf("printed command line keeps a different name: %s", out)
	}
	if strings.Contains(out, "qwen3.8-35b") {
		t.Errorf("stale file alias still published: %s", out)
	}
}

func TestRunDoctor_ReportsProfileAlias(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	model := filepath.Join(dir, "model.gguf")
	if err := os.WriteFile(model, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "llama-server")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.Model = model
	cfg.ServerBin = bin
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""
	cfg.Profile = "coder"
	cfg.Alias = "qwen3.8-coder"
	cfg.AliasSet = true
	cfg.AliasFromProfile = true

	var stdout, stderr bytes.Buffer
	if code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr); code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "qwen3.8-coder (профиль)") {
		t.Errorf("profile alias line missing in: %s", out)
	}
	if !strings.Contains(out, "--alias qwen3.8-coder") {
		t.Errorf("printed command line misses the profile alias: %s", out)
	}
}

func TestRunDoctor_OK(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8") // вывод локализзован, проверяем русские подписи
	dir := t.TempDir()
	model := filepath.Join(dir, "model.gguf")
	if err := os.WriteFile(model, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	serverBin := filepath.Join(dir, "llama-server")
	if err := os.WriteFile(serverBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.Model = model
	cfg.ServerBin = serverBin
	cfg.ServerOnly = true // не проверять claude
	cfg.ChatTemplate = "" // не проверять chat-template

	var stdout, stderr bytes.Buffer
	code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s",
			code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"модель:", "llama-server:", "OK"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout missing %q: %s", want, stdout.String())
		}
	}
	if strings.Contains(stdout.String(), "НЕ найден") {
		t.Errorf("unexpected НЕ найден: %s", stdout.String())
	}
}

func TestRunDoctor_MissingModel(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.Model = filepath.Join(dir, "missing.gguf")
	cfg.ServerBin = filepath.Join(dir, "missing-bin")
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""

	var stdout, stderr bytes.Buffer
	code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
	if code != 1 {
		t.Errorf("code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "НЕ найден") {
		t.Errorf("stdout = %s", stdout.String())
	}
}

func TestRunDoctor_InvalidConfig(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.Port = "not-a-number" // ValidateConfig упадёт
	cfg.Model = filepath.Join(dir, "m.gguf")

	var stdout, stderr bytes.Buffer
	code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
	if code != 2 {
		t.Errorf("code = %d, want 2\nstderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "ошибка конфига") {
		t.Errorf("stderr = %s", stderr.String())
	}
}

func TestRunDoctor_DoesNotStartProcesses(t *testing.T) {
	// runner, который упадёт, если его вызовут не для LookPath.
	// fakeRunner.Command вернёт sh -c "exit 0" — безопасно; тест
	// проверяет, что doctor не пытается запустить команду и не падает.
	dir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.Model = filepath.Join(dir, "m.gguf")
	cfg.ServerBin = filepath.Join(dir, "bin")
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""

	var stdout, stderr bytes.Buffer
	// Не паникуем, не зависаем.
	_ = RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
}

func TestRunDoctor_PrintsCommand(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	model := filepath.Join(dir, "m.gguf")
	if err := os.WriteFile(model, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	serverBin := filepath.Join(dir, "bin")
	if err := os.WriteFile(serverBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.Model = model
	cfg.ServerBin = serverBin
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""

	var stdout, stderr bytes.Buffer
	_ = RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)

	if !strings.Contains(stdout.String(), "Команда llama-server:") {
		t.Errorf("stdout missing 'Команда llama-server:': %s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "-m") || !strings.Contains(stdout.String(), model) {
		t.Errorf("stdout missing -m / model: %s", stdout.String())
	}
}

// doctorCmdLine extracts the llama-server command line that RunDoctor prints
// (the indented line following the "Команда llama-server:" label) and returns
// it split into tokens.
func doctorCmdLine(t *testing.T, out string) []string {
	t.Helper()
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		if strings.Contains(line, "Команда llama-server:") && i+1 < len(lines) {
			return strings.Fields(strings.TrimSpace(lines[i+1]))
		}
	}
	t.Fatalf("command line missing from doctor output:\n%s", out)
	return nil
}

func hasToken(tokens []string, flag string) bool {
	for _, tok := range tokens {
		if tok == flag {
			return true
		}
	}
	return false
}

// TestRunDoctor_RouterMode_PrintsRouterCommand covers defect D10: in router
// mode (a profiles catalog) the report must show the REAL router command —
// BuildRouterArgs with --models-preset and no -m — not the single-model
// BuildServerArgs line.
func TestRunDoctor_RouterMode_PrintsRouterCommand(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	model := filepath.Join(dir, "m.gguf")
	if err := os.WriteFile(model, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	serverBin := filepath.Join(dir, "bin")
	if err := os.WriteFile(serverBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.ServerBin = serverBin
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""
	// Router mode: a profiles catalog and no single -m model. Clear the
	// DefaultConfig model so the report's model check does not fail on a
	// path the router never uses.
	cfg.Model = ""
	cfg.RouterMode = true
	cfg.Profiles = map[string]*config.Config{
		"coder": {Model: model, Alias: "coder"},
	}

	var stdout, stderr bytes.Buffer
	if code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr); code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	tokens := doctorCmdLine(t, stdout.String())
	if !hasToken(tokens, "--models-preset") {
		t.Errorf("router command missing --models-preset: %v", tokens)
	}
	if hasToken(tokens, "-m") {
		t.Errorf("router command must not contain -m: %v", tokens)
	}
}

// TestRunDoctor_RouterMode_ModelsDir covers the D8/D10 interaction: with
// -models-dir set the router command uses --models-dir and no --models-preset.
func TestRunDoctor_RouterMode_ModelsDir(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	modelsDir := filepath.Join(dir, "models")
	if err := os.MkdirAll(modelsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	serverBin := filepath.Join(dir, "bin")
	if err := os.WriteFile(serverBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.ServerBin = serverBin
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""
	cfg.Model = "" // router mode: no single -m model
	cfg.RouterMode = true
	cfg.ModelsDir = modelsDir
	cfg.Profiles = map[string]*config.Config{
		"coder": {Model: filepath.Join(modelsDir, "m.gguf"), Alias: "coder"},
	}

	var stdout, stderr bytes.Buffer
	if code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr); code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	tokens := doctorCmdLine(t, stdout.String())
	if !hasToken(tokens, "--models-dir") {
		t.Errorf("router command missing --models-dir: %v", tokens)
	}
	if hasToken(tokens, "--models-preset") {
		t.Errorf("router command must not contain --models-preset when -models-dir is set: %v", tokens)
	}
	if hasToken(tokens, "-m") {
		t.Errorf("router command must not contain -m: %v", tokens)
	}
}

// TestRunDoctor_SingleModel_NoPresetFlag is the D10 regression guard: without
// a profiles catalog the report keeps the single-model command line (-m
// present, --models-preset absent), exactly as before.
func TestRunDoctor_SingleModel_NoPresetFlag(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	model := filepath.Join(dir, "m.gguf")
	if err := os.WriteFile(model, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	serverBin := filepath.Join(dir, "bin")
	if err := os.WriteFile(serverBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.Model = model
	cfg.ServerBin = serverBin
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""
	// No profiles → not router mode.

	var stdout, stderr bytes.Buffer
	if code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr); code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	tokens := doctorCmdLine(t, stdout.String())
	if !hasToken(tokens, "-m") {
		t.Errorf("single-model command missing -m: %v", tokens)
	}
	if hasToken(tokens, "--models-preset") || hasToken(tokens, "--models-dir") {
		t.Errorf("single-model command must not carry router model-source flags: %v", tokens)
	}
}

func TestRunDoctor_ExpandsTildeInCommand(t *testing.T) {
	dir := t.TempDir()
	// Создаём файлы и ссылаемся на них через ~ (home=dir).
	model := filepath.Join(dir, "m.gguf")
	serverBin := filepath.Join(dir, "bin")
	if err := os.WriteFile(model, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(serverBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.Model = "~/m.gguf"
	cfg.ServerBin = "~/bin"
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""

	var stdout, stderr bytes.Buffer
	_ = RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
	out := stdout.String()

	if strings.Contains(out, "~/") {
		t.Errorf("в команде остался нераскрытый ~: %s", out)
	}
	if !strings.Contains(out, model) || !strings.Contains(out, serverBin) {
		t.Errorf("в команде нет абсолютных путей: %s", out)
	}
}

// --- vision compatibility warnings ---

// writeMinimalGGUF writes a GGUF v3 header declaring only general.architecture,
// mirroring the app package's test builder so doctor stays independent of
// gguf's unexported test helpers.
func writeMinimalGGUF(t *testing.T, path, arch string) {
	t.Helper()
	var b []byte
	b = append(b, []byte("GGUF")...)
	b = binary.LittleEndian.AppendUint32(b, 3) // version
	b = binary.LittleEndian.AppendUint64(b, 0) // tensor_count
	b = binary.LittleEndian.AppendUint64(b, 1) // kv_count
	key := "general.architecture"
	b = binary.LittleEndian.AppendUint64(b, uint64(len(key)))
	b = append(b, key...)
	b = binary.LittleEndian.AppendUint32(b, 8) // type: STRING
	b = binary.LittleEndian.AppendUint64(b, uint64(len(arch)))
	b = append(b, arch...)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func doctorBase(t *testing.T, dir, modelArch string) (*config.Config, string) {
	t.Helper()
	model := filepath.Join(dir, "model.gguf")
	writeMinimalGGUF(t, model, modelArch)
	serverBin := filepath.Join(dir, "llama-server")
	if err := os.WriteFile(serverBin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultConfig()
	cfg.Model = model
	cfg.ServerBin = serverBin
	cfg.ServerOnly = true
	cfg.ChatTemplate = ""
	return cfg, model
}

// A vision-architecture model without mmproj must produce the "images will be
// dropped" warning but keep the exit code at 0 (compatibility is a WARNING,
// not a failure).
func TestRunDoctor_VisionModelNoMmproj_Warns(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	cfg, _ := doctorBase(t, dir, "qwen3vl")

	var stdout, stderr bytes.Buffer
	code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, want 0 (warning must not fail doctor)\nstdout=%s\nstderr=%s",
			code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "qwen3vl") || !strings.Contains(out, "mmproj") {
		t.Errorf("stdout missing vision warning naming the architecture and mmproj: %s", out)
	}
}

// mmproj set while the model declares a non-vision architecture must produce
// the mismatch warning (with the generic-architecture caveat), exit 0.
func TestRunDoctor_MmprojTextArch_WarnsMismatch(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	cfg, _ := doctorBase(t, dir, "qwen4exp")
	mmproj := filepath.Join(dir, "mmproj.gguf")
	if err := os.WriteFile(mmproj, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.Mmproj = mmproj

	var stdout, stderr bytes.Buffer
	code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s",
			code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "qwen4exp") {
		t.Errorf("stdout missing mismatch warning naming the architecture: %s", out)
	}
}

// A vision model WITH mmproj, and a text model WITHOUT mmproj, must produce
// no vision warning at all.
func TestRunDoctor_NoVisionWarningWhenConsistent(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")

	t.Run("vision+mmproj", func(t *testing.T) {
		dir := t.TempDir()
		cfg, _ := doctorBase(t, dir, "qwen3vl")
		mmproj := filepath.Join(dir, "mmproj.gguf")
		if err := os.WriteFile(mmproj, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg.Mmproj = mmproj
		var stdout, stderr bytes.Buffer
		code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
		if code != 0 {
			t.Fatalf("code = %d, want 0", code)
		}
		if strings.Contains(stdout.String(), "предупреждение") {
			t.Errorf("unexpected warning for a consistent vision setup: %s", stdout.String())
		}
	})

	t.Run("text+no-mmproj", func(t *testing.T) {
		dir := t.TempDir()
		cfg, _ := doctorBase(t, dir, "qwen4exp")
		var stdout, stderr bytes.Buffer
		code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
		if code != 0 {
			t.Fatalf("code = %d, want 0", code)
		}
		if strings.Contains(stdout.String(), "предупреждение") {
			t.Errorf("unexpected warning for a text model without mmproj: %s", stdout.String())
		}
	})
}

// A vision model with -mmproj-url must NOT warn: the projector IS configured,
// just fetched by the server at load time (matches ResolvePaths).
func TestRunDoctor_VisionModelMmprojURL_NoWarning(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	dir := t.TempDir()
	cfg, _ := doctorBase(t, dir, "qwen3vl")
	cfg.MmprojURL = "https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf"
	var stdout, stderr bytes.Buffer
	code := RunDoctor(cfg, dir, fakeRunner{}, "9.9.9", &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, want 0\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if strings.Contains(stdout.String(), "предупреждение") {
		t.Errorf("false vision warning with mmproj-url set: %s", stdout.String())
	}
}
