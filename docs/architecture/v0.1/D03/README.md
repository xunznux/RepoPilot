# D03 · 手写最小 ReAct 循环

“查询 Eino 根目录并列出 compose 所在路径。” 假设模型已经要求查根目录，Go 函数也查到了 `compose/`。这时模型能回答了吗？

**清单还在应用里。** 应用要保留模型提出调用的那条 `assistant` 消息，为每个调用追加一条同号 `tool` 消息，把完整历史发回去。下一次生成才能使用清单。模型可以继续提议查证，也可以交出一份引用证据的候选回答。权限、执行、终止和核验都由应用负责。

> 第一篇 · FR03、FR07 · [技术方案修订 157](../../../feishu/TECHNICAL_PLAN.md#L829)。从合入 D02 的 `ad8b1a3` 到 `d4fd1d6`，含提示词 `d03-ask-v4`、真实闭环验收与反例测试。离线回放、真实联调和[独立讲解](../../../PROGRESS.md#d03-oral)分别完成。

[七节导览](#sections) · [完整时序](#sequence) · [88 道思考题](questions.md) · [关键实现追问与过程图](details.md) · [独立复盘](review.md)

<a name="architecture"></a>

## 给原来两个入口补上哪段代码

[D01](../D01/README.md) 的 `doctor` 能发请求、识别工具调用，停在模型说“我要查”的位置。[D02](../D02/README.md) 的测试能让 Go 直接列目录，停在应用拿到清单的位置。D03 新增 `ask` 和原生运行时，把这两段放进同一个任务。

先看中间的蓝色运行时，沿实线找到两个调用对象，再沿虚线看它们返回的不同数据。`core` 定义各包共同使用的数据和接口，图中标在使用位置。

![CLI 装配原生运行时。运行时分别请求 Chat 服务与目录工具，用返回的目录证据驱动下一次生成](assets/architecture.png)

左侧只处理模型协议，右侧只按授权读取。`Generate` 返回一次模型回复，`Execute` 返回一次工具尝试的结果。两边都不决定用户的问题是否已经解决。对模型来说，工具名是一个可选动作，真正能调用 GitHub 的对象保存在本地。

[图源](assets/architecture.svg) · [命令分发](../../../../cmd/repopilot/main.go#L43-L47) · [依赖装配](../../../../cmd/repopilot/ask.go#L24-L65) · [任务入口](../../../../internal/runtime/native/runtime.go#L72) · [唯一循环](../../../../internal/runtime/native/loop.go#L23)

<a name="sequence"></a>

## 从终端追踪一次查证

配置步骤见[使用教程](../../../../README.md#usage)。已加载可信配置后，在仓库根目录发出这条查询。这条命令会请求真实模型，图示的冷缓存成功分支还会访问 GitHub。

```sh
go run ./cmd/repopilot ask \
  --repo cloudwego/eino \
  --ref 2a53e467b071335fc9010f829f7a9aae76743668 \
  "查询根目录并列出 compose 所在路径"
```

图中从上往下读，`call_001` 是示例编号。试着在第 ③ 步找到这个编号，推断第 ⑥ 步的哪两条消息需要带上它。图示走一次工具、两次生成的成功分支，GitHub 读取细节在[第 03 节](03-tools.md#tree)展开。

![用户经 CLI 提问，模型请求根目录，工具通过权限检查并访问 GitHub，运行时带原请求和结果再次生成，核对引用后写出答复](assets/sequence.png)

第 ⑤ 步只有应用知道目录里有什么。第 ⑥ 步的 `assistant.ToolCalls[0].ID` 与 `tool.ToolCallID` 都是 `call_001`。结果正文里的 `E1` 被第 ⑦ 步的结论引用。**前一个编号配对请求和结果，后一个编号连接结论和材料。** 两者从不同位置产生，不能互换。

[图源](assets/sequence.svg) · [单次模型通信](../../../../internal/model/generate.go#L24-L42) · [整轮写入](../../../../internal/runtime/native/tool_round.go#L49-L123) · [引用检查](../../../../internal/runtime/native/citation.go#L19) · [输出](../../../../cmd/repopilot/ask_command.go#L17)

这次查的是根目录 `.`，得到一项名为 `compose/` 的直接子目录。交付时，结论是 `存在路径「compose/」`，引用 `E1`。公开的证据指向[锁定提交的根目录](https://github.com/cloudwego/eino/tree/2a53e467b071335fc9010f829f7a9aae76743668)，`path` 仍为 `.`。用户能回到实际列举的位置核对结论。此时尚不知道该目录下哪个函数做了什么。

<a name="entry"></a>

## 谁能决定这一次读哪个仓库

[`prepareAsk`](../../../../cmd/repopilot/ask_input.go#L31-L74) 先检查两个选项和一个非空问题，再遍历完整校验过的 [`repos.lock`](../../../../repos.lock#L4-L15)。只有仓库名和完整提交同时命中同一条记录，才构造单仓 `Scope`。若把 Eino 的仓库名和 WeKnora 的提交拼在一起，装配到此停止。连模型配置都不用读取。

[`executeAsk`](../../../../cmd/repopilot/ask.go#L24-L55) 读取环境，构造模型客户端和空注册表。[`registerAskTools`](../../../../cmd/repopilot/ask.go#L60-L65) 用锁记录创建读取器，把绑定接收者的 `reader.ReadDir` 交给 `NewListTree`，再把工具注册进去。此时没有目录请求。`make doctor` 只检查本地配置，`go run ./cmd/repopilot doctor` 会主动探测模型，两者都不由 `ask` 自动执行。

等 [`NewRuntime`](../../../../internal/runtime/native/runtime.go#L40-L49) 拿到同一个注册表的声明快照和查找方法，命令才把 `core.Request{Question: input.question, Scope: input.scope}` 交给 `Run`。模型能选择 `path`，无法通过参数重写仓库或版本。若先取快照再注册，可能出现 Go 已能查到对象、模型却没有对应声明的情况。

<a name="layers"></a>

## 为什么 native 没有导入 tools 也能执行它

从上向下分开读三件事。第一行看 Go 的导入关系，中间看启动时注入的对象，下面看每次运行持有的数据。图中 A、B 来自同一运行时的隔离测试，余额取各自第二次生成**之前**，使用收窄过的测试授权。

![四个实现包都依赖 core。命令注入方法，A 执行十二次、B 执行一次，两边独立使用 call_001 与 E1，最终由适配器编码消息](assets/layers.png)

`go list -f '{{.Name}} {{.Imports}}' ./...` 可以核对第一层。启动时 [`Runtime`](../../../../internal/runtime/native/runtime.go#L17-L32) 保存 `core.Model`、`specs` 和绑定的 `lookup`，调用时通过 [`core.Tool`](../../../../internal/core/tool_execution.go#L10) 执行。原调用 ID 和返回值在 [`buildToolMessage`](../../../../internal/runtime/native/tool_message.go#L50) 汇合。到 [`toToolResultMessage`](../../../../internal/model/message.go#L114) 才变成厂商协议字段。

[图源](assets/layers.svg) · [隔离测试的授权、次数和交叠位置](../../../../internal/runtime/native/runtime_test.go#L44-L71) · [第二次生成的断言](../../../../internal/runtime/native/runtime_test.go#L126-L154)

A 的 12 次调用都看见 `compose/`，B 的一次调用只看见 `schema/`。两边各有一份 `E1`。用进程级 `map` 只按 `E1` 查找就会混淆授权。测试安排两次运行在生成阶段交叠，未让两批工具并行执行。图末三行切回真实装配下的调用路径。隔离测试本身用替身生成回复和提供目录，未访问 GitHub、读取器缓存或模型 SDK。当前 CLI 每次提问独立装配，图中复用的是包内能力。扩展为常驻服务前，需另测共享依赖的并发安全。

<a name="sections"></a>

## 按问题阅读

| 顺序 | 跟着案例要弄清什么 |
| --- | --- |
| [01 · 一次 RPC 与整个任务](01-loop.md) | 根据结束原因和剩余预算判断继续、拒绝或核验。 |
| [02 · 模型怎样收到工具结果](02-messages.md) | 对照 Go 对象与脱敏请求，数清单调用的四条消息和双调用的五条消息。 |
| [03 · 从工具名读到 Git 树](03-tools.md) | 查明何时拒绝整批、何时查缓存、何时正式登记 E1。 |
| [04 · 修正、重试和限流](04-recovery.md) | 换参数要用新号，原调用内部重试沿用旧号。逐次核算剩余额度。 |
| [05 · 能否交给用户](05-answer.md) | 分开核验结构、引用、目录事实，再看状态和退出码。 |
| [06 · 证明查证真的发生了](06-proof.md) | 从第二次请求找配对证据，区分回放、真实观测与终端输出。 |
| [07 · 三个项目把循环放在哪里](07-reference.md) | 区分图编排、模型适配和应用引擎，判断哪些能力值得引入。 |
| [思考题总表](questions.md) · [实现追问](details.md) | 按原题号复习，结合核对过的过程图解释关键实现。 |
| [本章总结与独立练习](review.md) | 用同一道题推演越权、失败与恢复，核对 32 条原则的去向。 |

[全书](../../README.md) · [第一篇](../README.md) · [上章复盘](../D02/review.md) · 下一节 [一次生成和整个任务](01-loop.md)
