# D01 · 沿着一份参数核对两次探测和七张过程图

[章导读](README.md) · [思考题](questions.md) · [设计追问](details.md) · [本章复盘](review.md)

模型照要求选了 `list_tree`，但只给 `{}`。为什么自检能通过，真正的查询却在读取目录前就停了？先把这个输入放进两个独立入口，再顺着当日的七张图找判断依据。

<a name="arguments"></a>

## 一份参数要过哪几道检查？

按列读。先遮住图的下半部，预测四个输入中有几个能通过点名探测。再看工具执行，数数 `ReadDir` 被叫了几次。

![四个参数分别进入点名探测和目录工具。残缺对象被两边拒绝，空对象和上级路径仅通过探测，只有根目录参数真正读取目录](assets/argument-checks.png)

[放大成图](assets/argument-checks.png) · [SVG 图源](assets/argument-checks.svg) · [四组离线对照](../../../PROGRESS.md#d01-report-qa)

**答案是三个通过探测，只有一个能触发读取。** 两行是两次独立实验。`doctor` 从没把第一行的数据交给 `Execute`。把残缺对象直接传给工具那一格，专门用来检查绕开模型适配器时工具是否还会保护自己。

- **第一列**　`{` 可以装进一个合法的 JSON 字符串，但它本身没有写完。[列表转换](../../../../internal/model/response.go#L126-L135)调用 [validToolArguments](../../../../internal/model/message.go#L108-L111)，拒绝整条助手消息。工具独立接收同样的字节也会报参数错误。
- **第二列**　`{}` 是完整的对象。[点名探测](../../../../cmd/repopilot/doctor.go#L100-L114)解出的 map 非 nil，因此通过。[工具解析](../../../../internal/tools/list_tree_args.go#L19-L31)检查 `Path` 时才发现没有非空路径。
- **第三列**　`..` 是非空字符串，却会离开授权范围。[目录权限检查](../../../../internal/tools/list_tree_access.go#L27)在调用读取方法前拒绝它。这里没有来自 GitHub 的 403。
- **第四列**　`.` 指根目录。测试读取函数返回一个可见的 `compose` 目录，工具交出一条证据。这里的 1 是方法调用次数。换成空缓存、完整成功的 [GitHub 回放](../D02/README.md#sequence)，还要分别请求提交和根树。

把条件换成一轮两个调用，第一项成功、第二项越权。D03 [中止整轮](../D03/review.md#two)，不发送本轮任何工具结果。第一项确实发生过的读取仍计入消耗。

<a name="probes"></a>

## 从自检报告沿原图往回找

图中的 `run` 来自 `192b08d`。在今天的源码里，先走 [main → runCLI → runDoctor](../../../../cmd/repopilot/main.go#L26-L68)。[probeChat](../../../../cmd/repopilot/doctor.go#L27-L43)仍按顺序执行两种探测。按名探测的声明已改为 [tools.ListTreeSpec](../../../../internal/tools/list_tree.go#L46-L54)，它只能告诉模型可请求什么。

| 按问题选图 | 从哪里读到哪里 | 最容易误读的地方 |
| --- | --- | --- |
| [01 两次往返](assets/doctor-roundtrip.png) · [正文](06-doctor.md#acceptance) | 从第一条问候到第二次返回工具请求，找两次输入的 `user` | 复用客户端没有把问候带进第二次请求。清单中的提交号来自本地 |
| [02 分层与实现](assets/doctor-architecture.png) · [正文](README.md#architecture) | 从探测函数进入 `Generate`，沿 SDK 返回箭头找到 `core.Message` | 接口和具体接收者说明同一次调用。两次 HTTP 源于两次探测 |
| [03 组装请求](assets/request-assembly.png) · [正文](03-tool-choice.md#request) | 找到 `tools` 和 `tool_choice` 中各自出现的 `list_tree` | 一个是函数说明，一个是本次选择。只有一个候选时，仅看结果辨认不出点名和强制任选 |
| [04 消息结构](assets/message-structure.png) · [正文](01-messages.md#identity) | 从 `ToolCalls[1].ID` 走到示意的 `ToolCallID` | 图只画第二项的关联。下一轮若重发含两个调用的助手消息，两项都需要结果。探测本身不回填 |
| [05 短编号往返](assets/id-roundtrip.png) · [正文](01-messages.md#roundtrip) | 检查 `"007"` 从字符串到核心消息再回到 SDK 是否原样保留 | 这个独立样本缺少 `model`，只做列表转换。不可接到前一幅图冒充下一次网络请求 |
| [06 整批校验](assets/batch-validation.png) · [正文](05-response.md#batch) | 第二项参数变为 `{` 时，沿失败箭头看第一项留在哪里 | 局部切片被放弃。列表返回 nil，上层返回消息零值，没有执行过需要回滚的工具 |
| [07 两个拒绝位置](assets/rejection-points.png) · [正文](05-response.md#rejection) | 比较坏参数和错函数名，找到第一次拒绝 | 坏参数留在适配器，错名称到达点名探测。两者都退出 3，不能从退出码反推根因 |

**消息图里的“可选”有范围。** [通用消息](../../../../internal/core/message.go#L57-L69)可以用来构造用户输入，此时没有生成元数据。[成功转换的助手回复](../../../../internal/model/response.go#L43-L53)会写入 `ResponseMeta`，其中用量仍可未知。测试替身若直接返回缺少元数据的消息，探测不会通过。

<a name="versions"></a>

## 哪些图适合排查今天的 ask？

旧图仍适合检查单次生成时怎样选候选、识别参数类型和保留编号。要调试今天的 `ask`，换到[当前分层图](../D03/README.md#layers)看依赖装配，再用[消息变化图](../D03/02-messages.md#history)核对临时系统消息和历史。`doctor` 点名探测和 `ask` 自主选工具采用不同的策略，后者还有[证据与事实检查](../D03/05-answer.md#fact)。

已有的[项目图解](../../../blog/repopilot/d01.html#project-reply)用甲乙指代两项查询，[技术视图](../../../blog/repopilot/d01.html#call-id)使用 `call_007` 和 `call_008`。两者沿用本地模拟，不代表真实服务的原始响应。上表保留每幅原图和相应的教学位置，本次新增的跨章对照单独标出两个入口。

[回到自测 2 的两个版本](questions.md#q03) · [比较 D02 的执行路径](../D02/README.md#sequence)
