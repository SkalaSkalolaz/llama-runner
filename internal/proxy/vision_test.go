package proxy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// imageBlock is a minimal Anthropic image content block.
func imageBlock() map[string]any {
	return map[string]any{
		"type": "image",
		"source": map[string]any{
			"type":       "base64",
			"media_type": "image/png",
			"data":       "aGVsbG8=",
		},
	}
}

func TestRequestHasImages(t *testing.T) {
	tests := []struct {
		name string
		req  map[string]any
		want bool
	}{
		{
			name: "image in user message",
			req: map[string]any{"messages": []any{
				map[string]any{"role": "user", "content": []any{imageBlock()}},
			}},
			want: true,
		},
		{
			name: "image nested in tool_result content",
			req: map[string]any{"messages": []any{
				map[string]any{"role": "user", "content": []any{
					map[string]any{"type": "tool_result", "tool_use_id": "t1", "content": []any{imageBlock()}},
				}},
			}},
			want: true,
		},
		{
			name: "text blocks only",
			req: map[string]any{"messages": []any{
				map[string]any{"role": "user", "content": []any{
					map[string]any{"type": "text", "text": "hi"},
				}},
			}},
			want: false,
		},
		{
			name: "plain string content",
			req: map[string]any{"messages": []any{
				map[string]any{"role": "user", "content": "hello"},
			}},
			want: false,
		},
		{
			name: "no messages key",
			req:  map[string]any{"model": "m"},
			want: false,
		},
		{
			name: "empty messages",
			req:  map[string]any{"messages": []any{}},
			want: false,
		},
		{
			name: "malformed message entries are skipped",
			req: map[string]any{"messages": []any{
				"not-a-message",
				map[string]any{"role": "user", "content": []any{imageBlock()}},
			}},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := requestHasImages(tt.req); got != tt.want {
				t.Errorf("requestHasImages() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestModelHasVision(t *testing.T) {
	withProj := &config.Config{Mmproj: "/models/mmproj.gguf"}
	withoutProj := &config.Config{}

	tests := []struct {
		name  string
		cfg   *config.Config
		alias string
		want  bool
	}{
		{
			name:  "profile with mmproj",
			cfg:   &config.Config{Profiles: map[string]*config.Config{"vision": withProj}},
			alias: "vision",
			want:  true,
		},
		{
			name:  "profile without mmproj",
			cfg:   &config.Config{Profiles: map[string]*config.Config{"text": withoutProj}},
			alias: "text",
			want:  false,
		},
		{
			name:  "unknown alias falls back to root mmproj",
			cfg:   &config.Config{Mmproj: "/models/mmproj.gguf", Profiles: map[string]*config.Config{"text": withoutProj}},
			alias: "unknown",
			want:  true,
		},
		{
			name:  "unknown alias, no root mmproj",
			cfg:   &config.Config{Profiles: map[string]*config.Config{"text": withoutProj}},
			alias: "unknown",
			want:  false,
		},
		{
			name:  "nil config",
			cfg:   nil,
			alias: "anything",
			want:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &proxyHandler{cfg: tt.cfg}
			if got := h.modelHasVision(tt.alias); got != tt.want {
				t.Errorf("modelHasVision(%q) = %v, want %v", tt.alias, got, tt.want)
			}
		})
	}
}

// TestWarnIfImagesWithoutVision_RouterIntegration drives the full router-mode
// path: a request carrying an image block reaches handleMessages, the model
// rewrite happens, and the vision warning (if any) lands in the -v log.
func TestWarnIfImagesWithoutVision_RouterIntegration(t *testing.T) {
	newUpstream := func() *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"type":"message"}`))
		}))
	}

	imageReq := `{"model":"text-model","messages":[{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"aGVsbG8="}}]}]}`
	textReq := `{"model":"text-model","messages":[{"role":"user","content":"hi"}]}`

	tests := []struct {
		name       string
		body       string
		profiles   map[string]*config.Config
		rootMmproj string
		wantWarn   bool
	}{
		{
			name:     "image to model without projector warns",
			body:     imageReq,
			profiles: map[string]*config.Config{"text-model": {}},
			wantWarn: true,
		},
		{
			name:     "image to model with projector is silent",
			body:     imageReq,
			profiles: map[string]*config.Config{"text-model": {Mmproj: "/models/mmproj.gguf"}},
			wantWarn: false,
		},
		{
			name:     "text request to model without projector is silent",
			body:     textReq,
			profiles: map[string]*config.Config{"text-model": {}},
			wantWarn: false,
		},
		{
			name:       "image to unknown alias falls back to root mmproj",
			body:       `{"model":"unknown","messages":[{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"aGVsbG8="}}]}]}`,
			profiles:   map[string]*config.Config{},
			rootMmproj: "/models/mmproj.gguf",
			wantWarn:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			up := newUpstream()
			defer up.Close()

			var log strings.Builder
			h := &proxyHandler{
				llamaServerURL: up.URL,
				cfg: &config.Config{
					RouterMode:     true,
					Alias:          "text-model",
					ModelsAutoload: true,
					Verbose:        true,
					Mmproj:         tt.rootMmproj,
					Profiles:       tt.profiles,
				},
				localClient: up.Client(),
				logWriter:   &log,
			}
			h.initRouterState([]string{"text-model"})

			w := httptest.NewRecorder()
			h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages", strings.NewReader(tt.body)))

			if w.Code != http.StatusOK {
				t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
			}
			warned := strings.Contains(log.String(), "mmproj")
			if warned != tt.wantWarn {
				t.Errorf("warning logged = %v, want %v; log: %q", warned, tt.wantWarn, log.String())
			}
		})
	}
}

// TestConvert_ImagesToOpenAI_Condition verifies the hybrid-mode image
// conversion gate: image blocks become OpenAI image_url parts when the local
// model has a projector (-mmproj) OR the external provider is declared
// vision-capable (-openai-vision); otherwise they are dropped as before.
func TestConvert_ImagesToOpenAI_Condition(t *testing.T) {
	imageReq := map[string]any{
		"model": "ext",
		"messages": []any{
			map[string]any{"role": "user", "content": []any{
				map[string]any{"type": "text", "text": "what is this?"},
				map[string]any{"type": "image", "source": map[string]any{
					"type": "base64", "media_type": "image/png", "data": "AAAA",
				}},
			}},
		},
	}

	tests := []struct {
		name         string
		cfg          *config.Config
		wantImageURL bool
	}{
		{
			name:         "mmproj set converts images",
			cfg:          &config.Config{Mmproj: "/models/mmproj.gguf"},
			wantImageURL: true,
		},
		{
			name:         "openai-vision converts images without mmproj",
			cfg:          &config.Config{OpenAIVision: true},
			wantImageURL: true,
		},
		{
			name:         "mmproj-url converts images without a local file",
			cfg:          &config.Config{MmprojURL: "https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf"},
			wantImageURL: true,
		},
		{
			name:         "neither drops images",
			cfg:          &config.Config{},
			wantImageURL: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &proxyHandler{cfg: tt.cfg}
			out, err := h.convert(imageReq)
			if err != nil {
				t.Fatal(err)
			}
			blob, _ := json.Marshal(out)
			got := strings.Contains(string(blob), "image_url")
			if got != tt.wantImageURL {
				t.Errorf("image_url present = %v, want %v; out: %s", got, tt.wantImageURL, blob)
			}
		})
	}
}
