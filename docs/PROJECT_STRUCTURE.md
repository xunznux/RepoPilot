# RepoPilot 项目结构与调用链

RepoPilot 是本地 Go 命令行程序。当前可以检查模型的工具调用能力，也可以查证**指定提交的目录里实际列出了哪些路径**。例如问“Eino 根目录里有 `compose/` 吗”，程序会核对目录清单，给出结论、提交和回查链接。仅凭目录名无法判断里面的代码如何调度。

[项目架构](#layers) · [全局链路](#ask) · [循环分支](#loop) · [双调用对照](#batch) · [doctor](#doctor) · [源码索引](#modules) · [离线验证](#checks) · [真实闭环](#live-checks)

<details>
<summary>查看两个子命令的输入、输出和当前交付范围</summary>

| 入口 | 输入 | 实际执行 | 终端结果 |
| --- | --- | --- | --- |
| `repopilot ask` | 仓库、完整提交 SHA、一个问题 | 由模型请求工具，程序按授权执行 `list_tree`、回填结果、核验引用 | 任务启动后向标准输出写一份答复 JSON，诊断和运行编号另写到标准错误 |
| `repopilot doctor` | 模型配置、本地锁清单 | 依次探测普通文本和按名请求工具，收到调用请求即检查协议 | 成功输出仓库版本、实际模型 ID 和能力报告，不执行目录工具 |

**当前已完成 [D03 原生 ReAct 循环](architecture/v0.1/D03/README.md)。** 两个子命令都可能请求真实模型。`make doctor` 只检查本机环境变量，`make verify` 运行离线工程检查。文件内容、历史检索、索引和单文件核验见[交付路线](../README.md#交付路线)。[开发记录](PROGRESS.md#d03)分列离线回放、真实联调和独立讲解。

</details>

<a name="layers"></a>

## 项目架构 · 四层职责与共享契约

先看从运行时层出发的两条蓝线。右侧通往模型，取回工具请求或候选答案。下方通往目录工具，只有通过权限检查才会读目录。橙线把结果送回调用方。图中只画 `ask` 的主要调用，`doctor` 有[独立的探测路径](#doctor)。

![RepoPilot 项目架构。ask 启动原生循环，循环分别调用模型和工具。目录工具获准后调用 GitHub 读取器。四层用 core 定义的数据交接。](assets/project/architecture.png)

*图 1　箭头连接运行中的调用方与实现方。* [查看大图](assets/project/architecture.png) · [SVG 图源](assets/project/architecture.svg) · [命令装配](../cmd/repopilot/ask.go#L24) · [任务入口](../internal/runtime/native/runtime.go#L72)

1. **命令层决定查哪个版本。** `cmd/repopilot` 从 [repos.lock](../repos.lock) 选出与仓库、提交同时匹配的记录，把问题和授权范围装进 `Request`。版本错配时，本地直接拒绝，模型和 GitHub 都收不到请求。
2. **运行时层决定下一步。** `internal/runtime/native` 为每次 `Run` 单独保存消息、证据和剩余额度。模型可以提出调用请求，`runLoop` 决定是否执行。模型给出候选结论后，程序还要核实引用。
3. **工具层决定能看见什么。** `internal/tools` 按名称找到 `list_tree`。读之前检查目标目录，读之后筛选可见的直接子项。授权清单里写了 `compose/`，只能说明允许查看它。要证明目录存在，还得在返回的清单里找到它。
4. **适配层分别连接两个服务。** `internal/model` 负责一次 `Generate` 的协议转换。`internal/source/github` 把锁定的提交解析到 Git 树，按需读取并缓存目录。两者各自响应上层请求。

**共享契约**单独画在底部。`internal/core` 定义四层交接时用到的接口和数据。例如工具交回 `ToolResult`，运行时给其中的 `Evidence` 编号，命令层最终把 `Answer` 写到终端。

<a name="imports"></a>

<details>
<summary>展开六个 Go 包的直接导入图，核对运行时怎样找到具体实现</summary>

这里每条箭头表示**生产代码直接导入**，可以用 [go list](#checks) 核对。命令包知道所有具体实现，其他包只从项目内导入 `core`。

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

</details>

<a name="ask"></a>

## 全局链路 · ask 查证根目录

沿用 [README 的问题](../README.md#d03-用-ask-查证目录)“查询根目录并列出 compose 所在路径”。从左到右读五步，留意两次生成之间多了什么。这里用固定响应演示成功路径，目录缓存起初为空。

![ask 查证 cloudwego/eino 的五步。绑定范围，模型请求根目录，工具读到 compose/，运行时按 call_001 回填 E1，第二次生成后本地核实引用并退出 0。](assets/project/workflow.png)

*图 2　蓝箭头表示步骤先后。底部是终端收到的查证结果。* [查看大图](assets/project/workflow.png) · [SVG 图源](assets/project/workflow.svg) · [固定响应](../cmd/repopilot/ask_test.go#L22) · [命令验收](../cmd/repopilot/ask_command_test.go#L55)

1. **锁定范围。** [prepareAsk](../cmd/repopilot/ask_input.go#L31) 核对 `cloudwego/eino` 和完整提交 SHA。模型只需给路径，不能另选仓库或提交。
2. **请求工具。** 第一次 `Generate` 收到问题、系统规则和工具声明。模型返回 `list_tree` 的请求 `{"path":"."}`，调用 ID 是 `call_001`。到这里还没读过仓库。
3. **查根目录。** [ListTree.Execute](../internal/tools/list_tree.go#L91) 检查权限，再交给 [ReadDir](../internal/source/github/tree.go#L61) 查提交和根树。工具筛出的清单中有一整行 `compose/`。
4. **回填结果。** [运行时](../internal/runtime/native/evidence.go#L27) 把这份根目录清单登记为 `E1`，把 `call_001` 写入对应的工具消息。整轮完成后，原始调用和同号结果一起进入[下一次请求](../internal/runtime/native/prompt.go#L67)。
5. **核验结论。** 第二次 `Generate` 返回引用 `E1` 的候选答案。[checkCitations](../internal/runtime/native/citation.go#L19) 核实编号和目录项，程序才交付“存在路径「compose/」”。本例 `status=answered`，`stop_reason=complete`，退出码为 `0`。

**为什么答复里的 `evidence[0].path` 是 `"."`？** 要证明根目录里有 `compose/`，回查根目录就够了。要证明 `compose/tool_node.go` 存在，还要读 `compose`，从它的清单里找 `tool_node.go`。

<a name="sequence"></a>

<details>
<summary>展开五个参与方的调用时序，逐字段追踪 call_001 和 E1</summary>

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

</details>

<a name="loop"></a>

## 循环分支 · 何时继续，何时停止

图 2 的第 2 步和第 5 步都从同一个 [runLoop](../internal/runtime/native/loop.go#L23) 发起。先沿左侧橙线走完一次工具调用，再从顶部沿中间往下读，就能走通刚才的成功示例。

![runLoop 分支。工具整轮完成和允许的一次格式修正回到同一入口。中间核对引用与路径，红线标出越权、格式错误及所有结论误引的失败出口。](assets/project/loop.png)

*图 3　两条回路共用生成额度。红线列举三种失败，退出码由命令层决定。* [查看大图](assets/project/loop.png) · [SVG 图源](assets/project/loop.svg) · [回复分类](../internal/runtime/native/reply.go#L40) · [修正测试](../internal/runtime/native/format_repair_test.go#L21) · [退出码](../cmd/repopilot/ask_command.go#L49)

- **左侧带回新的查证结果。** [runToolRound](../internal/runtime/native/tool_round.go#L49) 预检整批请求，按顺序执行，全部处理完才写入历史。工具被禁用时仍收到调用请求，程序在执行前就会拒绝。
- **右侧沿用已有证据。** 模型正常停止，但[候选正文](../internal/runtime/native/answer.go#L30)格式不对时，只要还有生成额度，就能禁用工具重写一次。错误正文不会追加到历史。重写后格式仍不合格，退出 `3`。
- **中间核对事实。** 唯一结论误引了未登记的 `E9`，直接退出 `5`，不会重写。若引用的 `E1` 确实存在，却用根清单推断下层文件，程序会[移除这条结论](../internal/runtime/native/tree_fact.go#L16)并记录缺口。没有其他结论和执行故障时，以 `abstained` 交付。

### 预算、预检与最终交付

- **预算**　一次 `Run` 最多生成 6 次、执行工具 12 次。最后一次生成留给回答。默认任务时限 120 秒，模型单次 30 秒，工具单次 10 秒，父上下文可以提前终止。只读工具超时或限流时，时间和次数允许才会用原 ID 重试一次。
- **整批与单项**　[prepareBatch](../internal/runtime/native/tool_batch.go#L41) 先检查整批预算、调用 ID、开放名称和实现。第二个 ID 重复时，第一项也不会执行。缺少 `path` 等参数错误会得到可回填的 `BAD_ARGS`，同一任务最多修正一轮。这个机会与正文格式修正分开计算。
- **交付**　[runAndBuildAnswer](../internal/runtime/native/delivery.go) 先看循环和读取故障，再区分 `answered`、`partial`、`abstained`。异常为 `failed`，可保留已完成轮次的定位，越权时收起全部定位。[finishAsk](../cmd/repopilot/ask_command.go) 处理输出故障与[进程退出码](../README.md#d03-用-ask-查证目录)。启动前拒绝时没有运行编号，标准输出留空。

<a name="batch"></a>

## 双调用对照 · 一个斜杠的影响

把图 2 的第一次模型回复换成**同一批两项请求**。两次回放都先请求列根目录，再请求列子目录。对照第二项的 `path`，看第一项暂存的 `E1` 什么时候才会送到模型。

![双调用回放。第二项传 compose 时，模型收到根目录 E1 和子目录 E2，答复只引用 E1。传 compose/ 时，第二项在读子树前被拒绝，整轮不回填，退出 5。](assets/project/batch.png)

*图 4　左右两栏是两次独立回放，每次都按顺序执行两项。* [查看大图](assets/project/batch.png) · [SVG 图源](assets/project/batch.svg) · [正常回放](../cmd/repopilot/ask_replay_test.go#L22) · [路径拒绝](../internal/tools/list_tree_access_test.go#L46) · [整轮中止](../internal/runtime/native/tool_round_test.go#L197)

- **左边传 `compose`。** 根目录和子目录分别得到 `E1`、`E2`。下一次模型请求包含两条工具消息。问题只问目录位置，最终结论只引用 `E1`，答复也只带这一份定位。
- **右边传 `compose/`。** 清单用末尾的 `/` 标识目录，工具实参要用相对路径 `compose`。[路径检查](../internal/tools/list_tree_access.go#L95)拒绝尾部空段，第二项返回 `FORBIDDEN`。此时提交和根树已读，子树未读。运行时丢弃本轮消息和证据，已消耗的工具次数仍然计入。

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

# 固定响应下检验联调观察点，以及首项成功、第二项越权的整轮中止
RP_LIVE=0 go test -count=1 -v -run '^Test(AskProof.*|AskReplayForbiddenSecondCall)$' ./cmd/repopilot

# 观察双调用配对、整轮中止、格式修正、引用核验和交付
RP_LIVE=0 go test -count=1 -v -run '^Test(RunLoopHistory|RunToolRoundRejected|RunToolRoundAbort|RunLoopFormatRepair|TreeFactText|CheckCitationsTreeFacts|DeliveryOutcomes)$' ./internal/runtime/native

# 验证授权之前不读目录，以及锁定版本的根目录样本
RP_LIVE=0 go test -count=1 -v -run '^Test(ListTreeAccessRejectsInvalidPaths|ListTreeRejectsBeforeRead|ListTreeReplay)$' ./internal/tools ./internal/source/github
```

调试成功路径时，从 [TestRunAsk 的“根目录有据”](../cmd/repopilot/ask_command_test.go) 进入，依次在 `runLoop`、`ListTree.Execute`、`checkCitations`、`finishAsk` 停下，观察原始请求、可见子项、被保留的结论和退出码。再换成“查证后误引”，目录读取仍成功，最终答复却没有结论，退出码变为 5。

调试[同轮两次查询](../cmd/repopilot/ask_replay_test.go#L53)时，在 [checkAskGeneration](../cmd/repopilot/ask_test.go#L217) 停下。比较 `msg[2].ToolCalls[i]` 和 `msg[3+i]`，再展开解码后的 `got` 看该 ID 对应的目录清单。切换到“两次根目录”，第一条结果应对应 `call_002`，两条结果都引用 `E1`。见[回放结果与错配反例](PROGRESS.md#d03-ask-replay)。

<a name="live-checks"></a>

## 真实闭环的核对位置

[单独运行真实测试](../README.md#ask-live)会请求模型和 GitHub。测试在 [runObservedAsk](../cmd/repopilot/ask_live_test.go#L49) 中复用生产装配函数，给现有接口加上仅测试使用的观察点，调用同一个 `Runtime.Run`。真实 CLI 另行验收命令分发、JSON 和退出码。两次运行的编号与证据不能混用。

| 观察位置 | 用根目录问题核对什么 |
| --- | --- |
| [Generate](../cmd/repopilot/ask_live_test.go#L127) | 核对本次请求实际采用的工具策略，按模型返回顺序暂存助手正文、调用 ID 和参数 |
| [Lookup](../cmd/repopilot/ask_live_test.go#L161) 与 [Execute](../cmd/repopilot/ask_live_test.go#L179) | 每项单独绑定工具。执行时核对仓库、提交和实参，按尝试计数，记录最后一次结果 |
| [RoundTrip](../cmd/repopilot/ask_live_test.go#L236) 与 [checkHistory](../cmd/repopilot/ask_live_test.go#L276) | 确认成功读取锁定提交及根树，用请求体副本逐项比对随后每次 POST 中的原调用、同号结果和证据正文。原请求仍由真实传输层发送 |
| [confirmsCompose](../cmd/repopilot/ask_live_test.go#L378) | 核实根树清单中有完整一行 `compose/`，最终结论引用已回填的证据编号，其定位与本次提交一致 |

详见[两次真实失败、改进和复测](PROGRESS.md#d03-live-results)。测试临时接管默认 HTTP 传输层，限串行使用，结束后恢复。生产命令不保存验收快照。

---

图 1 的横向分层和图 2 的编号分栏参考[小林 coding 的 DevFlow 项目架构与全局链路](https://www.xiaolincoding.com/project/devflow.html#项目架构)。各图以 RepoPilot 当前实现和文中链接的测试为准。
