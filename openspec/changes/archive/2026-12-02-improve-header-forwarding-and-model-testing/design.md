# Design

## Context

见 `proposal.md`。当前实现的关键约束：

- Provider 层的 9 个上游请求构造点全部只设置鉴权与 `Content-Type`，需要统一接入透传逻辑；
- 真实请求的客户端头可从 `gin.Context` 读取，测试请求由 `httptest` 手工构造，两者都通过 `c.Request.Header` 暴露请求头；
- 测试接口已统一收敛到 `executeTest`，它是注入测试头与测试参数的最小改动点；
- 前端三个测试入口（Provider 详情、虚拟模型列表、虚拟模型详情）目前点击即发请求，需要改为先配置后执行。

## Goals / Non-Goals

**Goals:**

- 用一套黑名单规则覆盖真实请求与测试请求，网关不依赖具体客户端品牌；
- 测试界面可配置自定义头与最大输出 tokens，并让思考内容与结束原因可见；
- 以共享组件与统一 helper 降低三个前端弹窗和后端 9 个请求点的重复。

**Non-Goals:**

- 不实现“关闭思考”或任意请求体覆盖；
- 不把测试选项持久化到数据库或 Provider 配置；
- 不改变响应头处理策略（除现有 Content-Type 外不新增响应头透传）。

## Decisions

### D1. 采用“全量复制 + 黑名单剔除”的请求头转发

在 `server/internal/provider` 新增 helper，例如 `applyClientHeaders(c *gin.Context, req *http.Request)`：

1. 遍历 `c.Request.Header`，复制到 `req.Header`；
2. 跳过黑名单；
3. 由调用方在 helper 之后写入鉴权与 `Content-Type`。

黑名单分四类：

| 类别 | 头 |
|---|---|
| 逐跳/连接 | `Connection`、`Proxy-Connection`、`Keep-Alive`、`Proxy-Authenticate`、`Proxy-Authorization`、`TE`、`Trailer`、`Transfer-Encoding`、`Upgrade` |
| 凭据 | `Authorization`、`x-api-key`、`Cookie` |
| 传输 | `Host`、`Content-Length`、`Accept-Encoding` |
| 来源 | `X-Forwarded-For`、`X-Real-IP`、`Forwarded` |

选择黑名单而非白名单：网关不需要认识 OpenCode、Claude Code 等客户端，任意厂商会话头与特性头自动通过；代价是黑名单必须完整，采用集中常量便于审计。

`Accept-Encoding` 必须剔除：Go Transport 仅在自行添加该头时才自动解压响应，透传后上游可能返回 gzip，而网关当前不回传 `Content-Encoding`，客户端会收到乱码。

### D2. 鉴权头最后写入

调用顺序固定为：

```text
创建上游 Request
  -> applyClientHeaders  (复制非黑名单头)
  -> 写入测试自定义头（仅测试路径）
  -> 写入 Provider 鉴权头
  -> 写入 Content-Type: application/json
```

鉴权最后写入，保证任何客户端头或测试自定义头都无法覆盖 Provider 凭据，也不会把网关 API Key 泄露给上游。

### D3. 测试选项使用请求体可选字段，不落库

三个测试接口统一接受：

```json
{
  "custom_headers": {"x-opencode-session": "test-abc"},
  "max_tokens": 4096
}
```

- `TestCustomModel` 扩展现有请求结构体；
- `TestProviderModel` 与 `TestModel` 使用“容忍空 body”的绑定：`Content-Length == 0` 或解码得到 `io.EOF` 时视为未提供；
- 测试选项只存在于本次请求的内存中，不写数据库、不写日志。

### D4. 测试自定义头做最小安全校验

即使只用于测试，也拒绝：

- 头名不符合 RFC token 字符规则；
- 头值包含 `\r` 或 `\n`；
- 黑名单中的头，以及 `Content-Type`（由网关统一设置）。

其余头允许，包括网关不认识的 `x-*` 头。校验在 handler 层完成，失败返回 400。

### D5. 测试请求复用真实请求的透传链路

`executeTest` 在构造 `testCtx` 后，将校验过的自定义头写入 `testCtx.Request.Header`。Provider 层随后通过 `applyClientHeaders` 统一带出，因此测试路径与真实路径共用同一套转发规则，不需要为测试单独写 HTTP 逻辑。

### D6. 测试提示词与最大输出 tokens

- 测试提示词默认使用现有的“简短介绍一下自己。”，请求显式提供时覆盖；
- 提示词去空白后为空时回退默认值，长度上限 10000 字符；
- 提示词分别作为 OpenAI/Anthropic 的 `messages` 内容与 Responses 的 `input`；
- 最大输出 tokens 默认值 4096；请求显式提供时覆盖；
- 允许范围 1 ~ 32768，越界返回 400；
- 若 `ProviderModel.MaxOutput > 0`，实际值取 `min(请求值, MaxOutput)`；
- 最终按测试协议映射：OpenAI Chat / Anthropic 使用 `max_tokens`，Responses 使用 `max_output_tokens`。

选择 4096 作为默认值：当前 100 常被思考过程耗尽；4096 能容纳常见思考长度，同时测试成本与延迟可控。

### D7. 结果提取扩展为正文、思考、结束原因

新增结果结构（概念）：

```go
type protocolTestResult struct {
    // ...existing
    Reasoning    string `json:"reasoning"`
    FinishReason string `json:"finish_reason"`
}
```

提取规则：

| 协议 | 正文 | 思考 | 结束原因 |
|---|---|---|---|
| OpenAI Chat | `choices[0].message.content`（兼容字符串与数组） | `reasoning_content` 或 `reasoning` | `finish_reason` |
| Anthropic | 所有 `text` 块拼接 | 所有 `thinking` 块拼接 | `stop_reason` |
| Responses | 所有 `output_text` 拼接 | reasoning item 的摘要文本 | `status` / `incomplete_details.reason` |

界面在正文为空且思考非空时展示思考；结束原因表示长度上限时给出“思考可能占满输出预算”的提示。

### D8. 前端测试弹窗统一为“先配置、后执行”

新增共享组件 `TestOptionsPanel.vue`，包含：

- 测试提示词与最大输出 tokens 位于同一行，提示词默认“简短介绍一下自己。”；
- 自定义请求头默认显示一行；
- 请求头最后一行右侧为“+”新增按钮，其余行右侧为“-”删除按钮；
- 提交前按名称过滤空行，仅发送非空请求头；
- 提交前做前端校验：模型 ID 必填、提示词非空且不超过 10000 字符、最大输出为 1~32768 的整数；校验失败时在对应字段下提示且不发起请求。

两个测试入口复用该组件：Provider 详情页与模型详情页。模型列表页不再提供测试入口，避免一次触发全部映射测试。

交互流程：

```text
点击测试
  -> 打开紧凑弹窗（不请求）
  -> 用户填写提示词 / 最大 tokens / 可选请求头
  -> 点击“开始测试”
  -> 调用测试 API 并展示结果
```

Provider 自定义模型测试的模型 ID 输入合并进同一个测试弹窗，不再使用独立的输入对话框。

### D9. 测试选项记忆按测试对象分区

使用 `localStorage` 保存，键设计：

```text
ag:test-options:provider:<providerId>   // Provider 模型测试与自定义测试
ag:test-options:model:<modelId>         // 虚拟模型测试
```

同一次虚拟模型测试的所有映射共用同一份选项；读取失败或 JSON 损坏时回退默认值。

## Risks / Trade-offs

- [黑名单遗漏导致凭据泄露] → 黑名单集中定义并覆盖四类头；鉴权头最后写入，即使透传层出现 `Authorization` 也会被覆盖。
- [透传未知头导致上游拒绝] → 真实请求来自客户端，测试头由管理员填写；绝大多数上游忽略未知头，异常时测试结果会显示上游错误。
- [透传 `User-Agent` 暴露客户端身份] → 这是预期行为；OpenCode Go 等上游要求客户端标识，网关不再伪造统一 UA。
- [`max_tokens=4096` 导致测试变慢或费用增加] → 仅测试路径使用；可取模型 `MaxOutput` 上限，用户可调低。
- [思考内容可能包含敏感信息] → 仅展示在管理员测试界面，不写入模型调用日志。
- [前端三个弹窗行为变更] → 统一组件与相同交互，减少不一致；保留原有结果展示结构，仅新增字段。

## Migration Plan

1. 先部署后端（请求头透传 + 测试接口可选字段 + 结果字段），旧前端仍可正常调用，因为测试选项全部可选；
2. 再部署前端（先配置后执行的弹窗）；
3. 无需数据库迁移；回滚前端即可恢复旧交互，回滚后端不影响存量数据。

## Open Questions

无。