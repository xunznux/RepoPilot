# RepoPilot 项目结构与调用链

RepoPilot 是本地 Go 命令行程序。当前可以检查模型的工具调用能力，也可以查证**指定提交的目录里实际列出了哪些路径**。例如问“Eino 根目录里有 `compose/` 吗”，程序会核对目录清单，给出结论、提交和回查链接。仅凭目录名无法判断里面的代码如何调度。

[分层与依赖](#layers) · [跟一次 ask](#ask) · [循环与故障](#loop) · [doctor](#doctor) · [按模块找源码](#modules) · [离线验证](#checks)

| 入口 | 输入 | 实际执行 | 终端结果 |
| --- | --- | --- | --- |
| `repopilot ask` | 仓库、完整提交 SHA、一个问题 | 由模型请求工具，程序按授权执行 `list_tree`、回填结果、核验引用 | 任务启动后向标准输出写一份答复 JSON，诊断和运行编号另写到标准错误 |
| `repopilot doctor` | 模型配置、本地锁清单 | 依次探测普通文本和按名请求工具，收到调用请求即检查协议 | 成功输出仓库版本、实际模型 ID 和能力报告，不执行目录工具 |

**当前范围为 D03 进行中。** 两个子命令都可能请求真实模型。`make doctor` 只检查本机环境变量，`make verify` 运行离线工程检查。文件内容、历史检索、索引和单文件核验见[交付路线](../README.md#交付路线)。[开发记录](PROGRESS.md#d03)区分离线通过、真实联调和待验收项。

<a name="layers"></a>

## 四层职责与一组共享契约

六个 Go 包按职责分为命令、运行时、工具、外部适配四层，以及共用的 `core` 契约。下图的箭头表示**生产代码直接导入**，可以用 `go list` 核对。命令包知道所有具体实现，其他包只从项目内导入 `core`。

```mermaid
flowchart TB
    cli["命令层 · cmd/repopilot<br/>参数、装配与输出"]
    native["运行时层<br/>internal/runtime/native<br/>生成、执行、核验、交付"]
    tools["工具层<br/>internal/tools<br/>注册、授权与筛选"]
    model["适配层 · 模型<br/>internal/model<br/>转换消息、请求模型"]
    github["适配层 · GitHub<br/>internal/source/github<br/>校验清单、读取目录树"]
    core["共享契约 · internal/core<br/>任务、消息、工具与证据"]
    cli --> native
    cli --> tools
    cli --> core
    cli --> model
    cli --> github
    native --> core
    tools --> core
    model --> core
    github --> core
    classDef entry fill:#17365d,color:#fff,stroke:#17365d
    classDef app fill:#e9f3ff,color:#163859,stroke:#6696c2
    classDef adapter fill:#e3f5ed,color:#124739,stroke:#54987f
    classDef contract fill:#fff2d8,color:#56390d,stroke:#c69b4c
    class cli entry
    class native,tools app
    class model,github adapter
    class core contract
```

**运行时怎样跨包调用？** [executeAsk](../cmd/repopilot/ask.go) 在启动前接好三处关系。沿着这三处就能从接口找到实现。

| 调用方看到的入口 | 命令层传入的实现 | 谁做决定 |
| --- | --- | --- |
| `native.Runtime` 调 `core.Model.Generate` | `model.NewChatModel` 返回的 `*chatModel` | 循环决定何时生成，模型适配器只处理一次非流式请求 |
| `native.ToolRegistry.Specs / Lookup` | `*tools.Registry`，先注册 `*tools.ListTree` 再构造运行时 | 循环决定本轮开放哪些工具，注册表按名称查找，执行还要经过权限检查 |
| `ListTree` 调 `ReadDirFunc` | `registerAskTools` 传入绑定了读取器的 `reader.ReadDir` | 工具决定任务能看到什么，读取器核对清单上限、加载并校验 Git 对象 |

例如 `native` 调用 `core.Tool.Execute` 时，实际执行的是 `ListTree.Execute`。更换目录数据源时，沿 `ReadDirFunc` 找装配点即可，不必让循环了解 GitHub 的 HTTP 协议。

<a name="ask"></a>

## 跟一次 ask 查证根目录

沿用 [README 的命令](../README.md#d03-用-ask-查证目录)，仓库是 `cloudwego/eino`，提交取自 [repos.lock](../repos.lock)，问题是“查询根目录并列出 compose 所在路径”。图中展示一次成功路径，假设目录缓存为空，模型先请求一次工具，再给出候选答案。

```mermaid
sequenceDiagram
    participant C as 命令层
    participant R as 原生循环
    participant M as 模型适配器
    participant T as 目录工具
    participant G as GitHub 读取器
    C->>C: 核对版本，装配依赖
    C->>R: Run 传入问题和 Scope
    R->>M: Generate 问题、规则、工具
    M-->>R: list_tree(".")，ID 为 call_001
    R->>R: 预检整批，绑定工具
    R->>T: Execute 传入 Scope 和路径
    T->>G: 授权通过，ReadDir 读根目录
    G->>G: 提交 → 根树 → 子项
    G-->>T: TreeListing 返回子项
    T-->>R: ToolResult 含可见清单，列出了 compose/
    R->>R: 按 call_001 配对，登记 E1
    R->>M: Generate 原始调用及结果
    M-->>R: 候选结论引用 E1
    R->>R: 核对引用与直接子项
    R-->>C: Answer 和 error
    C->>C: finishAsk 输出并返回退出码
```

同一次执行中有三个不同的编号。`run_id` 属于整次提问。`call_001` 把一次请求和一条 `tool` 消息配成一对。`E1` 标识可引用的材料。两次请求即使查到同一份清单，也要分别回填，内容、来源和截断状态都一致时可以共用 `E1`。

| 在哪里观察 | 本例中的值 | 能说明什么 |
| --- | --- | --- |
| `Scope.Repos[0].Allow` | 包含 `compose/` | 允许查这个目录。尚未证明目录存在 |
| 助手发出的 `ToolCall` | `ID="call_001"`，函数名 `list_tree`，实参 `{"path":"."}` | 模型只指定目录，仓库和版本由应用传入 |
| `ToolResult.Evidence[0]` | `Path="."`，`Text` 中有一行 `compose/` | 读取的是根目录，实际看到了这个子项。工具此时还没给证据编号 |
| 下一次 `Generate` 的历史 | `assistant` 保留原请求，`tool.ToolCallID="call_001"`，正文含 `E1` 和可见清单 | 模型能看到查证结果。系统消息每次重建，不累积到历史 |
| 公开答复 | `claims[0].text` 为“存在路径「compose/」”，`evidence_ids=["E1"]`，`evidence[0].path="."` | 用户回查的是根目录。定位还带锁定的提交 SHA 和链接，省去清单原文 |

<a name="loop"></a>

## 谁决定继续查、重写或结束

[runLoop](../internal/runtime/native/loop.go) 是唯一的 ReAct 循环。每次生成后，程序在本地决定能否执行请求，或能否把模型正文作为结论交付。图中两条“再次生成”路径都回到同一个循环入口，共用剩余额度。

```mermaid
flowchart TD
    start["检查预算 → Generate"] --> kind{"classifyReply"}
    kind -->|请求工具| tools["允许调用时进入 runToolRound<br/>整批预检、逐项执行"]
    kind -->|正常停止| parse["parseAnswerCandidate<br/>解析候选正文"]
    kind -->|异常| fail["保留错误原因<br/>结束循环"]
    tools -->|完整回填| again["再次生成<br/>带上整轮工具历史"]
    parse -->|格式有误且可修正| repair["再次生成<br/>禁用工具，只改格式"]
    parse -->|格式合格| cite["checkCitations<br/>核对引用与路径"]
    cite --> finish["runAndBuildAnswer<br/>组装答复或报告故障"]
    fail --> finish
    classDef entry fill:#17365d,color:#fff,stroke:#17365d
    classDef repeat fill:#e3f5ed,color:#124739,stroke:#54987f
    classDef err fill:#ffebe6,color:#71291d,stroke:#bf6756
    class start,finish entry
    class again,repair repeat
    class fail err
```

模型在禁用工具时仍发起调用、执行中越权、格式修正后仍不合法或所有结论都含未知引用时，循环也会返回错误。

- **预算**　一次 `Run` 最多生成 6 次、执行工具 12 次。最后一次生成留给回答。默认任务时限 120 秒，模型单次 30 秒，工具单次 10 秒，父上下文可以提前终止。只读工具超时或限流时，时间和次数允许才会用原 ID 重试一次。
- **整批与单项**　[prepareBatch](../internal/runtime/native/tool_batch.go) 先检查整批预算、调用 ID、开放名称和实现。第二个 ID 重复时，第一项也不会执行。如果第二项执行时越权，第一项已消耗的额度仍计入，但本轮消息和证据一起丢弃。参数错误 `BAD_ARGS` 可以回填，同一任务最多修正一轮，下一批调用共用这次机会。
- **引用与事实**　假如唯一结论引用了未登记的 `E9`，程序报告引用失败，退出 5。如果引用真实的根目录 `E1` 推断 `compose/tool_node.go` 存在，根清单只列到 `compose/`，程序移除这条结论并记录缺口。要确认文件名，需要再列 `compose`。
- **交付**　[runAndBuildAnswer](../internal/runtime/native/delivery.go) 先看循环和读取故障，再区分 `answered`、`partial`、`abstained`。异常为 `failed`，可保留已完成轮次的定位，越权时收起全部定位。[finishAsk](../cmd/repopilot/ask_command.go) 处理输出故障与[进程退出码](../README.md#d03-用-ask-查证目录)。启动前拒绝时没有运行编号，标准输出留空。

<a name="doctor"></a>

## doctor 在哪里停下

```text
runCLI → runDoctor
          ├─ chatConfigFromEnv → model.NewChatModel → github.LoadLock
          ├─ probeChat
          │    ├─ probeText      → Generate，要求完整纯文本
          │    └─ probeNamedTool → Generate，指定 list_tree 并检查返回的调用
          └─ 两项都通过 → 编码 doctorReport
```

[probeNamedTool](../cmd/repopilot/doctor.go) 只取工具声明，检查模型是否按名发出请求、调用 ID 是否非空、实参能否解为 JSON 对象。比如 `{}` 能通过对象检查，真正执行 `list_tree` 时会因缺少 `path` 返回 `BAD_ARGS`。`ask` 自己装配依赖，不会先跑这两次探测。

<a name="modules"></a>

## 按模块找源码

```text
RepoPilot/
├── cmd/repopilot/            进程入口、子命令与依赖装配
├── internal/
│   ├── core/                 跨包接口、消息、授权与交付数据
│   ├── runtime/native/       每次提问的状态、原生循环和证据核验
│   ├── tools/                注册表与 list_tree
│   ├── model/                Chat Completions 协议适配
│   └── source/github/        清单、Git 目录树、缓存与限流
├── repos.lock                允许读取的仓库、提交和路径
├── testdata/github/          目录读取的脱敏回放样本
└── docs/                     当前结构、进度、决策与历史学习笔记
```

[go.mod](../go.mod) 声明模块 `xunznux.top/repopilot` 和 Go 1.27.0。工具参数使用 `github.com/eino-contrib/jsonschema`，模型适配器使用 `github.com/openai/openai-go/v3`。下面的链接指向定义所在文件，可按符号名跳转。

### 命令层 · cmd/repopilot

| 从哪里读 | 核心数据与方法 | 职责边界 |
| --- | --- | --- |
| [入口](../cmd/repopilot/main.go) · [配置](../cmd/repopilot/config.go) · [探测](../cmd/repopilot/doctor.go) | `main → runCLI`，`runDoctor → probeChat`，`doctorReport` | 处理中断和子命令分发，读取显式配置。探测报告只公开允许展示的字段 |
| [输入](../cmd/repopilot/ask_input.go) · [装配](../cmd/repopilot/ask.go) | `prepareAsk → askInput`，`executeAsk`、`registerAskTools` | 选中同一条锁记录，为工具保留授权上限，给任务独立的 `Scope`。仓库与提交错配时零外呼 |
| [交付](../cmd/repopilot/ask_command.go) · [JSON](../cmd/repopilot/ask_output.go) | `finishAsk`、`askExitCode`、`writeAskAnswer`、`askAnswerJSON` | 将已核验结果映射为公开字段，分开处理运行失败和写入失败，断管不重发 |

### 共享契约 · internal/core

| 交接位置 | 数据与方法 | 谁拥有这些数据 |
| --- | --- | --- |
| [任务](../internal/core/runtime.go) · [授权](../internal/core/scope.go) | `Runtime.Run(ctx, Request) → Answer, error`，`Scope`、`Repo` | 应用绑定问题、版本和路径。模型只提交工具实参，不能覆盖授权 |
| [模型](../internal/core/model.go) · [消息](../internal/core/message.go) | `Model.Generate`、`Option`、`ResolveOptions`、`Message`、`ToolCall`、`ResponseMeta` | 一次生成返回一条助手消息。调用和结果通过 `ToolCall.ID` 与 `Message.ToolCallID` 关联 |
| [声明](../internal/core/tool.go) · [执行](../internal/core/tool_execution.go) | `Tool.Spec`、`ToolSpec`、`ParamsOneOf.ToJSONSchema`、`Tool.Execute → ToolResult, error` | 声明告诉模型如何调用，工具仍需检查实际参数。`error` 为空也要查看 `ToolResult.Code` |
| [限流](../internal/core/rate_limit.go) | `RateLimitError.RetryAfter`、`Unwrap` | 数据源将最短等待时长和错误原因传给工具，调用方无需解析响应头或错误文本 |
| [目录](../internal/core/tree.go) · [证据](../internal/core/evidence.go) · [答复](../internal/core/answer.go) | `TreeListing`、`TreeEntry`、`Evidence`、`Claim`、`Answer` | 数据源提供一层子项，工具生成可见清单，运行时为证据编号并核验结论。核心包不发网络请求 |

### 运行时层 · internal/runtime/native

| 沿执行顺序读 | 核心数据与方法 | 何时改变状态 |
| --- | --- | --- |
| [构造与启动](../internal/runtime/native/runtime.go) · [交付](../internal/runtime/native/delivery.go) | `NewRuntime`、`Runtime.Run`、`taskState.runAndBuildAnswer`、`locations` | 依赖和声明可复用。每次 `Run` 新建任务，最后按核验结果挑选定位 |
| [生成](../internal/runtime/native/loop.go) · [提示](../internal/runtime/native/prompt.go) · [分支](../internal/runtime/native/reply.go) | `runLoop`、`buildAskPrompt`、`requestMessages`、`classifyReply` | 固定规则每次提问组装一次。每次请求刷新余额与工具策略，生成前扣一次额度 |
| [预检](../internal/runtime/native/tool_batch.go) · [编号](../internal/runtime/native/call_ids.go) | `taskTools.prepareBatch`、`taskCallIDs.acceptBatch`、`boundToolCall` | 整批通过才登记调用 ID，并为每项绑定对应的工具实现 |
| [执行](../internal/runtime/native/tool_round.go) · [重试](../internal/runtime/native/tool_retry.go) | `taskState.runToolRound`、`executeWithRetry`、`executeTool`、`argCorrectionHint` | 每次尝试前扣一次工具额度。重试为后续调用预留次数，余额耗尽时收回参数修正提示 |
| [登记](../internal/runtime/native/evidence.go) · [编码](../internal/runtime/native/tool_message.go) | `taskEvidence.recordEvidenceAndBuildMessage`、`registerTree`、`buildToolMessage` | 先在副本上编号并编码。整轮成功后，历史与正式证据表一起更新 |
| [解析](../internal/runtime/native/answer.go) · [引用](../internal/runtime/native/citation.go) · [路径](../internal/runtime/native/tree_fact.go) | `parseAnswerCandidate → answerCandidate`，`checkCitations → treeFactText → matchTreeEntry` | 先检查结构，再逐条验证编号与可见子项。模型不能直接填写最终状态或链接 |

### 工具层 · internal/tools

| 从哪里读 | 核心数据与方法 | 职责边界 |
| --- | --- | --- |
| [注册表](../internal/tools/registry.go) | `Registry.Register / Specs / Lookup` | 按注册顺序提供声明，按名称查实现。名称相同的两次请求仍需分别执行 |
| [目录工具](../internal/tools/list_tree.go) · [参数](../internal/tools/list_tree_args.go) · [可见性](../internal/tools/list_tree_access.go) | `ListTree.Execute`、`parseListTreeArgs`、`allowsRepo`、`checkListTreePermission`、`listTreeAccess.allowsChild`、`treeResult` | 读前核对任务权限和目标目录，读后检查子项名称与类型。排序去重后最多保留 100 项，截断时不能推断缺项不存在 |

### 适配层 · internal/model 与 internal/source/github

| 从哪里读 | 核心数据与方法 | 职责边界 |
| --- | --- | --- |
| [模型客户端](../internal/model/client.go) · [生成](../internal/model/generate.go) · [请求](../internal/model/request.go) · [响应](../internal/model/response.go) | `ChatConfig`、`NewChatModel`、`chatModel.Generate`、`buildRequest`、`fromResponse` | 处理 SDK 请求和响应，选取序号为 0 的候选。模型端返回工具请求时，将它交还调用方 |
| [消息转换](../internal/model/message.go) · [工具定义](../internal/model/tool.go) · [选择策略](../internal/model/tool_choice.go) | `toMessages`、`toTools`、`toToolChoice` | 把历史和本次选项转换为 SDK 请求字段。保留原调用 ID，区分按名指定、自动选择和禁用工具 |
| [锁清单](../internal/source/github/lock.go) · [路径规则](../internal/source/github/allow.go) | `LoadLock`、`Repository`、`Revision`、`validateAllow`、`indexRules` | 校验整份清单。`allow` 限定读取，`index_include` 只限定入库，不能扩大读取范围 |
| [目录读取](../internal/source/github/tree.go) · [缓存](../internal/source/github/tree_cache.go) · [限流](../internal/source/github/rate_limit.go) | `TreeReader.ReadDir`、`cachedRoot`、`cachedTree`、`gitTree`、`objectCache`、`rateLimitWindow` | 提交 SHA 定位版本，树 SHA 定位 Git 对象。缓存复用已校验的对象，任务可见性逐次重算。数据源提供最短等待时间，重试由循环决定 |

<a name="checks"></a>

## 离线验证调用链

在仓库根目录执行。下面的命令会使用本地测试替身或脱敏样本，无需模型凭据。真实模型验收条件见 [D03 任务清单](PROGRESS.md#d03)。

```sh
# 核对包清单和生产导入关系
go list -json ./... | jq -r '[.ImportPath, (.Imports[] | select(startswith("xunznux.top/repopilot/")))] | join("  ")'

# 从命令入口跟踪正常查证、版本错配、未知引用和独立探测
RP_LIVE=0 go test -count=1 -v -run '^Test(RunAsk|RunAskLocalErrors|ExecuteAskUnknownCitation|DoctorTextAndNamedTool)$' ./cmd/repopilot

# 回放同轮两项请求，核对发往模型的五条消息和两次查询共用的目录缓存
RP_LIVE=0 go test -count=1 -v -run '^TestAskReplay$' ./cmd/repopilot

# 观察双调用的配对、第二项中止及只凭根清单推断下层路径
RP_LIVE=0 go test -count=1 -v -run '^Test(RunLoopHistory|RunToolRoundRejected|RunToolRoundAbort|TreeFactText|CheckCitationsTreeFacts)$' ./internal/runtime/native

# 验证授权之前不读目录，以及锁定版本的根目录样本
RP_LIVE=0 go test -count=1 -v -run '^Test(ListTreeRejectsBeforeRead|ListTreeReplay)$' ./internal/tools ./internal/source/github
```

调试成功路径时，从 [TestRunAsk 的“根目录有据”](../cmd/repopilot/ask_command_test.go) 进入，依次在 `runLoop`、`ListTree.Execute`、`checkCitations`、`finishAsk` 停下，观察原始请求、可见子项、被保留的结论和退出码。再换成“查证后误引”，目录读取仍成功，最终答复却没有结论，退出码变为 5。

调试[同轮两次查询](../cmd/repopilot/ask_replay_test.go#L53)时，在 [checkAskGeneration](../cmd/repopilot/ask_test.go#L217) 停下。比较 `msg[2].ToolCalls[i]` 和 `msg[3+i]`，再展开解码后的 `got` 看该 ID 对应的目录清单。切换到“两次根目录”，第一条结果应对应 `call_002`，两条结果都引用 `E1`。见[回放结果与错配反例](PROGRESS.md#d03-ask-replay)。
