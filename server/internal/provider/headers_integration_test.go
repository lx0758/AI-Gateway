package provider

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ai-gateway/internal/model"
)

// TestProviderExecuteForwardsClientSessionHeader 覆盖 9 条上游请求路径：
// 三种输入协议 × 三种上游协议（含原生与跨协议转换）。
func TestProviderExecuteForwardsClientSessionHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	type observed struct {
		sessionHeader string
		authHeader    string
		apiKeyHeader  string
		path          string
	}

	tests := []struct {
		name            string
		inputProtocol   string
		upstream        string
		newProvider     func(baseURL string) Provider
		wantPath        string
		wantAPIKeyOrNil bool
	}{
		{
			name:          "openai native",
			inputProtocol: "openai",
			upstream:      "openai",
			newProvider: func(baseURL string) Provider {
				return NewOpenAIProvider(&Config{OpenAIChatCompletionsBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath: "/chat/completions",
		},
		{
			name:          "openai to anthropic",
			inputProtocol: "openai",
			upstream:      "anthropic",
			newProvider: func(baseURL string) Provider {
				return NewAnthropicProvider(&Config{AnthropicMessagesBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath:        "/messages",
			wantAPIKeyOrNil: true,
		},
		{
			name:          "openai to responses",
			inputProtocol: "openai",
			upstream:      "responses",
			newProvider: func(baseURL string) Provider {
				return NewResponsesProvider(&Config{OpenAIResponsesBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath: "/responses",
		},
		{
			name:          "anthropic native",
			inputProtocol: "anthropic",
			upstream:      "anthropic",
			newProvider: func(baseURL string) Provider {
				return NewAnthropicProvider(&Config{AnthropicMessagesBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath:        "/messages",
			wantAPIKeyOrNil: true,
		},
		{
			name:          "anthropic to openai",
			inputProtocol: "anthropic",
			upstream:      "openai",
			newProvider: func(baseURL string) Provider {
				return NewOpenAIProvider(&Config{OpenAIChatCompletionsBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath: "/chat/completions",
		},
		{
			name:          "anthropic to responses",
			inputProtocol: "anthropic",
			upstream:      "responses",
			newProvider: func(baseURL string) Provider {
				return NewResponsesProvider(&Config{OpenAIResponsesBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath: "/responses",
		},
		{
			name:          "responses native",
			inputProtocol: "responses",
			upstream:      "responses",
			newProvider: func(baseURL string) Provider {
				return NewResponsesProvider(&Config{OpenAIResponsesBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath: "/responses",
		},
		{
			name:          "responses to openai",
			inputProtocol: "responses",
			upstream:      "openai",
			newProvider: func(baseURL string) Provider {
				return NewOpenAIProvider(&Config{OpenAIChatCompletionsBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath: "/chat/completions",
		},
		{
			name:          "responses to anthropic",
			inputProtocol: "responses",
			upstream:      "anthropic",
			newProvider: func(baseURL string) Provider {
				return NewAnthropicProvider(&Config{AnthropicMessagesBaseURL: baseURL, APIKey: "provider-key"})
			},
			wantPath:        "/messages",
			wantAPIKeyOrNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got observed
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = observed{
					sessionHeader: r.Header.Get("x-opencode-session"),
					authHeader:    r.Header.Get("Authorization"),
					apiKeyHeader:  r.Header.Get("x-api-key"),
					path:          r.URL.Path,
				}
				w.Header().Set("Content-Type", "application/json")
				switch {
				case strings.HasSuffix(r.URL.Path, "/chat/completions"):
					_, _ = w.Write([]byte(`{"id":"x","choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
				case strings.HasSuffix(r.URL.Path, "/messages"):
					_, _ = w.Write([]byte(`{"id":"x","type":"message","role":"assistant","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
				case strings.HasSuffix(r.URL.Path, "/responses"):
					_, _ = w.Write([]byte(`{"id":"x","object":"response","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":1,"output_tokens":1}}`))
				default:
					http.NotFound(w, r)
				}
			}))
			defer upstream.Close()

			provider := tt.newProvider(upstream.URL)

			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/test", bytes.NewReader(requestBody(tt.inputProtocol)))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Request.Header.Set("x-opencode-session", "ses_forward_me")
			c.Request.Header.Set("Authorization", "Bearer gateway-key")
			c.Request.Header.Set("x-api-key", "gateway-key")

			pm := &model.ProviderModel{ModelID: "test-model"}
			usage := &Usage{}
			var err error
			switch tt.inputProtocol {
			case "openai":
				err = provider.ExecuteOpenAIChatCompletionsRequest(c, pm, usage)
			case "anthropic":
				err = provider.ExecuteAnthropicMessagesRequest(c, pm, usage)
			case "responses":
				err = provider.ExecuteOpenAIResponsesRequest(c, pm, usage)
			}
			if err != nil {
				t.Fatalf("execute: %v", err)
			}

			if got.path != tt.wantPath {
				t.Errorf("upstream path = %q, want %q", got.path, tt.wantPath)
			}
			if got.sessionHeader != "ses_forward_me" {
				t.Errorf("upstream x-opencode-session = %q, want %q", got.sessionHeader, "ses_forward_me")
			}
			if tt.wantAPIKeyOrNil {
				if got.apiKeyHeader != "provider-key" {
					t.Errorf("upstream x-api-key = %q, want provider-key", got.apiKeyHeader)
				}
				if got.authHeader == "Bearer gateway-key" {
					t.Errorf("client Authorization leaked to upstream")
				}
			} else {
				if got.authHeader != "Bearer provider-key" {
					t.Errorf("upstream Authorization = %q, want Bearer provider-key", got.authHeader)
				}
				if got.apiKeyHeader == "gateway-key" {
					t.Errorf("client x-api-key leaked to upstream")
				}
			}
		})
	}
}

func requestBody(protocol string) []byte {
	var body map[string]interface{}
	switch protocol {
	case "openai":
		body = map[string]interface{}{
			"model":      "test-model",
			"messages":   []map[string]string{{"role": "user", "content": "hi"}},
			"max_tokens": 16,
			"stream":     false,
		}
	case "anthropic":
		body = map[string]interface{}{
			"model":      "test-model",
			"max_tokens": 16,
			"messages":   []map[string]string{{"role": "user", "content": "hi"}},
			"stream":     false,
		}
	case "responses":
		body = map[string]interface{}{
			"model":             "test-model",
			"input":             "hi",
			"max_output_tokens": 16,
			"stream":            false,
		}
	}
	data, _ := json.Marshal(body)
	return data
}
