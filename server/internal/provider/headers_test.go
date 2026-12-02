package provider

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newHeaderTestContext(headers map[string]string) *gin.Context {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	for name, value := range headers {
		c.Request.Header.Set(name, value)
	}
	return c
}

func TestApplyClientHeadersForwardsAllowedHeaders(t *testing.T) {
	c := newHeaderTestContext(map[string]string{
		"x-opencode-session": "ses_abc",
		"user-agent":         "opencode/2.0",
		"anthropic-beta":     "prompt-caching-2024-07-31",
		"x-custom":           "value",
	})
	req, _ := http.NewRequest(http.MethodPost, "https://upstream.example/v1/chat/completions", nil)

	applyClientHeaders(c, req)

	cases := map[string]string{
		"x-opencode-session": "ses_abc",
		"User-Agent":         "opencode/2.0",
		"Anthropic-Beta":     "prompt-caching-2024-07-31",
		"X-Custom":           "value",
	}
	for name, want := range cases {
		if got := req.Header.Get(name); got != want {
			t.Errorf("header %s = %q, want %q", name, got, want)
		}
	}
}

func TestApplyClientHeadersStripsBlacklistedHeaders(t *testing.T) {
	c := newHeaderTestContext(map[string]string{
		"Authorization":       "Bearer gateway-key",
		"X-Api-Key":           "gateway-key",
		"Cookie":              "session=secret",
		"Accept-Encoding":     "gzip",
		"Content-Length":      "123",
		"X-Forwarded-For":     "1.2.3.4",
		"X-Real-IP":           "1.2.3.4",
		"Forwarded":           "for=1.2.3.4",
		"Connection":          "keep-alive",
		"Keep-Alive":          "timeout=5",
		"Proxy-Authorization": "Basic abc",
		"TE":                  "trailers",
		"Transfer-Encoding":   "chunked",
		"Upgrade":             "websocket",
	})
	req, _ := http.NewRequest(http.MethodPost, "https://upstream.example/v1/chat/completions", nil)

	applyClientHeaders(c, req)

	blacklisted := []string{
		"Authorization", "X-Api-Key", "Cookie", "Accept-Encoding", "Content-Length",
		"X-Forwarded-For", "X-Real-IP", "Forwarded", "Connection", "Keep-Alive",
		"Proxy-Authorization", "TE", "Transfer-Encoding", "Upgrade",
	}
	for _, name := range blacklisted {
		if got := req.Header.Get(name); got != "" {
			t.Errorf("blacklisted header %s should not be forwarded, got %q", name, got)
		}
	}
}

func TestApplyClientHeadersDoesNotMutateClientHeader(t *testing.T) {
	c := newHeaderTestContext(map[string]string{"x-custom": "value"})
	req, _ := http.NewRequest(http.MethodPost, "https://upstream.example/v1/chat/completions", nil)

	applyClientHeaders(c, req)
	req.Header.Set("X-Custom", "changed")

	if got := c.Request.Header.Get("x-custom"); got != "value" {
		t.Errorf("client header mutated: %q", got)
	}
}

func TestValidateCustomHeaders(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		wantErr bool
	}{
		{
			name:    "valid session header",
			headers: map[string]string{"x-opencode-session": "ses_abc"},
		},
		{
			name:    "valid user agent",
			headers: map[string]string{"User-Agent": "my-agent/1.0"},
		},
		{
			name:    "empty name",
			headers: map[string]string{"": "value"},
			wantErr: true,
		},
		{
			name:    "invalid name",
			headers: map[string]string{"bad header": "value"},
			wantErr: true,
		},
		{
			name:    "value with newline",
			headers: map[string]string{"x-test": "line1\nline2"},
			wantErr: true,
		},
		{
			name:    "value with carriage return",
			headers: map[string]string{"x-test": "line1\rline2"},
			wantErr: true,
		},
		{
			name:    "authorization rejected",
			headers: map[string]string{"Authorization": "Bearer x"},
			wantErr: true,
		},
		{
			name:    "api key rejected",
			headers: map[string]string{"x-api-key": "x"},
			wantErr: true,
		},
		{
			name:    "host rejected",
			headers: map[string]string{"Host": "evil.example"},
			wantErr: true,
		},
		{
			name:    "accept encoding rejected",
			headers: map[string]string{"Accept-Encoding": "gzip"},
			wantErr: true,
		},
		{
			name:    "content length rejected",
			headers: map[string]string{"Content-Length": "1"},
			wantErr: true,
		},
		{
			name:    "content type rejected",
			headers: map[string]string{"Content-Type": "text/plain"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCustomHeaders(tt.headers)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateCustomHeaders() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
