# Proposal

## Why

模型映射详情页此前在批量优化中移除了"厂商禁用 → 映射开关置灰"的保护，导致被禁用厂商下的映射仍显示为可操作。同时厂商表单、测试结果和列表中的协议名称与顺序不统一，映射对话框无法识别已禁用厂商，也不展示厂商付费类型；"厂商类型"列宽度不足。需要一个统一的映射状态表达，并统一协议命名，避免以后每增加一种级联禁用原因就新增响应字段。

## What Changes

- **映射状态改为单一 `status` 字段**（**BREAKING**，仅管理端 API 响应）
  - `enabled` 继续表示映射自身的持久化开关，用于编辑回显与提交。
  - 新增 `status` 表示前端展示的整体有效状态：`1` 启用、`0` 禁用、`-1` 厂商禁用、`-2` 厂商模型失效，`-3` 起预留其他级联原因。
  - 移除 `forced_disabled`、`disable_reason` 两个响应字段。
  - 前端状态列只按 `status` 渲染：负数时显示灰色关闭开关并提示具体原因，`0/1` 时正常切换。
- **映射 Dialog 厂商下拉**
  - 已禁用厂商在下拉中以置灰样式提示，并在名称紧邻位置显示"已禁用"标签，但仍可被选择。
  - 每个厂商选项展示付费类型（套餐 / 按量付费 / 免费），未设置时不展示。
- **厂商类型列布局**
  - 加宽"厂商类型"列，并让协议标签在空间不足时换行而不是被压缩。
- **协议名称与顺序统一**
  - 添加厂商表单字段改为 `OpenAI Chat Completions BaseURL` → `OpenAI Responses BaseURL` → `Anthropic Messages BaseURL`。
  - 模型测试结果协议标签改为 `OpenAI Chat Completions` → `OpenAI Responses` → `Anthropic Messages`，结果按此顺序展示。
  - 厂商列表、厂商详情、模型映射列表使用同一个协议标签组件，命名与顺序全站一致。
- **Provider 结构体字段顺序**
  - 仅调整 Go 结构体字段声明顺序，不改列名、不做数据库迁移；存量数据库列顺序不变。
  - Provider 模型同步与协议回退顺序统一为 OpenAI Chat Completions → OpenAI Responses → Anthropic Messages。
- **控制台文案清理**
  - 修复 Providers 表单/详情与批量删除中的硬编码英文，统一使用 i18n。
  - 调整厂商对话框宽度，避免变长的 BaseURL 标签拥挤。
- **删除级联确认**
  - 确认删除厂商、删除厂商模型时都会级联删除关联的模型映射；本次不修改该行为，只保留验证任务。
- **规格修正**
  - 修正 `model-mapping` 中"API 层排除禁用 Provider 映射"与实际实现不一致的描述，改为"返回映射并标记级联状态"。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `model-mapping`：映射响应状态字段由 `forced_disabled`/`disable_reason` 改为 `status`；映射详情页按状态渲染开关；映射对话框厂商下拉置灰提示已禁用厂商并展示付费类型；映射列协议标签使用统一名称与顺序。
- `provider-multi-style`：添加厂商表单 BaseURL 字段名称与顺序；Provider 结构体字段顺序与展示顺序一致；存量数据库列名与顺序保持不变。
- `model-testing`：测试结果协议名称与展示顺序统一为 OpenAI Chat Completions → OpenAI Responses → Anthropic Messages。

## Impact

- **后端**：`server/internal/handler/model.go` 的 `mappingResponse` 与 `toMappingResponse`；`server/internal/model/db.go` 与相关 handler 结构体字段顺序；`server/internal/handler/model_testing.go` 测试结果顺序；`server/internal/provider/provider_automated.go` 的同步与协议回退顺序及调用点。
- **前端**：`web/src/views/Models/Detail.vue`、`web/src/views/Providers/index.vue`、`web/src/views/Providers/Detail.vue`、`web/src/components/ProtocolTestResult.vue`、新增协议标签共用组件、`web/src/utils/tableSort.ts`、`web/src/locales/zh.ts`、`web/src/locales/en.ts`。
- **API**：`GET /models`、`GET /models/:id`、映射相关响应移除 `forced_disabled`/`disable_reason`，新增 `status`；测试结果字段名不变，仅返回顺序变化。
- **数据库**：无迁移；`model_mappings.enabled` 保持原样，Provider 列名与存量列顺序不变。
- **级联删除**：已由 `Provider.Delete`、`ProviderModel.Delete` 实现，本次不改代码。