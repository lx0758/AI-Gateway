package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"ai-gateway/internal/model"
)

func TestNormalizeTestOptions(t *testing.T) {
	tests := []struct {
		name       string
		opts       testOptions
		wantMax    int
		wantPrompt string
		wantErr    bool
	}{
		{name: "default max tokens", opts: testOptions{}, wantMax: defaultTestMaxTokens, wantPrompt: defaultTestPrompt},
		{name: "explicit max tokens", opts: testOptions{MaxTokens: 1024}, wantMax: 1024, wantPrompt: defaultTestPrompt},
		{name: "zero is default", opts: testOptions{MaxTokens: 0}, wantMax: defaultTestMaxTokens, wantPrompt: defaultTestPrompt},
		{name: "custom prompt", opts: testOptions{Prompt: "say hi"}, wantMax: defaultTestMaxTokens, wantPrompt: "say hi"},
		{name: "blank prompt uses default", opts: testOptions{Prompt: "   "}, wantMax: defaultTestMaxTokens, wantPrompt: defaultTestPrompt},
		{name: "too small", opts: testOptions{MaxTokens: -1}, wantErr: true},
		{name: "too large", opts: testOptions{MaxTokens: maxTestMaxTokens + 1}, wantErr: true},
		{name: "prompt too long", opts: testOptions{Prompt: string(make([]rune, maxTestPromptLength+1))}, wantErr: true},
		{name: "invalid custom header", opts: testOptions{CustomHeaders: map[string]string{"Authorization": "x"}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.normalize()
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalize() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tt.opts.MaxTokens != tt.wantMax {
				t.Errorf("MaxTokens = %d, want %d", tt.opts.MaxTokens, tt.wantMax)
			}
			if !tt.wantErr && tt.wantPrompt != "" && tt.opts.Prompt != tt.wantPrompt {
				t.Errorf("Prompt = %q, want %q", tt.opts.Prompt, tt.wantPrompt)
			}
		})
	}
}

func TestMaxTokensForClampsToModelLimit(t *testing.T) {
	opts := testOptions{MaxTokens: 4096}
	pm := &model.ProviderModel{MaxOutput: 100}
	if got := opts.maxTokensFor(pm); got != 100 {
		t.Errorf("maxTokensFor() = %d, want 100", got)
	}
	if got := opts.maxTokensFor(&model.ProviderModel{}); got != 4096 {
		t.Errorf("maxTokensFor() without model limit = %d, want 4096", got)
	}
}

func TestExtractResponseContentOpenAIReasoningOnly(t *testing.T) {
	body := []byte(`{"choices":[{"message":{"content":null,"reasoning_content":"thinking..."},"finish_reason":"length"}]}`)
	got := extractResponseContent(body, "openai")
	want := extractedTestResponse{Reasoning: "thinking...", FinishReason: "length"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestExtractResponseContentAnthropicThinkingAndText(t *testing.T) {
	body := []byte(`{"content":[{"type":"thinking","thinking":"plan"},{"type":"text","text":"hello"}],"stop_reason":"end_turn"}`)
	got := extractResponseContent(body, "anthropic")
	want := extractedTestResponse{Content: "hello", Reasoning: "plan", FinishReason: "end_turn"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestExtractResponseContentResponsesReasoningAndLimit(t *testing.T) {
	body := []byte(`{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[{"type":"reasoning","summary":[{"type":"summary_text","text":"thought"}]},{"type":"message","content":[{"type":"output_text","text":"hi"}]}]}`)
	got := extractResponseContent(body, "responses")
	want := extractedTestResponse{Content: "hi", Reasoning: "thought", FinishReason: "max_output_tokens"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestExecuteTestAppliesCustomHeadersAndMaxTokens(t *testing.T) {
	var sawSession string
	var sawMaxTokens int
	var sawPrompt string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawSession = r.Header.Get("x-opencode-session")
		raw, _ := io.ReadAll(r.Body)
		var body map[string]interface{}
		_ = json.Unmarshal(raw, &body)
		if v, ok := body["max_tokens"].(float64); ok {
			sawMaxTokens = int(v)
		}
		if messages, ok := body["messages"].([]interface{}); ok && len(messages) > 0 {
			if msg, ok := messages[0].(map[string]interface{}); ok {
				sawPrompt, _ = msg["content"].(string)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`))
	}))
	defer upstream.Close()

	p := &model.Provider{
		OpenAIChatCompletionsBaseURL: upstream.URL,
		APIKey:                       "provider-key",
	}
	pm := &model.ProviderModel{ModelID: "m"}
	opts := testOptions{
		CustomHeaders: map[string]string{"x-opencode-session": "ses_test"},
		MaxTokens:     2048,
		Prompt:        "自定义测试提示词",
	}

	result := executeTest(p, pm, "openai", opts)
	if !result.Success {
		t.Fatalf("test failed: %s", result.Error)
	}
	if sawSession != "ses_test" {
		t.Errorf("upstream x-opencode-session = %q, want ses_test", sawSession)
	}
	if sawMaxTokens != 2048 {
		t.Errorf("upstream max_tokens = %d, want 2048", sawMaxTokens)
	}
	if sawPrompt != "自定义测试提示词" {
		t.Errorf("upstream prompt = %q, want 自定义测试提示词", sawPrompt)
	}
}

func TestExecuteTestClampsMaxTokensToProviderModel(t *testing.T) {
	var sawMaxTokens int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]interface{}
		_ = json.Unmarshal(raw, &body)
		if v, ok := body["max_tokens"].(float64); ok {
			sawMaxTokens = int(v)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`))
	}))
	defer upstream.Close()

	p := &model.Provider{
		OpenAIChatCompletionsBaseURL: upstream.URL,
		APIKey:                       "provider-key",
	}
	pm := &model.ProviderModel{ModelID: "m", MaxOutput: 100}
	opts := testOptions{MaxTokens: 4096}

	result := executeTest(p, pm, "openai", opts)
	if !result.Success {
		t.Fatalf("test failed: %s", result.Error)
	}
	if sawMaxTokens != 100 {
		t.Errorf("upstream max_tokens = %d, want 100", sawMaxTokens)
	}
}
