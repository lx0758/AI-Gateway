package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"ai-gateway/internal/model"
	"ai-gateway/internal/provider"
)

type ModelTestHandler struct{}

func NewModelTestHandler() *ModelTestHandler {
	return &ModelTestHandler{}
}

type protocolTestResult struct {
	Protocol     string `json:"protocol"`
	Success      bool   `json:"success"`
	CallMethod   string `json:"call_method"`
	LatencyMs    int64  `json:"latency_ms"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
	Response     string `json:"response"`
	Reasoning    string `json:"reasoning"`
	FinishReason string `json:"finish_reason"`
	Error        string `json:"error"`
}

const (
	defaultTestMaxTokens = 4096
	minTestMaxTokens     = 1
	maxTestMaxTokens     = 32768
	defaultTestPrompt    = "简短介绍一下自己。"
	maxTestPromptLength  = 10000
)

// testOptions 是测试请求的可选参数，仅用于本次测试，不落库。
type testOptions struct {
	CustomHeaders map[string]string `json:"custom_headers"`
	MaxTokens     int               `json:"max_tokens"`
	Prompt        string            `json:"prompt"`
}

// normalize 填充默认值并校验测试选项。
func (o *testOptions) normalize() error {
	if o.CustomHeaders == nil {
		o.CustomHeaders = map[string]string{}
	}
	if err := provider.ValidateCustomHeaders(o.CustomHeaders); err != nil {
		return err
	}
	if o.MaxTokens == 0 {
		o.MaxTokens = defaultTestMaxTokens
	}
	if o.MaxTokens < minTestMaxTokens || o.MaxTokens > maxTestMaxTokens {
		return fmt.Errorf("max_tokens 必须在 %d 到 %d 之间", minTestMaxTokens, maxTestMaxTokens)
	}
	if strings.TrimSpace(o.Prompt) == "" {
		o.Prompt = defaultTestPrompt
	}
	if len([]rune(o.Prompt)) > maxTestPromptLength {
		return fmt.Errorf("提示词长度不能超过 %d 个字符", maxTestPromptLength)
	}
	return nil
}

// maxTokensFor 返回受具体模型上限约束后的实际最大输出 tokens。
func (o testOptions) maxTokensFor(pm *model.ProviderModel) int {
	value := o.MaxTokens
	if value == 0 {
		value = defaultTestMaxTokens
	}
	if pm != nil && pm.MaxOutput > 0 && value > pm.MaxOutput {
		value = pm.MaxOutput
	}
	return value
}

// bindOptionalJSON 解析可选的 JSON 请求体；空 body 视为未提供。
func bindOptionalJSON(c *gin.Context, obj interface{}) error {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	return json.Unmarshal(body, obj)
}

type providerModelTestResponse struct {
	Provider struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	} `json:"provider"`
	Model struct {
		ModelID     string `json:"model_id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Tests []protocolTestResult `json:"tests"`
}

type customModelTestRequest struct {
	ModelID       string            `json:"model_id" binding:"required"`
	CustomHeaders map[string]string `json:"custom_headers"`
	MaxTokens     int               `json:"max_tokens"`
	Prompt        string            `json:"prompt"`
}

type customModelTestResponse struct {
	Provider struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	} `json:"provider"`
	Model struct {
		ModelID     string `json:"model_id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Tests []protocolTestResult `json:"tests"`
}

func (h *ModelTestHandler) TestCustomModel(c *gin.Context) {
	providerID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid provider id"})
		return
	}

	var req customModelTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "model_id is required"})
		return
	}

	opts := testOptions{CustomHeaders: req.CustomHeaders, MaxTokens: req.MaxTokens, Prompt: req.Prompt}
	if err := opts.normalize(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var p model.Provider
	if err := model.DB.First(&p, providerID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}

	pm := &model.ProviderModel{
		ModelID: req.ModelID,
	}

	var wg sync.WaitGroup
	var openAIResult, anthropicResult, responsesResult *protocolTestResult

	if p.OpenAIChatCompletionsBaseURL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := executeTest(&p, pm, "openai", opts)
			openAIResult = &result
		}()
	}

	if p.AnthropicMessagesBaseURL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := executeTest(&p, pm, "anthropic", opts)
			anthropicResult = &result
		}()
	}

	if p.OpenAIResponsesBaseURL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := executeTest(&p, pm, "responses", opts)
			responsesResult = &result
		}()
	}

	wg.Wait()

	tests := []protocolTestResult{}
	if openAIResult != nil {
		tests = append(tests, *openAIResult)
	}
	if anthropicResult != nil {
		tests = append(tests, *anthropicResult)
	}
	if responsesResult != nil {
		tests = append(tests, *responsesResult)
	}

	resp := customModelTestResponse{
		Provider: struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		}{ID: p.ID, Name: p.Name},
		Model: struct {
			ModelID     string `json:"model_id"`
			DisplayName string `json:"display_name"`
		}{ModelID: req.ModelID},
		Tests: tests,
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ModelTestHandler) TestProviderModel(c *gin.Context) {
	providerID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid provider id"})
		return
	}

	modelDBID, err := strconv.ParseUint(c.Param("mid"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid model id"})
		return
	}

	var p model.Provider
	if err := model.DB.First(&p, providerID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}

	var pm model.ProviderModel
	if err := model.DB.Where("id = ? AND provider_id = ?", modelDBID, providerID).First(&pm).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider model not found"})
		return
	}

	var opts testOptions
	if err := bindOptionalJSON(c, &opts); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := opts.normalize(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var wg sync.WaitGroup
	var openAIResult, anthropicResult, responsesResult *protocolTestResult

	if p.OpenAIChatCompletionsBaseURL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := executeTest(&p, &pm, "openai", opts)
			openAIResult = &result
		}()
	}

	if p.AnthropicMessagesBaseURL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := executeTest(&p, &pm, "anthropic", opts)
			anthropicResult = &result
		}()
	}

	if p.OpenAIResponsesBaseURL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := executeTest(&p, &pm, "responses", opts)
			responsesResult = &result
		}()
	}

	wg.Wait()

	tests := []protocolTestResult{}
	if openAIResult != nil {
		tests = append(tests, *openAIResult)
	}
	if anthropicResult != nil {
		tests = append(tests, *anthropicResult)
	}
	if responsesResult != nil {
		tests = append(tests, *responsesResult)
	}

	resp := providerModelTestResponse{
		Provider: struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		}{ID: p.ID, Name: p.Name},
		Model: struct {
			ModelID     string `json:"model_id"`
			DisplayName string `json:"display_name"`
		}{ModelID: pm.ModelID, DisplayName: pm.DisplayName},
		Tests: tests,
	}

	c.JSON(http.StatusOK, resp)
}

type mappingTestResult struct {
	MappingID     uint                 `json:"mapping_id"`
	Weight        int                  `json:"weight"`
	Provider      providerBasicInfo    `json:"provider"`
	ProviderModel modelBasicInfo       `json:"provider_model"`
	ProtocolTests []protocolTestResult `json:"protocol_tests"`
}

type providerBasicInfo struct {
	ID                           uint   `json:"id"`
	Name                         string `json:"name"`
	OpenAIChatCompletionsBaseURL string `json:"openai_chat_completions_base_url"`
	AnthropicMessagesBaseURL     string `json:"anthropic_messages_base_url"`
	OpenAIResponsesBaseURL       string `json:"openai_responses_base_url"`
	Enabled                      bool   `json:"enabled"`
}

type modelBasicInfo struct {
	ModelID     string `json:"model_id"`
	DisplayName string `json:"display_name"`
}

type virtualModelTestResponse struct {
	ModelName string              `json:"model_name"`
	Tests     []mappingTestResult `json:"tests"`
}

func (h *ModelTestHandler) TestModel(c *gin.Context) {
	modelID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid model id"})
		return
	}

	var m model.Model
	if err := model.DB.First(&m, modelID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "model not found"})
		return
	}

	var opts testOptions
	if err := bindOptionalJSON(c, &opts); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := opts.normalize(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var mappings []model.ModelMapping
	model.DB.Preload("Provider").Preload("ProviderModel").
		Where("model_id = ? AND enabled = ?", m.ID, true).
		Order("weight DESC").
		Find(&mappings)

	type testJob struct {
		mapping model.ModelMapping
		pm      *model.ProviderModel
	}

	var jobs []testJob
	for _, mapping := range mappings {
		if mapping.Provider == nil || !mapping.Provider.Enabled {
			continue
		}

		if mapping.ProviderModel == nil || mapping.ProviderModel.Availability == model.AvailabilityUnavailable {
			continue
		}

		jobs = append(jobs, testJob{mapping: mapping, pm: mapping.ProviderModel})
	}

	results := make([]mappingTestResult, len(jobs))
	var wg sync.WaitGroup

	for i, job := range jobs {
		wg.Add(1)
		go func(idx int, j testJob) {
			defer wg.Done()

			protocolTests := []protocolTestResult{}

			if j.mapping.Provider.OpenAIChatCompletionsBaseURL != "" {
				result := executeTest(j.mapping.Provider, j.pm, "openai", opts)
				protocolTests = append(protocolTests, result)
			}

			if j.mapping.Provider.AnthropicMessagesBaseURL != "" {
				result := executeTest(j.mapping.Provider, j.pm, "anthropic", opts)
				protocolTests = append(protocolTests, result)
			}

			if j.mapping.Provider.OpenAIResponsesBaseURL != "" {
				result := executeTest(j.mapping.Provider, j.pm, "responses", opts)
				protocolTests = append(protocolTests, result)
			}

			results[idx] = mappingTestResult{
				MappingID: j.mapping.ID,
				Weight:    j.mapping.Weight,
				Provider: providerBasicInfo{
					ID:                           j.mapping.Provider.ID,
					Name:                         j.mapping.Provider.Name,
					OpenAIChatCompletionsBaseURL: j.mapping.Provider.OpenAIChatCompletionsBaseURL,
					AnthropicMessagesBaseURL:     j.mapping.Provider.AnthropicMessagesBaseURL,
					OpenAIResponsesBaseURL:       j.mapping.Provider.OpenAIResponsesBaseURL,
					Enabled:                      j.mapping.Provider.Enabled,
				},
				ProviderModel: modelBasicInfo{
					ModelID:     j.pm.ModelID,
					DisplayName: j.pm.DisplayName,
				},
				ProtocolTests: protocolTests,
			}
		}(i, job)
	}

	wg.Wait()

	c.JSON(http.StatusOK, virtualModelTestResponse{
		ModelName: m.Name,
		Tests:     results,
	})
}

func executeTest(p *model.Provider, pm *model.ProviderModel, protocol string, opts testOptions) protocolTestResult {
	maxTokens := opts.maxTokensFor(pm)
	prompt := opts.Prompt
	if strings.TrimSpace(prompt) == "" {
		prompt = defaultTestPrompt
	}
	body := map[string]interface{}{
		"model":      pm.ModelID,
		"messages":   []map[string]string{{"role": "user", "content": prompt}},
		"max_tokens": maxTokens,
		"stream":     false,
	}
	if protocol == "responses" {
		body = map[string]interface{}{
			"model":             pm.ModelID,
			"input":             prompt,
			"max_output_tokens": maxTokens,
			"stream":            false,
		}
	}
	bodyBytes, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	testCtx, _ := gin.CreateTestContext(w)
	testCtx.Request = httptest.NewRequest("POST", "/", bytes.NewReader(bodyBytes))
	testCtx.Request.Header.Set("Content-Type", "application/json")
	for name, value := range opts.CustomHeaders {
		testCtx.Request.Header.Set(name, value)
	}

	providerImpl := provider.NewAutomatedProvider(
		p.OpenAIChatCompletionsBaseURL,
		p.AnthropicMessagesBaseURL,
		p.OpenAIResponsesBaseURL,
		p.APIKey,
	)
	usage := &provider.Usage{}

	ctx, cancel := context.WithTimeout(testCtx.Request.Context(), 30*time.Second)
	defer cancel()
	testCtx.Request = testCtx.Request.WithContext(ctx)

	start := time.Now()
	var err error
	callMethod := "direct"

	switch protocol {
	case "openai":
		if p.OpenAIChatCompletionsBaseURL == "" {
			callMethod = "convert"
		}
		err = providerImpl.ExecuteOpenAIChatCompletionsRequest(testCtx, pm, usage)
	case "anthropic":
		if p.AnthropicMessagesBaseURL == "" {
			callMethod = "convert"
		}
		err = providerImpl.ExecuteAnthropicMessagesRequest(testCtx, pm, usage)
	case "responses":
		if p.OpenAIResponsesBaseURL == "" {
			callMethod = "convert"
		}
		err = providerImpl.ExecuteOpenAIResponsesRequest(testCtx, pm, usage)
	}

	latencyMs := time.Since(start).Milliseconds()

	respBody, _ := io.ReadAll(w.Body)
	extracted := extractResponseContent(respBody, protocol)

	errorMsg := ""
	success := err == nil && w.Code == 200

	if err != nil {
		errorMsg = err.Error()
	} else if w.Code != 200 {
		var errResp struct {
			Error json.RawMessage `json:"error"`
		}
		json.Unmarshal(respBody, &errResp)
		if len(errResp.Error) > 0 {
			var obj struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(errResp.Error, &obj); err == nil && obj.Message != "" {
				errorMsg = obj.Message
			} else {
				var text string
				if err := json.Unmarshal(errResp.Error, &text); err == nil && text != "" {
					errorMsg = text
				}
			}
		}
		if errorMsg == "" {
			errorMsg = "HTTP " + strconv.Itoa(w.Code)
		}
	}

	return protocolTestResult{
		Protocol:     protocol,
		Success:      success,
		CallMethod:   callMethod,
		LatencyMs:    latencyMs,
		InputTokens:  usage.InputTokens,
		OutputTokens: usage.OutputTokens,
		Response:     extracted.Content,
		Reasoning:    extracted.Reasoning,
		FinishReason: extracted.FinishReason,
		Error:        errorMsg,
	}
}

type extractedTestResponse struct {
	Content      string
	Reasoning    string
	FinishReason string
}

func extractResponseContent(body []byte, protocol string) extractedTestResponse {
	var result extractedTestResponse
	if len(body) == 0 {
		return result
	}

	switch protocol {
	case "openai":
		var resp struct {
			Choices []struct {
				Message struct {
					Content          interface{} `json:"content"`
					ReasoningContent string      `json:"reasoning_content"`
					Reasoning        interface{} `json:"reasoning"`
				} `json:"message"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return result
		}
		if len(resp.Choices) > 0 {
			choice := resp.Choices[0]
			result.Content = textFromContent(choice.Message.Content)
			if choice.Message.ReasoningContent != "" {
				result.Reasoning = strings.TrimSpace(choice.Message.ReasoningContent)
			} else {
				result.Reasoning = textFromContent(choice.Message.Reasoning)
			}
			result.FinishReason = choice.FinishReason
		}
	case "anthropic":
		var resp struct {
			Content []struct {
				Type     string `json:"type"`
				Text     string `json:"text"`
				Thinking string `json:"thinking"`
			} `json:"content"`
			StopReason string `json:"stop_reason"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return result
		}
		var texts, thinkings []string
		for _, c := range resp.Content {
			switch c.Type {
			case "text":
				if c.Text != "" {
					texts = append(texts, c.Text)
				}
			case "thinking":
				if c.Thinking != "" {
					thinkings = append(thinkings, c.Thinking)
				}
			}
		}
		result.Content = strings.TrimSpace(strings.Join(texts, ""))
		result.Reasoning = strings.TrimSpace(strings.Join(thinkings, ""))
		result.FinishReason = resp.StopReason
	case "responses":
		var resp struct {
			Status            string `json:"status"`
			IncompleteDetails *struct {
				Reason string `json:"reason"`
			} `json:"incomplete_details"`
			Output []struct {
				Type    string `json:"type"`
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
				Summary []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"summary"`
			} `json:"output"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return result
		}
		var texts, reasonings []string
		for _, item := range resp.Output {
			switch item.Type {
			case "message":
				for _, c := range item.Content {
					if c.Type == "output_text" && c.Text != "" {
						texts = append(texts, c.Text)
					}
				}
			case "reasoning":
				for _, s := range item.Summary {
					if s.Text != "" {
						reasonings = append(reasonings, s.Text)
					}
				}
				for _, c := range item.Content {
					if c.Text != "" {
						reasonings = append(reasonings, c.Text)
					}
				}
			}
		}
		result.Content = strings.TrimSpace(strings.Join(texts, ""))
		result.Reasoning = strings.TrimSpace(strings.Join(reasonings, ""))
		if resp.IncompleteDetails != nil && resp.IncompleteDetails.Reason != "" {
			result.FinishReason = resp.IncompleteDetails.Reason
		} else {
			result.FinishReason = resp.Status
		}
	}

	return result
}

// textFromContent 兼容字符串与多段内容数组的正文提取。
func textFromContent(content interface{}) string {
	switch value := content.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(value)
	case []interface{}:
		parts := make([]string, 0, len(value))
		for _, item := range value {
			switch part := item.(type) {
			case string:
				parts = append(parts, part)
			case map[string]interface{}:
				if text, ok := part["text"].(string); ok {
					parts = append(parts, text)
				}
			}
		}
		return strings.TrimSpace(strings.Join(parts, ""))
	default:
		return ""
	}
}
