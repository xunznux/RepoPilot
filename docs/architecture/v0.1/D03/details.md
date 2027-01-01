# D03 · 12 个实现追问，沿过程图回到代码

[章导读](README.md) · [思考题总表](questions.md) · [过程图复核说明](#versions) · [原始图册](diagrams.md)

假设正在评审一个查证 Eino 根目录的 Go 服务。以下每个问题都可以沿图追到一个具体的程序判断。图号沿用开发时的记录，保留当时的示例，图后注明本次复核的条件和依据。只看当前的全局流程时，请先读[成功时序](README.md#sequence)与[状态机](01-loop.md#loop)。

<a name="k01"></a>

## 01 · Go 已经读到 compose/，为什么此时断开连接也不会丢掉它？

顺着最后两条返回线，辨认 ToolResult 实际回到哪一方。

![M02 · 工具已经返回，模型看见了吗](assets/dialogue/01-start/M02-observation.png)

**答**　生成返回时第一次 HTTP 请求已结束。清单在应用内存里，下一次请求显式携带它。连接被换掉，下一次仍可带齐四条消息。即使复用连接，只送 system、user 也没有结果。中断整个任务则另当别论，内存状态没有跨进程保存。

[图源与原题背景](diagrams/01-start.md#d03-m02) · [本地连接实验](../../../PROGRESS.md#d03-connection-test) · [任务、会话与连接的区别](review.md#session)

<a name="k02"></a>

## 02 · replyRejected 能概括所有非正常结束吗？

找到“有调用但 FinishReason 为 stop”和“无调用且 length”两个出口。

![M04 · 模型回复的三个出口](assets/dialogue/02-reply/M04-classify.png)

**答**　不能。前者是 errInvalidReply，后者是 errReplyTruncated。图只展开 classifyReply，本轮请求错误也属于回复不可用。回复可正常分类为工具请求，随后仍可能因为重号或权限拒绝而终止。生成后还会先看父任务是否取消，取消可在调用分类器之前返回。

[图源与原题背景](diagrams/02-reply.md#d03-m04) · [classifyReply](../../../../internal/runtime/native/reply.go#L40) · [生成后的第一项检查](../../../../internal/runtime/native/loop.go#L63-L72)

<a name="k03"></a>

## 03 · firstIndex 为什么不和 seenIDs 合成一个 map？

图中各轮都包含新工具请求。只给候选答案的轮次不会建 firstIndex。

![T066 · 同轮和跨轮查重各需保存什么](assets/dialogue/03-identity/T066.png)

**答**　前者只记录首次下标，重复时用当前循环下标 i 指出第二处，后者只需判断本次任务有没有接纳过某个 ID。临时表只活一批，任务表跨轮。技术上也可存一张含轮号、下标的表，但预检失败时更难做到不留下半批记录。局部变量只要仍引用共享 map 就可能竞争，这里靠每次 Run 独立创建并由串行循环独占。

[图源与原题背景](diagrams/03-identity.md#d03-t066) · [同轮位置和跨轮身份](../../../../internal/runtime/native/call_ids.go#L25-L71) · [任务隔离测试](../../../../internal/runtime/native/runtime_test.go#L33)

<a name="k04"></a>

## 04 · runLoop 改为返回 answerCandidate，谁还记得 ToolCallID？

从左边两个输入找到它们第一次汇合的位置。

![M10 · 从工具结果到下一次模型请求](assets/dialogue/04-evidence/M10-translation.png)

**答**　工具轮次仍持有原 ToolCall。即使 ToolResult 本身没有编号，也能取 item.call.ID 和最终结果构造 core.Message。适配器只编码已配好的消息。answerCandidate 出现在没有新调用的候选分支，改它的返回类型不影响工具配对。

[图源与原题背景](diagrams/04-evidence.md#d03-m10) · [暂存同号结果](../../../../internal/runtime/native/tool_round.go#L83-L96) · [编码器](../../../../internal/model/message.go#L114)

<a name="k05"></a>

## 05 · acceptBatch 已经登记 ID，为什么 Lookup 失败时正式集合仍不变？

看清复制集合和替换正式集合的先后次序。

![T079 · 整轮调用如何生成有序执行计划](assets/dialogue/05-round/T079.png)

**答**　acceptBatch 的接收者是副本 pendingIDs。后续查名称和实现，任一失败就丢弃副本。假如直接复制包含 map 的结构体，两个变量会指向同一份底层数据，所以这里显式 maps.Clone。生产循环在查表失败时直接停止，不会自动再试。整批预检完成之后才换表。那以后再越权，即使第三项没启动也不会撤销 ID。

[图源与原题背景](diagrams/05-round.md#d03-t079) · [prepareBatch](../../../../internal/runtime/native/tool_batch.go#L41-L88) · [三个调用的反例](questions/02-recovery.md#q88)

<a name="k06"></a>

## 06 · 为什么不给每个参数错误各发一张重试凭证？

从“等待修正”沿两条出口走，关注哪条真正启动了工具。

![M18 · 参数修正机会何时消耗](assets/dialogue/06-retry/M18-correction.png)

**答**　可纠正的 BAD_ARGS 在整轮完成且预算允许时把状态置为等待。只有下一批首项启动才消耗一次机会。同批改两项也只用一次，直接回答则没有新的工具成本。若按 ID 计数，换号就能一直获得新机会。图只画参数纠错，候选仍须单独核验。

[图源与原题背景](diagrams/06-retry.md#d03-m18) · [状态写入与启动时机](../../../../internal/runtime/native/tool_round.go#L113-L155) · [连续错误案例](04-recovery.md#correction)

<a name="k07"></a>

## 07 · 缓存里的树能绕过限流或权限吗？

顺序看缓存命中、缓存缺失、需要新 GET 三处。

![T115 · 限流期间缓存为何仍可读取](assets/dialogue/07-limits/T115.png)

**答**　权限永远先查。读取器有已校验的完整树时可以复用对象，工具仍按本次范围过滤。缺对象时才进 getJSON，限流未解就直接返回剩余等待时间。限流约束新网络请求，无法代替访问授权，也免不掉 Execute 的预算。

[图源与原题背景](diagrams/07-limits.md#d03-t115) · [ReadDir](../../../../internal/source/github/tree.go#L61-L88) · [发送请求前的检查](../../../../internal/source/github/tree.go#L245-L262)

<a name="k08"></a>

## 08 · 只查任务证据表，怎么知道模型能引用这份材料？

寻找让证据集合与已发送材料一致的三个前提。

![T129 · 怎样确认模型收到了登记的证据](assets/dialogue/08-candidates/T129.png)

**答**　本次任务从空表启动。每个完成的工具轮次把历史和证据一起写入，后续请求带全部历史。因此可在处理候选时用当前表判断引用资格。写表本身还不能证明传输成功，真实观察器额外核对请求。一旦裁剪历史，必须按每次实际发出的证据集合重建判断。

[图源与原题背景](diagrams/08-candidates.md#d03-t129) · [初始检查](../../../../internal/runtime/native/prompt.go#L32-L43) · [核对请求副本](../../../../cmd/repopilot/ask_live_test.go#L276-L337)

<a name="k09"></a>

## 09 · 同一结论把 E1、E2 都写上，材料越多越好吗？

图中只摘录有关行。E1 列根目录，E2 列 compose。

![T136 · 查证子目录文件该引用哪份清单](assets/dialogue/09-facts/T136.png)

**答**　“存在路径「compose/tool_node.go」”需要 E2。E1 只给出了目录入口。两份一起引用时，程序要求每份都能单独支持同一句话，这条结论会被移到缺口。代价是暂时不能拼接多份证据证明跨文件关系。若要证明函数调用，需要新的证据类型和组合规则。

[图源与原题背景](diagrams/09-facts.md#d03-t136) · [每个来源都要匹配](../../../../internal/runtime/native/tree_fact.go#L16-L30) · [同一行能证明什么](05-answer.md#fact)

<a name="k10"></a>

## 10 · 纠正工具参数以后再修答案，为什么仍只有两个 tool？

先看图中两类修正各有几次机会，再数它们实际占用了几次生成和工具执行。

![T157 · 两类修正怎样共用任务预算](assets/dialogue/10-delivery/T157.png)

**答**　第一次缺字段，第二次用新号改查根目录，两项各有一条结果。工具只交回未编号的清单，运行时随后分配 E1。第三次回复没有调用，格式却错误。应用更新 system 并禁用工具，不追加错误正文，第四次收到的仍是六条消息。最终余两次模型额度、十次工具额度。

[图源与原题背景](diagrams/10-delivery.md#d03-t157) · [组合测试](../../../../internal/runtime/native/format_repair_test.go#L125-L175) · [逐步余额](05-answer.md#correction)

<a name="k11"></a>

## 11 · 同一轮两次调用，为什么历史是四条，请求是五条？

比较左右首行，再看两份清单的路径。

![T186 · 四条任务历史怎样变成五条消息](assets/dialogue/11-runtime/T186.png)

**答**　图示采用根目录与子目录的异参回放。历史里有一个 user、一个含两项调用的 assistant、两个 tool。左侧没有 system，每次生成才在最前面临时拼入。换成两次根目录时，位置数不变，调用顺序换成 call_002、call_001，两个结果都带 E1。

[图源与原题背景](diagrams/11-runtime.md#d03-t186) · [构造请求](../../../../internal/runtime/native/prompt.go#L67-L81) · [两组回放](../../../../cmd/repopilot/ask_replay_test.go#L48-L86)

<a name="k12"></a>

## 12 · 运行时已拒绝，stdout 又写坏了，最终应该退出多少？

沿有 RunID、越权、写入失败这条路线走到底。

![M50 · ask 怎样写出答复并决定退出码](assets/dialogue/11-runtime/M50-ask-exit.png)

**答**　仍是 5。若先判为一般成功，写出失败则是 3。已经写出的字节无法收回，重发完整 JSON 可能让下游收到两份拼在一起的内容。再次告知用户失败时只写受控诊断。这里讨论的是程序本身的退出码，go run 外层还可能打印 exit status。

[图源与原题背景](diagrams/11-runtime.md#d03-m50) · [命令收尾](../../../../cmd/repopilot/ask_command.go#L17-L45) · [部分写入替身](../../../../cmd/repopilot/ask_command_test.go#L153-L178)

<a name="versions"></a>

## 哪些旧图不能直接当作今天的实现

[原图册](diagrams.md)保留 11 组共 237 张过程图，含 50 张 Mermaid 图和 187 张文字图。收尾按图源和代码检查后，上面每组至少选一张讲解。其余按原图号查阅，推演、实验和反例保留各自的前提。以下差异会改变调试结论。

| 开发时的图 | 今天应如何读 |
| --- | --- |
| [T028](diagrams/01-start.md#d03-t028)、[M07](diagrams/03-identity.md#d03-m07) | system 只进请求，不能把尚未完整配对的助手消息提前写进历史。正式 ID 在整批预检通过后登记，早于任何工具读取。见[当前流程](03-tools.md#publish)。 |
| [T075](diagrams/04-evidence.md#d03-t075)、[M15](diagrams/05-round.md#d03-m15) | 单项编码成功只更新暂存表。路径语法和授权在读取前检查，目标类型可能要逐层取树才知道。见[工具图](03-tools.md#tree)。 |
| [T099](diagrams/06-retry.md#d03-t099)、[T107](diagrams/07-limits.md#d03-t107) | 内部已能区分限流，回填才收敛到 UNAVAILABLE。早期系统指令未包含 v4 的父目录建议。见[限流路径](04-recovery.md#rate)和[真实联调](06-proof.md#live)。 |
| [T121](diagrams/08-candidates.md#d03-t121)、[M30](diagrams/08-candidates.md#d03-m30)、[T134](diagrams/09-facts.md#d03-t134) | 错误正文不重发，引用与事实核验均已接入。含有正确路径的自由表述仍可能不符合可接受句式，见[逐行核验](05-answer.md#fact)。 |
| [M35](diagrams/10-delivery.md#d03-m35) | 工具返回未编号的目录材料，原生循环为它分配 E1。用[配对图](02-messages.md#pair)核对编号归属，用 [T157](diagrams/10-delivery.md#d03-t157)对照两类修正消耗的预算。 |
| [M39](diagrams/10-delivery.md#d03-m39)、[M47](diagrams/11-runtime.md#d03-m47)、[T180](diagrams/11-runtime.md#d03-t180) | 旧图的 run 现为 runAndBuildAnswer。按 [Runtime.Run → runAndBuildAnswer → runLoop](README.md#architecture) 调试。 |
| [M46](diagrams/11-runtime.md#d03-m46)、[T181](diagrams/11-runtime.md#d03-t181) | B 的工具预算 12 是执行前的值，一次执行后剩 11。实际先创建 Registry 再装配目录工具，见[隔离测试图](README.md#layers)。 |

[返回思考题总表](questions.md) · [本章总结](review.md)
