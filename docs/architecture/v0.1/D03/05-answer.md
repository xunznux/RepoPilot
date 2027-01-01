# 05 · 模型写了 E1，就能把答案交给用户吗？

问的是“查询根目录并列出 compose 所在路径”。应用已经查过 Eino 根目录，给这份清单编了号 `E1`。模型读完却回答“存在路径「flow/」”，引用的正是 E1。程序会报错吗？

**这句话可能通过核验，命令甚至会以 0 退出。** 根目录确实列出了 `flow/`。程序能核实这条路径存在，至于它有没有回答用户的问题，还得再核对用户要找的目标。先从模型写回来的那段正文看起。

> D03 · FR03、FR07 · RepoPilot 从 `ad8b1a3` 到 `d4fd1d6`，含提示词 `d03-ask-v4`、真实闭环验收与反例测试。在[一次 ask 的调用链](../../../PROJECT_STRUCTURE.md#ask)上，从最后一次模型返回走到命令输出。下文的 E1 是本次任务内的证据编号。

<a name="candidate"></a>

## 哪些字段可以由模型填写？

上一步，应用把原始助手调用和按调用 ID 配好的工具结果放进了下一次模型请求。现在模型返回一条 `assistant` 消息。[classifyReply](../../../../internal/runtime/native/reply.go#L40-L69) 先看生成有没有报错，再看角色、调用列表和结束原因。带有调用的正文可能只是在说明打算做什么。没有工具调用、以 `stop` 结束且正文非空，才得到一份**候选答案**。若以 `length` 截断，哪怕最后一个字符恰好是右花括号，也不会进入下面的解析。

这是[离线测试中的成功正文](../../../../internal/runtime/native/answer_test.go#L18-L29)，已经取出 `Message.Content`，省略外层 HTTP 响应。

```json
{"claims":[{"text":"存在路径「compose/」","evidence_ids":["E1"]}],"unknowns":[]}
```

`claims` 是待核对的结论，每条写出自己依赖的编号。`unknowns` 用来说明还缺什么。把 `"status":"answered"` 加到顶层试试。即使其他字段完全正确，[parseAnswerCandidate](../../../../internal/runtime/native/answer.go#L30-L44) 仍会拒绝整份正文。否则，模型既能提出结论，又能宣布自己通过了检查。

这和 Go 服务接收修改订单的请求很像。服务端保存的订单有支付状态，客户端修改地址时却没有权力提交这个字段。这里专门定义了 [answerCandidate 和 candidateClaim](../../../../internal/runtime/native/answer.go#L13-L23)，将来 [core.Answer](../../../../internal/core/answer.go#L14-L26) 增加输出字段，模型也不会自动获得填写权限。代价是多维护一次转换。见 [ADR-032](../../../DECISIONS.md#adr-032) 和 [D03-P19](../../../PROGRESS.md#d03-p19)。

| 对成功正文做一个改动 | 最早能发现问题的地方 | 后果 |
| --- | --- | --- |
| 加未知字段、重复对象键、改键名大小写，或把整段包进代码围栏 | `encoding/json/v2` 严格解码 | 丢弃整个候选，返回脱敏的格式错误 |
| 去掉 `unknowns`、改成 `null`，或让两个数组同时为空 | 必填数组检查 | 拒绝。没有结论时至少要说明一项缺口 |
| 结论为空白、引用数组为空或其中一个编号是空白 | [逐项检查](../../../../internal/runtime/native/answer.go#L45-L66) | 整份格式不合格，不能悄悄删掉坏项继续 |
| 把 `E1` 换成 `E9`，或写成 `["E1","E1"]` | 结构检查通过 | 交给下一步查表，重复的数组元素与重复的对象键处理不同 |

<a name="citation"></a>

## E1 从哪里来，谁有资格引用它？

知道一个编号，就一定读过它指向的材料吗？WeKnora `3d8a8142` 的 [sourceRegistry](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L36-L47) 把来源登记限定在一次回答内。历史记录或工具参数能指明去哪里找材料，只有本次工具提供的依据才可以引用。例如 [registerChunk](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L86-L101) 登记一个新片段时，只有 `evidence` 为真才把它加入可引用集合。这样，知道片段在哪里和已经拿到片段就分开了。

RepoPilot 的目录查询暂时只用一张正式证据表。这个简化有三个前提。

1. [任务启动](../../../../internal/runtime/native/prompt.go#L32-L36)时证据表为空。系统提示里的示例、授权路径和上一次提问用过的 E1 都没有资格。
2. 工具返回清单后，[registerTree](../../../../internal/runtime/native/evidence.go#L58-L69) 在副本里分配或复用编号。只有[整轮配完且任务仍有效](../../../../internal/runtime/native/tool_round.go#L109-L115)时，历史与正式表才一起更新。
3. [requestMessages](../../../../internal/runtime/native/prompt.go#L67-L80) 为下一次生成重发完整历史。能收到基于这次请求的候选时，正式表里的材料也已经随历史提供给模型。

因此，[checkCitations](../../../../internal/runtime/native/citation.go#L32-L61) 可以逐条查表。`["E1","E1"]` 会按首次出现顺序去重，两条不同结论仍可各自引用 E1。`["E1","E9"]` 则整条移除。只删 E9 再交付原句，会擅自假定 E1 单独就足够。另一条引用完整的结论可以继续核验。若原来有结论，且**每一条**都至少有一个未知编号，返回 `core.ErrInvalidCitation`。诊断不回显 E9，程序也不会再让模型改一次格式。

如果将来要压缩历史，可能出现表里留着 E1、发给模型的请求里却已没有那条清单。届时要按每次请求追踪可引用集合，用这个反例重新验证。见 [D03-P20](../../../PROGRESS.md#d03-p20) 和 [ADR-033](../../../DECISIONS.md#adr-033)。

<a name="fact"></a>

## 清单支持这句话吗？这句话回答问题了吗？

假设 E1 列出根目录下的 `compose/`，E2 列出 `compose` 里的 `tool_node.go`。要确认 `compose/tool_node.go` 存在，应该引用谁？

[treeFactText](../../../../internal/runtime/native/tree_fact.go#L16-L30) 先逐份核对类型、仓库和锁定提交。[matchTreeEntry](../../../../internal/runtime/native/tree_fact.go#L38-L67) 用每份清单的父目录和一行直接子项还原相对路径，再拼出整句进行比较。根目录 `.` 不带入路径前缀，子目录 `compose` 才补上 `compose/`。E2 能直接证明这个文件。单引 E1 不行，同时引 E1、E2 也不行，因为每份引用都要独立支持同一个事实。

这个限制保住了判断方向。“没有 `compose/`”和“存在 `decompose/`”都可能命中同一段字符。逐行还原路径后，[通过检查才重新生成标准句](../../../../internal/runtime/native/citation.go#L48-L56)。已知编号却缺少直接支持，程序移除该结论并追加缺口。清单即使截断，也可确认已经列出的项。即使未截断，过滤后的清单也不能排除授权范围之外的项。D03 不靠清单证明缺失、源码调用或调度策略。

再看开头的问题。[一次离线对照](../../../PROGRESS.md#d03-oral-checks)固定同一问题、同一份六项根目录清单、同一个引用 E1 和空缺口，只改最后一句的路径。

| 模型写出的路径 | 应用交付 | 对“compose 在哪里”的判断 |
| --- | --- | --- |
| `compose/` | `answered / complete` | 有依据，答到了目标 |
| `flow/` | `answered / complete` | 有依据，答非所问 |
| `missing/` | `abstained / insufficient_evidence` | E1 未列出该项，零条结论、一个缺口 |

三组都退出 0。[D03-P18](../../../PROGRESS.md#d03-p18) 把结构、编号和论据分开检验，[D03-P21](../../../PROGRESS.md#d03-p21) 再追问究竟核验了什么。当前校验函数拿到仓库、证据和候选，没有拿原问题来判断相关性。固定验收题可以另查目标路径，开放式问题仍需独立评估。受限句式也会误拒正确的同义表述。若这类漏答频繁出现，再按 [ADR-034](../../../DECISIONS.md#adr-034) 对照扩充句式与结构化断言，复测否定句、错层和混合引用。

<a name="correction"></a>

## 参数错过一次，答案还能再改一次吗？

可以。先看两种出错时，应用分别手握什么。工具收到 `{}`，有一项请求正等着回复。模型只返回一句纯文本，手头已经没有待配对的新请求。若再发一条 `tool`，它的 `tool_call_id` 要填谁？

Eino `2a53e467` 的 [modelPreHandle](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L333-L349) 先积累历史，允许重写历史，也可以复制消息切片后仅调整当次模型输入。开发参考 eino-ext `03db0f5c` 由 [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 映射消息角色和编号，由 [populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1046-L1049) 把禁止调用映射为 `none`。这给了两个可以分别调整的位置，消息告诉模型做什么，协议限制可用动作。

WeKnora `3d8a8142` 在[委派草稿被截断](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1112-L1148)时保留草稿，追加系统要求，给一次缩短重写机会，[下一轮关闭工具](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L924-L926)。RepoPilot 借鉴“一次重写只用已有材料”，触发条件选在正常停止后的候选结构错误。短目录答案可以从原问题和证据重建，省掉错误草稿，代价是原来写对的部分也可能丢失。将来长答复频繁遗漏时，再评估保留受限草稿的成本。

下面沿同一个离线用例按生成顺序读。每次先找哪个调用 ID 还欠一条结果，再看模型与工具两项余额。特别留意第三次生成之后，历史中有没有多出一条工具消息。

![四次生成中，call_001 缺参，call_002 改正后取得 E1，随后纯文本触发一次禁用工具的格式修正](assets/correct.png)

[图源](assets/correct.svg) · [混合修正用例](../../../../internal/runtime/native/format_repair_test.go#L128-L175) · [循环的预算与修正分支](../../../../internal/runtime/native/loop.go#L49-L93)

第一次 `call_001` 的 `{}` 收到同号 `BAD_ARGS`。第二次模型用新编号 `call_002` 查 `.`，工具返回清单，运行时登记为 E1。两次执行只有一次读目录。第三次生成给出纯文本，应用在下次唯一的 `system` 中加入[固定的格式要求](../../../../internal/runtime/native/prompt.go#L67-L72)，不把原句、解码错误或伪造的工具结果加入历史。第四次仍发六条消息，保留两对调用和结果。模型额度从 6 降到 2，工具额度从 12 降到 10。

参数修正和格式修正各有一次机会，共享总预算。第四次请求保留工具声明，适配器把策略写成 [`tool_choice=none`](../../../../internal/model/tool_choice.go#L11-L28)。即使服务商仍返回工具调用，[循环也会在查表前拒绝](../../../../internal/runtime/native/loop.go#L87-L92)。再次格式错误或第一次格式错误时已没有剩余生成次数，都按输出无效结束。进入下一次生成之前才扣一次额度，不能在发现错误时先扣一遍。见 [D03-P22](../../../PROGRESS.md#d03-p22) 和 [ADR-035](../../../DECISIONS.md#adr-035)。

<a name="delivery"></a>

## 都拿到了 E1，为什么用户看到的内容不同？

换回一次成功读取根目录的场景。沿图分别假设下一步正常回答、仅有缺口、生成故障或越权。先追踪 E1 能否出现在最终定位里，再看有没有结论。

![取得同一份根目录证据后，正常回答按引用筛选定位，故障可保留定位，越权收起全部定位](assets/delivery.png)

[图源](assets/delivery.svg) · [runAndBuildAnswer](../../../../internal/runtime/native/delivery.go#L29-L75) · [已有证据后的中断测试](../../../../internal/runtime/native/delivery_test.go#L152-L199)

Go 调用方会同时收到 `(core.Answer, error)`。应用先确定运行编号，再检查循环为何停止。若所有实际读取最终都超时，模型随后说“缺少材料”也不能把故障改成正常缺证。工具轮次会[记住实际读取的结果](../../../../internal/runtime/native/tool_round.go#L73-L77)，一旦出现过 `OK` 或 `EMPTY` 就不属于全部读取失败。`BAD_ARGS` 没有读目录，不会抵消前一次服务故障。

正常结束时，有结论且无缺口才是 `answered`。有结论也有缺口是 `partial`，只有缺口是 `abstained`。[locations](../../../../internal/runtime/native/delivery.go#L83-L104) 只挑被结论引用的定位，沿用登记顺序和编号。两条结论都用 E2，交付的定位只有一份 E2。没有结论的正常缺证，即使内部已有 E1，也不交付定位。

异常结束时，`failed` 没有结论，仍可携带此前完整轮次的安全定位。越权时连定位也收起。比如[第三次生成同时返回正文和网络错误](../../../../internal/runtime/native/delivery_test.go#L268-L317)，应用保留两份定位，忽略那份看似正确的正文。先判定为什么停下，才能决定哪些材料还能交付。见 [D03-P23](../../../PROGRESS.md#d03-p23) 和 [ADR-036](../../../DECISIONS.md#adr-036)。

<a name="public"></a>

## 从模型正文到命令输出，哪些字段换了主人？

下面用开头的成功候选构造一份命令输出，`run_id` 使用示意值。对照开头的 JSON，找出 `compose/` 出现在哪里，再看看 `path`。

```json
{
  "run_id": "demo-01",
  "status": "answered",
  "stop_reason": "complete",
  "claims": [{"text": "存在路径「compose/」", "evidence_ids": ["E1"]}],
  "evidence": [{
    "id": "E1", "kind": "tree", "repo": "cloudwego/eino",
    "sha": "2a53e467b071335fc9010f829f7a9aae76743668",
    "path": ".",
    "url": "https://github.com/cloudwego/eino/tree/2a53e467b071335fc9010f829f7a9aae76743668"
  }],
  "unknowns": []
}
```

结论中的 `compose/` 是找到的子项，证据的 `path` 是实际查过的父目录 `.`。模型需要[带有清单正文的工具消息](../../../../internal/runtime/native/tool_message.go#L29-L43)，用户则收到应用构造的回查链接。[writeAskAnswer](../../../../cmd/repopilot/ask_output.go#L45-L66) 独立映射结论和证据，保留 `claims[].text`，省去证据原文、排名等内部字段。空集合仍写 `[]`。遇到没有定义公开格式的新证据类型，编码前拒绝整份输出。

如果测试只把 JSON 解回已知 Go 结构体，意外多发的 `evidence[].text` 可能被忽略。[输出测试](../../../../cmd/repopilot/ask_output_test.go#L92-L102) 把实际与预期样例都解成通用 JSON 值，比较所有键、值和数组顺序。明确限制外发字段的接口值得付出这份维护成本。见 [D03-P27](../../../PROGRESS.md#d03-p27) 和 [ADR-040](../../../DECISIONS.md#adr-040)。

[finishAsk](../../../../cmd/repopilot/ask_command.go#L17-L41) 对已启动的任务先调用 [askExitCode](../../../../cmd/repopilot/ask_command.go#L49-L66) 确定退出码，再把运行编号、状态、停止原因及必要提示写入标准错误，最后向标准输出写一份 JSON。写入失败时再决定是否改码。下表假设输出写入正常。

| 退出码 | 发生了什么 |
| --- | --- |
| 0 | `answered / complete` 或 `abstained / insufficient_evidence`。还要检查结论和缺口 |
| 2 | 参数、仓库、版本、清单或模型配置无效。尚无任务编号，标准输出为空 |
| 3 | 装配或依赖故障、持续格式错误等。装配失败也没有任务答复 |
| 4 | `partial / insufficient_evidence`，或任务因取消、超时、预算不足而失败 |
| 5 | 越权，或所有候选结论都含无法查回的引用 |

两个 `failed / invalid_output` 可以分别退出 3 和 5。命令用 `errors.Is` 沿[保留下来的错误链](../../../../internal/runtime/native/delivery.go#L110-L148) 识别 `core.ErrInvalidCitation`，不靠匹配字符串，也不打印底层错误原文。见 [D03-P26](../../../PROGRESS.md#d03-p26)。

<a name="write"></a>

## 查证成功了，写到一半还能重发吗？

下游已经收到半份 JSON 时，从头再写会把残片和新对象拼起来。重新运行模型还会产生新的运行编号和费用。[半写失败测试](../../../../cmd/repopilot/ask_command_test.go#L170)要求只写一次，另报写入故障。一般退出 3，已判定须停止自动操作的拒绝仍退出 5。等接收方支持确认写入位置或按幂等键去重，再评估恢复。见 [D03-P28](../../../PROGRESS.md#d03-p28) 和 [ADR-041](../../../DECISIONS.md#adr-041)。

读端关闭和读端停止消费也不同。[macOS 进程实验](../../../PROGRESS.md#d03-ask-cli-tests)中，关闭管道时，[main](../../../../cmd/repopilot/main.go#L26-L36) 忽略 `SIGPIPE`，让写入返回可处理的错误。读端仍开着却不读取时，同步写入可能一直阻塞。第一次 Ctrl+C 请求取消并恢复系统信号处理，第二次可以强制终止。此时无法保证 JSON 完整或得到上表的退出码。

<a name="predict"></a>

## 纸上推演 · 删掉一条正确结论之后

E1 已完整回填。候选里第一条说 `compose/` 存在，引用 E1。第二条说 `flow/` 存在，引用 E1 和未知的 E9。原缺口为空。程序会再请模型重写吗？用户收到几条结论、几份定位，退出码是多少？再删掉第一条，结果如何变化？

<details>
<summary>展开核对引用、缺口和退出码</summary>

两次都通过结构检查，不触发格式修正。第一次保留首条，第二条整体移除并增加一个缺口，交付一条结论、一份 E1 定位，`partial / insufficient_evidence`，退出 4。删掉首条后，每条候选都含未知编号，返回引用核验错误，`failed / invalid_output`，退出 5。没有结论和缺口，此前完整轮次的 E1 定位仍可保留。可以对照[逐条查表](../../../../internal/runtime/native/citation.go#L32-L61)和[异常交付](../../../../internal/runtime/native/delivery.go#L47-L53)。

</details>

[上一节 · 异常与恢复](04-recovery.md) · [章导读](README.md) · [下一节 · 怎样证明模型真的查过](06-proof.md)
