# Tasks

## 1. 后端映射状态

- [x] 1.1 `mappingResponse` 移除 `ForcedDisabled`、`DisableReason`，新增 `Status int`，保留 `Enabled bool`；验证 `go build ./...` 通过
- [x] 1.2 `toMappingResponse` 按 D1 优先级计算 `status`：`enabled` 决定 0/1，厂商禁用覆盖为 -1，厂商模型失效覆盖为 -2；验证构造四种组合时响应状态码符合规格
- [x] 1.3 检查仓库内 `forced_disabled`、`disable_reason` 引用并全部清理；验证 `rg "forced_disabled|disable_reason" server web/src` 无残留

## 2. 前端映射状态渲染

- [x] 2.1 `Models/Detail.vue` 的 `Mapping` 接口改为 `enabled: boolean` + `status: number`；验证 `vue-tsc` 无类型错误
- [x] 2.2 状态列按 `status` 渲染：负数显示关闭且禁用开关并按状态码显示 tooltip，0/1 正常绑定 `enabled`；验证 `npm run build` 通过
- [x] 2.3 编辑映射对话框继续用 `mapping.enabled` 初始化，提交只携带 `enabled`；验证强制禁用映射编辑保存后 `enabled` 不被改写
- [x] 2.4 `sortByStatusThenName` 增加数字状态排序分支，状态列改用 `status` 排序且启用项在前；验证三种状态混排时升序为 1、0、负数
- [x] 2.5 补充中英文 i18n：厂商已禁用、厂商模型已失效、通用上游禁用提示；验证界面无缺失翻译 key

## 3. 映射对话框厂商下拉

- [x] 3.1 每次打开映射对话框重新请求厂商列表，移除永久缓存；验证其他页面禁用厂商后重新打开对话框即可看到最新状态
- [x] 3.2 已禁用厂商选项增加置灰样式、名称紧邻显示"已禁用"标签但保留可选能力；验证置灰、标签位置与可选择行为
- [x] 3.3 厂商选项展示付费类型 tag（套餐 / 按量付费 / 免费），空值不展示；验证三种付费类型与未设置四种数据展示正确

## 4. 厂商类型列布局

- [x] 4.1 模型映射的厂商类型列与厂商列表的支持格式列均改为 `min-width="190"`，协议标签容器使用 flex + gap + flex-wrap；验证同时支持三种协议时标签完整可见、宽度不足时自动折行

## 5. 协议名称与顺序统一

- [x] 5.1 新增 `ProviderStyleTags.vue`，按 OpenAI Chat Completions → OpenAI Responses → Anthropic Messages 顺序渲染标签；验证三种协议组合展示正确
- [x] 5.2 厂商列表、厂商详情、模型映射列表替换为共用组件；验证三处名称、顺序、颜色一致
- [x] 5.3 添加厂商表单三个 BaseURL 标签改为 i18n 全称并按 Chat → Responses → Messages 排列；验证保存值与字段对应关系不变
- [x] 5.4 `ProtocolTestResult.vue` 将协议值映射为 OpenAI Chat Completions / OpenAI Responses / Anthropic Messages；验证不再显示原始大写协议值
- [x] 5.5 `model_testing.go` 三处测试结果追加顺序改为 openai → responses → anthropic；验证单模型、自定义模型、虚拟模型测试结果顺序一致

## 6. Provider 结构体字段顺序

- [x] 6.1 `model.Provider` 及 provider 相关请求/响应结构体的 BaseURL 字段顺序改为 Chat → Responses → Messages，列名与 JSON tag 不变；验证 `go build ./...` 通过
- [x] 6.2 确认未新增数据库迁移、未重命名列；验证存量库启动后列名与顺序不变
- [x] 6.3 `provider_automated.go` 构造参数、模型同步与协议回退顺序改为 Chat → Responses → Messages，并同步所有 `NewAutomatedProvider` 调用点；验证 `go build ./...` 与 `go test ./...` 通过
- [x] 6.4 更新 `provider-multi-style` 规格中的模型同步顺位；验证 `openspec validate --strict` 通过

## 7. 控制台文案清理

- [x] 7.1 Providers 表单 `Required`、`At least one BaseURL is required` 改为 i18n；验证中英文界面无硬编码英文
- [x] 7.2 Providers 详情 `Owned By`、`$x / 1K tokens` 改为 i18n；验证中英文展示正常
- [x] 7.3 各列表批量删除确认中的 ` (N items)` 改为统一 i18n 文案；验证中英文提示正确
- [x] 7.4 厂商新增/编辑对话框设置明确宽度，验证三个长 BaseURL 标签不拥挤

## 8. 集成验证

- [x] 8.1 验证删除厂商会级联硬删除其厂商模型与关联映射：`DELETE /providers/:id` 后映射不存在
- [x] 8.2 验证删除厂商模型会级联硬删除关联映射：`DELETE /providers/:id/models/:mid` 后映射不存在
- [x] 8.3 执行 `cd web && npm run build` 与 `cd server && go build ./...`，确认前后端构建通过
- [x] 8.4 手动回归：禁用厂商后映射开关置灰并提示；重新启用厂商后映射恢复自身 0/1 状态；对话框禁用厂商置灰、名称旁显示"已禁用"但仍可选择；三处协议标签与测试结果名称顺序一致

## Workflow follow-up

- 评审通过后归档本变更。
- 归档后确认 `model-mapping`、`provider-multi-style`、`model-testing` 主规格已采用新描述。