# Proposal

## Why

网关在构造上游请求时只设置 `Authorization` 与 `Content-Type`，导致客户端请求头全部丢失。OpenCode Go 等上游要求 `x-opencode-session` 会话头，真实流量因此返回 `400 MissingSessionID`；同时模型测试使用手工构造的请求，无法补充上游要求的头，且固定 `max_tokens=100` 常被推理模型的思考过程耗尽，测试结果显示不出模型正文。

## What Changes

- 网关向上游转发客户端请求头时采用“全量透传 + 黑名单剔除”：默认复制全部请求头，剔除逐跳头、鉴权/Cookie、`Host`、`Content-Length`、`Accept-Encoding`、`X-Forwarded-For` 等会破坏转发或泄露网关凭据的头；鉴权头由网关在最后按上游配置写入，自定义头不能覆盖。
- 模型测试界面改为“先配置、后测试”：点击测试先打开弹窗，用户可填写可选的自定义请求头、测试提示词与最大输出 tokens，点击开始测试后才发起请求。
- 测试选项（自定义头、测试提示词、最大输出 tokens）在浏览器 `localStorage` 中记住上次输入，按 Provider 区分；一次虚拟模型测试的所有映射共用同一份选项。
- 测试提示词默认沿用现有的“简短介绍一下自己。”，并允许在测试弹窗中修改。
- 测试弹窗采用紧凑布局：自定义请求头默认折叠，提示词、最大输出 tokens 与测试按钮集中展示。
- 移除模型列表页的测试入口，测试统一在 Provider 详情页与模型详情页按需发起。
- 测试请求的最大输出 tokens 由固定 100 改为可配置，默认 4096，并受 `ProviderModel.MaxOutput` 约束。
- 测试结果新增思考内容与结束原因：提取 OpenAI 的 `reasoning_content`/`reasoning`、Anthropic 的 `thinking` 块、Responses 的 reasoning item，并展示 `finish_reason`/`stop_reason`；命中长度上限时给出明确提示。
- 不实现“关闭思考”，不提供额外请求体 JSON，不把测试头写入 Provider 配置。

## Capabilities

### New Capabilities

- `request-header-forwarding`: 定义网关向各类上游转发客户端请求头时的透传范围、黑名单剔除规则与鉴权头覆盖顺序。

### Modified Capabilities

- `model-testing`: 测试执行参数由固定值改为可配置的测试选项；测试结果增加思考内容与结束原因；测试界面改为先配置后执行。
- `custom-model-testing`: 自定义模型测试 API 接受可选的测试选项（自定义请求头、最大输出 tokens），并在测试结果中返回思考内容与结束原因。

## Impact

- 后端：`server/internal/provider/` 下 9 个上游请求构造点接入统一的请求头转发 helper；`server/internal/handler/model_testing.go` 增加测试选项解析、头部注入、最大输出 tokens 与结果提取。
- 前端：`web/src/views/Providers/Detail.vue`、`web/src/views/Models/index.vue`、`web/src/views/Models/Detail.vue` 的测试弹窗改为先配置后执行，并新增共享的测试选项组件；`web/src/locales/` 增加文案。
- API：`POST /api/v1/providers/:id/test-custom`、`POST /api/v1/providers/:id/models/:mid/test`、`POST /api/v1/models/:id/test` 接受可选的 `custom_headers` 与 `max_tokens` 请求字段。
- 依赖：无新增第三方依赖。