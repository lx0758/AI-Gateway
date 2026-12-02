# Spec Delta

## MODIFIED Requirements

### Requirement: BaseURL 字段按产品名词表命名

系统 SHALL 将三个 BaseURL 字段在数据库列、Go 结构体字段、API JSON 与前端表单中统一按外部产品名词表命名：`openai_chat_completions_base_url`、`openai_responses_base_url`、`anthropic_messages_base_url`。系统 SHALL NOT 提供新旧字段名的自动兼容读取。

#### Scenario: 存量列更名由人工执行
- **WHEN** 运维在部署新版本前手动执行数据库列重命名 DDL，随后部署使用新列名的版本
- **THEN** 系统从新列名读取到原值，功能正常
- **AND** 代码中不存在对旧列名的兼容读取逻辑

#### Scenario: 新增 Responses 列默认为空
- **WHEN** 数据库迁移新增 openai_responses_base_url 列
- **THEN** 该列默认为空字符串，存量 Provider 因不具备原生 Responses 能力而走协议转换

#### Scenario: 表单提供 Responses BaseURL 输入
- **WHEN** 管理员打开 Provider 新增或编辑表单
- **THEN** 表单提供可选的 Responses BaseURL 输入框，与其余两个 BaseURL 输入并列

#### Scenario: 表单字段名称与顺序
- **WHEN** 管理员打开 Provider 新增或编辑表单
- **THEN** 表单依次展示 `OpenAI Chat Completions BaseURL`、`OpenAI Responses BaseURL`、`Anthropic Messages BaseURL` 三个可选输入框
- **AND** 三个字段的提交值仍分别对应 openai_chat_completions_base_url、openai_responses_base_url、anthropic_messages_base_url

#### Scenario: Responses BaseURL 前缀可与 Chat 不一致
- **WHEN** 管理员为智谱类上游配置 OpenAIChatCompletionsBaseURL="https://open.bigmodel.cn/api/paas/v4" 与 OpenAIResponsesBaseURL="https://open.bigmodel.cn/api/v1"
- **THEN** 系统分别存储两个值，Responses 请求按 OpenAIResponsesBaseURL 拼接 `/responses` 路径

### Requirement: Provider 支持多种 API 风格端点

系统 SHALL 允许单个 Provider 同时配置 OpenAI 风格、Anthropic 风格和 Responses 风格的 BaseURL 端点。

#### Scenario: Provider 配置了三种风格
- **WHEN** 管理员创建或更新 Provider，OpenAIChatCompletionsBaseURL="https://api.openai.com/v1"，AnthropicMessagesBaseURL="https://api.anthropic.com/v1"，OpenAIResponsesBaseURL="https://open.bigmodel.cn/api/v1"
- **THEN** 系统存储三个 BaseURL 值
- **AND** Provider 被视为支持 OpenAI、Anthropic 和 Responses 三种 API 风格

#### Scenario: Provider 配置了两种风格
- **WHEN** 管理员创建或更新 Provider，OpenAIChatCompletionsBaseURL="https://api.openai.com/v1"，AnthropicMessagesBaseURL="https://api.anthropic.com/v1"，OpenAIResponsesBaseURL=""
- **THEN** 系统存储 OpenAIChatCompletionsBaseURL、AnthropicMessagesBaseURL 和空的 OpenAIResponsesBaseURL
- **AND** Provider 被视为支持 OpenAI 和 Anthropic 两种 API 风格，不支持原生 Responses

#### Scenario: Provider 配置了单种风格
- **WHEN** 管理员创建 Provider，仅 OpenAIChatCompletionsBaseURL="https://example.com/v1"，其余两个 BaseURL 为空
- **THEN** 系统存储该值和空的其余两个 BaseURL
- **AND** Provider 被视为仅支持 OpenAI API 风格

#### Scenario: Provider 创建验证
- **WHEN** 管理员创建 Provider，OpenAIChatCompletionsBaseURL=""、AnthropicMessagesBaseURL="" 且 OpenAIResponsesBaseURL=""
- **THEN** 系统拒绝请求，返回验证错误 "至少必须提供一个 BaseURL"

#### Scenario: Provider 模型同步使用适当的端点
- **WHEN** 管理员在配置了一个以上 BaseURL 的 Provider 上触发模型同步
- **THEN** 系统按 OpenAI Chat Completions → OpenAI Responses → Anthropic Messages 的顺位选择可用端点
- **AND** 模型在该 Provider 下只存储一次（不重复）

## ADDED Requirements

### Requirement: 控制台协议标签名称与顺序统一

系统 SHALL 在厂商列表、厂商详情与模型映射列表中使用统一的协议标签名称与顺序：OpenAI Chat Completions → OpenAI Responses → Anthropic Messages。

#### Scenario: 厂商支持三种协议
- **WHEN** 厂商同时配置了 OpenAI Chat Completions、OpenAI Responses 与 Anthropic Messages 端点
- **THEN** 列表与详情按 OpenAI Chat Completions、OpenAI Responses、Anthropic Messages 的顺序展示三个标签

#### Scenario: 映射列表完整展示长标签
- **WHEN** 模型映射的厂商同时支持三种协议
- **THEN** 三个全称标签全部可见
- **AND** 空间不足时换行显示而不是被压缩

### Requirement: Provider 结构体字段顺序与展示一致

系统 SHALL 将 Provider 的 BaseURL 字段声明顺序统一为 OpenAI Chat Completions → OpenAI Responses → Anthropic Messages，同时保持列名不变。

#### Scenario: 新建数据库列顺序
- **WHEN** 系统在空数据库上创建 Provider 表
- **THEN** 三个 BaseURL 列按 openai_chat_completions_base_url、openai_responses_base_url、anthropic_messages_base_url 的顺序创建

#### Scenario: 存量数据库不重排
- **WHEN** 系统升级并连接已有 Provider 表
- **THEN** 不执行列重命名或列顺序迁移
- **AND** 现有列名与列顺序保持不变