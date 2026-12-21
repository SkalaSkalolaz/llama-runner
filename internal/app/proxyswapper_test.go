package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestProxySwapper_SwapToPostsInternalSwitch verifies SwapTo drives the
// proxy's /internal/switch endpoint (the hot-swap path) rather than
// restarting the server, and returns the proxy base URL.
func TestProxySwapper_SwapToPostsInternalSwitch(t *testing.T) {
	var gotPath, gotMethod, gotAuth string
	var gotBody map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		gotAuth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "active": "deep", "prev": "coder"})
	}))
	t.Cleanup(srv.Close)

	sw := newProxySwapper(srv.URL, "tok123", []string{"coder", "deep"})
	baseURL, err := sw.SwapTo(context.Background(), "deep")
	if err != nil {
		t.Fatalf("SwapTo: %v", err)
	}
	if baseURL != srv.URL {
		t.Errorf("baseURL = %q, want %q", baseURL, srv.URL)
	}
	if gotMethod != http.MethodPost || gotPath != "/internal/switch" {
		t.Errorf("request = %s %s, want POST /internal/switch", gotMethod, gotPath)
	}
	if gotBody["alias"] != "deep" {
		t.Errorf("body alias = %q, want deep", gotBody["alias"])
	}
	if gotAuth != "Bearer tok123" {
		t.Errorf("auth = %q, want Bearer tok123", gotAuth)
	}
}

// TestProxySwapper_SwapToErrorPropagates ensures a non-200 from the proxy
// surfaces as an error (the Slack bot reports it to the user).
func TestProxySwapper_SwapToErrorPropagates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"unknown profile"}`))
	}))
	t.Cleanup(srv.Close)

	sw := newProxySwapper(srv.URL, "", []string{"coder"})
	if _, err := sw.SwapTo(context.Background(), "nope"); err == nil {
		t.Fatal("expected error from a 400 switch response")
	}
}

// TestProxySwapper_CurrentAliasReadsInternalModel verifies CurrentAlias reads
// the proxy's /internal/model endpoint — the source of truth in router mode —
// instead of the stale profileSwapper state.
func TestProxySwapper_CurrentAliasReadsInternalModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/model" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"active": "deep"})
	}))
	t.Cleanup(srv.Close)

	sw := newProxySwapper(srv.URL, "", []string{"coder", "deep"})
	if got := sw.CurrentAlias(); got != "deep" {
		t.Errorf("CurrentAlias = %q, want deep (from /internal/model)", got)
	}
}

// TestProxySwapper_CurrentAliasFallback ensures an unreachable proxy falls
// back to the launch alias instead of failing the status display.
func TestProxySwapper_CurrentAliasFallback(t *testing.T) {
	sw := newProxySwapper("http://127.0.0.1:1", "", []string{"coder", "deep"})
	if got := sw.CurrentAlias(); got != "coder" {
		t.Errorf("CurrentAlias = %q, want coder (launch fallback)", got)
	}
}

// TestProxySwapper_CatalogAliases verifies the catalog is forwarded verbatim.
func TestProxySwapper_CatalogAliases(t *testing.T) {
	sw := newProxySwapper("http://x", "", []string{"coder", "deep", "author"})
	got := sw.CatalogAliases()
	if len(got) != 3 || got[0] != "coder" || got[2] != "author" {
		t.Errorf("catalog = %v", got)
	}
	// Mutating the returned slice must not affect the swapper.
	got[0] = "mutated"
	if sw.CatalogAliases()[0] != "coder" {
		t.Error("CatalogAliases returned a live reference to internal state")
	}
}
