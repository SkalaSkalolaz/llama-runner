package cli

import (
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

func TestValidateConfig_SlackTokenFormat(t *testing.T) {
	base := config.DefaultConfig()
	base.SlackEnabled = true
	base.SlackToken = "xoxb-ok"
	base.SlackAppToken = "xapp-ok"

	bad := *base
	bad.SlackAppToken = "export" // ровно ваш случай
	err := ValidateConfig(&bad)
	if err == nil || !strings.Contains(err.Error(), "xapp-") {
		t.Fatalf("ожидалась ошибка формата app-токена, получено %v", err)
	}

	bad2 := *base
	bad2.SlackToken = "xapp-swapped"
	err = ValidateConfig(&bad2)
	if err == nil || !strings.Contains(err.Error(), "xoxb-") {
		t.Fatalf("ожидалась ошибка формата bot-токена, получено %v", err)
	}
}
