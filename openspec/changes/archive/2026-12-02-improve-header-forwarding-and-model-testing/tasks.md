# Tasks

## 1. 后端请求头透传

- [x] 1.1 在 `server/internal/provider` 新增统一的请求头透传 helper 与黑名单常量，覆盖逐跳头、凭据、传输与来源四类；用表驱动单元测试验证每类头被剔除、非黑名单头被保留
- [x] 1.2 将 helper 接入 9 个上游请求构造点（OpenAI、Anthropic、Responses 的原生与跨协议转换路径），并验证每个构造点在上游请求中保留客户端 `x-opencode-session`
- [x] 1.3 调整鉴权头写入顺序为“透传 → 自定义头 → Provider 鉴权 → Content-Type”，用单元测试验证客户端 `Authorization`/`x-api-key` 不会到达上游
- [x] 1.4 验证 `Accept-Encoding` 与 `Content-Length` 不透传后，流式与非流式响应仍正常解码，运行现有 provider 测试

## 2. 测试接口与结果

- [x] 2.1 扩展测试请求结构，支持可选 `custom_headers` 与 `max_tokens`；`TestProviderModel`、`TestModel` 使用容忍空 body 的绑定方式，验证不传 body 的旧调用仍成功
- [x] 2.2 实现自定义头校验（头名 token 规则、拒绝 CRLF、拒绝黑名单头），用单元测试覆盖合法头、非法头名、CRLF 值、`Authorization`/`Host`/`Accept-Encoding` 等拒绝场景
- [x] 2.3 实现最大输出 tokens 的默认值 4096、范围 1~32768 校验与 `ProviderModel.MaxOutput` 截断，并映射到三种协议的字段；用单元测试覆盖默认、显式值、越界、模型上限截断
- [x] 2.4 在 `executeTest` 中将自定义头写入 `testCtx.Request.Header`，验证测试请求能通过统一透传 helper 到达上游
- [x] 2.5 扩展测试结果提取：新增 `reasoning` 与 `finish_reason`，按 OpenAI/Anthropic/Responses 三种协议解析；用样例响应单元测试覆盖“正文为空但思考非空”和 `length` 结束原因
- [x] 2.6 确认测试自定义头与思考内容不写入 `model_logs`，检查日志输出中不包含这些值

## 3. 前端测试界面

- [x] 3.1 新增共享组件 `TestOptionsPanel.vue`，提供自定义头键值对编辑与最大输出 tokens 输入；用组件构建或最小渲染验证空行被忽略、默认值 4096
- [x] 3.2 将 `Providers/Detail.vue` 的 Provider 模型测试与自定义模型测试改为“先配置后执行”，点击测试只打开弹窗，点击开始测试才发请求
- [x] 3.3 将 `Models/Detail.vue` 的测试弹窗接入同一组件与交互，并移除 `Models/index.vue` 列表页测试入口，验证测试统一从详情页发起
- [x] 3.4 实现 `localStorage` 记忆，按 `provider:<id>` 与 `model:<id>` 分区；验证重新打开弹窗恢复上次输入、损坏数据回退默认值
- [x] 3.5 在测试结果中展示思考内容与结束原因，正文为空时展示思考，结束原因为长度上限时显示提示；补充 `zh.ts`/`en.ts` 文案并验证前端构建通过
- [x] 3.6 测试选项增加可配置提示词，默认沿用“简短介绍一下自己。”；后端写入 OpenAI/Anthropic 的 `messages` 与 Responses 的 `input`，并用单元测试验证默认值、自定义值与超长校验
- [x] 3.7 精简测试弹窗：提示词与最大 tokens 同一行，请求头默认一行且末行“+”、其余行“-”，提交前过滤空行；更新中英文文案并验证前端构建通过
- [x] 3.8 将自定义模型测试的模型 ID 输入合并进同一个测试弹窗，校验空值并验证构建通过
- [x] 3.9 为模型 ID、测试提示词与最大输出增加前端校验，校验失败时在字段下提示且不发起请求；验证前端构建通过

## 4. 集成验证

- [x] 4.1 运行 `go test ./...` 与 `go vet ./...`，确认后端全部通过
- [x] 4.2 在本地启动前后端，手工验证真实请求透传 `x-opencode-session`、模型测试自定义头生效、思考内容与结束原因展示正常
- [x] 4.3 使用 OpenCode Go Provider 执行一次真实请求与一次模型测试，确认不再返回 `MissingSessionID`，并记录验证结果

## Workflow follow-up

- 实现完成后运行 `openspec validate "improve-header-forwarding-and-model-testing" --strict`。
- 项目评审通过后归档该 change。