# 07 · 同样查一次目录，谁来发第二个请求？

假设第一份模型回复里有 `call_001 → list_tree({"path":"."})`。你在调试器里单步跟进一个模型客户端，能一直跟到下次生成吗？

**沿调用栈先找到把工具结果写进下一次输入的那层。** 这通常需要离开客户端。Eino 在编排图里接回结果，eino-ext 的 OpenAI 客户端转换一份请求和响应，WeKnora 在应用引擎中维护步骤与历史。RepoPilot 把返回入口写成一个 Go 循环。

> 这里用 RepoPilot 的查询解释各仓库的机制。没有在参考仓库运行这条命令。Eino 和 WeKnora 的提交来自 [repos.lock](../../../../repos.lock#L4-L21)，eino-ext 按实际阅读的提交引用，仅作开发参考。下文的适用条件和代价是对实现的分析。

<a name="compare"></a>

## 调试时在哪一行停下来

从每行左端向右看，试着找出哪一行的返回值仍然只是一条模型回复。四行是互相独立的阅读路径。

![Eino 以图连接两节点，eino-ext 处理单次协议往返，WeKnora 用引擎追加步骤，RepoPilot 在完整工具轮次后回到循环](assets/reference.png)

[图源](assets/reference.svg) · [Eino 图分支](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L369-L387) · [eino-ext 非流式生成](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L781) · [WeKnora 回填](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1355-L1374) · [RepoPilot 循环](../../../../internal/runtime/native/loop.go#L55-L94)

第二行执行完，调用方拿到的可能仍是 `assistant` 的动作请求。如果模型客户端顺手运行工具，它还得知道当前任务允许访问哪个仓库、额度够不够、第二项失败时能否交付。这些约束属于使用客户端的应用。

<a name="eino"></a>

## Eino 如何把调用接回模型节点

**快照**　`2a53e467b071335fc9010f829f7a9aae76743668`。从 [`NewAgent`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L312-L349) 看一次装配。相同工具配置提供两类东西。模型节点拿工具说明来选择动作，工具节点持有可执行对象。图为每次运行建立局部 `state.Messages`。`modelPreHandle` 把节点输入接到历史后面，可选的 `MessageRewriter` 能改写所存历史，`MessageModifier` 则接收一份复制过的切片。复制切片不等于深拷贝每条消息。

1. [模型后的分支与工具前处理](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L353-L379) 决定走向工具还是结束。走工具时先保存助手消息，这样接下来出现的结果有对应请求。
2. [`genToolCallTasks`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L953) 按工具名定位实现，任务保留调用 ID。未找到名称时可配置专用处理器。没有处理器就报错。即使两次都叫 `list_tree`，仍是两项独立任务。
3. [`ToolsNode.Invoke`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1177-L1189) 选择顺序或并行执行，按任务下标收集输出。普通结果经 [`schema.ToolMessage`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1242) 传入该项 ID。[消息定义](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L522-L526) 把助手的 `ToolCalls` 和结果的 `ToolCallID` 分开。
4. [`buildReturnDirectly`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L399-L446) 允许指定工具直接给出结果。一般路径回到模型，前处理把工具消息加入历史。直接返回适合工具已经能产出最终交付物的场合。这里还需从六行目录中选出用户关心的一行，再核验引用，直接透传整张清单会漏掉这两步。

图节点适合多种运行方式与可配置分支。代价是要跨节点找状态变更，并辨认计数单位。Eino 把 `MaxStep` 交给[图运行器](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/graph_run.go#L250-L267)，普通“模型、工具、模型”可走三个图步，实际只生成两次。RepoPilot 的预算还要单独计入每次工具尝试。

<a name="adapter"></a>

## eino-ext 如何让模型认出 call_001

**快照**　`03db0f5c5bdf69f798db7ca6418fa499cf86a228`。从 [`ChatModel.Generate`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L250-L258) 进入 [`Client.Generate`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L781)。它调用 `genRequest`、`CreateChatCompletion` 和 `buildGenerateResponse`。在普通文本路径下，有两处适合打断点。

- [构造请求](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714)时，助手的 `ToolCalls` 经转换保留函数名、参数与调用编号。工具消息直接带入其 `ToolCallID`。漏掉原调用，客户端没有足够信息推回函数和实参。
- [还原响应](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818)时，把厂商消息转回 `schema.Message`，再由上层决定是否执行。`call_001` 在上层完成配对，适配器可以专注类型转换和请求选项。

这种分层使不同模型可复用编排逻辑，成本是每款协议都要测角色、编号、结束原因等边界。RepoPilot 采用自己的 [`core.Message`](../../../../internal/core/message.go#L58) 和 [OpenAI SDK 映射](../../../../internal/model/message.go#L67-L100)。换服务时要重跑协议探测和真实工具闭环，仅靠相同接口无法证明服务接受整段历史。

<a name="engine"></a>

## WeKnora 为什么还要保存步骤

**快照**　`3d8a814284a4622f48c9353df37044d3c8265142`。[`Execute`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L457-L475) 组装上下文并进入 [`executeLoop`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L732-L792)。外层处理继续、退出、轮数推进和收尾。一次 [`runReActIteration`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L939-L983) 内部还可能因上下文溢出压缩后再次请求，所以应用轮数与网络请求数不能直接相等。

在普通工具路径，先看 [`runRoundTools`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1405-L1425) 如何进入 [`executeToolCalls`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L243-L283)。引擎支持串行，也可在配置允许且至少有两项时进入并行分支。[并行实现](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L320-L368) 对允许并发的工具限制同时执行数，遇到需要串行的操作先等已有读取完成，再处理后续项。结果按原下标保存，使完成顺序不会改变请求次序。单项在 [`runToolCallAnswered`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L469-L478) 规范化编号，通过[注册表](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L637-L650)执行。

看 [`appendToolResults`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1065-L1119) 就知道步骤的另一项用途。引擎由步骤重新构造 `assistant`，把参数重新编码，再按每项的 ID 追加面向模型的工具输出。这让应用能从执行记录选择模型可见字段，也意味着字节级空白未必保留。RepoPilot [直接暂存原始助手消息](../../../../internal/runtime/native/tool_round.go#L55-L58)，[回放](../../../../cmd/repopilot/ask_replay_test.go#L31-L40)还特意在子目录实参中留了空格，能发现按语义重建调用的改动。

<a name="stalled"></a>

## 每轮都换新号就能说明任务有进展吗

两轮都查根目录，第二轮换成 `call_002`，清单一行未变。此时配对合法，新增信息仍然为零。若第一次超时、第二次终于得到了清单，同样的参数又确实带来了进展。

WeKnora 在[追加结果后](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1361-L1398)检查工具轮次。[`observeToolCall`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L32-L58) 使用工具名、参数及成功时的输出，刻意排除变化的 ID 和失败诊断。[`observe`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L78-L139) 跟踪近期重复与整轮相同的情况，还为轮询和等待区分条件。这样可以及早阻止空转，也需要处理外部任务仍在推进等容易误停的情况。

D03 只检查协议重号、截止时间和预算。后续若回放反复出现新号同参同结果，可在 D05 比较实际减少的调用与误停数。并发同样要有慢调用的耗时证据，还需测取消、结果顺序和共享额度。压缩历史要等上下文压力明确，再用“旧材料已被删，候选却引用旧 E1”检查可见性。以上均未接入当前原生循环。

<a name="practice"></a>

## 纸上推演 · 两个 ID，一份清单

把第二个调用的执行时间缩短，让它先完成。哪一处负责把两份结果送回正确的位置？只改协议适配器能解决吗？

<details>
<summary>展开判断依据</summary>

应用或工具编排层保留原任务下标与 ID，按原次序放回两份结果。Eino 和 WeKnora 的相应分支都可按下标收集。协议适配器只转换交来的配对，无法修复上游已经配错的内容。D03 目前串行，先完成第二项属于调度变更后的推演。用根目录和子目录两份不同材料，才能发现“编号正确、内容互换”。

</details>

[上一节 · 验收](06-proof.md) · [章导读](README.md) · [思考题总表](questions.md) · [本章总结](review.md)
