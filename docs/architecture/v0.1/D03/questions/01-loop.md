# D03 思考题 · 生成、消息与证据

[思考题总表](../questions.md) · [第 01–17 题](#q01) · [第 34–37 题](#q34)

你在 Go 服务里处理一次 `ask`，用户想查 Eino 根目录并定位 `compose/`。应用绑定了[仓库和提交](../../../../../repos.lock#L5-L6)，工具名为 `list_tree`，根目录用 `{"path":"."}` 查询。下面每题独立推演，改变授权或预算时另行说明。题号沿用[学习与自测](../../../../PROGRESS.md#d03-learning)。参考实现来自锁定的 Eino、WeKnora 和仅供开发参考的 eino-ext，链接均固定到所读版本。

<a name="q01"></a>

## 01 · 第一次生成请求查根目录，Go 已拿到清单。第二次请求要带什么？

1. **答案与实现**　按顺序发送本轮 `system`、原始 `user`、含正文与调用列表的 `assistant`、携带结果的 `tool`。最后一条的 `ToolCallID` 对应前一条的 `ToolCalls[0].ID`，如 `call_001`。工具声明及选择策略由 [`buildRequest`](../../../../../internal/model/request.go#L20-L40) 另传。参见[两次请求示例](../02-messages.md#wire)。
2. **设计取舍**　重新发送历史让每次请求都能独立说明“想查什么、实际查到什么”，代价是输入随轮次增长。复用连接或命中缓存只影响传输和读取，无法替模型请求补上 Go 返回值。
3. **其他方案**　Eino [`toolsNodePreHandle` 与 `modelPreHandle`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L333-L365) 分别在工具节点前保存助手消息、模型节点前追加输入。图里多个节点共用一份局部状态，能自动接续。D03 直接由一次循环组织这些动作。

<a name="q02"></a>

## 02 · 已经有结果和调用 ID，能删掉提出请求的助手消息吗？

1. **答案与实现**　不能单删。编号只指向某一项，工具名、实参和同轮次序还在原助手消息中。[`runToolRound`](../../../../../internal/runtime/native/tool_round.go#L55-L58) 把原消息放在第一个位置，随后按项附上结果。即使助手正文为空，调用列表也要保留。
2. **设计取舍**　多占一段上下文，换来完整的对应关系。把根目录和子目录的结果 ID 互换，条数和非空检查仍能通过，必须在[第二次 POST](../../../../../cmd/repopilot/ask_test.go#L212-L241)对照原调用、编号和清单。
3. **其他方案**　需要压缩长历史时，可以决定保留哪些完整组。WeKnora [`isCutPointMessage`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/compaction/cutpoint.go#L21-L32) 明确禁止在工具结果之前切开，防止留下无原请求的结果。压缩后仍需让引用可回查。

<a name="q03"></a>

## 03 · 一次调用成功后，第二次生成前要保留哪些状态？

1. **答案与实现**　[`Runtime.Run`](../../../../../internal/runtime/native/runtime.go#L72-L88) 为本次提问独立保存授权、历史、已用调用 ID、证据、读取情况、修正状态和剩余额度。一次根目录调用无重试时，任务历史从 1 条到 3 条，实发消息从 2 条到 4 条，余额从 6 / 12 变为 5 / 11。
2. **设计取舍**　共享模型与注册表可以减少重复装配。把可变状态留给任务需要另建切片和集合，却能防止下一位用户继承旧证据，或每轮重置预算让限制失效。见[任务与循环](../01-loop.md#loop)。
3. **其他方案**　Eino 在 [`NewGraph` 的局部状态工厂](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L329-L341)中建立消息切片，让图运行时管理状态生命周期。只有需要多个节点接力处理时，这种抽象才开始抵消额外的接线成本。

<a name="q04"></a>

## 04 · 模型返回了正文，生成错误为 nil，可以给用户交付吗？

1. **答案与实现**　还要看 [`classifyReply`](../../../../../internal/runtime/native/reply.go#L40-L74)。助手角色、结果编号与元数据合规后，有调用且以 `tool_calls` 结束，转入预检。无调用、`stop` 且正文非空才进入答案校验。`length`、`content_filter` 下的无调用正文分别按截断、过滤拒绝。
2. **设计取舍**　多做一次组合判断，能防止把“我先查看目录”当作答案，或把碰巧能解析的截断 JSON 当作完整回复。代价是拒绝了部分仍能读懂的文字。候选还要过格式、引用和事实检查。
3. **其他方案**　流式场景中，Eino 的[默认检查器](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L218-L240)跳过前导空片段，遇调用就走工具分支，先遇纯正文便结束判断。这样能早选分支，若调用晚于首段正文，便可能漏掉。D03 等非流式回复完整返回后再判断。

<a name="q05"></a>

## 05 · 同轮两次 list_tree，第二项可能缺号或与首项同号，何时检查？

1. **答案与实现**　在第一次查表和执行前，用 [`validateToolCallIDs`](../../../../../internal/runtime/native/call_ids.go#L25-L39) 检查整轮。缺号、全空白或重复均拒绝，零执行。同名同参但编号不同的两项都保留，各自回填一次。正式适配器还会[提前拦截缺号](../../../../../internal/model/response.go#L115-L121)。
2. **设计取舍**　用一张随调用数增长的临时表记下首次出现的位置，可以指出哪两项冲突。边执行边检查，可能等到首项已用掉 GitHub 配额才发现整轮无法配对。
3. **其他方案**　为兼容不提供编号的服务，WeKnora [`NormalizeToolCallID`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/normalize_id.go#L17-L52) 可根据工具名和下标补号，遇特殊字符或超长编号时另作处理。这个兼容措施无法单独保证整批唯一。D03 要按服务原编号回填，缺号就拒绝。

<a name="q06"></a>

## 06 · 上轮用过 call_001，本轮或另一次提问还能再用吗？

1. **答案与实现**　同一任务的新调用不能复用。[`acceptBatch`](../../../../../internal/runtime/native/call_ids.go#L53-L72) 先查同轮和过往编号，[`prepareBatch`](../../../../../internal/runtime/native/tool_batch.go#L59-L87) 等所有名称与实现都通过才更新正式集合。独立提问从空集合开始。重发历史、回填和同项重试均沿用原编号。
2. **设计取舍**　查重范围覆盖整份任务历史，避免同号指向两个请求。只查本轮会漏检，进程级查重又会误伤独立查询。运行时需跨轮保留集合，检查完整请求的[联调观察器](../../../../../cmd/repopilot/ask_live_test.go#L313-L332)却要每份请求重新建表。
3. **其他方案**　Eino [恢复工具任务时按调用 ID 查已执行结果](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L895-L924)，用来避免恢复时重做已完成的调用。这段代码没有规定 D03 的跨轮唯一性。若服务只保证轮内唯一，可以另用轮序和原编号联合定位，前提是往返协议也能消除歧义。

<a name="q07"></a>

## 07 · ToolResult 已经返回，工具、原生循环和模型适配器谁负责变成消息？

1. **答案与实现**　[`runToolRound`](../../../../../internal/runtime/native/tool_round.go#L65-L92) 同时持有请求和最终结果，用原 ID 构造 `core.Message{Role: core.RoleTool, …}`。整轮通过后追加到历史。[模型适配器](../../../../../internal/model/message.go#L113-L124)只把已有正文与结果 ID 写入 SDK 请求。
2. **设计取舍**　工具不必理解对话协议，直接从 Go 也能调用。循环多维护一层关联，却能在同名同参时分别回应两个 ID。适配器只拿到已经组装的消息，无法替执行层修复两条互换的清单。
3. **其他方案**　WeKnora 从 [`AgentStep` 重建助手消息和结果](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1084-L1118)，适合以执行记录为中心的应用，但重新编码参数可能改变空白。eino-ext [`genRequest`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L723) 展示了协议层按已有字段做映射的部分。

<a name="q08"></a>

## 08 · 工具只说“已列出可见的直接子项”，能据此确认 compose/ 吗？

1. **答案与实现**　不能。[`buildToolMessage`](../../../../../internal/runtime/native/tool_message.go#L84-L108) 保留状态、摘要、可重试与截断标记、证据数组。证据含编号、种类、仓库、完整提交、所列目录与可见清单。要核对 `.` 下确有完整一行 `compose/`。调用编号留在外层。
2. **设计取舍**　保留可核实条目会占用输入空间。[`treeResult`](../../../../../internal/tools/list_tree.go#L183-L214) 按条目限制清单并标识截断，避免直接截破 JSON。截断时仍能确认已见项，不能据此断定未列出项不存在。
3. **其他方案**　WeKnora [`ModelToolResultForTool`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/registry.go#L302-L340) 根据工具类型选择结构化来源或文本，并处理输出和错误里的内部标识。多工具场景能按类型定制，D03 只有目录证据，显式选取字段更容易核对遗漏与外泄。

<a name="q09"></a>

## 09 · 模型传入空对象，缺少 path，工具返回 BAD_ARGS 和 nil，如何继续？

1. **答案与实现**　[`ListTree.Execute`](../../../../../internal/tools/list_tree.go#L91-L99) 在读取前返回字段提示。应用保留原调用 ID，回填 `BAD_ARGS` 和空证据数组。整轮完成后，若[修正机会及两项预算允许](../../../../../internal/runtime/native/tool_round.go#L60-L86)，模型可用新 ID 提出一轮修正。越权或父任务取消则终止。
2. **设计取舍**　给模型反馈能修复遗漏，代价是再花生成和执行额度。给整轮一次机会可以限制反复改错。同一份空对象原样重试仍然缺字段，`Retryable` 还要按[整轮最终余额](../../../../../internal/runtime/native/tool_round.go#L94-L104)调整。
3. **其他方案**　Eino 的 [`toolArgumentsHandler`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L959-L971) 可以在构造任务时处理参数，处理器报错就停止组装。适合希望在执行前统一拒绝错误的场景，但不会自动产生 D03 的逐项字段提示和修正额度。

<a name="q10"></a>

## 10 · 两项同名同参的查询能共用 E1 吗？

1. **答案与实现**　要比较实际材料。[`registerTree`](../../../../../internal/runtime/native/evidence.go#L58-L69) 在同一任务内核对类型、仓库、提交、目录、可见正文和截断标记，六项一致才复用。[双根回放](../02-messages.md#pair)中先回填 `call_002`，再回填 `call_001`，都含 `E1`。
2. **设计取舍**　同一棵树在不同授权下可以只显示部分条目，文本相同也可能一份完整、一份截断。比较实际清单更稳妥，会多做字符串比较。D03 至多十二次执行，按登记顺序扫描即可。
3. **其他方案**　WeKnora [`registerChunk`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L82-L113) 以片段标识登记来源，[相同键复用原编号并合并元数据](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/handle_table.go#L58-L80)。稳定片段适合这种办法。若把目录的树标识直接当键，会丢掉本次过滤后的差别。

<a name="q11"></a>

## 11 · 工具各自从 E1 起号可以吗？如果构造消息失败，编号算用掉了吗？

1. **答案与实现**　由任务统一分配。`list_tree` 提供未编号的目录事实，[`recordEvidenceAndBuildMessage`](../../../../../internal/runtime/native/evidence.go#L27-L50) 在副本上编号，编码成功才更新暂存表，整轮通过才发布。预填编号会被拒绝。空集、可回填失败和编码错误不占新号。
2. **设计取舍**　多个工具自行起号会让同一个 `E1` 指向不同材料。复制并暂存多用了一些内存，避免失败项留下模型从未收到、程序却能反查的编号。
3. **其他方案**　WeKnora 的 [`handleTable.register`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/handle_table.go#L61-L85) 持锁分配前缀加序号，维护键和编号的双向索引，便于多个使用者登记和反查。该函数本身没有等待 D03 这种完整工具轮次，若用于这里还需增加暂存边界。

<a name="q12"></a>

## 12 · E1 可查，能用它证明 compose/ 存在和内部采用某种调度吗？

1. **答案与实现**　若 `E1` 是本任务锁定版本的根目录清单且整行列出 `compose/`，能支持目录存在。[`treeFactText`](../../../../../internal/runtime/native/tree_fact.go#L16-L30) 还要核对每份所引材料，目录清单无法证明源码实现。未支持的结论移除并记缺口。
2. **设计取舍**　[按条目构造整句](../../../../../internal/runtime/native/tree_fact.go#L47-L65)能排除 `decompose/` 之类的子串误判，代价是能接受的措辞有限。事实核实也不能自动确认答中了用户所问的那一项。
3. **其他方案**　WeKnora 的图谱查询用 [`relationsBackedBy`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/query_knowledge_graph.go#L835-L864) 先从授权证据定位实际节点，再保留两个端点都有依据的关系，避免仅凭同名实体推论。这是图谱里的相似检查，目录事实需要自己的核对规则。

<a name="q13"></a>

## 13 · 只剩一次工具额度，模型同轮要求两次查根目录，能先执行一项吗？

1. **答案与实现**　不能。[`prepareBatch`](../../../../../internal/runtime/native/tool_batch.go#L54-L61) 发现两项超过余额，先于登记和查表拒绝整批。工具仍剩一次，已发出的模型请求计一次，停止原因为 [`budget_exhausted`](../../../../../internal/runtime/native/delivery.go#L110-L120)。
2. **设计取舍**　宁可少用一次额度，也不让助手的两项请求只得到一条回应。即使第二项很可能命中缓存，进入工具仍要计次。若要利用这最后一次机会，应在生成前告知模型剩余次数。
3. **其他方案**　Eino [编译图时设置 `WithMaxRunSteps`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L382-L389)，[单个工具节点可以处理一批调用](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1177-L1189)。用图步数约束整体运行有助于限制循环，若还要限制实际工具访问，就得另计每项执行。

<a name="q14"></a>

## 14 · 第一个工具已查到，第二个名称未知，第一项会执行吗？

1. **答案与实现**　不会。[`prepareBatch`](../../../../../internal/runtime/native/tool_batch.go#L64-L88) 可能已经查到首项对象，但整批绑定成功前不会执行。第二项未向本轮开放是 `errToolNotOffered`，已声明却找不到对象是 `errToolLookup`。保留原下标，不登记本轮 ID，不生成工具消息。
2. **设计取舍**　把模型选错名字和应用装配有误分开，调用方才知道应查输出还是依赖。代价是合法的第一项也不能提供结果，换来预检失败时零执行。
3. **其他方案**　Eino [查表未命中时可选择 `unknownToolHandler`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L934)，通过[替代任务](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L974-L995)保留原调用。需要向模型反馈未知名称时可以这样做，但必须同时设计其他各项的完整结果与修正上限。

<a name="q15"></a>

## 15 · 第二项请求未获授权的 schema，能否先回传第一项的根目录清单？

1. **答案与实现**　假设本任务只允许 `compose/`。[`ListTree.Execute`](../../../../../internal/tools/list_tree.go#L95-L113) 在调用读取器前检查授权。即使这里通过，[读取器](../../../../../internal/source/github/tree.go#L61-L99)还会核对版本与目录，逐层拒绝链接等不允许跟随的项。遇 `FORBIDDEN` 终止，保留实际消耗，不回传本轮任何结果。
2. **设计取舍**　路径字符串只能提前排除一部分拒绝，逐层读取才能知道目标类型。遇拒绝就停会舍弃本轮首项材料，但模型没有机会借失败响应扩大权限。GitHub [403 带明确限流信号](../../../../../internal/source/github/tree.go#L260-L273) 时另按限流处理。
3. **其他方案**　WeKnora [`authorizeLoadedKnowledge`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/scope_authorization.go#L82-L105) 对已取得的文档先核所属知识库，再核本次限定的文档范围。对象归属有时需要读到元数据才能判断。RepoPilot 能提前确定的路径拒绝仍应放在访问前。

<a name="q16"></a>

## 16 · 初始五次工具额度，两项均进入 Execute，第二项失败，还剩多少？

1. **答案与实现**　假设无重试，首项查根目录成功，第二项缺少路径或越权，余额均为 3。[`executeTool`](../../../../../internal/runtime/native/tool_round.go#L138-L155) 在进入工具前逐项扣减。若第一项执行中取消，第二项尚未启动，则余 4。若预检即发现重号，仍余 5。
2. **设计取舍**　按实际尝试收费能约束失败调用和缓存命中。代价是要分开记录已接纳的 ID、实际执行次数与 HTTP 请求数。第二项可能根本没有发出 GET，但已执行过参数检查。
3. **其他方案**　WeKnora 的 [`executeToolCallsParallel`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L320-L340) 用 `SetLimit(8)` 限制同时进行的工作，并在非并发操作前等待。并发上限解决同一时刻启动过多的问题，无法给出本题的累计余额。引入并发后仍需在启动点协调总额。

<a name="q17"></a>

## 17 · 首项暂存 E1，第二项分别返回 BAD_ARGS 或 FORBIDDEN，哪些状态要等整轮？

1. **答案与实现**　[`runToolRound`](../../../../../internal/runtime/native/tool_round.go#L87-L124) 等所有结果可编码且任务有效后，一起写入历史、正式证据和读取结果。第二项 `BAD_ARGS` 时，原助手和两条结果都追加，正式表有 `E1`，没有 `E2`。越权则丢弃本轮暂存内容，原历史与旧表不变，停止生成。
2. **设计取舍**　暂存避免只交付前半轮，需要额外切片和证据副本。两组都保留预检已接纳的 ID 和已发生的扣减。保留内部旧表也不意味着能对外公开，[越权交付会收起所有定位](../../../../../internal/runtime/native/delivery.go#L47-L53)。
3. **其他方案**　Eino [在工具节点前保存助手消息](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L357-L365)，中断时可以取最后一条输入恢复。[工具节点还保存已执行结果](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1222-L1246)。D03 没有中断恢复流程，选择[整轮写入](../03-tools.md#publish)以简化中止后的状态。

第 34–37 题把本次任务的授权缩小到 `compose/`，首轮只声明 `list_tree`。各轮共用十二次工具执行额度。第 34 题另将生成上限缩小到两次，观察第二次请求前的边界。

<a name="q34"></a>

## 34 · 只开放 compose/ 和 list_tree，系统提示在循环外写一次就够了吗？

1. **答案与实现**　[`buildAskPrompt`](../../../../../internal/runtime/native/prompt.go#L32-L59) 一次生成固定规则、授权、工具简介及输出要求。每次请求用 [`requestMessages`](../../../../../internal/runtime/native/prompt.go#L67-L80) 补本轮余额与策略，整条指令随请求发送。若第二次生成前只剩一次模型额度、十次工具额度，提示写 1 / 10，禁用工具，生成后仍要处理答案。
2. **设计取舍**　固定段避免每轮重复拼装授权，动态段避免过期余额。每次仍要发送完整指令，不能据此宣称节省了模型输入用量。若允许任务中途更新工具，固定简介也要随之更新。
3. **其他方案**　WeKnora [每轮在前批结束后刷新工具并重建声明](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L750-L756)，能接收迟到的外部工具定义。只有工具集合确实动态变化时，才值得增加刷新与版本一致性检查。

<a name="q35"></a>

## 35 · 更新剩余次数时，追加一条 system，还是原地改掉上次那条？

1. **答案与实现**　每次新建一份请求切片，首条放当前 `system`，后接用户问题和完整工具轮次。任务历史从不保存 `system`。同轮两项、无重试时，[第二次请求](../02-messages.md#history)有五条消息，只显示 5 / 10。
2. **设计取舍**　多复制一层切片，避免追加后两套数字冲突，或原地改写影响旧请求。[保留首轮切片的测试](../../../../../internal/runtime/native/prompt_test.go#L75-L96)能暴露这种污染。嵌套的调用与参数仍只读共享。
3. **其他方案**　Eino [`modelPreHandle`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L333-L347) 允许用 `MessageRewriter` 回写历史，也允许 `MessageModifier` 临时处理浅拷贝。前者适合持续生效的压缩，后者适合本轮提示，修改共享指针所指内容仍会影响原历史。

<a name="q36"></a>

## 36 · 已有 ToolSpec，系统提示还要重复哪些工具信息？

1. **答案与实现**　[`buildAskPrompt`](../../../../../internal/runtime/native/prompt.go#L53-L59) 从声明取名称和简短用途，固定规则说明何时停、怎样引用。仅在本轮允许工具时，[requestMessages](../../../../../internal/runtime/native/prompt.go#L67-L76) 才加入先查父目录的建议。参数类型、必填项只在 `tools` 的 schema 中传递。有声明但禁用时 [`tool_choice` 为 `none`](../../../../../internal/model/tool_choice.go#L11-L28)，无声明则两个工具字段均省略。
2. **设计取舍**　保留简短说明会多用少量输入，却能把工具用途与本题查证目标联系起来。重复抄写整份 schema 会让参数变更时出现两套相互冲突的要求。声明仍在也不能推断本轮允许调用。
3. **其他方案**　eino-ext [`genRequest`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L659-L685) 从绑定或调用选项取得工具，分别填写函数说明、参数和选择策略。若任务没有额外的查证与引用要求，应用也可只依赖这些声明。协议转换本身不会替应用规定何时证据已足够。

<a name="q37"></a>

## 37 · 提示写明只允许 compose/，为什么仍要检查 Scope？

1. **答案与实现**　提示说明规则，执行权由应用掌握。循环检查工具是否开放，工具核对单仓、提交及任务授权上限，再用 [`checkListTreePermission`](../../../../../internal/tools/list_tree_access.go#L27-L58) 判断路径。可列根目录定位 `compose/`，仅显示获准项，不能据此列 `schema`。读取器在[查缓存前再次核对](../../../../../internal/source/github/tree.go#L61-L74)。
2. **设计取舍**　分层判断增加了检查与测试成本，却能在模型误读指令或仓库内容诱导越权时阻止实际读取。授权条目和提示示例中的 `E1` 都不能证明路径存在，仍须取得本次目录证据。
3. **其他方案**　WeKnora [先登记上下文中的文档和片段](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L952-L977)，[`RegisterContextChunk`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/registry.go#L226-L233) 只使片段可被定位，不让尚未取回的内容支持答案。多文档检索适合区分可寻址与可引用，实际读取还需[核对知识库和文档范围](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/scope_authorization.go#L90-L105)。

[思考题总表](../questions.md)
