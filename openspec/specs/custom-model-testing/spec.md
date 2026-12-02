# custom-model-testing 规格

## Purpose

定义自定义模型测试能力：为数据库中不存在的临时模型提供不入库的测试 API 与控制台测试入口 UI，使用户无需先创建模型即可验证 Provider 端点的连通性与响应质量。

## Requirements

### Requirement: 自定义模型测试 API

系统 SHALL 提供 API 端点，允许用户使用自定义模型 ID 对指定 Provider 执行测试，无需该模型在数据库中存在。

```
POST /api/v1/providers/:id/test-custom
```

请求体:
```json
{
  "model_id": "gpt-4-turbo",
  "custom_headers": {"x-opencode-session": "test-abc"},
  "prompt": "简短介绍一下自己。",
  "max_tokens": 4096
}
```

#### Scenario: 使用自定义模型 ID 测试 OpenAI 协议

- **WHEN** Provider 配置了 OpenAIChatCompletionsBaseURL 且用户提交 model_id
- **THEN** 系统使用 OpenAI Chat Completions 协议以该 model_id 执行测试
- **AND** 返回测试结果，包含延迟、Token 数、响应内容

#### Scenario: 使用自定义模型 ID 测试 Anthropic 协议

- **WHEN** Provider 配置了 AnthropicMessagesBaseURL 且用户提交 model_id
- **THEN** 系统使用 Anthropic Messages 协议以该 model_id 执行测试
- **AND** 返回测试结果，包含延迟、Token 数、响应内容

#### Scenario: 使用自定义模型 ID 测试 Responses 协议

- **WHEN** Provider 配置了 OpenAIResponsesBaseURL 且用户提交 model_id
- **THEN** 系统使用 Responses 协议以该 model_id 执行测试
- **AND** 返回测试结果，包含延迟、Token 数、响应内容

#### Scenario: 同时测试多种协议

- **WHEN** Provider 同时配置了 OpenAIChatCompletionsBaseURL、AnthropicMessagesBaseURL、OpenAIResponsesBaseURL 中的多个且用户提交 model_id
- **THEN** 系统为每个已配置的协议各执行一次测试
- **AND** 返回对应的多个测试结果

#### Scenario: 自定义测试携带可选测试选项

- **WHEN** 用户提交 `custom_headers`、`prompt` 或 `max_tokens`
- **THEN** 系统将该测试选项应用到本次自定义模型测试
- **AND** 返回包含思考内容与结束原因的测试结果

#### Scenario: Provider 不存在

- **WHEN** Provider ID 不存在
- **THEN** 系统返回 404 错误

#### Scenario: model_id 为空

- **WHEN** 请求体中 model_id 为空字符串
- **THEN** 系统返回 400 错误

#### Scenario: 测试失败返回错误

- **WHEN** 测试请求失败（连接错误、超时、API 错误、模型不存在）
- **THEN** 系统返回 success=false 并附带错误消息

### Requirement: 自定义模型测试 UI

系统 SHALL 在 Provider 详情页提供自定义模型测试入口，并将模型 ID 输入与测试选项合并在同一个测试弹窗中。

#### Scenario: 点击自定义测试按钮

- **WHEN** 用户在 Provider 详情页点击"自定义测试"按钮
- **THEN** 系统打开测试弹窗
- **AND** 弹窗内提供模型 ID、测试提示词、最大输出 tokens 与自定义请求头输入
- **AND** 在用户点击开始测试前不发起请求

#### Scenario: 提交自定义模型 ID 进行测试

- **WHEN** 用户输入模型 ID 并点击开始测试
- **THEN** 系统调用自定义测试 API
- **AND** 在同一个测试弹窗中展示测试结果

#### Scenario: 模型 ID 为空

- **WHEN** 用户未填写模型 ID 就点击开始测试
- **THEN** 系统在模型 ID 输入框下提示必填
- **AND** 不发起测试请求

#### Scenario: 取消自定义测试输入

- **WHEN** 用户关闭测试弹窗
- **THEN** 系统不执行任何测试请求

#### Scenario: 测试结果展示

- **WHEN** 自定义测试完成
- **THEN** 系统以与现有模型测试相同的格式展示结果（协议、成功/失败、延迟、Token、思考内容、正文、结束原因、错误信息）
