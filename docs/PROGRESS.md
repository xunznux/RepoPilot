# 当前进度

2026-12-26 · 路线 A · 尚无产品版本。D00 单列准备，D01–30 计划 150 小时，实际投入未计时。[技术方案](feishu/TECHNICAL_PLAN.md)修订 150，[AI 手册](feishu/AI_GUIDE.md)修订 29。开发者当前确认的实现选择优先，冲突时按 AGENTS.md 同步本地 Markdown 和飞书技术方案。

## D00 · DONE · 工程准备

从 main 的 `fb499ff` 在 `chore/d00-bootstrap` 建立工程基线。主变更 `28a5f51`，检查修复 `1c0ec86`，见 [ADR-001](DECISIONS.md)。用 `git log -1 --oneline` 确定交接提交，现场状态以 `git status --short --branch` 为准。

### 复现记录

- **协作更新**　`docs/d00-ai-handoff` 从 `502c484` 开始。AGENTS.md 标题改为《RepoPilot 开发与 AI 协作指南》，按 [ADR-002](DECISIONS.md) 由 AI 维护记忆。已更新 README 和 task-bootstrap，`make verify` 和 Skill 格式校验通过。新会话中断补记尚未实测。
- **模块路径已确定**　`chore/d00-module-path` 从 `99030c8` 开始，按 [ADR-003](DECISIONS.md) 使用 `xunznux.top/repopilot`。关闭代理后 `go list -m` 返回新路径，隔离副本中临时内部包导入测试通过。仓库仍无 Go 业务代码。
- **远程安装未验证**　本机和 Google 公共 DNS 查询 `xunznux.top` 返回 NXDOMAIN，HTTPS 请求未成功。当前无 Git 远端。公开安装前需确认真实仓库地址、DNS 和 HTTPS 静态映射，均不阻塞 D01。
- **通过**　macOS arm64，Go 1.27.4、Git 2.50.1、GNU Make 3.81。用 `git clone --no-local . <新目录>` 检出 `1c0ec86`，从新目录执行 `make setup` 和 `make verify`，复查工作区干净。首次在 /tmp 下因路径别名误判，现用文件身份比较，已复测。
- **通过**　Skill 的 `quick_validate.py` 校验通过。按接手步骤核对 Git、文档链接和本地检查。README 的两条 lark-cli 查询可用。未在独立 Codex 新会话验证自动触发。
- **通过**　`cmp` 逐字节比对资料包、飞书方案第 02 章与仓库的 repos.lock。Eino 省略索引规则，WeKnora 仅索引 README、agent 目录及 service 下的 knowledgebase_search*.go，均在 allow 内。临时副本把 SHA 改为 bad，检查按预期失败。用 `git check-ignore` 验证 .env、本地运行记录和 bin 被排除，.env.example 可提交。
- **负例与跳过**　仓库没有 Go 包，`make test` 显示 SKIP。在隔离副本放入临时 Go 测试，确认失败会阻止 verify，改为通过后检查成功。临时测试不入库，无产品测试成绩。
- **未联调**　当前进程缺下面三项，`make doctor` 仅报缺失变量名并非零退出。用虚拟值重跑成功且未回显值。没有调用模型、安装 SDK 或访问数据库。

### 学习记录

本人尚未口述，未评分。

1. 为什么 WeKnora 的 `internal/models/api/embeddings.go` 允许读取却不会入库？
2. 怎样证明 A 的可运行性不依赖 Graph？

## 当前任务 · D01 · IN_PROGRESS · FR01 起点

从干净的 main `3a83d71` 新建 `feat/d01-model-protocol`。已用 lark-cli 核对方案修订 144 的开篇、第 01–03、04（D01）、11 章和手册修订 29 的第 02 章。开工时第 02 章的清单与本地 repos.lock 逐字节一致。

- **FR01 版本更新**　按开发者要求将 [repos.lock](../repos.lock) 中 WeKnora 从 `291ca9f5` 更新为本地 HEAD [`3d8a8142`](https://github.com/Tencent/WeKnora/commit/3d8a814284a4622f48c9353df37044d3c8265142)。Eino、读取和索引范围不变。飞书修订 145 已同步锁清单、命令和引用。GitHub 提交页与本地 SHA 一致，公开 README 的 Git blob ID 与本地一致，D02 参考的 `registry.go` 和 `param_validate.go` 两版无差异。

- **开工复测**　`make verify` 工程检查通过，无 Go 包，测试跳过。`make doctor` 离线检查按预期非零退出，当前进程缺 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY`。协议设计和离线测试可继续。CLI 尚未实现，回放未测，真实联调受阻。

- **调用结构**　按开发者意愿参考 Eino，将方案第 03 章的扁平 `Call` 拆为 `ToolCall`（调用 ID）和内嵌于其 `Function` 字段的 `FunctionCall`（名称、参数）。模型生成的实参仍以 `json.RawMessage` 保存。D01 仅支持非流式函数调用，暂不引入 `Index`、`Type` 和 `Extra`。
- **响应信息**　基础消息与测试已提交为 `1153cef`。本轮在 `internal/core/message.go` 和 `message_test.go` 实现并测试 [ADR-004](DECISIONS.md) 中的 `Message.ResponseMeta` 和 `TokenUsage`。已同步 AGENTS.md、README 和接手 Skill。通过 lark-cli 回读[技术方案修订 145](https://my.feishu.cn/wiki/JHgRwiXceiCvmRkUUA9c4pmBn9c#doxcnwTZsdguxrgQ6wD7GmJVp6b)，38 个更新块的文字和链接符合预期，第 03 章消息类型与代码一致。
- **文档同步**　两份飞书文档已导出至 `docs/feishu/` 并加入 Git 跟踪。用 `lark-cli docs +fetch --scope full --doc-format markdown` 复取核对，106 个标题、24 个代码块、52 张表格和 36 处文内跳转已检查。手册第 1.4 节的白板缺少下载权限，保留飞书直达链接。后续在相同路径更新，手册只从飞书同步。
- **工具声明**　在 `496ec08` 上新增 `internal/core/tool.go`、`tool_test.go`，按 [ADR-005](DECISIONS.md) 支持字段描述与 `*jsonschema.Schema`。在 go.mod 和 go.sum 锁定 `github.com/eino-contrib/jsonschema v1.0.3` 及依赖。AGENTS.md 和 README 已同步。已回读核对飞书修订 147 的 5 个变更块，同步本地方案第 02–04 章。
- **模型接口**　按 [ADR-006](DECISIONS.md) 新增 `internal/core/model.go` 和 `model_test.go`。实现 Model 接口与单次请求的函数式选项，覆盖普通文本、自动选择、按名称强制选择和禁止调用。开发者新增 `ToolChoiceForbidden` 后，离线测试复现了“未知的工具选择策略”，已补齐解析和切换测试。按开发者选择参考 Eino 引入 `AllowedToolNames`，自动和强制模式可限定多个候选，统一校验最终配置。对照 Eino 的 `AgenticModel` 后，开发者确认沿用 `Model` 和 `Message`，暂缓泛型重构。未新增依赖。已回读核对飞书修订 150 的 3 个变更块，同步本地方案第 02–04 章。
- **当前复测**　`go test -count=1 -cover ./internal/core`、`go test -race -count=1 ./internal/core`、`go vet ./internal/core` 和 `make verify` 通过。离线测试覆盖单个及多个候选、名单替换与清除、工具与名单切片并发隔离、无效策略、空白及重复名称、未声明工具。此前 `go mod verify` 通过。两种写法生成等价的 `list_tree` 定义，测试覆盖嵌套参数、循环引用、顶层类型冲突、组合约束和扩展字段。已有消息及用量测试通过。离线 `make doctor` 仍缺上述三项配置。模型适配尚未完成，调用结果回填未实现，回放和真实服务均未测。
- **协议参考**　对照 Eino [Generate 与工具绑定](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L32-L103)、[FunctionCall 与 ToolCall](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L144)、[消息字段](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L503-L532)，画普通文本与指定工具两条请求/响应，标出内部类型、协议转换点和失败输入。独立推演尚未核验。
- **SDK 离线验证**　在 `ce18446` 上按方案修订 150 引入官方 OpenAI Go SDK v3.111.0，更新 go.mod、go.sum 和 README。新增 [tool_choice_test.go](../internal/model/tool_choice_test.go)。`GOPROXY=off go test -count=1 -v ./internal/model`、`go mod verify`、`go vet ./internal/...` 和 `make verify` 通过。已验证字段省略、required 字符串、按名调用对象，以及多个分支同时赋值时报错。未创建客户端，回放和真实服务均未测。
- **按名强制调用**　AI 按开发者委托实现 [namedToolChoice](../internal/model/tool_choice.go)，只处理强制模式且显式指定一个候选名的情况。`GOPROXY=off go test -count=1 -cover -v ./internal/model`、`go vet ./internal/...` 和 `make verify` 通过。6 个映射用例验证了指定函数的请求 JSON、选中第二个声明，以及多候选、未指定、自动和禁止时返回零值与 false。独立讲解待核验。
- **工具选择策略**　在 `9e173a1` 上，AI 按委托实现 [toToolChoice](../internal/model/tool_choice.go)，复用按名调用分支，并通过 SDK 的 OfAuto 编码 auto、required 和 none。[TestToToolChoice](../internal/model/tool_choice_test.go) 的 8 个离线用例验证请求 JSON，包括无工具时省略整个字段、强制模式下只声明一个工具但未指定名称时仍用 required。`GOPROXY=off go test -count=1 -cover ./internal/model` 通过，语句覆盖率 100%。`go vet ./internal/...` 和 `make verify` 通过。未联调真实模型。
- **下一步**　将 `ToolSpec` 转为 SDK 的工具声明，按 `AllowedToolNames` 过滤候选，验证 `list_tree` 的参数定义。普通文本请求和历史消息中 ResponseMeta 的过滤待做。
- **停止条件**　实现后才运行 `go run ./cmd/repopilot doctor`。显示两个锁定仓库、实际模型 ID 和脱敏结果。真实非流式文本与强制 `list_tree` 均须通过，检查名称、非空调用 ID 与可解码参数。缺配置仅报变量名并非零退出。第二配置可用回放验证装配，须标明未联调。本人能解释后再记完成。D02 才执行工具，D03 才写循环。

<a name="d01-tool-choice"></a>

### D01 选型对比 · tool_choice 的 Go 表示

开发者提出用 `any` 或沿用 `ParamsOneOf` 的思路。选择在适配层复用官方 SDK 的联合类型，原因与回退见 [ADR-007](DECISIONS.md)。自己用 `net/http` 可以直接控制请求字节、减少依赖，但也要自行维护协议字段、序列化和错误转换。

| 方案 | 优点 | 代价与适用边界 |
| --- | --- | --- |
| `any` | 可直接编码字符串和对象，适合原型 | 数字、布尔值等错误类型也能编译，调用方需自行校验 |
| `OneOf` 结构体（SDK 采用） | 每个分支有明确类型，统一编码，调用方可复用构造函数 | 仍可同时填写多个字段，需要运行时检查互斥。字符串分支也不能保证枚举合法 |
| 封闭接口 | 非导出标记方法限制包外直接实现，一个接口值只持有一种动态类型，具体值可直接编码 | 包外可通过嵌入获得方法集。若需解码，还要识别 JSON 形状。自建接口需再转换为 SDK 参数 |
| 泛型类型约束 | 编译期限定可接受的类型，适合复用泛型函数 | 约束不能直接用作普通字段。不同类型实参生成不同请求类型，按运行时策略切换较繁琐 |

**协议反例**　只有 list_tree 一个候选时，`"required"` 也可能让模型选中它，但只能证明模型接受强制调用。doctor 必须发送 `{"type":"function","function":{"name":"list_tree"}}`，再检查返回的函数名、调用 ID 和参数。SDK 用 `OfAuto` 表示字符串分支，`OfFunctionToolChoice` 表示指定函数分支，二者同时设置时 `json.Marshal` 返回错误。

### D01 设计备忘 · 可选参数与 Go 零值

**何时需要额外状态**　假设将来支持 `Temperature`，省略该字段表示沿用服务端默认值，显式传 `0` 表示请求使用零值。普通 `float64` 无法区分这两种意图，直接加 `omitempty` 还会丢掉显式的零。判断依据是业务能否区分这两种输入。

| 表示方式 | 能表达的状态 | 取舍 |
| --- | --- | --- |
| `T` | 值本身 | 最简单。当前 `MinLength` 省略和设为零都不限制字符串长度 |
| `*T` | 未设置、已设置（含零值） | 适合少量字段。`Usage == nil` 表示未知，`&TokenUsage{}` 表示有记录且各计数为零 |
| 自定义 `Optional[T]` | 用 `value T` 和 `set bool` 区分未设置与已设置 | 可跨字段复用，需维护构造、取值和映射逻辑。两态本身无法独立表达显式 null |
| SDK 的 `param.Opt[T]` | 省略、显式 null、已设置（含零值） | 配合 SDK 的字段标签和编码器使用。仅放在适配层，仍需确认服务是否接受 null 和具体取值 |

**源码与反例**　见锁定版本的 [Opt、NewOpt 和 Valid](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/param/option.go#L11-L43)。`param.Opt[string]{}` 和 `openai.String("")` 的 Value 都是空字符串，后者标记为已设置。`Valid()` 只说明有非 null 值，不能证明空字符串是合法的 `tool_choice`。只有请求中整个联合类型未设置时，SDK 才通过 `omitzero` 省略该字段。

**当前取舍**　D01 保留 `ToolChoice` 的自动默认值和 `Usage` 指针，暂不新增通用类型。将来多个参数需要保留显式零值时，再评估在 core 引入两态 `Optional[T]`，由适配器转换到 SDK。仅当业务还要区分显式 null 时再考虑三态。

### D01 学习与复盘

开发者选择用常量表示消息角色，并说明了 `ToolCalls` 保存调用列表、每条工具结果只关联一个 `ToolCallID`。AI 按委托实现消息结构，按开发者选择参考 Eino 组织响应信息和工具声明。本轮开发者选择方案 B，AI 实现函数式选项和离线测试。单次请求的配置隔离、`Function.Arguments` 的校验边界和未知用量的处理仍待独立讲解。耗时、人工核对与返工、完整口述和独立复现情况未知，未评分。

1. HTTP 200 且外层响应能解码，为什么 `function.arguments` 仍可能无效？
2. 为什么 doctor 的第二次请求只传 `tool_choice=required` 无法验证按名称选择函数？

## 后续风险与交接习惯

D01 更新 WeKnora 后，GitHub 匿名提交 API 首次返回 403，剩余额度为 0。重置后重试 `GET /repos/Tencent/WeKnora/commits/{sha}` 返回 200，完整提交 SHA 和根目录树 SHA 均与本地一致。D10 再准备数据库和 Embedding，当前 PATH 未找到 Docker。P1 及 A+ 均未启动。

每次收尾更新任务状态（TODO / IN_PROGRESS / PARTIAL / BLOCKED / DONE）、分支与提交、变更范围、实测证据、失败及未测项、学习缺口和下一步。D01 起另记一行协作复盘，包含耗时、AI 工作、人工核对与返工、主要错误、独立复现情况和下次改进。未知项留空。
