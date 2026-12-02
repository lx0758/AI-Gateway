# Spec Delta

## ADDED Requirements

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