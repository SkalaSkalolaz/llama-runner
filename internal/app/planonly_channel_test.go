package app

import (
	"bytes"
	"encoding/json"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// planOnlyChannelCfg — минимальный конфиг с auto-профилем и моделью, которая
// реально существует в фикстурном HOME (serverHomeWithConfig создаёт оба GGUF).
const planOnlyChannelCfg = `{
	"model": "~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf",
	"profiles": {
		"auto": {"mode": "auto", "alias": "auto", "model": "~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf"}
	}
}`

// TestRun_PlanOnly_StdoutStaysCleanOnLaunchDiagnostics — регрессия D12 на
// уровне ВСЕГО Run(), а не одного runPlanOnly. Сервер-заглушка умирает
// сразу, прогон обрывается на ожидании готовности — но к этому моменту
// диагностика запуска (auto-строка, "Запуск llama-server", путь лога,
// "Ожидание готовности") уже напечатана. В stdout её быть НЕ должно.
//
// -port 1 намеренно: заведомо недоступный порт, чтобы health-проба не
// попала в чужой живой llama-server на 8080.
func TestRun_PlanOnly_StdoutStaysCleanOnLaunchDiagnostics(t *testing.T) {
	home := serverHomeWithConfig(t, planOnlyChannelCfg)
	var out, errb bytes.Buffer
	_ = Run([]string{
		"-config", filepath.Join(home, "config.json"),
		"-p", "auto", "-task", "smoke", "-plan-only",
		"-port", "1", "-ready-timeout", "1s",
	}, &out, &errb, recordingRunner{log: &argLog{}}, testVersion)

	if out.Len() != 0 {
		t.Errorf("-plan-only: stdout must carry only the plan JSON; got launch diagnostics:\n%s", out.String())
	}
	if errb.Len() == 0 {
		t.Error("launch diagnostics must be printed to stderr")
	}
}

// TestRun_PlanOnly_SuccessStdoutIsPureJSON — позитивный путь целиком:
// httptest-сервер отвечает и на /health, и на /v1/chat/completions, поэтому
// Run доходит до runPlanOnly. stdout обязан быть чистым JSON плана,
// заголовок — в stderr.
func TestRun_PlanOnly_SuccessStdoutIsPureJSON(t *testing.T) {
	srv := planUpstream(t, `{"steps":[{"id":"1","role":"coder","goal":"g","alias":"auto"}]}`)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse httptest URL: %v", err)
	}
	home := serverHomeWithConfig(t, planOnlyChannelCfg)

	var out, errb bytes.Buffer
	code := Run([]string{
		"-config", filepath.Join(home, "config.json"),
		"-p", "auto", "-task", "smoke", "-plan-only",
		"-port", u.Port(), "-ready-timeout", "5s",
	}, &out, &errb, aliveRunner{}, testVersion)
	if code != 0 {
		t.Fatalf("Run = %d, want 0\nstderr=%s", code, errb.String())
	}

	body := out.String()
	if !strings.HasPrefix(body, "{") {
		t.Fatalf("stdout must start with the plan JSON, got:\n%s", body)
	}
	if strings.Contains(body, "Plan") || strings.Contains(body, "План") {
		t.Errorf("human-readable header leaked into stdout:\n%s", body)
	}
	var plan struct {
		Steps []struct{ ID, Alias string } `json:"steps"`
	}
	if err := json.Unmarshal([]byte(body), &plan); err != nil {
		t.Fatalf("stdout is not pure JSON: %v\n%s", err, body)
	}
	if len(plan.Steps) != 1 || plan.Steps[0].Alias != "auto" {
		t.Errorf("plan = %+v", plan)
	}
	if !strings.Contains(errb.String(), "Plan") && !strings.Contains(errb.String(), "План") {
		t.Errorf("plan header must be on stderr, got:\n%s", errb.String())
	}
}
