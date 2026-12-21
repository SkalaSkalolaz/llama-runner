package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// proxySwapper is the router-aware implementation of slack.ChatSwapper for
// CHAT mode. It talks to the already-running proxy instead of driving the
// llama-server lifecycle directly:
//
//   - SwapTo POSTs /internal/switch — the same hot-swap path the MCP
//     switch_model tool uses. This is what makes a Slack-driven switch a
//     hot swap in router mode rather than a full server restart (the
//     profileSwapper.SwapTo path), and it keeps the proxy's routerActive in
//     sync so subsequent requests route to the new model.
//   - CurrentAlias reads the proxy's view of the active model. In router
//     mode the proxy is the source of truth (it observes every model name);
//     the profileSwapper's currentAlias goes stale after a router-driven
//     switch, so it must not be used here.
//   - CatalogAliases lists the profiles the proxy can route to.
//
// The proxy base URL is the same one ChatAdapter uses for /v1/messages
// ("http://127.0.0.1:8082"); proxyToken is cfg.ProxyToken (may be empty).
type proxySwapper struct {
	baseURL    string
	proxyToken string
	catalog    []string
	client     *http.Client
}

// newProxySwapper builds a proxySwapper for the proxy at baseURL. catalog is
// the list of profile aliases the proxy can route to (cfg.Profiles keys);
// it is static for the life of the process.
func newProxySwapper(baseURL, proxyToken string, catalog []string) *proxySwapper {
	return &proxySwapper{
		baseURL:    strings.TrimRight(baseURL, "/"),
		proxyToken: proxyToken,
		catalog:    append([]string(nil), catalog...),
		client:     &http.Client{Timeout: 30 * time.Second},
	}
}

// SwapTo hot-swaps the active model through the proxy's /internal/switch
// endpoint and returns the proxy's base URL (the model is reached through
// the proxy, not a direct server URL).
func (s *proxySwapper) SwapTo(ctx context.Context, alias string) (string, error) {
	payload, err := json.Marshal(map[string]string{"alias": alias})
	if err != nil {
		return "", err
	}
	url := s.baseURL + "/internal/switch"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.proxyToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.proxyToken)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("proxy switch returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var result struct {
		Success bool   `json:"success"`
		Active  string `json:"active"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}
	if !result.Success {
		return "", fmt.Errorf("proxy switch reported success=false")
	}
	return s.baseURL, nil
}

// CurrentAlias returns the alias of the model the proxy currently routes to,
// read from the proxy's /internal/model endpoint (the read-side companion to
// /internal/switch). The proxy is the source of truth in router mode: it
// observes every model name and updates routerActive on every switch, so
// this stays fresh even after a switch driven by the MCP tool or another
// Slack command. When the endpoint is unreachable (proxy down, non-router
// build) the launch alias is the fallback.
func (s *proxySwapper) CurrentAlias() string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/internal/model", nil)
	if err != nil {
		return s.fallbackAlias()
	}
	if s.proxyToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.proxyToken)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return s.fallbackAlias()
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return s.fallbackAlias()
	}
	var result struct {
		Active string `json:"active"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return s.fallbackAlias()
	}
	if result.Active == "" {
		return s.fallbackAlias()
	}
	return result.Active
}

// fallbackAlias returns the launch alias when the proxy's active model cannot
// be read: the first catalog entry, or "" when there is no catalog.
func (s *proxySwapper) fallbackAlias() string {
	if len(s.catalog) > 0 {
		return s.catalog[0]
	}
	return ""
}

// CatalogAliases lists every alias the proxy can route to.
func (s *proxySwapper) CatalogAliases() []string {
	return append([]string(nil), s.catalog...)
}
