# D03 思考题 · 候选、证据与交付

[思考题总表](../questions.md) · [从候选到交付](../05-answer.md) · [查证过程的验收](../06-proof.md)

以下题目沿用[学习与自测第 38–57 题](../../../../PROGRESS.md#d03-answer-exercise)。每道题独立作答。除特别说明，查询的是 [Eino 的锁定提交](../../../../../repos.lock#L5-L14)，工具结果已经过授权过滤，任务未取消，命令输出写入成功。题中的三项根目录清单是教学样本，[双调用回放](../06-proof.md#replay)使用六项清单。

参考版本为 Eino `2a53e467`、WeKnora `3d8a8142` 和仅供开发对照的 eino-ext `03db0f5c`。每个源码链接固定到对应提交。“其他方案”会指出参考代码解决的具体问题。没有直接对应的做法时，另列适合重新评估的条件。

<a name="q38"></a>

## 38 · 同一份根目录清单，四种候选分别走哪条分支？

E1 是本任务唯一的证据，父目录为 `.`，列出 `README.md`、`compose/`、`schema/`。用户要找 `compose`。四次假设都以 `stop` 结束且无工具调用。A、B、C 各自只有一条结构合法的结论，缺口数组为空。A 用 E1 确认 `compose/` 存在，B 把编号换成 E9，C 用 E1 断言内部采用 DAG 并发调度，D 只写一句普通文本。

1. **答案与实现**　A 通过，交付 `answered / complete`。B 的唯一结论引用未知编号，`failed / invalid_output`，退出 5。C 的编号有效，材料却不能证明调度行为，移除结论、补一个缺口，`abstained / insufficient_evidence`，退出 0。D 卡在[正文解析](../../../../../internal/runtime/native/answer.go#L30-L44)，满足条件时进入一次格式修正。前三种差别见[逐条核验](../../../../../internal/runtime/native/citation.go#L32-L61)。
2. **设计取舍**　按结构、引用、事实依次检查，才能把重写正文、拒绝无效引用和说明缺口分开。代价是多维护几种失败结果。C 目前无法证实，不能据此判定 DAG 说法为假。
3. **其他方案**　Eino 的 [modelPostBranchCondition](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L369-L378) 依据是否有工具调用选择工具节点或结束，让通用图能接不同业务。这个分支没有对应的目录核验。若多种应用共用一个生成器，可在生成器外接各自的校验器，但要保留本次证据和剩余预算供修正使用。

<a name="q39"></a>

## 39 · JSON 合法，E1 也查得到，结论就有依据吗？

本次 E1 确实列出 `compose/`。模型的两条结论都引用 E1，分别断言该目录存在和内部用 DAG 并发调度。

1. **答案与实现**　保留路径结论，移除实现判断并补缺口，得到 `partial`。[treeFactText](../../../../../internal/runtime/native/tree_fact.go#L16-L30) 要求每份被引材料在同仓、同版本下直接支持这一句。即使另外一份未引用的材料可能有帮助，程序也不代换依据。
2. **设计取舍**　把“找得到来源”与“来源能证明这句话”分别检查，可以拦住用真编号包装的推断。代价是目录层不能给出需要阅读源码或综合多份材料的结论。
3. **其他方案**　WeKnora 的 [citationTag](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L217-L238) 先检查当前可引用集合，再从片段或网页元数据生成公开标签。这一步解决来源归属，没有直接核对 DAG 判断。若未来开放实现问答，需要另取相应源码片段，核对符号、调用关系和版本后再决定支持范围。

<a name="q40"></a>

## 40 · Go 可以确定性地检查到哪一步？

用户指定 Eino 的锁定提交并询问 `compose`。给定候选 JSON 和若干带来源的目录清单，程序能检查格式、路径、实现行为和答题相关性中的哪些部分？

1. **答案与实现**　可按[候选结构](../../../../../internal/runtime/native/answer.go#L30-L66)检查键名、类型、必填数组和非空项，再按原值查本任务的编号，核对证据类型、仓库、提交、父目录和完整子项。固定问题还能由[专项验收](../../../../../cmd/repopilot/ask_live_test.go#L378-L403)明确检查 `.` 下的 `compose/` 及对应引用。通用核验本身不判断是否答到目标，也不解释因果。
2. **设计取舍**　固定题的正确目标可以写成测试断言，通用代码只处理有明确判据的部分。代价是 `flow/` 确实存在时，答成 `flow/` 仍可能得到 `answered`。开放式问题要另验相关性。
3. **其他方案**　eino-ext 在 [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L725-L737) 中将 `ResponseFormat`、JSON Schema 和严格模式传给模型服务。支持该能力的服务可以提前约束输出结构，降低解码失败的机会。采用前要核对服务兼容性，任务证据和实际路径仍须在本地核实。

<a name="q41"></a>

## 41 · 正常停止后正文格式错误，允许改几次？还查目录吗？

根目录清单已成功回填，第一次候选只有普通文字。假定仍有模型额度，任务尚未截止，也从未修正过正文。

1. **答案与实现**　[循环](../../../../../internal/runtime/native/loop.go#L44-L89)最多再生成一次，沿用本任务预算并禁用工具。第二次仍有正文格式错误，或首次错误出现时已经没有额度，都以 `failed / invalid_output` 结束，退出 3。进入修正前若已取消，则按取消结束。
2. **设计取舍**　材料已经具备，一次额外生成可以纠正忘写 JSON 的错误，同时限制时延和费用。代价是再次出错就要停止，即使还剩其他额度。工具参数错误有自己的修正机会。
3. **其他方案**　WeKnora 在[委派草稿触及长度上限](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1112-L1148)时，若还有轮次，就保留草稿并要求一次缩短重写，防止把截断内容当成完整交付。D03 把 `length` 视为异常。若以后有长报告需要保留草稿，可以单独评估截断恢复，验证重写后没有漏掉约束。

<a name="q42"></a>

## 42 · 一条引用 E1，另一条同时引用 E2 和 E9，能保留什么？

E1 是含 `compose/` 的根目录清单，E2 是含 `tool_node.go` 的 `compose` 清单，E9 未登记。第一条确认 `compose/` 存在，第二条确认 `compose/tool_node.go` 存在，引用如题。初始没有缺口。

1. **答案与实现**　[checkCitations](../../../../../internal/runtime/native/citation.go#L32-L56) 保留第一条，移除整个第二条，写明第 2 条含有本次未返回的证据。正常交付一条结论、一份 E1 定位、一个缺口，`partial / insufficient_evidence`，退出 4。即使 E2 恰好足够，也没有自动改写第二条引用。
2. **设计取舍**　拿掉一个未知编号后沿用原句，等于替模型认定剩余材料足够。按结论整体移除保住了独立可信的部分，代价是本例中真实存在的文件也暂时无法交付。
3. **其他方案**　WeKnora 的 [ExpandText](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L201-L215) 会移除模型直接写的公开标签，按已登记来源展开私有引用，未知来源不显示。该策略适合处理展示标记。若要挽回本题第二条，应把“仅用 E2”当成新候选，完整重验来源与事实，并标明程序发生过修订。

<a name="q43"></a>

## 43 · 一条结论写了两次 E1，是否整条拒绝？

根目录 E1 直接支持 `compose/` 存在。模型的 `evidence_ids` 为 `["E1","E1"]`。再把第二个元素换成 `" E1 "` 或 `"E01"`，结果一样吗？

1. **答案与实现**　解析时保留数组原值。[逐条核验](../../../../../internal/runtime/native/citation.go#L32-L47)时按首次出现顺序保留一次 E1。带空格或前导零的编号经过[精确查表](../../../../../internal/runtime/native/evidence.go#L77-L84)均未命中，该结论整体移除。若这是唯一结论，则引用核验失败。
2. **设计取舍**　重复引用不增加独立信息，去重后同一条结论只需检查一次这份材料。程序仍要逐个查号，对小数组采用线性扫描。对象键重复会破坏解码，同一任务内调用 ID 重复会破坏配对，两者仍须拒绝。
3. **其他方案**　WeKnora 的 [handleTable.register](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/handle_table.go#L58-L85) 按键复用已有短编号并可合并元数据，适合多处反复登记同一来源。它处理的是登记去重，没有直接处理候选数组。若每条结论引用数量明显增长，可用集合判重并保留有序切片，代价是额外分配。

<a name="q44"></a>

## 44 · 两条不同结论能否共用 E1？

E1 同时列出 `compose/` 和 `schema/`。模型分别报告两条路径存在，并且各引用一次 E1。若把第二条换成 `compose/tool_node.go` 呢？

1. **答案与实现**　可以共用。每条结论都从空的编号切片开始，分别核实依据。两条通过时各自保留 E1，最终只附一次 E1 定位。换成子目录中的文件后，E1 无法直接支持第二条。参见[共用一份清单的交付测试](../../../../../internal/runtime/native/delivery_test.go#L33-L39)，测试用的是 E2 下的两个文件。
2. **设计取舍**　同一份清单能回答多个独立问题，逐条保留关系便于核查。代价是两条结论要分别匹配清单。若全局去重时把第二条的 E1 也删掉，读者就无从判断它依据什么。
3. **其他方案**　WeKnora 的 [citationTag](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L219-L237) 每次从当前集合查询短编号，再生成可读标签，查询不会耗掉编号。长文可以在事实附近重复标注来源。结构化输出更适合保留每条结论的引用数组，并单列一份定位表。

<a name="q45"></a>

## 45 · 新任务没查目录，模型猜中 compose/ 并写 E1，怎样识别？

上一条命令查过根目录，这次是独立的 `ask`。系统提示中有 E1 示例，授权中也有 `compose/`。第一次生成就给出结构正确、只引用 E1 的路径结论。

1. **答案与实现**　[启动时要求证据表为空](../../../../../internal/runtime/native/prompt.go#L32-L36)。本次没有完整回填的工具轮次，E1 查不到。唯一结论引用失效，返回 `core.ErrInvalidCitation`，退出 5。即便字符串正确，[真实查证验收](../06-proof.md#observer)也不通过。
2. **设计取舍**　[整轮写入](../../../../../internal/runtime/native/tool_round.go#L109-L115)和完整重发使正式表能代表本次提供过的材料，免去每轮重新扫描请求。代价是输入随轮次增长。若以后压缩历史，要单独记录本轮模型实际能看见哪些编号。
3. **其他方案**　WeKnora 将 [sourceRegistry](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L36-L47) 限定在一次回答内，历史或参数提供的地址可以登记，只有本次工具交付材料后才加入可引用集合。需要跨会话复用来源地址时，这种分开管理的做法能防止旧编号直接获得引用资格。

<a name="q46"></a>

## 46 · 一份未截断的根目录清单，能确认哪四件事？

E1 是 `.` 下未截断的可见清单，含 `README.md`、`compose/`、`schema/`。逐项判断 A 根下有 `compose/`，B 根下没有 `workflow/`，C 存在 `compose/tool_node.go`，D 内部采用 DAG 并发调度。

1. **答案与实现**　只有 A 可由 E1 直接确认。B 只能说这份清单没列出该项。C 应在授权许可时另查 `list_tree({"path":"compose"})`，寻找完整一行 `tool_node.go`。D 需要能说明执行行为的源码等材料。[matchTreeEntry](../../../../../internal/runtime/native/tree_fact.go#L38-L67) 只确认直接子项的存在。
2. **设计取舍**　每条事实可以回到具体父目录中的一行，便于复核。代价是查深一层多花一次工具额度，行为问题还得等具备相应的取证能力。B、C、D 都不能仅凭 E1 判断真假。
3. **其他方案**　WeKnora 的 [ReadDocumentTool](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/read_document.go#L183-L191) 在给出查询词时搜索所属文档，避免只查一个片段就误判无匹配。目录查询没有直接对应实现。若将来要查内部行为，应选能覆盖目标的授权源码范围，再核实实际调用关系。

<a name="q47"></a>

## 47 · 可见三项不变，改成 Truncated=true 后还能证明什么？

E1 仍显示 `README.md`、`compose/`、`schema/`，但结果已截断。再判断 `compose/` 是否存在、`workflow/` 是否不存在、子目录文件是否存在，以及内部是否使用 DAG。

1. **答案与实现**　已返回的完整条目仍能确认 `compose/`。漏掉的条目不能证明不存在。子目录文件和调度逻辑仍缺相应材料。[treeResult](../../../../../internal/tools/list_tree.go#L195-L214) 有可见项时可以返回 `OK` 并标记截断，零可见项且截断则返回 `UNAVAILABLE`。
2. **设计取舍**　保留已知的正向事实，能让局部清单仍然有用。代价是必须把“已经看到”和“全部看完”分开保存。[证据登记](../../../../../internal/runtime/native/evidence.go#L58-L69)也会区分文字相同、截断标记不同的两份结果。
3. **其他方案**　WeKnora 的 [WebFetchTool.fetchItem](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/web_fetch.go#L395-L416) 在网页没有取完时给出 `truncated` 和 `next_offset`，让后续请求接着读取。若目录服务将来提供绑定版本的稳定游标，可评估分页补齐，仍需逐页检查权限和剩余额度。

<a name="q48"></a>

## 48 · 只允许看三项，清单完整就能排除 workflow/ 吗？

允许展示的只有 `README.md`、`compose/`、`schema/`，结果恰好含这三项，`Truncated=false`。比较两个可能的根目录，一个还含 `workflow/`，另一个没有。

1. **答案与实现**　不能排除。[allowsChild](../../../../../internal/tools/list_tree_access.go#L67-L87) 按授权、名称和类型筛选，[treeResult](../../../../../internal/tools/list_tree.go#L183-L201) 再计算展示结果及截断标记。两个根目录经过过滤得到同样三行，观察结果不足以区分它们。
2. **设计取舍**　授权控制能看什么，截断描述结果是否完整。分开判断可避免用权限范围外的数据作结论。代价是即使原始目录恰好完全读完，当前可见材料也不能回答授权外的存在性问题。
3. **其他方案**　WeKnora 的 [resolveTarget](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/read_document.go#L195-L217) 对已找到的文档或片段另做授权，明确区分无权访问与查找不到。若未来要支持否定结论，应先证明目标在授权范围内，数据源和展示层都完整覆盖所问类型，再限定结论的适用范围。

<a name="q49"></a>

## 49 · 如何挡住 decompose/、否定句和夹带的实现判断？

用户要确认根下 `compose/`。备选清单可能只有 `decompose/`、普通文件 `compose`，或其他目录下的 `compose/`。即使正确路径确实存在，模型也可能写“没有 compose/”或附带调度判断。

1. **答案与实现**　先核对证据类型、仓库、提交。[按行还原路径](../../../../../internal/runtime/native/tree_fact.go#L38-L67)时保留父目录和区分目录的斜杠，排除多层子项、非法字符及句式边界。再从条目构造整句比较，接受标准句、带句号的版本和两种兼容的根目录说法，交付统一句式。
2. **设计取舍**　完整路径排除同后缀和错层，完整句子限制断言方向。代价是意思正确但未覆盖的自然表达也会被移入缺口。适合事实类型少且边界清楚的查询。
3. **其他方案**　WeKnora 的 [parseSourceHandleToken](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/source_text.go#L34-L61) 先取完整编号文本，再验证数字部分，避免把 `url://3a` 当成 `url://3`。这是相似的边界检查，无法判定自然语言真假。若同义表达误拒过多，可以让模型单独交付操作类型和路径，由程序核验后造句。

<a name="q50"></a>

## 50 · 修正输出格式时，必须把错误正文也发回去吗？

第一次生成请求 `call_001` 查根目录，已回填 E1。第二次生成正常停止，只给普通文字，没有新调用。模型剩 4 次，工具剩 11 次。

1. **答案与实现**　[格式修正分支](../../../../../internal/runtime/native/loop.go#L73-L85)跳过不合格的候选，下一次仍发四条消息。它们依次是更新后的 `system`、原 `user`、发起 `call_001` 的原 `assistant`、同号 `tool`。错误正文没有发起调用，省略它不破坏配对。
2. **设计取舍**　短答案可由原问题和 E1 重建，省掉草稿能减少输入并避免继续沿用错误表达。代价是草稿里已经写对的细节可能丢失。原始调用消息仍有配对义务，不能一起删掉。
3. **其他方案**　WeKnora 在[委派答复被截断](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1120-L1143)时保留草稿作为助手消息，另加系统要求，方便模型压缩现有内容。长草稿重写若经常漏项，值得比较保留受限草稿与重新生成的成本和覆盖度。

<a name="q51"></a>

## 51 · 谁提出格式要求？为什么不能再填一条 tool？

`call_001` 已收到根目录 E1。随后模型返回无新调用的纯文本。应用希望模型改成只含 `claims` 和 `unknowns` 的 JSON。

1. **答案与实现**　应用检查出格式问题，在[当次唯一的 system](../../../../../internal/runtime/native/prompt.go#L67-L80) 中加入固定提示。没有新的调用待回复。再写 `tool` 要么缺少 ID，要么重复回复 `call_001`，要么虚构一个找不到原始调用的编号。
2. **设计取舍**　把应用的格式规则与外部工具结果分开，保住调用和结果的一一对应。系统指令不拼入候选原文或上游错误，代价是模型只能依据通用提示重写，无法按某个具体报错位置修补。
3. **其他方案**　Eino 分别提供 [SystemMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1117-L1123) 和 [ToolMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1157-L1169)，后者接收调用编号。另一种做法是在允许多条系统消息的协议里追加一次应用提示，像 [WeKnora 的委派修正](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1125-L1142)那样保留改写顺序。需先核对服务端的角色约束和旧指令冲突。

<a name="q52"></a>

## 52 · 还有 11 次工具额度，重写 JSON 时能再查一次根目录吗？

第一次调用已有 E1。首次候选格式错误后，模型剩 4 次、工具剩 11 次。任务仍然有效。若服务商忽略禁用策略，返回另一条 `list_tree` 呢？

1. **答案与实现**　不能再查。[生成前的策略判断](../../../../../internal/runtime/native/loop.go#L53-L64)保留工具声明，设置 `ToolChoiceForbidden`，并更新本轮提示。修正请求发出后模型剩 3 次，工具仍剩 11 次。若返回调用，[查表前拒绝](../../../../../internal/runtime/native/loop.go#L87-L90)，不启动工具。
2. **设计取舍**　额度表示最多还能做多少，本轮策略决定此刻允许做什么。关闭工具能把重写限定在已有证据内，代价是即使模型此时才发现缺少新材料，也只能报告缺口。
3. **其他方案**　eino-ext 的 [populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1046-L1049) 把禁止调用编码为 `none`。WeKnora 的委派重写则[移除可用工具](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L924-L926)，并在[仍返回调用时终止](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1146-L1148)。接入不支持 `none` 的服务时可评估省略声明，先复测含历史调用的请求能否被服务接受。

<a name="q53"></a>

## 53 · 重写后的 JSON 只引用未知 E9，还能再修正格式吗？

本任务只取得 E1。模型已经重写一次，结构合规，唯一结论写的是 `compose/` 存在，引用数组只有 E9。若第一次候选就如此呢？

1. **答案与实现**　两种情况都走[引用核验](../../../../../internal/runtime/native/citation.go#L32-L61)，返回 `core.ErrInvalidCitation`，`failed / invalid_output`，退出 5。第一次就遇到未知编号也不启动格式修正。若另有独立且有据的结论，可保留那部分并补缺口。
2. **设计取舍**　改 JSON 格式不能产生本任务从未取得的材料。区分失败类别，避免模型靠多次改号碰巧过关。代价是写错一个数字也可能终止回答，哪怕 E1 就能证明路径。
3. **其他方案**　WeKnora 的 [UnresolvedTextHandles](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/source_text.go#L180-L190) 可以收集文本中无法解析的来源，让调用方决定如何处置。将来若要允许纠正引用，应单设次数、可选来源和逐条复验规则，先用“引用真实但不相关的 E1”检验是否会误放。

<a name="q54"></a>

## 54 · 取得 E1、E2、E3，最后应该列出几份定位？

三份材料都属于当前任务并通过来源检查。正常结束后，保留的两条结论先引用 E2，后引用 E1 和 E2。假定每条所引材料都能直接支持该条事实。E3 只曾用于已移除的结论。

1. **答案与实现**　[收集保留结论的编号](../../../../../internal/runtime/native/delivery.go#L67-L75)得到 E1、E2，再由 [locations](../../../../../internal/runtime/native/delivery.go#L83-L104) 按登记顺序各输出一次。E3 留在内部表中。若只剩 E2，就只给 E2，编号不重新排列。定位保留锁定提交、目录和由应用构造的链接。
2. **设计取舍**　正常交付让读者可以沿每条结论找到依据，避免把读过却没采用的材料混入答案。代价是无法仅凭公开 JSON 还原全部探索过程，排查调用过程要看专门的验收记录。
3. **其他方案**　WeKnora 的 [ExpandHandleText](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/source_text.go#L220-L244) 在正文出现来源的位置展开为引文、文档链接或网页地址，适合直接展示长文。若要求审计全部读取过程，更适合另建受控记录，分清已读取、已回填和已引用的材料。

<a name="q55"></a>

## 55 · 有结论、有缺口和异常停止，分别选什么状态？

比较四次独立任务。A 有两条有据结论，完整回答且无缺口。B 一条有据，另有一个缺口。C 正常查证后无可交付结论，已说明缺口。D 正文经过允许的修正仍不合格。没有越权、取消或全部读取失败。

1. **答案与实现**　[运行时先分异常与正常](../../../../../internal/runtime/native/delivery.go#L37-L66)，再由[命令映射退出码](../../../../../cmd/repopilot/ask_command.go#L49-L66)。A 为 `answered / complete`，退出 0。B 为 `partial / insufficient_evidence`，退出 4。C 为 `abstained / insufficient_evidence`，退出 0。D 为 `failed / invalid_output`，退出 3。若每条结论都含未知编号，状态和停止原因与 D 相同，错误链使退出码改为 5。
2. **设计取舍**　状态说明交付了多少，停止原因解释为什么停下，退出码供脚本决定后续操作。分开表达可以区分正常缺证与运行故障，代价是读者不能只看退出码。B 的停止原因和 D 的状态名称是 [D03 的选定映射](../../../../DECISIONS.md#adr-036)。
3. **其他方案**　WeKnora 的 [Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L474-L500) 在循环返回错误时发出错误事件，成功时返回带完成标记的状态。事件适合已经订阅进度的界面。它没有直接对应的 CLI 退出码约定，命令行仍需明确部分完成与正常缺证怎样区分。

<a name="q56"></a>

## 56 · RunID 何时确定？首次生成之前已经超时也要给吗？

启动参数和装配已通过，任务进入运行时。考虑可信调用方已经给出编号、没有给出编号、进入循环时已超时这三种情况。

1. **答案与实现**　[runAndBuildAnswer](../../../../../internal/runtime/native/delivery.go#L29-L37) 在进入循环前沿用非空白的运行编号，否则调用 `rand.Text()` 生成，先写入答复。即使首次生成前已截止，答复仍带该编号，结果为 `failed / timeout`。启动参数校验失败尚未进入这一步。
2. **设计取舍**　从任务开始到交付使用一个标识，可以关联同次运行的答复和诊断。它不承担工具配对或证据引用，也不需要放入模型消息。代价是调用方若提供编号，就要自己保证来源可信且能区分不同任务。
3. **其他方案**　WeKnora 的 [Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L380-L413) 从入口接收会话和消息标识，启用追踪时用一个顶层跨度归集多轮模型与工具操作。多请求服务可以延续上游追踪上下文，再用独立的任务编号区分同一会话内的多次运行。

<a name="q57"></a>

## 57 · 已有 E1、E2，第三次生成同时返回正文和网络错误，如何交付？

两轮完整工具调用取得根目录和 `compose` 清单。第三次模型请求返回一份看似正确的正文和普通网络读取错误。任务没有超时或取消，此前也没有独立核验过的结论。

1. **答案与实现**　[第三次生成失败测试](../../../../../internal/runtime/native/delivery_test.go#L268-L313)验证忽略该正文。Go 同时返回带原 `RunID` 的失败答复和可分类错误，`failed / dependency_error`，退出 3。`Claims`、`Unknowns` 为空，`Evidence` 只保留 E1、E2 定位。请求消息数为 2 → 4 → 6，模型剩 3 次，工具剩 10 次。
2. **设计取舍**　已核实来源的材料便于回查，网络失败时的正文没有通过核验，不能作为部分成功交付。[deliveryError](../../../../../internal/runtime/native/delivery.go#L132-L148) 保留本地可检查的错误链，打印时只给固定原因。代价是外部诊断无法还原底层原文。若改成越权，定位也要隐藏。
3. **其他方案**　WeKnora 的 [Execute 错误分支](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L474-L489) 在循环返回错误时通过事件报告故障，并返回 `nil, err`。订阅者若已接收前面各步，可在界面另行保留进度。一次性 CLI 没有此前的事件流，因此同一份失败答复仍需携带可安全交付的定位。

[思考题总表](../questions.md) · [从候选到交付](../05-answer.md) · [查证过程的验收](../06-proof.md)
