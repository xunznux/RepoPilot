# D03 思考题 · 预算、恢复与整轮中止

[思考题总表](../questions.md) · [18–21 生成预算](#q18) · [22–25 参数修正](#q22) · [26–29 超时重试](#q26) · [30–33 限流](#q30) · [86–88 任务交付与中止](#q86)

沿用“查询 Eino 根目录并列出 compose 所在路径”。一次提问默认有 6 次模型生成、12 次工具执行。下面的余额都按“模型 / 工具”排列，调用 ID 是便于核对的教学代号。假设只改变题干给出的条件。源码以 RepoPilot `f92b956` 和 D03 收尾工作区为准，外部链接固定到本章核对的提交。

<a name="q18"></a>

## 18 · 已发五次模型请求，工具还剩八次。第六次选 Auto 还是 Forbidden？

1. **答案与实现**　选 `ToolChoiceForbidden`。在[最后一次生成](../../../../../internal/runtime/native/loop.go#L49-L64)仍传工具声明和完整历史，[适配器](../../../../../internal/model/tool_choice.go#L11-L29)发送 `none`。模型应据已有材料回答，缺证处写入 `unknowns`。若服务仍返回调用，应用在查表前拒绝。1 / 8 是题设余额。[从默认值连走五轮、每轮执行一次工具](../../../../../internal/runtime/native/loop_test.go#L45-L49)，实际是 1 / 7，策略相同。
2. **设计取舍**　`Auto` 允许继续请求工具。拿到新清单后还得再生成一次才能用上，留出最后一次让模型读证据，代价是失去一次补查机会。清空 `AllowedToolNames` 也不能在自动模式下禁用全部声明。
3. **其他方案**　WeKnora 的普通任务在[常规迭代结束后仍未完成](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L777-L791)时可以另发收尾请求，取消和挂起时跳过。它也[指定 none](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/finalize.go#L89-L100)，并[拒绝违规调用](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/finalize.go#L183-L192)。若限制的是常规迭代数，单列收尾成本能多留一次查证机会。RepoPilot 的六次上限包含收尾。

<a name="q19"></a>

## 19 · 假设第六次仍允许查根目录，已经执行并写入结果，能再请求一次模型吗？

1. **答案与实现**　不能。从 1 / 8 开始，仅生成一次、执行一次且无重试后剩 0 / 7。若按题设回到[循环入口](../../../../../internal/runtime/native/loop.go#L44-L51)，任务因缺少生成额度而停止。[失败交付](../../../../../internal/runtime/native/delivery.go#L47-L53)保留允许公开的完整证据定位，状态为 `failed/budget_exhausted`，不会替模型写出结论。本题假设放开了第六次的工具限制，实际收到违规请求时会[提前拒绝](../../../../../internal/runtime/native/loop.go#L87-L90)并归为[无效输出](../../../../../internal/runtime/native/delivery.go#L118-L125)。
2. **设计取舍**　应用写入历史只能证明材料已备好，模型还没读过它。硬性停止守住调用上限，代价是这次查证无法形成回答。D03 没有跨任务续跑，不能给下个问题沿用这份历史。
3. **其他方案**　Eino 允许指定工具[直接返回结果](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L427-L448)，适合工具本身已经产出完整交付物的场合。若产品只要求原样导出目录清单，可以评估这条路径。这里还需从清单中选出目标路径并核对引用，直接交付整张清单会跳过两步。

<a name="q20"></a>

## 20 · 第五次生成后工具余额恰好归零，已有 E1 包含 compose/，要马上停止吗？

1. **答案与实现**　任务仍有效、整轮已写入时继续生成。把已有清单交给模型，禁用工具。若候选对 `compose/` 的引用通过核验，仍可正常回答。确实没有可支持结论时应给出缺口和空的 `claims`。见[最后一次生成的三条路径](../../../../../internal/runtime/native/loop.go#L53-L90)。
2. **设计取舍**　用完查询次数仍能整理已有材料，代价是再消耗一次生成，且缺少的事实无法补查。若本来只剩一次执行却收到两项请求，[预检超额](../../../../../internal/runtime/native/tool_batch.go#L41-L58)就要整批停止。越权、取消或全部读取失败也有各自的处理规则。
3. **其他方案**　Eino [把 MaxStep 交给图](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L386-L387)，非 DAG 路径在[提交下一步前检查上限](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/graph_run.go#L250-L267)。普通的“模型 → 工具 → 模型”计三个图步，便于统一限制调度深度。要区分工具用完和生成用完，还需分别记录两种余额。

<a name="q21"></a>

## 21 · 最后一次生成超时，模型额度在进入 Generate 前扣，还是成功返回后扣？

1. **答案与实现**　[检查取消和余额后，在调用前扣](../../../../../internal/runtime/native/loop.go#L44-L72)。调用前已取消仍余 1 次，实际进入 `Generate` 后超时则余 0 次，按超时退出。若最后一次返回合法候选，仍处理这份候选。即使余额归零，也不会覆盖刚得到的结果或错误。
2. **设计取舍**　只数成功请求会低估失败开销。按方法调用计数简单可测，代价是不能精确代表网络流量。[D01 适配器](../../../../../internal/model/generate.go#L24-L41)可能在发包前构造请求失败，发送时设置最长 30 秒并关闭 SDK 自动重试。生成次数和 HTTP 请求数仍应分开观测。
3. **其他方案**　Eino 的[重试包装器](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/retry_chatmodel.go#L463-L486)可按自身的重试上限和退避策略管理失败，调用方不必重复实现等待。它没有在这里替应用扣减本题的六次额度。若采用这类封装且要求逐次约束外部请求，须在每次实际尝试处也能核对预算。

<a name="q22"></a>

## 22 · 连续两次参数错误，第三次传对了路径并且还有余额，能执行吗？

1. **答案与实现**　不能。初始 6 / 12。`call_001` 传 `{}`，`call_002` 改为 `{"path":123}`，分别收到 `BAD_ARGS`，修正提示从 `true` 变为 `false`。第三次只许回答，若仍给出 `call_003` 和 `{"path":"."}`，应用[拒绝新调用](../../../../../internal/runtime/native/correction_test.go#L32-L96)。剩 3 / 10，只登记前两个 ID，目录读取零次。
2. **设计取舍**　参数有效、本轮有权调工具、目标路径获准读取是三个判断。一次修正上限能截断反复改参，代价是本来可能查对的第三次也被拒绝。若第三次正常作答，本例只能说明缺口，不能猜测路径。
3. **其他方案**　Eino 在[工具任务准备阶段](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L946-L967)可先转换参数别名，再交给 `ToolArgumentsHandler`，出错则停止准备。适合处理已知的字段映射，省一次模型往返。这个钩子没有定义任务级修正次数，缺失的目录意图也不能靠字段改名补齐。

<a name="q23"></a>

## 23 · 每次改参数都换了 ID。修正额度应按 ID、工具名、参数还是任务计算？

1. **答案与实现**　一次 `ask` [共享一轮修正](../../../../../internal/runtime/native/tool_round.go#L17-L29)。整轮提示写入后转为待修正，下一批[首项真正启动](../../../../../internal/runtime/native/tool_round.go#L138-L154)才消耗机会。直接作答、预检失败或启动前取消不扣。修正成功仍可查证，机会不会重置。
2. **设计取舍**　新调用要换 ID，修正也会改变参数，用两者计数容易漏掉连续错误。同名 `list_tree` 又可以查不同目录。按任务计数容易验证，代价是一次独立的新查询也会占用机会。
3. **其他方案**　WeKnora 的[工具循环检测](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L29-L54)按名称、参数和结果判断观察有无变化，适合识别反复得到相同材料。它不直接回答参数错误该修正几次。若不同工具相互挤占，再按工具分组回放，核对完成率与换组多次修正的风险。

<a name="q24"></a>

## 24 · 同一批两个请求都返回 BAD_ARGS，模型已经用掉几次修正机会？

1. **答案与实现**　假设预算充分，模型初次收到这两条提示时已花两次执行，修正机会仍用掉零次。保留原助手消息，分别回填两个原 ID。下一批可用两个新 ID 同时提出修正，通过预检并启动后合计消耗一轮。见[双错误测试](../../../../../internal/runtime/native/correction_test.go#L103-L162)。
2. **设计取舍**　第二项执行时模型尚未看见第一条错误。按错误条数扣修正机会，模型还没来得及改就已经用完。整轮计数允许一起改，代价是修正一轮也可能消耗多次执行，必须重新检查总余额。
3. **其他方案**　WeKnora 在[发现输出长度截断](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L254-L264)时整批拒绝执行，[为每个调用生成失败记录](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L281-L310)，避免半截内容产生副作用。那是整批实参都可能损坏的情形。本题两份 JSON 各自完整，适合逐项检查再统一反馈。参考分支未规定本题的修正额度。

<a name="q25"></a>

## 25 · 两次都叫 list_tree，能用助手正文判断新请求在修正哪一次旧调用吗？

1. **答案与实现**　无法可靠判断。[ToolCall](../../../../../internal/core/message.go#L19-L34) 记录本次 ID、函数和参数，没有指向旧请求的修正字段。模型可不写正文，也可声明这是全新查询。循环看 `ToolResult.Code`、完整轮次是否已经写入和后续执行是否启动。
2. **设计取舍**　依据可观察事件，无须解析自由文本，也避免模型换个说法重获机会。代价是不能区分独立查询与修正意图。结果 ID 可以证明这条结果回应了谁，无法证明新旧请求的因果关系。
3. **其他方案**　WeKnora [构造工具观察记录](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L42-L54)时明确排除自由正文、调用 ID 和变化的失败诊断，减少识别重复时的干扰。它也没有建立修正关联。若要按旧项精确追踪，可增加应用能验证的原请求引用，并核对同任务、已失败且尚可修正。

<a name="q26"></a>

## 26 · 同轮先查根目录再查 compose，初始只有两次执行。首项超时后应重试吗？

1. **答案与实现**　不重试。两项已接纳，首次尝试后余额 1，尚未启动的项也有 1。[重试条件](../../../../../internal/runtime/native/tool_retry.go#L18-L39)要求前者严格更大。父任务仍有效时先暂存 `call_001` 的 `TIMEOUT` 和 `retryable=false`，把最后一次给 `call_002`。两项齐全后再交付。
2. **设计取舍**　把全部余额给首项会让已接纳的第二项无法执行。给后项留机会，代价是可能错过一次关键的根目录查证。初始若有三次、时间足够，才可走[根目录两次、子目录一次](../04-recovery.md#retry)。
3. **其他方案**　Eino 的[工具节点](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1177-L1189)支持在任务准备完后选择串行或并行。对相互独立的慢工具，并行能让第二项更早启动。该分支没有本题的共享重试额度。若改并行，需要在各项争用余额前预留首次执行次数，也要处理取消时已有请求在途的问题。

<a name="q27"></a>

## 27 · 根目录首次超时，余量足够再试。要重新登记或更换 call_001 吗？

1. **答案与实现**　都不用。应用[再次调用同一个已绑定的工具](../../../../../internal/runtime/native/tool_retry.go#L43-L60)，沿用 `call_001`、实参和授权，从父任务[新建最长十秒的子上下文](../../../../../internal/runtime/native/tool_round.go#L138-L155)。模型没有发出新请求，不再查表或登记编号。
2. **设计取舍**　原 ID 能把最终结果对应到原助手调用。擅自换号会产生没有原请求的结果，沿用首次过期的上下文又会让第二次立刻失败。代价是仅凭 ID 看不出尝试次数，要单独记录执行。模型读到参数错误后主动改参则需新 ID。
3. **其他方案**　Eino 的[中断重跑状态](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1203-L1229)用原调用 ID 区分要重跑的项和已有输出的项，[恢复时取回原输入和结果](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1165-L1178)。适合需要暂停恢复的任务。本题只在一次函数调用内再试，保留当前项就够了。

<a name="q28"></a>

## 28 · 根目录首次超时、第二次成功，回填几条消息、登记几份证据、扣几次额度？

1. **答案与实现**　假设本次首次取得这份清单、同轮其余项正常完成。对 `call_001` [只回填一次最终成功](../../../../../internal/runtime/native/tool_round.go#L65-L92)，根目录登记一份 E1。实际扣两次执行，内部重试额外生成零次。`call_002` 仍有自己的一条结果。
2. **设计取舍**　调用数、实际尝试数和证据数分别统计，能保住配对，也能计入失败成本，代价是历史不会列出中间超时。再超时仅回填一条最终超时。若重试中越权或父任务结束，整批不写入，执行次数照扣。已有相同证据时可[复用旧号](../../../../../internal/runtime/native/evidence.go#L58-L69)。
3. **其他方案**　Eino [按任务下标生成 ToolMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241)，用[同一个调用 ID](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1158-L1167)构造结果，适合通用消息配对。这里没有目录证据登记和按次扣减额度。若还要调查中间失败，可另记脱敏的尝试序号与错误类别，避免追加第二条同号消息。

<a name="q29"></a>

## 29 · 工具说超时可以重试，谁最终决定要不要等、要不要执行？

1. **答案与实现**　数据源识别协议故障，工具[归纳失败类型](../../../../../internal/tools/list_tree.go#L158-L175)，[原生循环](../../../../../internal/runtime/native/tool_retry.go#L18-L60)检查是否允许重试、还有多少项未启动、余额和父任务截止时间。超时和限流共用一次额外尝试。等待中取消不扣第二次，重新进入工具之后再取消则已扣。
2. **设计取舍**　只有循环同时知道本批其他项与本次提问的约束。集中安排可避免内部多次尝试只扣一次，代价是循环要维护计数和可取消的退避。此处限于只读工具，写操作要先核实重复执行的后果。
3. **其他方案**　开发参考 eino-ext 的[搜索客户端](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/duckduckgo/ddgsearch/client.go#L129-L156)在发送失败或遇到 429 且仍可重试时，内部等一秒再尝试，每次尝试前检查取消。若客户端独立管理重试上限，调用方更简单。跨工具共享额度时，外层难以据此给后项留次数。

<a name="q30"></a>

## 30 · 提交查询成功，根树 GET 返回 429。需要增加独立的错误码吗？

1. **答案与实现**　[读取器](../../../../../internal/source/github/tree.go#L260-L277)把 429 识别为限流，工具在内部使用 `RATE_LIMITED`。普通 403 是权限拒绝，只有带合法等待提示或配额为零才判限流。普通 `UNAVAILABLE` 不自动重试。若最终仍限流，模型收到的仍是 `UNAVAILABLE` 和安全摘要。
2. **设计取舍**　只看 `Retryable` 无法区分应换参数的错误和可按原参数再试的失败。过早合并成不可用，会错过[等两秒就能拿到清单的情况](../../../../PROGRESS.md#d03-rate-limit-tests)。保留内部类别的代价是增加跨层转换和分类测试。
3. **其他方案**　WeKnora 的模型客户端 [Endpoint.Do](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/api/endpoint.go#L190-L203) 把传输故障和带状态码、响应头的 `HTTPError` 分开，便于调用方再分类。若上层本来就负责 HTTP，结构化错误也能承载限流。RepoPilot 的工具循环只需类别和时长，保留整份响应会扩大暴露范围。

<a name="q31"></a>

## 31 · Retry-After 是 5 秒，配额却要 30 秒后才恢复。谁来解析和传递？

1. **答案与实现**　假设 `X-RateLimit-Remaining` 为 `0`，GitHub [读取器](../../../../../internal/source/github/rate_limit.go#L17-L58)比较 `Retry-After` 的相对秒数或 HTTP 日期与 `X-RateLimit-Reset` 的 Unix 时间戳，取较晚的期限。它交出带 30 秒时长的 [RateLimitError](../../../../../internal/core/rate_limit.go#L7)。[目录工具](../../../../../internal/tools/list_tree.go#L158-L175)用 `errors.As` 识别，复制到 `ToolResult.RetryAfter`，循环判断能否等待。
2. **设计取舍**　传递 `time.Duration` 让循环无需理解不同服务的响应头。读取器另存[绝对期限](../../../../../internal/source/github/rate_limit.go#L60-L86)，十秒后只需再等二十秒。代价是共享状态需加锁，同一实例的其他仓库也可能受影响。`time.Duration(5)` 仅为五纳秒，五秒应写成 `5*time.Second`。
3. **其他方案**　WeKnora 的 [HTTPError.RetryAfter](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/api/endpoint.go#L293-L316) 在调用方需要时解析整数秒或日期，适合通用 HTTP 等待提示。它不处理本题的 GitHub 配额重置头。如果有多个数据源，可以复用秒数和日期解析，各自保留服务特有规则。

<a name="q32"></a>

## 32 · 已经取得等待时长，要把这个值也放进 tool 消息吗？

1. **答案与实现**　不用。应用已决定是否等待。重试成功就发最终清单，否则仍受限时按原 ID [只编码五个字段](../../../../../internal/runtime/native/tool_message.go#L55-L87)，即 `UNAVAILABLE`、摘要“目录读取受到限流”、`retryable=false`、`truncated=false` 和空证据。省略等待时间、响应头和原始错误。
2. **设计取舍**　模型需要知道哪些材料可用。把调度细节留在应用能减少泄露和再次请求的诱因，代价是模型无法据此告知精确恢复时间。限流只说明没拿到结果，不能把它写成 `EMPTY` 或据此断言路径不存在。
3. **其他方案**　WeKnora [构造工具消息](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1106-L1118)时调用 `ModelToolResultForTool`，再把供模型阅读的正文和原 ID 放在一起。这个分支展示了统一转换的位置，没有规定本题的五字段格式。若运维需要等待详情，可通过独立的脱敏诊断提供，不必改动模型消息。

<a name="q33"></a>

## 33 · 服务端要求等 30 秒，整次任务还剩 15 秒，是否等到任务截止？

1. **答案与实现**　[立即跳过重试](../../../../../internal/runtime/native/tool_retry.go#L25-L39)，不扣第二次执行。只剩恰好 30 秒也跳过。父任务仍有效就把本项失败和同轮其余结果一起交给模型。若任务已经截止，停止本轮，不发布部分历史。若循环随后正常返回候选，但全部实际读取都失败，[交付层仍按读取故障处理](../../../../../internal/runtime/native/delivery.go#L37-L53)。
2. **设计取舍**　缩短等待会提前访问，重置截止时间则突破整次任务的时限。放弃重试能给其他项和回答留时间，代价是即使工具次数充足也拿不到这份材料。已有依据仍可用于回答，缺少的部分需要明确说明。
3. **其他方案**　WeKnora 的[模型退避策略](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/const.go#L210-L225)把服务端等待提示最多计为 30 秒，与本地退避取较大值，[等待过程中响应取消](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/think.go#L692-L712)。这能限制一次模型退避的长度。RepoPilot 要遵守 GitHub 的最短等待要求，要求剩余时间严格大于退避时长，没有另留固定的收尾时长。

<a name="q86"></a>

## 86 · 从 ask 启动到交付，哪些信息必须随这一次提问延续？

1. **答案与实现**　[命令入口](../../../../../cmd/repopilot/ask.go#L24-L65)按仓库和完整提交匹配锁清单，装配模型、读取器与注册表。[Run](../../../../../internal/runtime/native/runtime.go#L72-L88)复制授权，创建用户历史、调用 ID 集合、两份余额和证据表。任务还要保存修正状态、读取结果与运行编号。首发 `system + user`，声明和工具策略另传。工具按授权查缓存，未命中才请求 GitHub。整轮写入原始助手消息和每个同号结果，下一次在完整历史前放当轮 `system`。收到正常停止的候选后解析正文、核对证据，再由[应用生成状态和定位](../../../../../internal/runtime/native/delivery.go#L29-L75)，[CLI 分开写 JSON 与诊断](../../../../../cmd/repopilot/ask_command.go#L17-L41)。
2. **设计取舍**　调用 ID 用于配对请求与结果，E1 用于配对结论与材料，运行编号串起本次交付。任务隔离可以避免跨问题继承权限和证据，代价是要保存并反复发送扩大的历史。材料确实存在、后续请求确实带上它、答案切题仍需分别验证。
3. **其他方案**　Eino 用[图的局部状态](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L329-L366)保存消息，进入工具节点前存助手请求，回到模型节点时追加新结果。接入不同节点或修改消息更方便。D03 用一次 `Run` 内的结构体保存这些内容，工具授权、预算和引用核验都能沿普通函数调用直接追踪。

<a name="q87"></a>

## 87 · 同轮第一项查到根目录，第二项失败，哪些状态已经生效？

1. **答案与实现**　假设两项预检都通过，均已执行且无重试。两个 ID 已登记，扣两次工具额度。第二项是 `BAD_ARGS` 时，应用[写入原请求和两条结果](../../../../../internal/runtime/native/tool_round.go#L96-L123)，首项证据转为正式记录，预算允许时可用新 ID 修正。若是 `FORBIDDEN`，[立即中止](../../../../../internal/runtime/native/tool_round.go#L65-L73)，本轮新增历史和正式证据均为零。旧轮次仍在任务内部，拒绝答复不公开定位。
2. **设计取舍**　已发生的访问和消耗无法撤销。暂存消息与证据能避免模型看见半轮，代价是额外复制，并且遇到越权时首项成功也无法交付。缓存已经有目录对象，不代表证据已经登记。见[两种故障的逐项对照](../03-tools.md#publish)。
3. **其他方案**　WeKnora 对[一般工具执行错误](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L655-L671)可在调用记录里保存失败结果，再按[整轮步骤追加消息](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1355-L1365)。这适合能让模型调整行动的失败。该路径不等同于 RepoPilot 的权限规则，越权不能交由模型决定是否继续。

<a name="q88"></a>

## 88 · 上一轮已有 E1，工具剩五次。新一批三项在第二项越权，最终留下什么？

1. **答案与实现**　假设旧 ID 为 `call_001`，新一批均通过预检且无重试。`call_002`、`call_003`、`call_004` 已一起登记。第一项得到与 E1 不同的新材料，暂存 E2，第二项越权，第三项未启动。[任务内留下四个 ID、三次执行余额、原来的历史和 E1](../../../../../internal/runtime/native/tool_round_test.go#L197-L245)。本轮消息增加零条，E2 被丢弃，不再生成。[对外答复](../../../../../internal/runtime/native/delivery.go#L47-L53)为 `failed/forbidden`，证据定位为空，[命令退出 5](../../../../../cmd/repopilot/ask_command.go#L45-L55)。
2. **设计取舍**　ID 数记录已经接纳的请求，执行次数只算真正进入工具的项，正式证据只能来自完整轮次。分开记录能解释为何四个 ID 仍剩三次额度。越权时连旧 E1 的定位也隐藏，代价是用户无法从这份失败答复复用前一轮材料。
3. **其他方案**　Eino 的[串行分支](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1079-L1089)先遍历任务，普通工具的 Go 错误[留在对应任务里](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1025-L1035)，随后由 [Invoke 检查](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1203-L1212)。它适合各项可独立尝试的任务，没有定义本题的权限拒绝和退出码。若要求越权后第三项绝不能启动，就必须在两项之间判断拒绝。

[思考题总表](../questions.md) · [目录工具与整轮回填](../03-tools.md) · [参数修正与超时重试](../04-recovery.md)
