# D01 · 从两次探测复习模型协议

[章导读](README.md) · [设计问答](details.md) · [读图与版本对照](figures.md) · [独立复盘](review.md#practice)

看到 `named_tool_available=true`，你能证明客户端点名了 `list_tree`，还是只能证明模型回了这个名字？先在纸上画出请求，再检查答案中的观察位置。

<a name="index"></a>

下表收齐[学习记录](../../../PROGRESS.md#d01-learning)、章内练习和[旧版练习](../../../blog/repopilot/d01.html#try)。开工记录 `00b550c` 和收尾记录沿用了同一个第 2 题号，题干不同，两版都保留。Q01–Q21 是本次增补的检索号。结论按 `192b08d` 的非流式 `doctor` 判断，执行与回填另标阶段。参考源码说明实际行为，适用条件是结合本例的分析。

| 来源 | 先挑一道题 |
| --- | --- |
| 开工画图与自测 | [01 两条报文](#q01) · [02 自测 1](#q02) · [03 自测 2 开工版](#q03) · [04 自测 2 收尾版](#q04) |
| 学习记录中的四问 | [05 模型与 Go](#q05) · [06 选错目标](#q06) · [07 同一句话](#q07) · [08 第二项截断](#q08) |
| 六个技术小节 | [09 编号类型](#q09) · [10 可选路径](#q10) · [11 候选名单](#q11) · [12 联合类型](#q12) · [13 重定向](#q13) · [14 用量](#q14) · [15 空对象](#q15) |
| 复盘两问与综合题 | [16 请求证明](#q16) · [17 长度上限](#q17) · [18 四组返回值](#q18) |
| 旧版练习的三个单变量对照 | [19 看似完整](#q19) · [20 省略正文](#q20) · [21 同名同参](#q21) |

<a name="q01"></a>

## 01 · 开工画图。问候和查目录的请求分别带什么？

1. **答案与实现**　沿[双探测图](figures.md#probes)画两条往返。`probeText → Generate → 仅一条 user → stop + 正文`。问候通过才有 `probeNamedTool → Generate → 新的 user + 工具声明 + 点名对象 → tool_calls + 调用列表`。两条路都经过 [buildRequest](../../../../internal/model/request.go#L15-L41)、SDK、[fromResponse](../../../../internal/model/response.go#L19-L53)。类型顺序是 `[]core.Message + ...core.Option → ChatCompletionNewParams → SDK → ChatCompletion → core.Message`。组装失败不发请求。问候返回正文却以 `length` 结束时，`probeText` 拒绝，不再探测工具。点名回复若参数只有 `{`，则停在适配器。
2. **设计取舍**　两次实验共享客户端，各自只带一条用户消息，避免上一次问候影响工具选择。分别定位故障要付出两次成功请求的时间和费用。两次都通过也没有目录内容。
3. **其他方案**　Eino 的 [WithTools](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L90-L103) 支持把工具绑定到返回的模型实例，适合反复使用同一组能力。这里两次要求不同，[按次传选项](04-client.md#lifetimes)更方便对照请求。

<a name="q02"></a>

## 02 · 自测 1。HTTP 200 且外层 JSON 合法，arguments 还会出错吗？

1. **答案与实现**　会。`"arguments":"{"` 里有一个合法的字符串，内容只有左花括号。[fromToolCalls](../../../../internal/model/response.go#L106-L136) 调用 [validToolArguments](../../../../internal/model/message.go#L108-L111) 检查 JSON 合法性和去掉空白后的首字节是否为 `{`。`null`、数组和残缺内容都不合格。点名探测再把合格对象解码成 map，拒绝 nil。`{}` 得到长度为 0 的非 nil map，可以通过。
2. **设计取舍**　通信成功、响应结构有效、参数对象可解析各有不同的判据。多验一层可以在交出消息前定位坏项，代价是具体工具以后还要检查字段语义。[空对象反例](#q15)说明两次检查分别能发现什么。
3. **其他方案**　eino-ext [转换列表](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L367)时把参数字符串交给通用表示，便于在下游选择解码方式。若只在执行时发现坏参数，单独跑探测就难以证明返回对象完整。

<a name="q03"></a>

## 03 · 自测 2（开工版）。同一轮两次调用同名函数，靠什么认领结果？

1. **答案与实现**　助手消息里的 `ToolCalls[i].ID` 对应另一条 `role=tool` 消息的 `ToolCallID`。第二项编号为 `call_008`，第二份结果就带这个原值。[D01 只提供往返转换](01-messages.md#identity)，[D03 才按项组装并回填](../D03/02-messages.md#pair)。
2. **设计取舍**　名字决定调用哪个函数，路径决定查哪里。两者都可能相同。保留身份能避免错配，应用也必须保存原助手消息和各项编号，不能只存最后一份输出。
3. **其他方案**　Eino 的 [ToolMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1157-L1169) 也显式接收编号。固定批次内可用下标归集完成顺序不同的结果，但发回模型时仍须按原协议写回编号。

<a name="q04"></a>

## 04 · 自测 2（收尾版）。只发送 required 能证明按名选函数吗？

1. **答案与实现**　不能。即使只声明一个工具，[namedToolChoice](../../../../internal/model/tool_choice.go#L33-L41) 也要求强制模式下显式传一个名字，才编码为 `{"type":"function","function":{"name":"list_tree"}}`。只强制却没点名会得到字符串 `"required"`。
2. **设计取舍**　唯一候选使两种请求很可能收到同一回复。保留两种表达可以分别验证能力，代价是调用方要说清意图，测试也要[检查实际报文](../../../../internal/model/generate_test.go#L94-L125)。
3. **其他方案**　eino-ext 的 [populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1067-L1098) 在只有一个声明时也能推得名字。这样少写一次名称，本例却需要刻意区分“必须调用”与“必须点名”。

<a name="q05"></a>

## 05 · 查询根目录时，模型和 Go 程序怎样协作？

1. **答案与实现**　应用在 `messages` 里问问题，在 `tools` 中列出可用函数，用 `tool_choice` 指定选择要求。模型交回助手消息，其中含编号、名称和参数。[doctor 检查每一项](../../../../cmd/repopilot/doctor.go#L76-L114)后报告能力。直到 [D02](../D02/README.md#sequence) 才从 Go 实际查目录，[D03](../D03/README.md#sequence) 才把结果再交给模型。
2. **设计取舍**　模型提出动作，持有清单和访问能力的应用决定是否允许。只探测协议能把模型故障和 GitHub 故障分开，也意味着 `doctor` 成功仍不能回答 `compose/` 是否存在。
3. **其他方案**　Eino 在[模型回复后选分支](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L369-L384)，[工具之后通常回到模型](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L427-L448)，适合验证连续交互。要证明底层能否按名发出请求，单独观察两次探测更容易找出第一处分歧。

<a name="q06"></a>

## 06 · 只想列目录却返回 read_file，违反 required 吗？

1. **答案与实现**　假设实际发送了 `list_tree` 和 `read_file`，强制任选时选择后者符合选择要求，但不能证明列过目录。若它没在本轮名单内，或[显式点名](03-tool-choice.md#request)了 `list_tree`，就不合格。两个名字是教学输入。
2. **设计取舍**　[筛选工具](../../../../internal/model/tool.go#L13-L36)只限制可选动作，无法保证选择切题。给模型自由有助于探索，应用还需检查候选、授权和回答依据。D01 探测明确只接受一个指定名字。
3. **其他方案**　eino-ext [支持显式允许列表](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1090-L1104)。服务支持该语法时可以保留完整声明再限定子集。RepoPilot 先过滤声明，减少对这一扩展的依赖。

<a name="q07"></a>

## 07 · 两次都回“好的，我来帮你查询。”，为什么只通过一次？

1. **答案与实现**　假设两份都是正常结束的助手文本，没有调用。分别送进两个[探测函数](../../../../cmd/repopilot/doctor.go#L46-L98)，问候去掉空白后仍有正文且以 `stop` 结束，可以通过。点名探测看不到结构化调用，返回错误，命令退出 3。
2. **设计取舍**　文本能力检查到能正常生成文字为止，工具能力另有判据。这样不必对问候语措辞打分，但不能证明文字有用。若声称以 `tool_calls` 结束却给出空列表，[适配器会更早拒绝](../../../../internal/model/response.go#L79-L85)。
3. **其他方案**　[通用转换器](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818)可以把内容、调用与结束原因一并保留给应用判断。若只用“正文非空”这个共同条件，会把一句意愿误当成动作。

<a name="q08"></a>

## 08 · 第一项有效，第二项参数截断，能先交出第一项吗？

1. **答案与实现**　不能。第二项只剩 `{` 时，列表转换返回 `nil` 和带 `tool_calls[1]` 的错误，[fromResponse 返回消息零值](../../../../internal/model/response_test.go#L204-L215)。按名探测没有收到可检查的调用，工具还没执行。
2. **设计取舍**　首项可能本身有效，丢掉它确实浪费了这部分输出。但单独交出首项会改变这一轮的含义。交出完整助手请求却只回复一个结果，还会留下未配对的第二项。
3. **其他方案**　WeKnora 在[执行前检查长度截断](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L243-L264)，把可能残缺的调用转入失败处理，适合需要继续记录步骤的应用。它依据结束原因。本题结束原因正常，只能靠逐项解析发现残缺。

<a name="q09"></a>

## 09 · 第 1 节。SDK 显示的编号都是 7，字符串和数字都能用吗？

1. **答案与实现**　只接受 `"7"`。[isJSONString](../../../../internal/model/response.go#L139-L143) 回看原始 JSON，拒绝数字 `7`。另一个[往返用例](01-messages.md#roundtrip)要求 `"007"` 完整保留三个字符。
2. **设计取舍**　只看解码后的 Go 字符串会掩盖类型变化，转整数还会把两个编号合并。严格检查需要底层能提供原始类型，也会拒绝宽松服务的非标准编号。
3. **其他方案**　WeKnora 的 [Ollama 适配](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L413-L437)遇到缺号可用函数下标生成字符串，适用于相应协议的兼容处理。这里缺号、数字和前导零是三种问题，补号无法验证原编号是否被原样传递。

<a name="q10"></a>

## 10 · 第 2 节。删掉 required 数组，省略 path 与传空串等价吗？

1. **答案与实现**　按修改后的声明，`{}` 合法，`{"path":""}` 仍违反 `minLength: 1`。两者都是完整对象，都能通过点名探测。真正的 [list_tree 参数解析](../../../../internal/tools/list_tree_args.go#L19)要求给出非空路径。
2. **设计取舍**　必填控制字段是否出现，长度约束只检查已经出现的值。区分两者让协议能表达可选但非空的字符串，代价是维护者必须同步声明和执行约束。题中只改声明，没有更改工具行为。
3. **其他方案**　Eino [允许简写或直接提供 Schema](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L250-L334)。简写利于把常用规则集中生成，手写 Schema 更灵活，也要自行补齐必填和额外字段策略。见[两种入口](02-schema.md#types)。

<a name="q11"></a>

## 11 · 第 3 节。允许名单顺序和声明相反，到底发哪几个名字？

1. **答案与实现**　强制调用，依次声明 `list_tree、read_file、search_code`。不指定名字时三项原序发送。只允许 `search_code、list_tree` 时，输出 `list_tree、search_code`。两次都用 `"required"`。[测试](../../../../internal/model/tool_test.go#L17-L69)按声明顺序核对。
2. **设计取舍**　名单用于判断成员资格，遍历声明才能让输出稳定，还能跳过未入选工具的转换错误。代价是要先建集合再扫描声明，不能靠名单顺序表达偏好。
3. **其他方案**　Eino 的 [WithToolChoice](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L154-L164)保留允许名称，具体协议由组件映射。支持 `allowed_tools` 的服务可以把候选放在策略里，客户端不用裁剪全部工具描述。

<a name="q12"></a>

## 12 · 第 3 节。tool_choice 为什么不用 any、封闭接口或泛型？

1. **答案与实现**　核心层保留策略和名字，适配器选 [SDK 联合类型](../../../../internal/model/tool_choice.go#L11-L41)的一个分支。零值省略。字符串模式放在 `OfAuto`，点名对象由构造函数生成。[序列化测试](../../../../internal/model/tool_choice_test.go#L84)看最终 JSON。
2. **设计取舍**　SDK 已处理多种形状的编码。复用它减少手写转换，代价是字段名未必直观，且 Go 结构体仍可能被填入多个分支，须测试冲突和省略。
3. **其他方案**　`any` 太宽，封闭接口要维护额外实现，泛型约束更适合编译时限制参数类型。eino-ext [直接组装策略对象](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1080-L1104)也能表达新扩展，适合底层客户端支持多种动态形状的情况。

<a name="q13"></a>

## 13 · 第 4 节。配置 B 收到同主机 307，两个路径各收到几次？

1. **答案与实现**　按题设推演，B 的原路径收到一次，目标零次。[双客户端用例](../../../../internal/model/client_test.go#L17-L79)核对配置隔离，另一个[单客户端用例](../../../../internal/model/client_test.go#L114-L127)验证 307 拒绝与错误脱敏。`NewChatModel` 配置 [CheckRedirect](../../../../internal/model/client.go#L50-L53)，拒绝转发，提示检查基地址。
2. **设计取舍**　同一主机的另一条路径也可能由其他服务处理。阻止跟随可以免于把消息和认证信息转交给未知处理方，代价是地址迁移时要更新配置。初始地址仍要由使用者确认可信。
3. **其他方案**　Go 的 `http.Client` 默认可以跟随重定向，307 在正文可重放等条件满足时会保留方法和正文。受控网关可另设严格目标白名单，允许已知迁移，但须验证每一跳的目标和凭据范围。[本章客户端取舍](04-client.md#attempts)还把自动重试与重定向分开处理。

<a name="q14"></a>

## 14 · 第 5 节。usage 缺失和服务明确上报三个零，哪份会被拒绝？

1. **答案与实现**　其余字段合法时两份都能交付。[fromTokenUsage](../../../../internal/model/response.go#L145) 对缺失或不完整的统计返回 `nil`，完整的零计数对应非空指针。[测试](../../../../internal/model/response_test.go#L121)分开验证。
2. **设计取舍**　缺统计不改变调用对象，却会影响成本解释。区分未知和零能避免低估，代价是读取前多判断一次。只有缺省和零确实等价时才适合合并。
3. **其他方案**　eino-ext [将用量转换交给专门函数](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L806-L818)。若要保留不完整统计，还可给三个计数分别增加有效标记。这能利用部分信息，统计逻辑也要逐字段处理未知。

<a name="q15"></a>

## 15 · 第 6 节。把第二项参数换成空对象，能通过自检吗？

1. **答案与实现**　能，前提是名称、编号和结束原因等都正确。`{}` 解到 Go 的 map 后长度是零，值仍非 `nil`。[探测检查](../../../../cmd/repopilot/doctor.go#L100-L114)通过。[直接执行对照](figures.md#arguments)则因缺少 `path` 返回 `BAD_ARGS`，读取零次。
2. **设计取舍**　探测只承诺协议层能提出可解码的请求，工具在所有调用路径上统一验证自己的字段。这样更换工具无需改通用适配器，但探测成功不能被解读为“参数可执行”。
3. **其他方案**　可以在探测末尾再用 Schema 验参，能提前发现模型漏填字段，却无法证明有读取权限。Eino 的[任务参数处理入口](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L959-L971)允许应用在构造执行任务时介入，适合希望集中处理多类工具的系统。

<a name="q16"></a>

## 16 · 闭卷一。工具名答对了，还差哪两份证据？

1. **答案与实现**　查发出的 `tools` 和 `tool_choice`，再逐项核对返回名。若两项候选都已发出且策略为 `required`，`read_file` 是合法选择。若点名 `list_tree` 就是错名。[请求对照](03-tool-choice.md#assertion)能区分这个差别。
2. **设计取舍**　固定模拟服务的响应，只去掉点名参数，检查收到的 HTTP 报文才能抓到回归。对报文做断言维护成本较高，且只能证明本地编码正确，真实服务是否遵循还要另验。
3. **其他方案**　像 [WeKnora 的两轮模拟](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama_native_id_test.go#L16-L80)那样在后续请求中检查原编号，可以验证另一种协议承诺。只看最终文本无法定位客户端丢字段还是服务选错工具。

<a name="q17"></a>

## 17 · 闭卷二。同为 length，只有文本和另带两项调用分别在哪里停？

1. **答案与实现**　去掉空白后仍有正文、无调用时，[validateChoice](../../../../internal/model/response.go#L79-L97) 允许交出正文和原因。问候要求 `stop`，点名要求调用，两者都不过。有调用时转换先拒绝，探测函数只收到错误和零值。
2. **设计取舍**　文本有机会供别的上层展示不完整草稿。调用一旦执行就可能产生副作用，不能从眼前两项齐全推出整份请求齐全。分开处理使上层仍须检查结束原因。
3. **其他方案**　可以对所有 `length` 一律拒绝，简化调用方但失去部分文本。WeKnora 的[截断分支](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L252-L263)还保留执行步骤的失败信息，便于后续解释。

<a name="q18"></a>

## 18 · 综合题。只改第二项，哪一层还能看到第一项？

1. **答案与实现**　沿[四组输入](review.md#practice)从同一基准出发。首项为根目录，第二项正常查询 `schema` 时，列表转换和点名探测各看到两项，退出 0。A 的 `{` 使转换交出零项，退出 3。B 的 `read_file` 能交出两项，点名时拒绝第二项，退出 3。C 的 `{}` 仍交出两项，退出 0。四组读取远端仓库的次数均为零。
2. **设计取舍**　按[最早能作判断的位置](05-response.md#rejection)区分格式和业务错误，可避免通用适配器硬编码工具名。终端使用较少的退出码，代价是诊断还需结合失败阶段与下标。
3. **其他方案**　把被允许的名字传给响应转换器也能提前拒绝 B，但会让通用层依赖本次任务。eino-ext [在响应转换时映射通用消息](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818)，也把本次探测目标留给调用者。

<a name="q19"></a>

## 19 · 旧版变体一。两项都闭合了，服务仍报告 length，能交付其中一项吗？

1. **答案与实现**　不能。[结束原因检查](../../../../internal/model/response.go#L79-L92)早于逐项解析。即使两段参数都能解析，转换也没有交给探测层任何一项。
2. **设计取舍**　参数局部完整无法证明没有第三项。整批拒绝会损失有效内容，换来一条可以明确说明的停止条件。
3. **其他方案**　若服务支持有明确完成标记的分步协议，可按已经确认的独立步骤推进。当前非流式回复没有提供这种保证。对照 [WeKnora 对残缺写入的说明](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L252-L264)。

<a name="q20"></a>

## 20 · 旧版变体二。两个调用仍有效，删掉助手说明正文呢？

1. **答案与实现**　可通过。只要 `finish_reason=tool_calls` 且有合法列表，正文可缺省或为 `null`。[本地响应样本](../../../../internal/model/response_test.go#L73-L119)直接覆盖无说明正文的情况。名字、编号和实参仍逐项检查。
2. **设计取舍**　独立承认结构化动作，不强迫服务生成无用的铺垫。下游不能再把空正文统一解释为没有回答，必须先识别调用列表。
3. **其他方案**　Eino 的 [AssistantMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1126-L1134)也分别接收内容和调用。需要展示理由的应用可另外要求一段说明，但会增加协议约束，仍须检查动作本身。

<a name="q21"></a>

## 21 · 旧版变体三。两项都改查根目录，调用会被合并吗？

1. **答案与实现**　不会。[列表转换](../../../../internal/model/response.go#L106-L136)保留 `call_007`、`call_008` 和原顺序。D01 只检查两项。后来的[双根回放](../D03/02-messages.md#pair)使用另一组编号，实测两次执行、两条工具消息，共用一份 E1。
2. **设计取舍**　保留两个请求身份才能证明两者都得到回应，代价是消息里会出现重复内容。缓存可以复用读取，不能替代回填。
3. **其他方案**　Eino [按任务下标写出携带调用 ID 的消息](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1243)。若底层做相同只读操作合并，还得按原调用分别分发结果，并在各自授权下过滤。

[返回题目索引](#index) · [继续追问设计](details.md) · [核对图中职责](figures.md)
