# 01 · 模型已经返回，为什么还要再调一次？

你给 Go 服务发来一个问题，“查询根目录并列出 compose 所在路径”。服务向模型发出请求，得到一句“我先查看目录。”和一项 `list_tree({"path":"."})` 调用。HTTP 已经成功返回。现在把这句话写给用户，用户能找到 `compose/` 吗？

**这次生成只交代了模型接下来想做什么。** 应用还要核对请求、实际查目录、带着清单再请模型回答。第二次调用同一个模型方法时，改变的是输入。用户仍然只提了一个问题。

> D03 · FR03、FR07 · 从[架构图](README.md#architecture)中的 `ask` 入口跟到原生循环。基线 `ad8b1a3`，截至 `d4fd1d6`，含提示词 `d03-ask-v4`、真实闭环验收与反例测试。下文以 `cloudwego/eino` 的[锁定提交](../../../../repos.lock#L6)为例。

## 从一次远程调用到一个任务

写 Go 服务时，调用方通常已经知道要调哪个远程方法，等这次 RPC 返回，就能处理它的返回值。这里的 [`chatModel.Generate`](../../../../internal/model/generate.go#L24) 也只做一次这样的往返。它组装请求，调用 Chat Completions，解析一个候选，交还一条消息和一个错误。它不负责访问仓库，也不持有工具注册表。

有趣的是，服务发出请求之前，未必知道要查几次目录。模型可能先请求列根目录，读了清单又提出另一次查询，也可能直接说明证据不足。应用每次收到回复，都要结合已经发生的事，决定能否接受这个提议。

把这种交替叫作 **ReAct**，即让推理和行动交替进行。拿这次查证来说，模型根据问题提出查根目录的行动，应用执行后给它一份可观察的结果，模型再依据结果选择下一步。我们可以核实请求、执行和返回的清单，无法从这些消息还原模型内部的推理。

### 谁把结果带回下一次生成

**Eino 用图表达下一步。** [`NewAgent`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L329-L378) 创建局部消息状态，先进入模型节点。检查器识别到调用就转入工具节点，进入前先把助手原消息放进状态。没有调用则选结束节点。工具执行后，[`buildReturnDirectly`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L427-L443) 配置的分支可以按指定调用直接返回，也可以把结果交回模型。后一路再次经过 `modelPreHandle`，它把新输入追加进历史。列目录后还要让模型从清单中挑出 `compose/`，适合走这一路。

**WeKnora 把更多决定放在应用里。** [`executeLoop`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L750-L792) 调用 `runReActIteration`，按结果决定继续、结束或增加轮数。普通工具路径在[执行后追加结果](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1355-L1374)，还会检查最近几轮是否原地打转。比如两次都查根目录，[`observeToolCall`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L29-L54) 比较时关注工具名、参数和结果，排除变化的调用编号。换个编号并不意味着查到了新材料。

RepoPilot 在 D03 只做一次提问、一个仓库、非流式生成。用 Go 的 `for` 和条件分支就能写清哪些输入会让任务继续。它保留 Eino 的原请求和结果配对，也像 WeKnora 一样由应用判断能否继续。没有引入框架运行时。串行执行让我们能按顺序检查取消、额度和回填，代价是慢工具会拖住同轮后续项。D05 再用慢调用、取消和反复查询的回放检验并发与无进展判断，尤其要区分“仍查同一个目录”和“这次终于从超时恢复”。见[日终取舍](../../../PROGRESS.md#d03-review)。

<a name="loop"></a>

## 状态机藏在哪一段 Go 代码里

从图中的模型回复开始，先沿 `tool_calls` 走到下一次生成，再沿 `stop` 看看何时能离开循环。留意另一条也会回到生成的路线，它不执行工具。

![原生循环按模型回复选择工具、候选或拒绝分支。工具轮次完成后回到生成，候选格式错误可禁用工具再试一次](assets/loop.png)

查到根目录后，应用有了第一份目录证据 `E1`。下一次请求带着原调用和这份结果。若模型只写了纯文本，应用可以再给它一次机会，把已有材料整理成规定的 JSON。两次回到循环入口，一次增加了查证记录，另一次只改变生成要求。

[图源](assets/loop.svg) · [`Runtime.Run` 建立任务](../../../../internal/runtime/native/runtime.go#L72-L88) · [`runAndBuildAnswer` 调用循环](../../../../internal/runtime/native/delivery.go#L29-L47) · [`runLoop` 的两条返回路线](../../../../internal/runtime/native/loop.go#L43-L94)

所谓**状态机**，就是给出当前状态和新事件，就能判断下一步允许做什么以及要更新哪些值。这里没有另一个后台调度器。[`Runtime`](../../../../internal/runtime/native/runtime.go#L27) 持有模型、声明和查表方法。每次 `Run` 新建一份 [`taskState`](../../../../internal/runtime/native/tool_round.go#L31-L41)，保存授权、余额、历史、证据和修正状态。每轮的临时变量 `reply` 可以换，上一轮花掉的额度不能恢复，已经查到的 `E1` 也不能丢。另一次提问则从空证据表开始。

整个任务只有 `runLoop` 决定何时再调用模型。原生循环安排的单项重试只重新执行同一项工具。分清这两种重复，就能解释为什么执行两次工具未必多发一次模型请求。见 [D03-P03](../../../PROGRESS.md#d03-p03) 和 [ADR-038](../../../DECISIONS.md#adr-038)。

<a name="reply"></a>

## 助手写了正文，为什么有时仍要执行工具

试着给“我先查看目录。”加上一项调用，再把它删掉。只检查正文，两种输入会走同一路。只检查调用列表，又会把遭到截断的回答当成自然结束。

[`classifyReply`](../../../../internal/runtime/native/reply.go#L40-L74) 接收 `Generate` 返回的消息和错误。它先保留生成错误，再要求角色为 `assistant`，消息顶层没有结果编号 `ToolCallID`，且有 `ResponseMeta` 可读。随后才对照其中的 `FinishReason` 与调用列表。

| 收到什么 | 返回的 `replyKind` | 应用下一步 |
| --- | --- | --- |
| 有调用，结束原因是 `tool_calls`，可以同时有正文 | `replyToolCalls` | 检查本轮能否用工具，再核对整批请求 |
| 无调用，`stop`，正文去掉首尾空白后仍非空 | `replyAnswerCandidate` | 解析候选正文，核对引用及路径事实 |
| 无调用，`length` 或 `content_filter` | `replyRejected` | 分别返回 `errReplyTruncated` 或 `errReplyFiltered` |
| 调用与结束原因冲突、角色或元数据不合规、`stop` 只有空白、未知原因 | `replyRejected` | 返回 `errInvalidReply`，不执行也不交付 |

[`replyKind` 的零值](../../../../internal/runtime/native/reply.go#L11-L27)就是拒绝。它只回答该走哪条路，配套的 `error` 才能说明为什么走不下去。即使某个模型实现同时返回了看似完整的调用和错误，[生成错误仍优先](../../../../internal/runtime/native/reply_test.go#L76)。本版循环收到分类错误就退出。

有一个容易看错的分界。[同正文对照测试](../../../../internal/runtime/native/reply_test.go#L27-L40)只改结束原因，把 `stop` 换成 `length`，即使结尾恰好有完整的右花括号，也不能进入答案校验。若换成**带调用**的截断响应，实际模型适配器会在 [`validateChoice`](../../../../internal/model/response.go#L79-L97) 先拒绝整批，循环收到的是转换错误。直接给分类函数传矛盾消息和空错误，才会走表里的冲突分支。WeKnora [`executeToolCalls`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L243-L288) 同样拒绝执行可能截断的参数，但会记录失败调用，提示重新发起。D03 在这里停止，避免猜测缺失的调用内容。

所以 `replyToolCalls` 只表示有请求待检查，`replyAnswerCandidate` 只表示有回答待核验。把分类函数移到模型适配器里，会让需要查看截断正文的其他调用方也丢掉正文。这是 [ADR-020](../../../DECISIONS.md#adr-020) 和 [D03-P04](../../../PROGRESS.md#d03-p04) 的取舍。

<a name="budget"></a>

## 还剩八次工具额度，为什么这次只能回答

设想只剩一次模型请求。若把它用来请求查目录，等程序拿回清单，就没有下一次生成机会把清单变成回答了。WeKnora 在循环结束后，还可以为符合条件、未取消且未挂起的任务补做一次回答。D03 要把回答和格式修正都算进[六次生成上限](../../../../internal/runtime/native/runtime.go#L12-L15)，因此在总额内预留最后一次。见 [ADR-027](../../../DECISIONS.md#adr-027) 和 [D03-P12](../../../PROGRESS.md#d03-p12)。

下面是 [`runLoop` 的条件摘录](../../../../internal/runtime/native/loop.go#L53-L64)。从左到右看，任意一项不满足，都不能再交给模型选择工具。

```go
canCallTools := !repairingFormat && s.correction != correctionClosed &&
    s.modelRemaining > 1 && s.tools.remaining > 0 && len(specs) > 0
```

这次既不能是答案格式修正，也不能已因工具参数错误而关闭查证。此外，还要有后续生成机会、有工具额度、有已声明的工具。**预算写进提示时包含本次请求**，进入 `Generate` 前扣一次。工具的十二次限额按实际进入 [`Execute`](../../../../internal/runtime/native/tool_round.go#L138-L154) 的次数扣，缓存命中、参数错误、重试都各花一次。

假定每项只执行一次，下面三行是同一个起点的三种独立推演。数字依次是模型余额和工具余额。

| 第一次请求前 | 这次发生什么 | 第二次请求前 | 工具策略 |
| --- | --- | --- | --- |
| 6 / 12 | 查询一次根目录 | 5 / 11 | 可继续查证或回答 |
| 6 / 12 | 同轮两次查根目录 | 5 / 10 | 可继续查证或回答 |
| 6 / 12 | 无调用，正常停止但只返回纯文本 | 5 / 12 | 只修正格式，不能查证 |

当有声明时，这个判断同时控制[系统提示](../../../../internal/runtime/native/prompt.go#L67-L80)和[请求中的 `tool_choice`](../../../../internal/model/tool_choice.go#L11-L28)，分别允许自主选择 `auto` 或禁用 `none`。没有工具声明时，适配器[省略两个工具字段](../../../../internal/model/request.go#L34-L40)。即使服务无视禁用要求仍发回调用，应用也会[在查表前拒绝](../../../../internal/runtime/native/loop.go#L87-L94)。余额为零却仍然尝试第七次生成，和第六次恰好给出合格答案，是两种不同的结果。

<a name="stop"></a>

## 哪些失败还能回到循环

**带工具结果再次生成。** 工具的参数有误时，可把 `BAD_ARGS` 作为该调用的结果，整轮完成后在预算内给模型一次修正参数的机会。单项重试策略处理完后，父任务仍有效且整轮可交付时，`TIMEOUT` 和 `UNAVAILABLE` 也可以回填。内部 `RATE_LIMITED` 到模型侧映射成 `UNAVAILABLE`。若循环随后正常返回候选，但实际读取全部失败，交付层仍按读取故障处理。见[工具消息转换](../../../../internal/runtime/native/tool_message.go#L50-L85)。

**只重写格式。** 模型可能已经停止，却把答案写成普通文字。此时没有工具请求可回填。只有[候选格式错误且仍有余额](../../../../internal/runtime/native/loop.go#L73-L85)，才允许禁用工具重写一次。不会把错误正文追加进历史，也不会替未知引用或截断回复重写。见[格式修正对照](../../../../internal/runtime/native/format_repair_test.go#L42-L52)。

**需要当场停下的情形。** 任务上下文取消或截止时，即使模型恰好返回一份好答案，[生成后的检查](../../../../internal/runtime/native/loop.go#L62-L68)也会拦住它。调用方未指定截止时间时，[整个任务共用 120 秒](../../../../internal/runtime/native/loop.go#L23-L32)，每次模型请求另有 [30 秒上限](../../../../internal/model/generate.go#L31-L37)，每次工具尝试另有 [10 秒上限](../../../../internal/runtime/native/tool_round.go#L13)。单项超时还有可能在父任务有效时[重试一次](../../../../internal/runtime/native/tool_retry.go#L18-L60)。父任务取消、整轮重号或越权都不会靠继续生成解决。

**离开循环还要定交付结果。** [`runAndBuildAnswer`](../../../../internal/runtime/native/delivery.go#L37-L75) 会检查实际读取是否全都失败。没有这类故障时，核实了结论且没有缺口是 `answered`，同时存在结论与缺口是 `partial`，只有缺口是 `abstained`。发生错误则是 `failed`，由 [`failureReason`](../../../../internal/runtime/native/delivery.go#L110-L129) 区分取消、超时、越权、预算不足、输出无效或依赖故障。模型直接猜出 `compose/` 并引用不存在的 `E1`，唯一结论连编号都查不回，会按输出无效结束。

回看[两次真实观察](../../../PROGRESS.md#d03-live-results)，提示词 v4 下都只执行了一次根目录工具，模型请求却分别为三次和两次。根据前一次的请求数和分支可以推断，多出的一次用于格式修正。没有保留候选原文，具体哪处格式出错未知。单看请求数，容易误以为多查了一次目录。

<a name="practice"></a>

## 纸上推演 · 最后一次请求还想查目录

本题把模型和工具额度分别设为两次和九次。首轮仅执行一次工具，无重试。查根目录已得到列有 `compose/` 的 `E1`，还剩一次生成和八次工具执行。比较两份回复。甲以 `tool_calls` 请求再查根目录，编号从未出现过。乙以 `stop` 给出格式正确的唯一结论 `存在路径「compose/」`，引用 `E1`，缺口为空。两次推演都从同一个状态开始。写出请求策略、是否查询工具注册表、结束时的两项余额和交付状态。

<details>
<summary>展开核对最后一次机会</summary>

两次都带着工具声明和 `tool_choice=none`，生成后余额为 0 / 8，都不查工具注册表。甲可以通过单轮分类，但循环拒绝未开放的行动，得到 `failed/invalid_output`。乙仍会查证据表，由原有根目录清单核实路径，得到 `answered/complete`。余额恰好为零没有抹去本次生成的结果。对照[最后一次请求的策略](../../../../internal/runtime/native/loop_test.go#L44-L50)与[拒绝分支](../../../../internal/runtime/native/loop_test.go#L127-L171)。

</details>

[上一节 · 章导读](README.md) · [下一节 · 消息历史与结果配对](02-messages.md)
