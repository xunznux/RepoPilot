# 工程决策

按时间倒序记录采用方案、约束、备选方案与回退方法。关联提交可用 `git log --oneline -- docs/DECISIONS.md` 追踪。

## ADR-007 · D01 · 在适配层复用官方 SDK 的 tool_choice 联合类型

- **选择**　按技术方案第 02 章锁定 `github.com/openai/openai-go/v3 v3.111.0`。沿用 ADR-006 的请求语义，在 `internal/model` 映射为 SDK 的 [ChatCompletionToolChoiceOptionUnionParam](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L3659-L3691)。SDK 类型不进入 `internal/core`。
- **理由**　同一个协议字段可省略、传字符串或传指定函数对象。复用 SDK 能减少维护请求结构与自定义 JSON 编码的工作。代价是新增依赖，需跟踪版本及兼容服务的行为差异。[MarshalUnion](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/param/encoder.go#L151-L176) 在序列化时检查分支互斥，字符串取值、候选范围和响应仍需应用校验。详见 [D01 选型对比](PROGRESS.md#d01-tool-choice)。
- **回退**　若服务协议无法用 SDK 表达，可在适配层改用 `net/http` 和私有请求结构，保留 `core.Model`。复测请求 JSON、错误处理和超时取消，再用真实 doctor 验证按名调用。

## ADR-006 · 2026-12-26 · Model.Generate 按请求接收函数式选项

- **选择**　参考 Eino [Option、WithTools 和 WithToolChoice](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L60-L166)。用 `Generate(ctx, messages, opts...)` 表达一次非流式对话。适配器逐次调用 `ResolveOptions`。同类选项以后者为准，ResolveOptions 统一校验最终配置。工具声明和候选名单切片独立复制，嵌套参数按 ADR-005 只读共享。
- **理由**　`ToolChoice` 控制是否调用，`AllowedToolNames` 控制可选范围。自动和强制模式允许多个候选，空名单表示全部已声明工具。候选名必须已声明、非空且唯一。强制模式至少需要一个工具，doctor 仍显式指定 list_tree 验证按名选择。禁止模式保留声明且不接受候选名单。有工具时默认自动选择，禁止时映射为 `tool_choice=none`。无工具时省略两个协议字段。配置错误用 `ErrInvalidModelOptions` 识别，Schema 转换错误单独处理。
- **消息类型**　目前 `Model.Generate` 直接使用 `Message`，已能表达文本、工具调用和结果回填。多个服务商可通过适配器共用这一类型。若以后需要第二种独立的消息结构，且两种结构共享生成接口，再评估 Eino 的 `BaseModel[M messageType]` 设计。
- **备选与回退**　直接传 `[]ToolSpec` 还需额外表达选择策略。将策略绑定到共享客户端会增加并发隔离成本。若选项间的约束增多，可改为显式传递 `Options`，保留逐请求校验并迁移调用方、适配器与测试。

## ADR-005 · 2026-12-26 · ToolSpec 支持两种参数声明

- **选择**　参考 Eino [ParamsOneOf](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L250-L334)。`internal/core` 优先使用标准库，允许采用与服务商无关的基础库。工具声明使用 `github.com/eino-contrib/jsonschema v1.0.3`，不引入 Agent 框架运行时。模型 SDK 留在适配层。
- **理由**　`ToolSpec.Params` 通过 `ParameterInfo` 或 `*jsonschema.Schema` 构造。简写支持必填、枚举、嵌套和最小长度，生成的对象禁止额外字段。复杂约束可直接使用 Schema 的类型化字段。适配器统一调用 `ToJSONSchema()`，无参工具可省略 `Params`。
- **边界与回退**　完整入口只检查顶层对象类型，返回共享指针，调用方须按只读使用。模型生成的 `FunctionCall.Arguments` 仍用 `json.RawMessage` 保存，执行前另行校验。若需移除该依赖，可恢复修订 146 的原始 JSON 入口和返回类型，复测两种声明序列化后的等价性及适配器。

## ADR-004 · 2026-12-26 · 模型响应信息跟随 Message

- **选择**　参考 Eino 锁定版本的 [ResponseMeta](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L452-L461)。约定 `Model.Generate` 返回 `(Message, error)`。模型回复可携带 `ResponseMeta`，记录实际模型 ID、结束原因和可选的 `TokenUsage`。适配器发送历史消息时应排除响应元数据。
- **理由**　普通输入和工具结果无需填充模型用量。服务未报告用量时保留 `Usage == nil`，统计时能区分未知和明确的零值。实际模型 ID 用于 doctor 核实服务端返回的标识。暂不保存概率和明细用量。
- **备选与回退**　修订 144 用 `Turn` 包装消息和用量。若将来一次请求返回多条消息并共享统计量，可恢复请求级包装，迁移用量到该层，更新接口、适配器及回放测试，避免重复计数。

## ADR-003 · 2026-12-25 · Go Module 使用 xunznux.top/repopilot

采用开发者的个人域名，保留小写项目名作为路径，替代 ADR-001 的临时模块名。其他项目可使用同一域名下的不同路径。Git 远端可以单独确定，迁移托管平台时无需改动项目内的 import。

本地开发不依赖域名解析。公开分发时需持续维护域名和 HTTPS，让 `/repopilot?go-get=1` 和包子路径返回匹配的 [go-import 元数据](https://go.dev/ref/mod#vcs-find)。若无法长期维护域名，在首次发布前改用实际托管路径并同步 import。

## ADR-002 · 2026-12-25 · AI 负责维护项目记忆

开发者无需手填记录。开发任务收尾、暂停或受阻时，AI 按 [协作指南](../AGENTS.md) 更新进度，出现长期取舍时更新本文件。中断后由 [接手流程](../.agents/skills/task-bootstrap/SKILL.md) 结合 Git 和复测补记。仅凭 Git 提交无法判断口述、测试与未提交工作的状态，因此暂不引入提交钩子自动生成结论。只读任务不写入。若记录有误，保留真实证据并按 Git 差异纠正相关条目。

## ADR-001 · 2026-12-25 · D00 本地工程基线

- **背景**　空目录，无远端地址。飞书技术方案修订 144 第 02 章建议 Go 1.27.x，开发手册修订 28 要求首周先建最小可复现流程。
- **选择**　起点 `fb499ff` 使用临时模块名（已由 ADR-003 替代），`go.mod` 最低 Go 1.27.0，开发机 1.27.4。
- **取舍**　提前绑定猜测的 GitHub 地址可能引用错误仓库。现在只保留模块、清单、协作文件和离线检查，首个有代码的任务再引入 SDK、go.sum 和包目录。代价是 D00 无法做业务回归，必须明示跳过。
- **验证边界**　D00 的 `make doctor` 仅查变量是否非空。D01 新增真实模型探测时保留独立的离线检查，避免每次本地验收调用付费服务。若 jq 成为额外负担，待 Go 已有清单读取测试后可由它接替结构检查。

## 方案约束 · A 与 A+

沿用技术方案第 01–03、07 章。A 在唯一原生循环下直接调用检索函数，便于逐步调试和独立交付。提前图化会同时引入调度、取消和汇聚语义，使故障归因更难。只保留 Retriever 替换边界，按 D11 任务再定义接口。A+ 若有资格启动，仅改变一次检索的执行方式，回退至 native 时不改模型循环、证据格式或评测输入。此处是设计约束，尚无运行时实现。
