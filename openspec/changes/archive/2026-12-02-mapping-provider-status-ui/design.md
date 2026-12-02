# Design

## Context

见 `proposal.md`。当前后端 `mappingResponse` 同时返回 `enabled`、`forced_disabled`、`disable_reason`，前端在 2026-11-13 的批量优化中移除了强制禁用渲染。现有主规格 `model-mapping` 仍写着 API 排除禁用厂商映射，与实现不一致。

## Goals / Non-Goals

**Goals:**
- 用单一 `status` 表达映射整体有效状态，替代两个级联禁用字段。
- 保留 `enabled` 作为映射自身持久化开关，保证强制禁用期间编辑不丢配置。
- 映射详情页恢复厂商禁用时的置灰与提示。
- 映射对话框厂商下拉置灰提示已禁用厂商并展示付费类型。
- 全站统一协议名称与顺序，消除三处重复标签。
- 修正 `model-mapping` 规格与实现不一致的描述。

**Non-Goals:**
- 不修改数据库结构，不迁移 `model_mappings.enabled`，不重命名或重排存量 Provider 列。
- 不修改路由、统计、级联删除逻辑，不改变模型同步选择端点的功能优先级。
- 不恢复 Keys/MCPs 详情页"父对象禁用 → 子项置灰"的旧行为。

## Decisions

### D1: `enabled` 与 `status` 并存

- `enabled`：映射自身开关，存库，用于编辑表单回显和提交。
- `status`：后端计算的整体有效状态，仅用于前端展示与排序。

计算优先级：

```
status = enabled ? 1 : 0
if Provider != nil && !Provider.Enabled:
    status = -1
else if ProviderModel != nil && ProviderModel.Availability == unavailable:
    status = -2
```

厂商禁用优先于厂商模型失效。后续新增级联原因从 `-3` 继续递减，不再新增响应字段。

替代方案：只保留 `status`。被否决，因为强制禁用期间编辑表单无法回显用户原先的开关，保存时容易覆盖数据库值。

### D2: 前端状态列按 `status` 分流

```
status > 0 / status == 0 → el-switch v-model=row.enabled，可切换
status < 0              → el-switch :model-value=false disabled + tooltip
```

tooltip 按状态码映射：
- `-1` → "厂商已禁用，此映射被强制禁用，无法启用"
- `-2` → "厂商模型已失效，此映射被强制禁用，无法启用"
- 其他负数 → 通用"上游已禁用，此映射被强制禁用，无法启用"

编辑对话框仍用 `mapping.enabled` 初始化开关，提交仍只发送 `enabled`。

### D3: 状态列排序适配数字状态

`sortByStatusThenName` 增加数字状态分支：状态码越大越靠前，使 `1`（启用）在 `0`（禁用）之前，`0` 在负数之前。现有布尔与字符串状态路径不变。

### D4: 映射对话框每次打开重新拉取厂商列表

移除 `providersLoaded` 的永久缓存，每次打开对话框重新请求 `/providers`。理由：厂商启用状态与付费类型可能在其他页面被修改，缓存会导致下拉仍可选中已禁用厂商。请求体量很小。

厂商选项不使用原生 disabled，仅在已禁用厂商的内容上增加置灰样式（降低透明度），保留可选择能力。名称后紧贴显示"已禁用"标签，付费类型 tag（`subscription` / `usage` / `free`）靠右展示，未设置时不展示。

### D5: 厂商类型列改为可伸展宽度

协议标签统一为全称后，模型映射的厂商类型列改为 `min-width="190"`，厂商列表的"支持格式"列同样使用 `min-width="190"`。标签容器使用 flex、`gap`、`flex-wrap`，宽度不足时自动折行，避免被压缩或截断。

### D7: 协议名称与顺序由单一来源维护

新增 `ProviderStyleTags.vue` 组件，按固定顺序渲染：
- `OpenAI Chat Completions`：`openai_chat_completions_base_url` 非空时显示
- `OpenAI Responses`：`openai_responses_base_url` 非空时显示
- `Anthropic Messages`：`anthropic_messages_base_url` 非空时显示

厂商列表、厂商详情、模型映射列表统一使用该组件，避免三处重复维护。测试结果由 `ProtocolTestResult.vue` 通过 i18n 映射协议值：
- `openai` → `OpenAI Chat Completions`
- `responses` → `OpenAI Responses`
- `anthropic` → `Anthropic Messages`

后端 `model_testing.go` 将测试结果追加顺序统一为 openai → responses → anthropic，包括单 Provider 模型测试、自定义模型测试和虚拟模型测试。

### D8: Go 结构体字段顺序与展示一致，但不迁移数据库

`model.Provider` 及 `createProviderRequest`、`updateProviderRequest`、`providerResponse`、`providerBasicResponse`、`provider.Config` 等结构体字段顺序调整为 Chat → Responses → Messages。GORM 列名标签保持不变；AutoMigrate 不会重排存量表列，因此现有数据库列名和顺序不受影响，新建库按新声明顺序建列。

`AutomatedProvider` 的构造参数、模型同步端点选择与协议回退顺序统一为 Chat → Responses → Messages；原生协议仍优先，仅在需要转换时按该顺序回退。所有 `NewAutomatedProvider` 调用点同步调整实参顺序。

### D9: 控制台文案与对话框宽度清理

- Providers 新增/编辑表单的三个 BaseURL 标签使用 i18n，顺序按 D7。
- `Required`、`At least one BaseURL is required` 等硬编码英文改为 i18n。
- 厂商详情中的 `Owned By`、`$x / 1K tokens` 改为 i18n。
- 各列表批量删除确认中的 ` (N items)` 改为统一的 i18n 文案。
- 厂商对话框设置明确宽度（850px），容纳变长后的字段标签与输入内容。

### D6: 级联删除不改代码

`Provider.Delete` 与 `ProviderModel.Delete` 已显式硬删除关联 ModelMapping，与 `delete-strategy` 规格一致。本次只增加验证任务，防止未来回归。

## Risks / Trade-offs

- **API 字段变更** → 移除 `forced_disabled`/`disable_reason` 属于响应破坏性变更；已确认当前仅管理端前端消费这两个字段，影响可控。
- **状态码可读性** → 负数编码需要文档约束；在规格和常量注释中固定含义，避免魔法数字扩散。
- **对话框请求变多** → 每次打开多一次 `/providers` 请求；数据量小，换取状态实时性。
- **排序行为变化** → 数字状态排序与旧 `enabled` 排序不同；强制禁用项会排在正常禁用项之后，符合有效状态直觉。
- **协议标签变长** → 全称标签占用更多水平空间；通过共用组件、加宽列和换行缓解，小屏可能出现横向滚动。
- **结构体字段重排** → 新库列顺序与旧库不同；这是预期行为，列名不变，代码不使用位置依赖的数据库访问。

## Migration Plan

1. 后端先返回 `status`，前端同步切换；同一次发布内完成，不保留旧字段兼容层。
2. 无数据库迁移；回滚只需回退代码。