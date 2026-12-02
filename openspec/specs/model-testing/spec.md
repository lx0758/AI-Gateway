# model-testing 规格

## Purpose

定义模型测试能力：Provider 模型与虚拟模型（映射组合）的测试 API、测试执行行为与 Provider 逻辑复用。

## Requirements

### Requirement: Provider 模型测试 API

系统 SHALL 提供 API 端点来测试特定的 Provider 模型，同时支持对数据库中不存在的模型进行自定义测试。

```
POST /api/v1/providers/:id/models/:model_id/test
POST /api/v1/providers/:id/test-custom
```

#### Scenario: 使用 OpenAI 协议测试 Provider 模型

- **WHEN** Provider 配置了 OpenAIChatCompletionsBaseURL
- **THEN** 系统使用 OpenAI Chat Completions 协议执行测试
- **AND** 返回测试结果，包含延迟、Token 数、响应内容

#### Scenario: 使用 Anthropic 协议测试 Provider 模型

- **WHEN** Provider 配置了 AnthropicMessagesBaseURL
- **THEN** 系统使用 Anthropic Messages 协议执行测试
- **AND** 返回测试结果，包含延迟、Token 数、响应内容

#### Scenario: 使用 Responses 协议测试 Provider 模型

- **WHEN** Provider 配置了 OpenAIResponsesBaseURL
- **THEN** 系统使用 Responses 协议执行测试
- **AND** 返回测试结果，包含延迟、Token 数、响应内容

#### Scenario: 同时测试多种协议的 Provider 模型

- **WHEN** Provider 同时配置了 OpenAIChatCompletionsBaseURL、AnthropicMessagesBaseURL、OpenAIResponsesBaseURL 中的多个
- **THEN** 系统为每个已配置的协议各执行一次测试
- **AND** 返回对应的多个测试结果

#### Scenario: 测试失败返回错误

- **WHEN** 测试请求失败（连接错误、超时、API 错误）
- **THEN** 系统返回 success=false 并附带错误消息

#### Scenario: Provider 不存在

- **WHEN** Provider ID 不存在
- **THEN** 系统返回 404 错误

#### Scenario: Provider 模型不存在

- **WHEN** 该 Provider 的模型 ID 不存在
- **THEN** 系统返回 404 错误

### Requirement: 虚拟模型测试 API

系统 SHALL 提供 API 端点来测试虚拟模型（别名）及其所有映射。

```
POST /api/v1/models/:id/test
```

#### Scenario: 测试具有单个映射的虚拟模型

- **WHEN** 模型有一个启用的映射
- **THEN** 系统执行该映射的测试
- **AND** 返回测试结果，包含 Provider 和模型详细信息

#### Scenario: 测试具有多个映射的虚拟模型

- **WHEN** 模型有多个启用的映射
- **THEN** 系统按权重顺序为每个映射执行测试
- **AND** 返回所有测试结果，按权重排序

#### Scenario: 测试具有禁用映射的虚拟模型

- **WHEN** 模型有禁用的映射
- **THEN** 系统跳过禁用的映射
- **AND** 仅测试启用的映射

#### Scenario: 虚拟模型不存在

- **WHEN** 模型 ID 不存在
- **THEN** 系统返回 404 错误

#### Scenario: 虚拟模型没有启用的映射

- **WHEN** 模型没有启用的映射
- **THEN** 系统返回空的测试数组

### Requirement: 测试执行行为

系统 SHALL 使用请求中提供的可选测试选项执行测试请求，未提供时使用默认值，测量延迟、提取 Token 使用量与响应内容，并在请求超时（30 秒）时返回超时错误。

#### Scenario: 测试使用固定消息

- **WHEN** 执行测试且未提供测试提示词
- **THEN** 系统向模型发送默认提示词 "简短介绍一下自己。"
- **AND** 默认设置最大输出 tokens 为 4096
- **AND** 设置 stream 为 false

#### Scenario: 测试使用请求指定的提示词

- **WHEN** 测试请求提供 `prompt`
- **THEN** 系统以该提示词作为测试消息
- **AND** OpenAI Chat 与 Anthropic 使用 `messages`，Responses 使用 `input`

#### Scenario: 提示词超长

- **WHEN** 测试请求提供的 `prompt` 超过 10000 个字符
- **THEN** 系统拒绝请求并返回 400 错误

#### Scenario: 测试使用请求指定的最大输出 tokens

- **WHEN** 测试请求提供 `max_tokens` 且值在允许范围内
- **THEN** 系统以该值作为 OpenAI Chat 与 Anthropic 的 `max_tokens`、Responses 的 `max_output_tokens`

#### Scenario: 最大输出 tokens 受模型上限约束

- **WHEN** 测试请求提供的 `max_tokens` 超过 `ProviderModel.MaxOutput` 且该值大于 0
- **THEN** 系统使用 `ProviderModel.MaxOutput` 作为实际值

#### Scenario: 最大输出 tokens 越界

- **WHEN** 测试请求提供的 `max_tokens` 小于 1 或大于 32768
- **THEN** 系统拒绝请求并返回 400 错误

#### Scenario: 测试测量延迟

- **WHEN** 执行测试时
- **THEN** 系统记录延迟（毫秒）

#### Scenario: 测试提取 Token 使用量

- **WHEN** 测试响应包含 Token 使用量
- **THEN** 系统提取 input_tokens 和 output_tokens

#### Scenario: 测试提取响应内容

- **WHEN** 测试成功
- **THEN** 系统提取响应文本内容

#### Scenario: 测试超时

- **WHEN** 测试请求超过 30 秒
- **THEN** 系统返回超时错误

### Requirement: 测试代码复用现有的 Provider 逻辑

系统 SHALL 复用现有的 Provider 请求执行逻辑，而不是为测试实现独立的 HTTP 客户端。

#### Scenario: 测试使用 httptest 上下文

- **WHEN** 执行测试时
- **THEN** 系统使用 httptest.NewRecorder 和 gin.CreateTestContext 创建 gin.Context
- **AND** 调用现有的 Provider.ExecuteOpenAIRequest 或 ExecuteAnthropicRequest

### Requirement: 测试接口接受可选测试选项

系统 SHALL 允许 Provider 模型测试与虚拟模型测试的请求体携带可选字段 `custom_headers`（对象）、`prompt`（字符串）与 `max_tokens`（整数）。请求体为空时 SHALL 使用默认测试选项。

#### Scenario: 省略测试选项

- **WHEN** 测试请求不携带请求体或携带空的 `custom_headers`
- **THEN** 系统使用默认测试选项执行测试

#### Scenario: 测试请求携带自定义头

- **WHEN** 测试请求携带 `custom_headers: {"x-opencode-session": "test-abc"}`
- **THEN** 系统将该头写入测试请求
- **AND** 该头随透传规则到达上游

#### Scenario: 测试请求携带提示词

- **WHEN** 测试请求携带 `prompt: "只回复 OK"`
- **THEN** 系统将该提示词作为本次测试的模型输入

#### Scenario: 自定义头包含非法字符

- **WHEN** 自定义头的名称包含非法字符，或值包含回车、换行
- **THEN** 系统拒绝请求并返回 400 错误

#### Scenario: 自定义头包含黑名单头

- **WHEN** 自定义头包含 `Authorization`、`x-api-key`、`Cookie`、`Host`、`Content-Length`、`Accept-Encoding` 或逐跳头
- **THEN** 系统拒绝请求并返回 400 错误

### Requirement: 测试结果包含思考内容与结束原因

系统 SHALL 在测试结果中返回模型可见正文 `response`、思考内容 `reasoning` 与结束原因 `finish_reason`，并按上游协议提取对应字段。

#### Scenario: OpenAI 协议提取思考内容

- **WHEN** OpenAI Chat 响应包含 `reasoning_content` 或 `reasoning`
- **THEN** 测试结果的 `reasoning` 包含该思考文本
- **AND** `finish_reason` 取自响应的结束原因

#### Scenario: Anthropic 协议提取思考内容

- **WHEN** Anthropic 响应包含 `thinking` 内容块
- **THEN** 测试结果的 `reasoning` 包含该思考文本
- **AND** `finish_reason` 取自 `stop_reason`

#### Scenario: Responses 协议提取思考内容

- **WHEN** Responses 响应包含 reasoning item
- **THEN** 测试结果的 `reasoning` 包含该 reasoning 摘要文本
- **AND** `finish_reason` 取自响应状态或不完整原因

#### Scenario: 正文为空但存在思考内容

- **WHEN** 测试响应的可见正文为空且思考内容非空
- **THEN** 测试结果仍返回非空的 `reasoning`
- **AND** 界面展示思考内容而非空白

#### Scenario: 达到输出上限

- **WHEN** 测试结果的结束原因表示达到输出长度上限
- **THEN** 界面提示思考过程可能占满输出预算

### Requirement: 测试界面先配置后执行

测试界面 SHALL 在用户点击测试后先展示测试选项，不立即发起请求；用户点击开始测试后才调用测试 API。

#### Scenario: 打开测试弹窗不发起请求

- **WHEN** 用户点击测试按钮
- **THEN** 系统打开测试弹窗
- **AND** 在用户点击开始测试前不调用测试 API

#### Scenario: 配置自定义头与最大输出 tokens

- **WHEN** 测试弹窗打开
- **THEN** 提供可增删的键值对自定义请求头输入
- **AND** 提供测试提示词输入，默认值为 "简短介绍一下自己。"
- **AND** 提供最大输出 tokens 输入，默认值为 4096

#### Scenario: 紧凑的测试弹窗布局

- **WHEN** 测试弹窗打开
- **THEN** 测试提示词与最大输出 tokens 位于同一行
- **AND** 自定义请求头默认显示一行

#### Scenario: 自定义请求头行编辑

- **WHEN** 自定义请求头显示多行
- **THEN** 最后一行的右侧显示“+”按钮，用于新增一行
- **AND** 其余行的右侧显示“-”按钮，用于删除该行

#### Scenario: 提交前过滤空请求头

- **WHEN** 用户提交测试
- **THEN** 名称为空的请求头行不会写入请求
- **AND** 仅非空请求头随测试请求发送

#### Scenario: 开始测试

- **WHEN** 用户点击开始测试
- **THEN** 系统以当前测试选项调用测试 API
- **AND** 展示思考内容、正文、结束原因、延迟与 Token 数

#### Scenario: 前端校验测试提示词

- **WHEN** 用户清空测试提示词或输入超过 10000 个字符后点击开始测试
- **THEN** 系统在提示词输入框下提示错误
- **AND** 不发起测试请求

#### Scenario: 前端校验最大输出

- **WHEN** 用户输入的最大输出小于 1 或大于 32768 后点击开始测试
- **THEN** 系统在最大输出输入框下提示允许范围
- **AND** 不发起测试请求

### Requirement: 测试入口仅位于详情页

模型列表页 SHALL NOT 提供测试入口；Provider 详情页与模型详情页 SHALL 提供按需发起的测试入口。

#### Scenario: 模型列表页不提供测试

- **WHEN** 用户浏览模型列表页
- **THEN** 列表行不展示测试按钮
- **AND** 用户需进入模型详情页发起测试

#### Scenario: Provider 详情页按需测试

- **WHEN** 用户进入 Provider 详情页
- **THEN** 可对单个 Provider 模型发起测试
- **AND** 可对自定义模型 ID 发起测试

#### Scenario: 模型详情页按需测试

- **WHEN** 用户进入模型详情页
- **THEN** 可对单个映射发起测试

### Requirement: 测试选项记忆与共享

测试界面 SHALL 在浏览器本地记住上次使用的测试选项，并按 Provider 区分；同一次虚拟模型测试的所有映射 SHALL 共用同一份测试选项。

#### Scenario: 记住上次输入

- **WHEN** 用户再次打开同一 Provider 的测试弹窗
- **THEN** 自定义头与最大输出 tokens 使用上次保存的值

#### Scenario: 多映射共用测试选项

- **WHEN** 虚拟模型测试包含多个映射
- **THEN** 所有映射的测试请求使用同一份自定义头与最大输出 tokens

### Requirement: 测试结果协议名称与顺序统一

系统 SHALL 在模型测试结果中使用统一协议名称：OpenAI Chat Completions、OpenAI Responses、Anthropic Messages，并按该顺序返回和展示同一次测试中的多个协议结果。

#### Scenario: 多协议测试结果顺序
- **WHEN** Provider 同时配置了 OpenAI Chat Completions、OpenAI Responses 与 Anthropic Messages 端点
- **AND** 管理员对某个模型发起测试
- **THEN** 测试结果依次返回 OpenAI Chat Completions、OpenAI Responses、Anthropic Messages
- **AND** 虚拟模型测试中每个映射的协议结果也遵循该顺序

#### Scenario: 测试结果标签名称
- **WHEN** 测试结果展示在界面上
- **THEN** 协议标签显示为 `OpenAI Chat Completions`、`OpenAI Responses`、`Anthropic Messages`
- **AND** 不再显示 `OPENAI`、`ANTHROPIC`、`RESPONSES` 这类原始协议值
