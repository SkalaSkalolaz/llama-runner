package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// probeAppToken объясняет, какой из двух токенов отклонён. Чистая диагностика:
// результат не меняет поведение бота — соединение всё равно открывает
// socketmode со своими ретраями. Сетевая ошибка игнорируется молча.
func (b *Bot) probeAppToken(ctx context.Context) {
	if b.appToken == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://slack.com/api/apps.connections.open", nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+b.appToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	var out struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.OK {
		return
	}
	switch out.Error {
	case "invalid_auth", "not_authed", "token_revoked", "account_inactive":
		fmt.Fprint(b.stderr, i18n.TF(i18n.MsgSlackAppTokenRejected, out.Error))
	}
}
