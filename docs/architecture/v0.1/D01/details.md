# D01 · 35 个设计问答，从一次点名查询看模型协议

[章导读](README.md) · [思考题](questions.md) · [过程图](figures.md) · [独立复盘](review.md)

模型同时提议查根目录和 `schema`，你能从哪个字段看出第二份结果该交给谁？**看调用编号。** 先沿[同名双调用](review.md#response)追踪 `call_008`，再换一个字段，判断是整批无法转换，还是自检发现模型选错了函数。双调用是本地模拟。D01 的真实 `doctor` 先测问候，再单独检查点名调用请求，没有执行工具或回填历史。

[01 消息、声明和选项](#k01) · [07 写入请求](#k07) · [14 读回响应](#k14) · [18 发送与验收](#k18) · [22 客户端与探测](#k22) · [28 归档与讲解](#k28) · [33 锁清单](#k33) · [34 Go 类型备忘](#k34)

01–33 按[设计问答](../../../PROGRESS.md#d01-qa)原序补编，34–35 来自[选型与备忘](../../../PROGRESS.md#d01-tool-choice)。产品以 `192b08d` 为准，仓内代码链接指向 D03 收尾时的对应实现。D01 的 `run` 在 `cmd/repopilot/main.go` 第 31–81 行处理自检，现由 [`runDoctor`](../../../../cmd/repopilot/main.go#L63-L105) 负责。D01 的 `probeNamedTool` 在 `doctor.go` 第 75–88 行就地声明工具，现[复用工具声明](../../../../cmd/repopilot/doctor.go#L76-L84)。真正把结果送回模型的是 D03 的 [`ask`](../D03/02-messages.md)。

[本章版本](README.md)对应 Eino `2a53e467`、WeKnora `3d8a8142` 和仅供开发参考的 eino-ext `03db0f5c`。官方 openai-go 为 v3.111.0（`c372dfc4`）。下文的适用条件和代价是结合本例的分析。协作题另列后续修订。

<a name="k01"></a>

## 01 · 同一条消息两次调用 list_tree，为什么还要区分 ToolCall 和 FunctionCall？

1. **答案与实现**　[助手消息](../../../../internal/core/message.go#L58-L68)中的 `ToolCalls[1]` 是第二项。外层 [`ToolCall.ID`](../../../../internal/core/message.go#L20-L34) 是 `call_008`，内层 `FunctionCall` 保存名称 `list_tree` 和实参 `{"path":"schema"}`。假如收到第二项结果，另一条 `tool` 消息用 `ToolCallID="call_008"` 认领它。
2. **设计取舍**　两项都改成查根目录，名称和参数就完全一样了。拆开后，配对只读 ID，解参才进 `Function`，代价是多一层访问。[同名调用测试](../../../../internal/core/message_test.go#L40)检查编号与实参能一起保存。D01 未检查跨轮重号。见 [D01-P06](../../../PROGRESS.md#d01-p06)。
3. **其他方案**　Eino 的 [`ToolCall`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L144) 还用 `Index` 合并流式片段。这里只收完整的函数调用，省去了分片位置和扩展信息。扁平结构也能保存三个值，适合只做一次转发，仍要单独保留调用编号。

<a name="k02"></a>

## 02 · 参数按名称存在 map 里，转换时为何还要排序、检查指针？

1. **答案与实现**　`path` 是字段名，`*ParameterInfo` 描述约束。换成两个必填字段 `from`、`to`，即使共用同一份枚举，[`parameterSchema`](../../../../internal/core/tool.go#L96-L139) 也按名称依次展开两次。数组元素若指回数组本身，则在递归时拒绝。
2. **设计取舍**　Go 遍历 map 的顺序不稳定。排序使必填列表可复测。只在当前递归路径上标记指针，退出时删除，避免全局去重误伤同级复用。代价是排序、维护标记和重复展开，共享定义还须只读。见[嵌套用例](../../../../internal/core/tool_test.go#L41-L65)和[错配与循环](../../../../internal/core/tool_test.go#L93)。
3. **其他方案**　Eino 把[字段 map](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L250-L265) 的键[排好再写入对象](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L309-L334)。若声明者还要控制展示次序，可改用有序字段列表，另查重名。RepoPilot 只需要稳定顺序，按名称排序即可。

<a name="k03"></a>

## 03 · 为什么保留多个工具名，却暂缓 Eino 的泛型模型接口？

1. **答案与实现**　声明三个工具，只允许在 `list_tree` 和 `read_file` 中强制任选。[`ResolveOptions`](../../../../internal/core/model.go#L55-L112) 合并选项后检查名称非空、唯一且已声明。[请求映射](../../../../internal/model/tool_choice.go#L11-L40)保留两项时用 `"required"`，显式指定一个名字时才点名。
2. **设计取舍**　旧接口只留首项，第二个合法选择消失了。现在复制并检查完整名单，代价是每次组装请求都要分配切片。策略切到禁止时还要一起清空旧名单，见[策略切换与隔离](../../../../internal/core/model_test.go#L10-L97)。当前输入输出都用 [`core.Message`](../../../../internal/core/model.go#L12-L16)，增加类型参数解决不了丢名字的问题。
3. **其他方案**　Eino 同样[保留完整名单](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L154-L164)。它的 [`BaseModel[M]`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L26-L39) 还能让两种消息各自复用生成和流式接口。等第二种独立消息也需要同一套操作，再评估迁移调用方、重跑两套测试的成本。见 [D01-P02](../../../PROGRESS.md#d01-p02)。

<a name="k04"></a>

## 04 · SDK 最终接收 map[string]any，为什么还要先定义 Schema？

1. **答案与实现**　[`ParameterInfo`](../../../../internal/core/tool.go#L34-L66) 描述 `path` 必填且字符串长度至少为 1。简写和完整参数定义都能[生成相同的规则](../../../../internal/core/tool_test.go#L12-L40)。[`toFunctionParameters`](../../../../internal/model/tool.go#L57-L82) 编码这份定义，只拆开顶层，把各值作为原始 JSON 交给 SDK。
2. **设计取舍**　随手拼 map，拼错 `minLength` 或把数字写成字符串也能编译。具名字段可提前发现两类错误，但给整数设最小长度要到[转换时](../../../../internal/core/tool.go#L96-L114)才会失败。多一次编解码保留了嵌套和扩展字段，收到的 `{}` 仍要在执行前另验。见 [ADR-005](../../../DECISIONS.md#adr-005)。
3. **其他方案**　Eino 的 [`ParamsOneOf`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L267-L284) 也允许简单对象和完整 Schema 两种入口。遇到“整数或 null”可用完整定义表达组合条件，避免不断扩充简写。RepoPilot 对该入口只做[顶层对象检查](../../../../internal/core/tool.go#L73-L86)，复杂约束由声明者负责。

<a name="k05"></a>

## 05 · 已用 UseNumber 保住大整数，为什么服务收到的类型仍会错？

1. **答案与实现**　测试把数组元素上限设为 `9007199254740993`。`UseNumber` 能让解码器保留数字文本，openai-go v3.111.0 再编码 `json.Number` 时却加了引号。[实际修复](../../../../internal/model/tool.go#L67-L82)用 `json.RawMessage` 携带每个顶层值，嵌套数字也原样保留。
2. **设计取舍**　只查 Go 中间值看不到最后一次变形。[回归测试](../../../../internal/model/tool_test.go#L227-L245)在 SDK 编码后再用 `UseNumber` 读回，既查类型也查数值。代价是多保存一份原始数据，升级 SDK 还要重跑。见[故障记录](../../../PROGRESS.md#d01-fixes)和 [D01-P07](../../../PROGRESS.md#d01-p07)。
3. **其他方案**　若只支持固定的整数上限，可逐字段映射到精确整型。面对任意嵌套和扩展关键字，这样要长期维护映射表。普通 `float64` 在这里又可能把数值舍入。这个故障来自本项目的 SDK 编码路径，未据此推断其他客户端也会出错。

<a name="k06"></a>

## 06 · 名单先写 search_code，再写 list_tree，为什么发出的顺序相反？

1. **答案与实现**　假设声明顺序是 `list_tree`、`read_file`、`search_code`。[`toTools`](../../../../internal/model/tool.go#L14-L38) 把允许名单做成查找表，沿原声明顺序筛选，再转换入选项。最终先发 `list_tree`，后发 `search_code`。空名单保留所有声明。
2. **设计取舍**　名单只限定范围。未入选的 `read_file` 即使参数定义损坏也不会阻塞请求。一旦入选，[整批转换失败](../../../../internal/model/tool_test.go#L71-L96)，不擅自缩小范围。代价是要建表，还得另查未入选项的质量。禁止调用时保留声明并发 `"none"`，无声明时省略这两个字段。
3. **其他方案**　eino-ext 的[强制多候选分支](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1091-L1101)可用 `allowed_tools` 对象表达名单。服务支持这种格式时能分开传声明和限制。RepoPilot 直接减少本次发出的声明，仍需在执行前独立检查权限。见 [ADR-006](../../../DECISIONS.md#adr-006)。

<a name="k07"></a>

## 07 · 回复里明明有正文，为什么不能当作普通文本写回？

1. **答案与实现**　模型说“我先查看目录。”并附上 `call_008`。写入历史时，[`toToolCallMessage`](../../../../internal/model/message.go#L67-L82) 把说明和调用列表一起写进同一条助手消息。结束原因、模型 ID 和用量留在本地。可对照[六条历史的编码结果](../../../../internal/model/message_test.go#L15-L54)。
2. **设计取舍**　只保留正文会使后续结果找不到请求。[`toTextMessage`](../../../../internal/model/message.go#L48-L64) 因而拒绝混入调用或结果编号的输入。分支多了，但可以按需选出字段，不必清空原消息的 `ResponseMeta`。见 [ADR-004](../../../DECISIONS.md#adr-004)。
3. **其他方案**　Eino 的 [`AssistantMessage`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1126-L1132) 直接同时接收正文和调用列表。共用一个结构体便于保存完整回复。转到按角色区分输入的 SDK 时，仍须按消息实际携带的信息选择写法。

<a name="k08"></a>

## 08 · 从 Eino 的通用消息往下走，谁真正构造 OpenAI 请求？

1. **答案与实现**　Eino 主仓构造通用消息。eino-ext 的 [`ChatModel.Generate`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L250-L258) 调用协议客户端，后者在 [`genRequest`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 写入角色、正文、调用列表和结果 ID。重发这段历史时，客户端先把 `call_008` 填进请求，随后才交给 SDK 发送。响应元数据由 [`buildGenerateResponse`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818) 在回程填入。
2. **设计取舍**　通用消息能跨模型使用，代价是每种协议都要维护转换。只看 Eino 的消息构造器无法判断最终会发送哪些字段。排查编号丢失，先比较适配器输入和 SDK 请求，再查实际报文。
3. **其他方案**　eino-ext [遇到未知角色会传原字符串](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L261-L274)，便于透传服务扩展。RepoPilot 的 [`toMessages`](../../../../internal/model/message.go#L23-L64) 只接受已支持的角色，写错会在本地停止。新角色需先补转换与拒绝用例。

<a name="k09"></a>

## 09 · 为什么两边的 Go 类型分别叫 ChatCompletionMessageParamUnion 和 ChatCompletionMessage？

1. **答案与实现**　差异来自 SDK。eino-ext [依赖 go-openai 的分支版本](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/go.mod#L8-L11)，用一个带 `Role` 的结构体。RepoPilot 使用官方 openai-go，[请求的 `Messages`](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L3889-L3896) 中每个元素选一个角色分支，整个切片仍能混放用户、助手与工具消息。
2. **设计取舍**　单个角色可以使用的字段更明确，代价是[逐条分派](../../../../internal/model/message.go#L28-L45)，同时填多个分支也要到编码时才能发现。[核心消息](../../../../internal/core/message.go#L58-L68) 统一保存通用数据，调用方无需感知两种 SDK 的名字差异。
3. **其他方案**　如果只在官方 SDK 内重放助手响应，可以直接用 [`ChatCompletionMessage.ToParam`](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion_helpers.go#L51-L58) 得到 `OfAssistant`。这样少写一段转换，但把这个返回值交给通用循环就会引入 SDK 依赖。

<a name="k10"></a>

## 10 · 为什么写回调用参数可以直接用 string(args)？

1. **答案与实现**　以 `{"path":"schema"}` 为例，`Arguments` 保存的是解开外层字符串后的 JSON 字节。[`toToolCalls`](../../../../internal/model/message.go#L85-L110) 先确认实参是合法对象，再把字节转成字符串。SDK 编码整条请求时才加外层引号和转义。
2. **设计取舍**　先对字符串做一次 `json.Marshal` 会多包一层引号，解成普通 map 再编码可能改变大整数和空格。[往返用例](../../../../internal/model/response_test.go#L217-L251)同时核对引号、数字、空格和 `"007"`。保留字节的代价是后面仍要按工具的字段规则解码。
3. **其他方案**　eino-ext [直接传递参数字符串](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L370-L389)。WeKnora 的 [`OllamaChat.toolCallFrom`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L383-L407) 则把字符串解成 Ollama 所需的参数对象。目标协议要求对象时，要在适配器完成这种转换。

<a name="k11"></a>

## 11 · toToolCalls 是收还是发？助手和工具都能省略正文吗？

1. **答案与实现**　收到响应走 [`fromToolCalls`](../../../../internal/model/response.go#L106-L138)，发历史走 [`toToolCalls`](../../../../internal/model/message.go#L67-L105)。按[助手消息契约](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L718-L731)，助手只发调用时可省略正文。工具结果即使为空，也[发送空字符串和原编号](../../../../internal/model/message_test.go#L236-L262)。
2. **设计取舍**　“还没给正文”和“这个请求已有一条空结果”不能混为一谈。`openai.ToolMessage(正文, 编号)` 两个实参都是字符串，传反仍能编译，所以要同时核对 `content` 与 `tool_call_id`。转换本身不会执行工具。
3. **其他方案**　Eino 的 [`ToolMessage`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1158-L1169) 也按正文、编号接收两个值。若同类错误反复出现，可用带字段名的结构体包住两者，换来更醒目的调用位置，同时多维护一层转换。

<a name="k12"></a>

## 12 · 选了 OfFunction 却没写 Type，模型会收到什么？

1. **答案与实现**　写回 `call_008` 时，[转换代码](../../../../internal/model/message.go#L95-L104)只填函数调用分支的编号、名称和实参。官方 SDK 在[参数类型](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L2865-L2875)中把 `Type` 的零值编码为 `"function"`。因此请求中仍有 `"type":"function"`。
2. **设计取舍**　少写一个重复值的代价是依赖特定 SDK 的编码规则。调试器里字段为空不能证明发出的 JSON 缺字段。升级后应复跑[序列化测试](../../../../internal/model/message_test.go#L150-L190)，核对发出的类型和调用编号。
3. **其他方案**　eino-ext [显式填入 `ToolTypeFunction`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L375-L386)，读结构体就能看见类型。换到没有默认值的 SDK 时也应显式设置。接收响应另有[类型检查](../../../../internal/model/response.go#L111-L121)，不能替服务补写缺失类型。

<a name="k13"></a>

## 13 · 为什么消息角色和调用列表要一起判断？

1. **答案与实现**　[`toMessages`](../../../../internal/model/message.go#L23-L45) 先让 `tool` 走结果分支，再让带调用的 `assistant` 走调用分支，其余交给文本转换。工具消息漏掉 ID 会报结果错误，助手的说明文字不会抢走调用。输入和输出按下标一一对应。
2. **设计取舍**　任一项非法就丢弃整段，代价是前面的合法消息也发不出去。[失败测试](../../../../internal/model/message_test.go#L64-L95)能同时定位 `messages[1]` 和 `tool_calls[0]`，`%w` 保留原因。逐条转换并不证明所有结果都已配对。
3. **其他方案**　固定只有问候的客户端可以只接受文本。要支持多轮历史，eino-ext [在同一结构里映射多个字段](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714)，RepoPilot 依角色选分支。跨消息配对要交给持有原请求和执行记录的地方，见 D03 [工具轮次](../../../../internal/runtime/native/tool_round.go#L55-L90)。

<a name="k14"></a>

## 14 · 为什么不能直接取 Choices[0]，也不能用数字判断是否上报了用量？

1. **答案与实现**　[乱序样例](../../../../internal/model/response_test.go#L25-L46)先给编号 1 的正常回复，再给编号 0 的截断文本。[`fromResponse`](../../../../internal/model/response.go#L19-L54) 选明确标为 0 的第二项，保留 `length`。另看[用量测试](../../../../internal/model/response_test.go#L121-L145)，缺报得到 `nil`，明确上报三个零得到非空指针。
2. **设计取舍**　两种缺失都可能留下 Go 零值。选错候选会改变回复，所以找不到零号就报错。计数缺失、不全、为负或超出 `int` 范围只影响统计，[保留回复并标记未知](../../../../internal/model/response.go#L146-L163)。代价是要检查字段存在性，测试也要从 JSON 解码。
3. **其他方案**　eino-ext [同样按编号选取响应](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818)。若业务要比较多个候选，应改返回契约，另存请求级用量，以免每个候选都累计同一笔消耗。当前一次生成只交付一条消息。见 [D01-P05](../../../PROGRESS.md#d01-p05)。

<a name="k15"></a>

## 15 · SDK 已解码 HTTP 200 响应，为什么还要检查函数参数？

1. **答案与实现**　`"arguments":"{"` 是合法的外层字段，解开后只剩一个左花括号。[`fromToolCalls`](../../../../internal/model/response.go#L106-L143) 检查类型、字符串编号和名称，再检查内层 JSON 对象。第二项损坏就返回 `nil` 和带 `tool_calls[1]` 的错误。[`fromResponse`](../../../../internal/model/response_test.go#L204-L215) 交回消息零值。D01 的错误类型由适配器内部识别，D03 [让循环也能按同一个错误值分类](../../../../internal/model/response.go#L15-L16)。
2. **设计取舍**　丢弃首项损失了一次可能有用的查询，却避免把半批请求交给后续执行。错误只给位置和原因。还要检查原始字段类型，数字 `7` 不能借 SDK 转换冒充字符串 `"7"`。`{}` 过了对象检查，也不能证明有 `path`。
3. **其他方案**　WeKnora 的 [`OllamaChat.toolCallTo`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L413-L437) 接收参数对象，编码成字符串，缺号时还能用函数下标补号。适配旧服务时有用。此处恰好要测服务能否返回编号，补号会使[缺号反例](../../../../internal/model/generate_test.go#L94-L133)失去意义。

<a name="k16"></a>

## 16 · 两项参数都完整，结束原因却是 length，还能交出去吗？

1. **答案与实现**　不能。[`validateChoice`](../../../../internal/model/response.go#L58-L97) 在逐项解参前核对结束原因。只有 `tool_calls` 配非空列表才继续转换调用，助手正文可省略。`length`、`content_filter` 或 `stop` 配非空列表都拒绝，旧式 `function_call` 也拒绝。
2. **设计取舍**　眼前两项完整，第三项可能根本没传过来。提前拒绝能阻止不完整的动作，代价是有些宽松的服务会被判为不兼容。无调用时，截断或过滤后仍有非空白文本则保留正文和原因。见[冲突测试](../../../../internal/model/response_test.go#L184-L202)与 [D01-P08](../../../PROGRESS.md#d01-p08)。
3. **其他方案**　WeKnora 在[执行工具前](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L243-L264)识别长度截断并转入失败处理，应用有机会记录这轮失败。RepoPilot 的所有调用者都不应拿到可疑调用，适配器先拒绝。此时还没有执行需要撤销的操作。

<a name="k17"></a>

## 17 · stop 加空调用列表能通过转换，谁决定这次探测是否通过？

1. **答案与实现**　假定角色和模型标识有效。“好的，我来帮你查询。”加 `stop` 和 `[]` 可[转换成文本](../../../../internal/model/response_test.go#L50-L71)。[`probeText`](../../../../cmd/repopilot/doctor.go#L46-L72) 接受它，[`probeNamedTool`](../../../../cmd/repopilot/doctor.go#L76-L96) 找不到结构化调用，按名探测失败。
2. **设计取舍**　`fromResponse` 只拿到响应，空列表只说明这次未请求工具。统一拒绝会连问候也挡住。把目标留给探测函数，代价是各入口要明确自己的成功条件。见[同一输入的两种判断](../../../PROGRESS.md#d01-probe-boundary)。
3. **其他方案**　若多个调用方都要求“指定了就一定符合”，可在同时拿到请求选项和响应的地方集中核对名单。当前 [`Generate`](../../../../internal/model/generate.go#L24-L41) 没有给出这项通用保证。D03 另在[循环层](../../../../internal/runtime/native/loop.go#L73-L94)拒绝禁用时收到的工具请求。

<a name="k18"></a>

## 18 · 为什么把请求组装和 HTTP 发送拆开？

1. **答案与实现**　[`buildRequest`](../../../../internal/model/request.go#L15-L41) 只解析一次选项，依次转换消息与工具，让 `tools` 和 `tool_choice` 共用同一份名单。任何一步报错都返回请求零值，[`Generate`](../../../../internal/model/generate.go#L24-L41) 随即返回，不发送半份请求。
2. **设计取舍**　先声明两个工具再点名 `list_tree`，应当和只声明并点名它发出相同的数据。[离线比较最终 JSON](../../../../internal/model/request_test.go#L45-L95)能检查是否多发声明、漏掉约束。多留一个组装入口便于隔离故障，仍须再测 HTTP 路径和请求次数。
3. **其他方案**　eino-ext 的 [`Client.Generate`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L777) 先调 `genRequest`，再交给 SDK。WeKnora [构造 Ollama 请求](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L117-L127)时另传流式开关。两种格式可以沿用相同的分工，具体字段各自在适配器处理。

<a name="k19"></a>

## 19 · 已经收到 list_tree 调用，为什么还要检查发出的 HTTP 请求？

1. **答案与实现**　只声明 `list_tree` 时，强制任选和明确点名都可能得到同名回复。[模拟服务](../../../../internal/model/generate_test.go#L94-L152)先查请求中是否有指定函数对象，客户端再查 `call_007`、函数名、`{"path":"."}` 和响应信息。
2. **设计取舍**　[临时去掉点名参数](../../../PROGRESS.md#d01-fixes)，保留相同的模拟回复，服务端断言就会失败。观察两端多维护一套请求样例，却能发现只看返回值漏掉的退化。模拟仍无法代替[真实服务探测](../../../PROGRESS.md#d01-live-probes)。
3. **其他方案**　eino-ext [强制模式下可从唯一声明推得函数名](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1067-L1091)，适合希望简写选项的调用方。RepoPilot 要独立验证点名能力，只有[显式给一个名称](../../../../internal/model/tool_choice.go#L31-L41)才生成对象，遗漏时会发 `"required"`。

<a name="k20"></a>

## 20 · 一次非流式生成中，接口、适配器和 SDK 分别做什么？

1. **答案与实现**　问候时，调用方给 [`core.Model.Generate`](../../../../internal/core/model.go#L12-L16) 一条用户消息。[`(*chatModel).Generate`](../../../../internal/model/generate.go#L16-L42) 组装请求，让 SDK 的 `completions.New` 发一次请求，拿到完整响应再转换。请求别名 `chat-alias`、返回 `chat-v1` 时，[上层看到后者](../../../../internal/model/generate_test.go#L63-L92)。
2. **设计取舍**　接口约定输入输出，网络访问发生在具体实现中。调用方可以换成本地替身测拒绝条件，但替身不会验证 SDK 编码。非流式方式只需判断一次完整回复，代价是等待时无法逐段消费。
3. **其他方案**　eino-ext 的 [`Client.Generate`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L792) 用回调通知开始、错误和结束。WeKnora 的 [`OllamaChat.Chat`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L159-L209) 关闭流式后仍用回调接收正文、调用和结束原因。需要过程观测时可加通知，需要边生成边展示时才另议分片合并和中断处理。

<a name="k21"></a>

## 21 · 一次 Generate 遇到 429，为什么不让 SDK 自动重试？

1. **答案与实现**　SDK [默认最多重试两次](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/option/requestoption.go#L109-L122)。RepoPilot [发送前](../../../../internal/model/generate.go#L31-L41)设最长 30 秒并传 `WithMaxRetries(0)`。上游只剩 2 秒就按 2 秒。[本地 429 用例](../../../../internal/model/generate_test.go#L172-L214)只收到一次请求，错误链保留状态码，对外不回显响应原文。
2. **设计取舍**　一次方法调用可能隐藏三次网络尝试。关闭自动重试让上层知道何时失败，代价是短暂限流也会直接报错。调用前取消和[发送中取消](../../../../internal/model/generate_test.go#L217)要分开检查，已发送的数据无法撤回。见 [D01-P09](../../../PROGRESS.md#d01-p09)。
3. **其他方案**　Eino 的[模型重试包装器](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/retry_chatmodel.go#L463-L486)能在等待时响应取消，适合独立约束重试上限的客户端。若多项操作共享预算，要让掌握余量的一层判断。D03 的[内部重试](../../../../internal/runtime/native/tool_retry.go#L18-L39)只针对工具超时或限流，不会重发模型请求。

<a name="k22"></a>

## 22 · 为什么创建 ChatConfig，不能让 Generate 每次读环境变量？

1. **答案与实现**　[`NewChatModel`](../../../../internal/model/client.go#L29-L63) 按显式地址、模型名和凭据直接建立 `ChatCompletionService`，避开 SDK 顶层客户端自动读取的环境配置。两套配置在同一进程[并发请求两个本地服务](../../../../internal/model/client_test.go#L17-L79)，各自收到预期路径与身份信息。
2. **设计取舍**　每次查同一组环境变量无法可靠地隔离两份配置。绑定实例后改配置要重建客户端，还得信任初始地址。同主机另一条路径也可能属于别的服务，因此[拒绝 307 跳转](../../../../internal/model/client_test.go#L114)，避免把正文和凭据转发过去。见 [ADR-008](../../../DECISIONS.md#adr-008)。
3. **其他方案**　WeKnora 用 [`ConfigFromModel`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/chat.go#L116-L157) 统一数据库与测试表单的字段映射，再按来源创建实例。多个配置入口时，这能避免探测和生产读到不同设置。当前 CLI 一个入口就能完成映射。

<a name="k23"></a>

## 23 · RepoPilot 和 Eino 都有接口与实现，适配器内部也分两层吗？

1. **答案与实现**　RepoPilot 在核心层定义 `Model`，适配器里 [`chatModel` 直接持有官方 SDK 服务](../../../../internal/model/generate.go#L15-L25)。两套兼容配置只改变地址、凭据和模型名，没有再包一层自研协议客户端。
2. **设计取舍**　契约与实现分开，切换配置不影响消息调用者。再拆一层就要预先决定哪些选项往下传。暂缓的代价是另一种组件出现时可能需要迁移已有转换。见 [D01-P01](../../../PROGRESS.md#d01-p01)。
3. **其他方案**　eino-ext 的 [OpenAI 组件](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L250-L258) 和 [Qwen 组件](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/qwen/chatmodel.go#L221-L230) 都调用协议客户端，Qwen 先[处理思考开关的两种字段位置](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/qwen/chatmodel.go#L285-L307)。当两个组件有专属选项又重复相同的消息转换时，才值得用各自的报文做回归并提取共用部分。

<a name="k24"></a>

## 24 · 将来接入多个厂商，现在先预留什么？

1. **答案与实现**　先让装配层选择配置，业务只接触通用消息。对兼容服务换配置复测问候、点名、错误和取消即可。只能接受 `"required"` 的服务即使回了 `list_tree`，也不能通过点名验收。D01 的[第二套配置](../../../../internal/model/client_test.go#L17-L79)是本地模拟，第二家真实服务未验证。
2. **设计取舍**　保住接口需要双向转换。提前塞进 `Extra map[string]any` 会让业务知道厂商字段和嵌套位置，还可能把布尔值发成字符串。先把专属开关放在对应适配器。只有多个实现的语义一致才考虑提升到公共选项。见[多厂商取舍](../../../PROGRESS.md#d01-provider-design)。
3. **其他方案**　WeKnora 的 [`NewRemoteChat`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/chat.go#L197-L249) 按解析出的 API 选择 Chat Completions、Responses 等实现。协议确实分化时可仿此分派，外部组件还要独立接入时再评估动态注册及重名处理。D03 以后换模型还要重测[真实工具闭环](../D03/06-proof.md)，配置隔离本身无法证明回填有效。

<a name="k25"></a>

## 25 · CLI 查过配置，为什么构造函数还要查一次？

1. **答案与实现**　假设只设置了模型名，基地址为空，凭据全是空格。[`chatConfigFromEnv`](../../../../cmd/repopilot/config.go#L11-L32) 一次列出两个缺失变量名，丢弃不完整配置。变量齐全后，[`NewChatModel`](../../../../internal/model/client.go#L29-L48) 还会拒绝夹带凭据的 URL、误填的完整接口路径等。
2. **设计取舍**　入口知道用户该改哪个变量，构造函数还能保护绕过 CLI 的调用方。两处重复检查少量空值，换来清楚的提示和统一的格式约束。[命令测试](../../../../cmd/repopilot/main_test.go#L10-L48)要求失败退出 2，不能回显配置值。构造成功也不能证明服务接受凭据。
3. **其他方案**　eino-ext [示例入口](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/examples/generate/generate.go#L30-L53)也从环境组装具名配置后创建模型。单一脚本可以读到一个错误就停。这里一次报告全部缺项，减少反复启动。见 [D01-P10](../../../PROGRESS.md#d01-p10)。

<a name="k26"></a>

## 26 · Generate 已经返回消息，doctor 为什么还要检查结束原因？

1. **答案与实现**　问候请求收到 HTTP 200、非空正文和 `length`，转换函数仍能交出正文。[`probeText`](../../../../cmd/repopilot/doctor.go#L46-L73) 要求助手正常以 `stop` 结束、正文非空白、无调用且模型 ID 有效。[截断用例](../../../../cmd/repopilot/doctor_test.go#L178-L217)退出 3，后续点名探测不再发出。
2. **设计取舍**　通用适配器保留可读文本和结束原因，允许其他调用方展示片段。自检需要证明这次能完整生成，所以判断更严格。代价是可能拒绝使用其他正常结束标识的服务，确认语义等价后再考虑转换。见 [D01-P11](../../../PROGRESS.md#d01-p11)。
3. **其他方案**　WeKnora 的 [`checkChatModelConnection`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/handler/initialization.go#L2294-L2335) 把最大生成量设为 1 个 token 来探测连接与鉴权，部分非鉴权类 HTTP 400 也可通过。适合判断端点可达，无法替本题证明完整生成。

<a name="k27"></a>

## 27 · 复用同一个客户端，为什么第二次探测另建消息，还要再记一个模型 ID？

1. **答案与实现**　[`probeChat`](../../../../cmd/repopilot/doctor.go#L27-L44) 先发问候，通过后再单独发“请查询仓库根目录。”。第二次只带这一条用户消息，另带工具声明和点名要求。[本地模拟](../../../../cmd/repopilot/doctor_test.go#L126-L148)将同一别名的两次返回分别记为 `model_id="chat-v1"`、`tool_model_id="tool-v1"`。
2. **设计取舍**　两个独立请求能区分哪项能力失败，代价是成功时要发两次。只记首个 ID 会把工具能力归给未经该项测试的名字。服务报告的名字也不能证明内部路由。点名仍需[逐项检查](../../../../cmd/repopilot/doctor.go#L87-L114)，`null` 解成 nil map 要拒绝，`{}` 解成空对象可以通过。见 [D01-P03](../../../PROGRESS.md#d01-p03)。
3. **其他方案**　WeKnora 的[连续对话测试](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama_native_id_test.go#L64-L80)反过来要求第二次请求带上原助手调用和同号结果。它检验的是连续对话中的配对。D01 问候没有提供查目录所需的信息，D03 的 `ask` 才要把真实工具结果交回模型。

<a name="k28"></a>

## 28 · 每完成一个开发小步都写文章吗？

1. **答案与实现**　[D01 的协作选择](../../../PROGRESS.md#d01-report)是遇到问题时记录具体输入、失败、取舍与复测，完成实现、验收和独立讲解并写完日终复盘后，再按知识依赖组织整章。例如先留存第二项参数截断的反例，成文时再和错名对照。
2. **设计取舍**　同一份双调用样例能串起多个小步，减少结对中途反复改写。推迟组织文章会丢失讨论背景，所以要用[问题记录](../../../PROGRESS.md#d01-fixes)和[原则编号](../../../PROGRESS.md#d01-principles)查漏。缺少当时依据时，只写能复核的行为。见 [D01-P12](../../../PROGRESS.md#d01-p12)。
3. **其他方案**　独立短文适合只解释“为什么 `{}` 能通过探测”这类已明确的小问题。[阶段报告](../../../../.agents/skills/stage-review/SKILL.md#L13-L20)还要核对整日的证据，不能用一篇短文替代。里程碑复盘再看跨模块结果。

<a name="k29"></a>

## 29 · 动笔前，哪些事由 AI 规划，哪些需要开发者确认？

1. **答案与实现**　[写作约定](../../../../.agents/skills/stage-review/references/teaching.md#L3-L11)要求先核实材料，选例子、顺序、配图和交付位置，向开发者说明范围。已经指定完整 D01，就沿问候和点名两次探测展开，整章共用这份计划。
2. **设计取舍**　如果只说“当时的自检”，`ae0674a` 只有文本探测，`192b08d` 还有点名探测和清单检查。画错版本会多画一次请求。这样的歧义需要先说明差异并等确认，代价是暂缓写作。见[变更记录](../../../PROGRESS.md#d01-changes)。
3. **其他方案**　每画一张图都确认适合逐张委托的情形。整章事实已确定时，可以把核对放在成稿前，沿[请求和返回](review.md#architecture)检查谁能接触清单、谁真正发 HTTP，减少重复打断。

<a name="k30"></a>

## 30 · 如何借鉴长篇图文写法，又让一次小修只查相关规则？

1. **答案与实现**　如果只核对 `call_008` 的去向，按[局部审稿规则](../../../../.agents/skills/tech-article/SKILL.md#L10-L25)查原图、相关段落和测试即可。新写长篇时再用[图文范本](../../../../.agents/skills/stage-review/references/exemplar.md)安排提问与读图顺序，源码结论仍取自 RepoPilot。
2. **设计取舍**　拆分说明能减少无关步骤，也要维护跨文件引用。早期入口允许短文省图，后续规则却仍要求打开完整模板。[专项核对](../../../PROGRESS.md#d01-skill-checks)促成了按任务选择资料的调整，没有实测节省多少上下文。
3. **其他方案**　一份完整清单便于整章验收，例如[核对全部图文和原则](../../../../.agents/skills/stage-review/references/review.md#L16-L23)。局部修改只查受影响处。若改了共享示例的编号，就要顺着引用扩展到图注、答案和其他页面。

<a name="k31"></a>

## 31 · 日章要放到个人网站，应该把网页生成并入归档流程吗？

1. **答案与实现**　[归档与网页分开](../../../PROGRESS.md#d01-blog)。完整日章先保留可追溯的 Markdown，需要博客时再按[专题写作规则](../../../../.agents/skills/blog-series/SKILL.md#L12-L24)将一个开发日改写为一篇独立 HTML。后续的 [D01 网页](../../../blog/repopilot/d01.html)可以切换项目图解与技术视图。
2. **设计取舍**　独立页面可以离线读，文章能围绕“根目录有 README 吗”组织，不依赖读者在仓库里跳转。代价是修改 Markdown 后需核对网页和已有手工编辑。[离线检查](../../../PROGRESS.md#d01-blog-tests)不能证明已在个人网站发布。
3. **其他方案**　面向能访问仓库的开发者，直接链接[六个技术小节](README.md#sections)更便于查源码，也少维护一个成品。面向第一次来访的读者，原样拼接小节容易留下依赖仓内上下文的解释，因此单独重写。

<a name="k32"></a>

## 32 · 初次来访的读者，怎样看出一次查询停在哪里？

1. **答案与实现**　先问“根目录里有 README 吗”，再看[两次请求](../../../blog/repopilot/d01.html#project-overview)。问候后，查询、工具说明和点名要求随同一份请求发出。模型只交回调用意图。仓库版本来自本地清单，报告里没有目录内容。
2. **设计取舍**　[修订记录](../../../PROGRESS.md#d01-blog-revision)把同一次发送的内容放在一起，避免把“第二次向模型提问”和“回复里第二项调用”混淆。多维护一组图，需要核对两个视图的输入、编号和失败点。页面能切换不代表读者已经理解。见 [D01-P13](../../../PROGRESS.md#d01-p13)。
3. **其他方案**　查字段时可从[技术视图](../../../blog/repopilot/d01.html#first-failure)直接对照两种失败。只看流程时则先问“谁还能看见第一项”。第二项截断时适配器不交出调用，第二项错名时探测函数能看到两项。两条路径都没有读仓库。

<a name="k33"></a>

## 33 · 为什么不把 repos.lock 直接解码成 doctor 的输出结构？

1. **答案与实现**　[`LoadLock`](../../../../internal/source/github/lock.go#L43-L90) 校验完整清单，命令只[输出 `Revision`](../../../../cmd/repopilot/main.go#L96-L104)。若只允许 `agent/`，`agent/search*.go` 在范围内，`agent_extra/search.go` 越界。后一份清单即使仓库名和提交号完全相同，也要在模型请求前拒绝。
2. **设计取舍**　[`indexRules`](../../../../internal/source/github/lock.go#L97-L117) 用原始字段区分省略、`[]` 和 `null`，分别表示复制读取范围、不入库和拒绝。显式规则多解码一次，避免将错误解释成扩大授权。D01 的同名方法逐条检查覆盖关系，D02 才加入[读取规则重叠检查](../../../../internal/source/github/lock_test.go#L65-L89)。见 [ADR-009](../../../DECISIONS.md#adr-009)。
3. **其他方案**　WeKnora [解析技能来源链接](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/application/service/tenant_skill_source.go#L401-L422)时可从 URL 取版本和子目录，未给版本就用 `HEAD`。适合接收普通链接。RepoPilot 要能回到同一份证据，只认清单中的完整提交。这里对比的是版本来源，参考代码没有规定本项目的锁文件格式。

<a name="k34"></a>

## 34 · tool_choice 有时是字符串，有时是对象。Go 里四种表示方式怎样选？

1. **答案与实现**　问候请求省略这个字段，强制任选用 `"required"`，显式点名用函数对象。[适配器](../../../../internal/model/tool_choice.go#L11-L41)复用 SDK 的[联合类型](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L3665-L3691)，分别设置 `OfAuto` 或 `OfFunctionToolChoice`。前者也承载 `"none"` 和 `"required"`。
2. **设计取舍**　这个结构体让各分支有明确类型，省去自写编码器，但互斥要到[编码时才检查](../../../../internal/model/tool_choice_test.go#L127)。同时设置字符串和对象会报错。策略和名单是否合法还要由 [`ResolveOptions`](../../../../internal/core/model.go#L65-L111) 检查。见 [ADR-007](../../../DECISIONS.md#adr-007)。
3. **其他方案**　另三种[备选表示](../../../PROGRESS.md#d01-tool-choice)各有边界。`any` 适合原型，却允许传入数字。封闭接口用包内标记方法限制直接实现，适合自己掌管类型和编码，还要映射到 SDK。泛型约束能限定函数的类型参数，不能直接当成按运行时策略切换的普通字段。

<a name="k35"></a>

## 35 · 可选参数怎样区分没给、给零和显式 null？

1. **答案与实现**　先问接收方是否区别处理。`MinLength` 省略和零都不限制长度，所以用[普通整数](../../../../internal/core/tool.go#L140-L149)。服务没报用量时 `Usage == nil`，明确报三个零时保留 [`&TokenUsage{}`](../../../../internal/model/response_test.go#L121-L145)。这里用指针就能区分。
2. **设计取舍**　假设以后加入 `Temperature`，省略意味着沿用服务默认值，显式零表示请求使用零。普通 `float64` 加标准库 `encoding/json` 的 `omitempty` 会丢掉显式零。这是假设输入，D01 没有这个选项。等多处确实需要两个状态，再考虑用值和设置标记组成 `Optional[T]`，承担构造和映射成本。
3. **其他方案**　官方 SDK 的 [`param.Opt[T]`](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/param/option.go#L11-L43) 配合编码器可表示省略、显式 null 和已设置。`param.Opt[string]{}` 与 `openai.String("")` 的值都是空串，只有后者标记为已设置。`Valid()` 不检查空串能否用作策略。只有业务也区分 null，才值得把第三种状态带入核心契约。

[回到章导读](README.md) · [思考题](questions.md) · [过程图](figures.md) · [独立复盘](review.md#practice)
