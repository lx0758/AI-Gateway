# request-header-forwarding Specification

## Purpose

定义网关向 OpenAI、Anthropic、Responses 等上游转发客户端请求头时的透传范围、黑名单剔除规则与鉴权头覆盖顺序，使网关无需认识具体客户端即可保留其会话与身份头。

## Requirements

### Requirement: 默认透传客户端请求头

系统 SHALL 默认将客户端请求头复制到上游请求，仅剔除黑名单中的头。未列入黑名单的头 SHALL 原样透传，包括网关不认识的厂商会话头（如 `x-opencode-session`）、`User-Agent` 与协议特性头（如 `anthropic-beta`）。

#### Scenario: 透传客户端会话头

- **WHEN** 客户端请求携带 `x-opencode-session: ses_abc`
- **THEN** 上游请求携带相同的 `x-opencode-session: ses_abc`

#### Scenario: 透传客户端 User-Agent

- **WHEN** 客户端请求携带 `User-Agent: opencode/2.0`
- **THEN** 上游请求携带相同的 `User-Agent: opencode/2.0`

#### Scenario: 未携带的头不额外生成

- **WHEN** 客户端请求未携带某个非黑名单头
- **THEN** 网关不为该头生成默认值或空值

### Requirement: 剔除凭据与代理类请求头

系统 SHALL 在透传前剔除 `Authorization`、`x-api-key` 与 `Cookie`，避免把网关自身的凭据或会话 Cookie 泄露给上游。

#### Scenario: 客户端鉴权头不转发

- **WHEN** 客户端使用网关 API Key 发起请求
- **THEN** 上游请求不包含客户端原始的 `Authorization` 与 `x-api-key`
- **AND** 网关随后按上游配置写入新的鉴权头

#### Scenario: Cookie 不转发

- **WHEN** 客户端请求携带 `Cookie`
- **THEN** 上游请求不包含该 `Cookie`

### Requirement: 剔除传输与来源类请求头

系统 SHALL 在透传前剔除逐跳头（`Connection`、`Keep-Alive`、`Proxy-Authenticate`、`Proxy-Authorization`、`TE`、`Trailer`、`Transfer-Encoding`、`Upgrade`）、`Host`、`Content-Length`、`Accept-Encoding` 以及 `X-Forwarded-For`、`X-Real-IP`、`Forwarded`。

#### Scenario: 请求体长度由网关重新计算

- **WHEN** 网关解析并重新序列化请求体
- **THEN** 上游请求不沿用客户端的 `Content-Length`
- **AND** 由网关按新请求体设置正确长度

#### Scenario: 响应压缩由网关与传输层处理

- **WHEN** 客户端请求携带 `Accept-Encoding`
- **THEN** 上游请求不包含该头
- **AND** 网关按自身传输策略处理响应压缩

#### Scenario: 客户端来源地址不转发

- **WHEN** 客户端请求携带 `X-Forwarded-For`、`X-Real-IP` 或 `Forwarded`
- **THEN** 上游请求不包含这些头

### Requirement: 鉴权头最后覆盖

系统 SHALL 在完成客户端头透传与自定义头写入后，最后按上游协议写入鉴权头：OpenAI 与 Responses 使用 `Authorization: Bearer <Provider API Key>`，Anthropic 使用 `x-api-key: <Provider API Key>`。

#### Scenario: 实现层配置无法覆盖鉴权

- **WHEN** 透传或测试自定义头中出现 `Authorization` 或 `x-api-key`
- **THEN** 网关最终写入的 Provider 鉴权头生效
- **AND** 客户端凭据不会到达上游

### Requirement: 全部上游协议一致应用

系统 SHALL 对 OpenAI Chat Completions、Anthropic Messages、OpenAI Responses 三种上游协议的原生请求与跨协议转换请求应用同一套透传规则。

#### Scenario: 原生协议请求透传

- **WHEN** 请求目标为任一上游原生协议端点
- **THEN** 该请求按透传规则携带客户端请求头

#### Scenario: 跨协议转换后透传

- **WHEN** 请求经过 OpenAI、Anthropic、Responses 之间的协议转换
- **THEN** 转换后的上游请求仍按透传规则携带客户端请求头

### Requirement: 测试请求复用透传规则

系统 SHALL 对模型测试构造的请求应用同一套透传规则，使测试界面填写的自定义请求头能够到达上游。

#### Scenario: 测试自定义头到达上游

- **WHEN** 模型测试请求携带 `x-opencode-session` 等自定义头
- **THEN** 上游请求携带这些头
- **AND** 黑名单中的头仍被剔除
