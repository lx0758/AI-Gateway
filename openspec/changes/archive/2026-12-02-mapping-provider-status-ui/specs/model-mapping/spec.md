# Spec Delta

## REMOVED Requirements

### Requirement: API 层排除禁用 Provider 的映射

**Reason**: 该描述与当前实现不一致。禁用厂商或失效厂商模型下的映射实际会返回给管理端，用于展示和清理，而不是从 API 响应中排除。新的行为统一由映射整体状态码表达。

**Migration**: 管理端改用 `status` 字段判断映射是否可用；统计仍排除禁用厂商与失效模型，规则不变。

## MODIFIED Requirements

### Requirement: ModelMapping 响应包含 Provider 信息

系统 SHALL 为 ModelMapping 查询 Preload Provider 关系。

#### Scenario: 映射包含 Provider 信息
- **WHEN** API 返回 ModelMapping
- **THEN** 映射包含 provider 对象，带 {id, name, openai_chat_completions_base_url, anthropic_messages_base_url, openai_responses_base_url, billing_type, enabled}
- **AND** UI 可以显示 Provider 名称、协议类型标签与付费类型

## ADDED Requirements

### Requirement: ModelMapping 响应包含整体状态码

系统 SHALL 在 ModelMapping 响应中同时返回映射自身的 `enabled` 与表示整体有效状态的 `status`。`enabled` 保持持久化开关语义，`status` 用于管理端渲染。

状态码定义：
- `1`：映射自身启用且上游可用
- `0`：映射自身被禁用
- `-1`：厂商被禁用导致强制禁用
- `-2`：厂商模型失效导致强制禁用
- `-3` 及以下：预留给其他级联禁用原因

#### Scenario: 映射启用且上游可用
- **WHEN** ModelMapping.enabled=true
- **AND** 关联 Provider.enabled=true
- **AND** 关联 ProviderModel 可用
- **THEN** 响应 status=1

#### Scenario: 映射自身被禁用
- **WHEN** ModelMapping.enabled=false
- **AND** 关联 Provider.enabled=true
- **AND** 关联 ProviderModel 可用
- **THEN** 响应 status=0

#### Scenario: 厂商禁用优先于厂商模型状态
- **WHEN** 关联 Provider.enabled=false
- **THEN** 响应 status=-1
- **AND** 即使关联 ProviderModel 同时失效也返回 -1

#### Scenario: 厂商模型失效
- **WHEN** 关联 Provider.enabled=true
- **AND** 关联 ProviderModel 失效
- **THEN** 响应 status=-2

#### Scenario: 厂商恢复后还原映射自身状态
- **WHEN** 某映射因厂商禁用返回 status=-1
- **AND** 管理员重新启用该厂商
- **THEN** 该映射的 status 恢复为 0 或 1
- **AND** 恢复值取决于映射自身的 enabled 字段，不被强制禁用状态改写

### Requirement: 映射列表按整体状态渲染开关

系统 SHALL 在模型详情页的映射列表中按 `status` 渲染状态开关，而不是只使用 `enabled`。

#### Scenario: 正常状态可切换
- **WHEN** 映射 status=1 或 status=0
- **THEN** 状态开关显示为正常的开启或关闭
- **AND** 管理员可以切换开关

#### Scenario: 厂商禁用时置灰并提示
- **WHEN** 映射 status=-1
- **THEN** 状态开关显示为关闭且不可操作
- **AND** 悬停提示"厂商已禁用"

#### Scenario: 厂商模型失效时置灰并提示
- **WHEN** 映射 status=-2
- **THEN** 状态开关显示为关闭且不可操作
- **AND** 悬停提示"厂商模型已失效"

#### Scenario: 编辑强制禁用映射保留自身开关
- **WHEN** 管理员编辑一个 status 为负数的映射
- **THEN** 编辑表单仍按 `enabled` 回显映射自身的开关状态
- **AND** 保存时使用 `enabled` 字段，不把强制禁用状态写回数据库

### Requirement: 映射对话框标记已禁用厂商

系统 SHALL 在模型映射新增/编辑对话框的厂商下拉中，将已禁用厂商以置灰方式提示，但不阻止管理员选择。

#### Scenario: 已禁用厂商选项置灰
- **WHEN** 管理员打开映射新增/编辑对话框
- **AND** 某厂商 enabled=false
- **THEN** 该厂商选项以置灰样式显示
- **AND** 厂商名称紧邻位置显示"已禁用"标签
- **AND** 该厂商仍可被选择

#### Scenario: 已启用厂商正常显示
- **WHEN** 管理员打开映射新增/编辑对话框
- **AND** 某厂商 enabled=true
- **THEN** 该厂商选项正常显示且可被选择

### Requirement: 映射对话框展示厂商付费类型

系统 SHALL 在映射新增/编辑对话框的厂商选项中展示厂商付费类型。

#### Scenario: 展示付费类型
- **WHEN** 厂商 billing_type 为 subscription、usage 或 free
- **THEN** 该厂商选项展示对应翻译的付费类型标签

#### Scenario: 未设置付费类型
- **WHEN** 厂商 billing_type 为空
- **THEN** 该厂商选项不展示付费类型标签

### Requirement: 映射列表完整展示厂商类型标签

系统 SHALL 在模型详情页的厂商类型列完整展示 OpenAI Chat Completions、OpenAI Responses、Anthropic Messages 协议标签，按该顺序排列，不得因列宽不足而压缩或截断。

#### Scenario: 多协议标签完整显示
- **WHEN** 某映射的厂商同时支持 OpenAI Chat Completions、OpenAI Responses、Anthropic Messages
- **THEN** 三个协议标签全部可见且顺序一致
- **AND** 空间不足时标签换行显示而不是被压缩