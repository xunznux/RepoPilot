# D03 思考题 · 命令、装配与验收

[思考题总表](../questions.md) · [授权和装配](#q58) · [答复与进程](#q70) · [回放和真实验证](#q78)

用户在 Eino [锁定版本](../../../../../repos.lock#L5-L15) 查询根目录，定位 `compose/`。下文的 `E1` 指本次任务首次登记的可见目录清单，`call_001` 是用来演示配对的调用编号。第 61、65 题讨论包内运行时复用，当前 CLI 一次只接收一个问题。三个参考项目的对照入口见[第 07 节](../07-reference.md)，进程退出码和清单策略由 RepoPilot 自行定义。

<a name="q58"></a>

## 58 · 能否用 `--repo`、`--ref` 直接生成 `Scope`？

1. **答案与实现**　[prepareAsk](../../../../../cmd/repopilot/ask_input.go#L31-L74) 先校验输入，再用仓库名与完整提交共同选择清单记录。从命中记录复制权限。问题和模型均不能补写 allow。
2. **设计取舍**　同名仓库换提交可能已变更目录。固定提交可重放，代价是不能临时传分支名，升级需更新清单。
3. **其他方案**　常驻服务可由可信身份服务签发范围。WeKnora 对[`*MCPRegisteredTool` 分支](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L208-L216)先授权再验参数，防止暴露工具定义。这里授权的是仓库快照，凭据来源不同。

<a name="q59"></a>

## 59 · 仓库对了，提交不匹配，谁拒绝？

1. **答案与实现**　[入口测试](../../../../../cmd/repopilot/ask_input_test.go#L119) 覆盖错误提交。[executeAsk](../../../../../cmd/repopilot/ask.go#L24-L37) 在创建模型之前返回输入错误，退出 2，零外部请求。
2. **设计取舍**　提前拒绝能避免把不合法目标发给模型，诊断只给稳定类别，定位具体拼写需自行对照清单。
3. **其他方案**　也可在每次资源访问时才拦截，适合目标由模型动态发现的服务。[WeKnora 单项执行](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L637-L649) 通常会拦截未解析的引用。[`web_fetch` 遇到全部为页面句柄的情形](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L715-L728)交给工具逐项核验。固定目标已知时仍应提前查。

<a name="q60"></a>

## 60 · 清单有两个仓库，本次请求、工具和读取器分别拿什么？

1. **答案与实现**　[装配函数](../../../../../cmd/repopilot/ask.go#L60-L65) 只传选中的 Eino 记录，读取器和工具独立保存上限，`Run` 收到单仓 `Scope`。另一条记录仅参与清单校验。
2. **设计取舍**　path 单独不能确定仓库。单仓输入消除歧义，代价是无法在一次 ask 横跨两仓。
3. **其他方案**　[NewTreeReader](../../../../../internal/source/github/tree.go#L41) 接受多条记录，可为常驻服务复用对象缓存，但每次仍需限制任务范围。对照 WeKnora 的[会话绑定](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L113-L125)，带可变会话信息的工具不能照搬这种共享方式。

<a name="q61"></a>

## 61 · 把 ask 放入 HTTP 服务，哪些对象能复用？

1. **答案与实现**　[`Runtime`](../../../../../internal/runtime/native/runtime.go#L25-L49) 可复用并发安全的模型、只读声明和注册表查找方法。读取器可按权限上限与服务配置复用。每个 `Run` 新建任务状态。
2. **设计取舍**　省去反复装配和读树的成本，代价是维护共享对象的同步和隔离。并发安全取决于具体依赖，切片快照也没有深拷贝声明里的所有对象。
3. **其他方案**　每请求单独装配更容易隔离，当前 CLI 就这样做。Eino 的[图局部状态](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L329-L345)展示了另一种分离方式，复用图定义，各次运行单独累积消息。

<a name="q62"></a>

## 62 · 直接导出 `taskState` 和 `runAndBuildAnswer` 就能让 CLI 安全启动吗？

1. **答案与实现**　[`NewRuntime` 与 `Run`](../../../../../internal/runtime/native/runtime.go#L40-L88) 封装初始化，CLI 只提供 `Request`。只导出类型和方法，其他包仍无法填写私有字段。零值缺少初始消息、单仓范围、额度和查找方法。对外不开放历史、已用 ID 和证据表的写权限。
2. **设计取舍**　减少了忘设预算或复用上次 E1 的机会。代价是测试特殊余额时要进入包内，不能从 CLI 随意覆盖。`Run` 仍假设调用方可信，导出方法本身不构成鉴权。
3. **其他方案**　需要恢复时可设计带版本和校验的快照。Eino 的[工具重跑状态](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1203-L1229)保留已执行结果以避免恢复时重做，D03 无中断恢复契约。

<a name="q63"></a>

## 63 · 哪些字段真正属于 `Runtime`？

1. **答案与实现**　[字段定义](../../../../../internal/runtime/native/runtime.go#L25-L32) 是 model、specs 和 lookup。注册表通过绑定的 `Lookup` 方法可达。`Scope`、证据和剩余预算在任务中。
2. **设计取舍**　只保留读取入口，降低误改注册表风险。注册后还须遵守只读约定，绑定方法仍能观察接收者的变化。
3. **其他方案**　Eino [NewAgent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L312-L330) 把同一份工具配置交给模型和工具节点，便于组合图。D03 让 CLI 决定具体对象，循环靠窄接口读取。

<a name="q64"></a>

## 64 · 应用与运行时各负责哪些初始状态？

1. **答案与实现**　[命令包](../../../../../cmd/repopilot/ask.go#L24-L55) 选范围、建立依赖。[`Run`](../../../../../internal/runtime/native/runtime.go#L72-L88) 复制权限并建立 `user`、6/12 余额和空任务状态。[交付入口](../../../../../internal/runtime/native/delivery.go#L29-L38) 沿用可信编号或生成新编号。
2. **设计取舍**　不同入口共用初始规则，超时也有追踪标识。代价是预设额度需要在运行时统一调整。
3. **其他方案**　[WeKnora 的 `Execute`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L457-L475) 在引擎内构造会话输入后进入循环，适合已有会话上下文的服务。若由上层恢复历史，必须额外验证授权和证据的有效期。

<a name="q65"></a>

## 65 · A 用完工具额度，B 又收到 `call_001`，能执行吗？

1. **答案与实现**　能。[隔离用例](../../../../../internal/runtime/native/runtime_test.go#L126-L154) 中 A 执行 12 次，B 执行一次。第二次生成前各剩 5/0、5/11，两份 E1 分别列 compose/ 和 schema/。
2. **设计取舍**　任务独占集合让同号互不影响。需要多存一份任务状态，日志和外部索引关联时也必须带运行维度。
3. **其他方案**　同一任务并行处理时可让单一调度者维护集合。WeKnora [并行分支](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L320-L368) 按下标归集结果，适合完成顺序不定的任务。并发调度本身不会替代跨任务隔离。

<a name="q66"></a>

## 66 · ask 应按什么顺序装配？中途失败怎么办？

1. **答案与实现**　[executeAsk](../../../../../cmd/repopilot/ask.go#L24-L55) 依次准备输入、加载配置、构造客户端、注册工具、创建运行时、`Run`。失败就返回，尚未 `Run` 时没有业务 POST 或 GET。
2. **设计取舍**　先注册后取声明快照可避免工具已可查而模型不知情。每次启动都要完成这些本地步骤，服务化后可分离固定初始化。
3. **其他方案**　Eino [在构图时绑定工具](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L312-L326)便于在入口一次发现装配错误。动态加载则需确保模型声明和实际查找来自同一版本。

<a name="q67"></a>

## 67 · TreeReader、ListTree 与任务如何共同限制权限？

1. **答案与实现**　[registerAskTools](../../../../../cmd/repopilot/ask.go#L60-L65) 从锁记录构造读取器和工具上限。[`Execute`](../../../../../internal/tools/list_tree.go#L91-L113) 校验本次授权和具体路径，`ReadDir` 复核版本与可访问路径。`Scope` 只能在上限内取值。
2. **设计取舍**　越过工具直接访问读取器时仍有锁清单上限。但读取器看不到任务子集，工具仍须过滤可见项。检查分层会增加重复验证成本。
3. **其他方案**　可让独立资源服务验证每个带签名的请求，适合跨进程部署。WeKnora 的[调用前授权](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L208-L216)也贴近资源入口，但它没有这里的双层 Git 路径语义。

<a name="q68"></a>

## 68 · 为什么 reader.ReadDir 能复用同一个对象？怎样验证？

1. **答案与实现**　Go 方法值在求值时绑定接收者。[传入方法值](../../../../../cmd/repopilot/ask.go#L60-L65) 不会读取。单测注入同签名函数检查实参与调用次数，双根[回放](../../../../../cmd/repopilot/ask_replay_test.go#L52-L85)核对两次执行只需两次 GET。
2. **设计取舍**　共享缓存和限流期限，工具无须导入 GitHub 包。代价是函数值隐藏了接收者的寿命，重建读取器就丢掉复用。
3. **其他方案**　可定义带多个方法的读取接口，适合协同提供原文和目录。eino-ext [允许注入 HTTPClient](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L198-L213) 复用整套客户端策略。D03 只需一个目录方法。

<a name="q69"></a>

## 69 · 第一次 ask 是否应该自动运行 doctor？

1. **答案与实现**　不需要。[命令分发](../../../../../cmd/repopilot/main.go#L43-L61) 分开处理。make doctor 离线检查变量，Go 的 doctor 主动探测，ask 直接装配业务。
2. **设计取舍**　避免每道题额外消耗两次模型请求，代价是模型兼容性故障可能直到真实提问才暴露。
3. **其他方案**　部署时可独立做就绪探测。eino-ext [客户端构造](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L198-L214) 与 [`Generate`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L250-L258) 也分别处理配置和调用。换服务时单独验证闭环。

<a name="q70"></a>

## 70 · 已有 E1、E2，第三次生成失败，遇到 err 直接返回会丢失什么？

1. **答案与实现**　普通网络故障下，[交付层](../../../../../internal/runtime/native/delivery.go#L45-L53) 返回运行编号、`failed`、`dependency_error` 和两份定位，结论和缺口为空，同时返回 error。命令输出后退出 3。
2. **设计取舍**　保留可回查材料，避免把网络失败说成证据不足。调用者要同时处理返回值与错误。若原因是越权，定位也不交付。
3. **其他方案**　[WeKnora 循环](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L762-L768) 在内部返回状态和错误。[外层 Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L474-L489) 忽略该返回值，在失败时发错误事件并返回 nil 和错误。对外 API 若只给错误码，则需另提供经授权的运行查询。

<a name="q71"></a>

## 71 · 完整回答、缺证、部分回答、普通依赖故障各向哪里写？

1. **答案与实现**　四例均已启动。[`finishAsk`](../../../../../cmd/repopilot/ask_command.go#L17-L42) 向 `stdout` 写一份 JSON，依次为结论与定位、仅缺口、结论定位加缺口、失败状态与允许保留的定位。`stderr` 给运行编号和状态摘要，依次退出 0、0、4、3。
2. **设计取舍**　管道可以单独解析 JSON，操作者还能看到诊断。代价是合并两条流后无法把整段当单个 JSON 解析。
3. **其他方案**　[WeKnora 的事件交付](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L401-L425) 适合界面逐步呈现工具结果。改用事件流须定义结束标志、缺失事件和断连后的处理，CLI 暂用一次写入。

<a name="q72"></a>

## 72 · 为什么不直接编码 `core.Answer`？

1. **答案与实现**　[writeAskAnswer](../../../../../cmd/repopilot/ask_output.go#L45-L67) 逐层选择公开字段，空集合写成 []，只支持 tree 定位。遇到未知证据类型先拒绝整份映射。
2. **设计取舍**　内部新增字段不会自动泄露。代价是公开结构和映射都要维护，用[严格字段测试](../../../../../cmd/repopilot/ask_output_test.go#L18)防止多发或漏发。
3. **其他方案**　可专门定义对外版本化协议并生成转换代码。eino-ext [显式构造厂商消息](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 展示了相同的边界思路，目标是模型协议，字段集与 CLI 不同。

<a name="q73"></a>

## 73 · `status`、`stop_reason`、error 和退出码分别给谁？

1. **答案与实现**　[交付层](../../../../../internal/runtime/native/delivery.go#L47-L70) 用 `status` 说明完成程度、`stop_reason` 说明原因。error 供 Go 调用者分类。[`askExitCode`](../../../../../cmd/repopilot/ask_command.go#L49) 为 shell 编排提供信号。
2. **设计取舍**　例如 `partial` 没有 Go 错误却退出 4。多维表达避免混淆，维护时必须测试这些组合，不能只断言 err。
3. **其他方案**　HTTP 可用响应体承载业务状态，用 HTTP 状态码表达接入问题。WeKnora [用迭代结果与错误分别控制流程](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L762-L775)，没有本项目的 CLI 退出码。

<a name="q74"></a>

## 74 · 本地参数无效与第三次生成失败，何时写 JSON？

1. **答案与实现**　[`finishAsk`](../../../../../cmd/repopilot/ask_command.go#L17-L37) 按 `RunID` 分界。本地非法选项没有运行编号，只写诊断。运行中的生成故障有编号，即使 err 非空也要尝试交付失败答复。工具的 `BAD_ARGS` 则在任务内处理。
2. **设计取舍**　避免脚本收到虚构任务或丢掉真实失败，前提是运行时在首次外部操作前定好编号，缺号会影响判断。
3. **其他方案**　可定义显式的启动结果类型，避免约定空串。WeKnora [外层循环](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L762-L775) 将状态和错误一起返回内部调用方。[公开入口](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L474-L489) 另发失败事件，对外只返回错误，适合已有事件订阅者的服务。

<a name="q75"></a>

## 75 · 已经 `answered`，`stdout` 写入失败怎么办？

1. **答案与实现**　[`finishAsk`](../../../../../cmd/repopilot/ask_command.go#L31-L43) 向 `stderr` 补写诊断，进程退出 3，任务的业务判断仍是 `answered`。`stdout` 是程序向终端或管道的标准输出，接收方可能已经读到部分字节。
2. **设计取舍**　区分计算和交付能防止脚本误信残缺 JSON。代价是业务指标和命令是否成功需要分开统计。
3. **其他方案**　若目标是文件，可以先写临时文件再替换目标。WeKnora [通过事件发布工具结果](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L401-L425)，交付通道不同，不能从其业务完成推断本地管道成功。

<a name="q76"></a>

## 76 · 模型请求与写出答复都失败，是否重试？

1. **答案与实现**　不自动重发。[生成请求](../../../../../internal/model/generate.go#L31-L39) 关闭 SDK 内部重试。[部分写入测试](../../../../../cmd/repopilot/ask_command_test.go#L153-L181) 检查只写一次。普通失败退出 3，原有拒绝码 5 保留。
2. **设计取舍**　已经写出的半段 JSON 不能撤回，从头再写会拼坏同一条记录。避免二次副作用的代价是部分瞬时故障需要调用者重新运行。
3. **其他方案**　[WeKnora 在模型侧使用带重试的调用](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L939-L967)，适合有独立重试规则的生成操作。交付端只有在有幂等编号、确认和去重协议时才适合重发。

<a name="q77"></a>

## 77 · 同为 `failed` / `invalid_output`，如何区分格式错误与引用错误？

1. **答案与实现**　[`askExitCode`](../../../../../cmd/repopilot/ask_command.go#L49-L66) 通过 errors.Is 检查 `core.ErrInvalidCitation`。若候选含结论且每条至少含一个未知编号，则拒绝并退出 5。只有一条引用 E1 与 E9 的结论时，即使 E1 存在也属于此类。正文格式无法修复通常退出 3。
2. **设计取舍**　同一业务类别便于统计，调用方仍能决定是否停止自动操作。只存 `stop_reason` 会损失细节，需同时保留退出码或受控诊断。
3. **其他方案**　也可细分公开错误码，但会增加客户端分支。WeKnora 将[反复失败与没有进展](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L127-L136)分成两个停止原因，展示了按上层处置需要拆码的方式。

<a name="q78"></a>

## 78 · 双调用回放应该替换哪一层？

1. **答案与实现**　[interceptAsk](../../../../../cmd/repopilot/ask_test.go#L52-L76) 在 HTTP 传输层为模型与 GitHub 提供固定响应。由 runCLI 进入真实装配、循环、权限、缓存、序列化和交付。
2. **设计取舍**　固定响应能稳定重现错误顺序并观察发出的请求，需要维护样本和请求断言。它无法检验服务端是否主动调用。
3. **其他方案**　[Eino 的 TestReact](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react_test.go#L40-L81) 使用模拟模型与假工具，便于精确控制图走几轮。若也替换整段 `Run`，就测不到实际回填。

<a name="q79"></a>

## 79 · 最终回答正确能证明两次 `list_tree` 的配对吗？

1. **答案与实现**　不能。[双调用回放](../../../../../cmd/repopilot/ask_replay_test.go#L43-L86) 在放行最终响应前核对两条结果。根目录与 compose 子目录各有专属内容，能检出互换。
2. **设计取舍**　仅用终态断言，即使只收到第一份结果也可能答对。增加异参样本和逆序同参样本可分别验证内容与顺序，代价是多维护一份子树。
3. **其他方案**　[WeKnora 构造历史](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1085-L1119)时按步骤关联结果。可单测这一步定位局部错误，但还要查适配后内容，才能发现协议转换丢字段。

<a name="q80"></a>

## 80 · 首次回复含两个调用，第二次模型请求共有几条消息？

1. **答案与实现**　[第二次请求断言](../../../../../cmd/repopilot/ask_test.go#L167-L241) 核对五条。`system`、`user`、一条含两个调用的 `assistant`、两条分别带 ID 的 `tool`。声明单独传递，任务只存后四条。
2. **设计取舍**　一条助手消息能保持批次边界，结果逐项可追踪。代价是多个相同结果也会重复占用输入空间。
3. **其他方案**　Eino 的[任务输出切片](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1242) 同样按项构造消息。只有下游明确支持批量结果协议，才能考虑聚合为一个对象，不能在现有协议中直接合并。

<a name="q81"></a>

## 81 · 交换两个结果 ID，固定模型仍答对，测试怎样发现？

1. **答案与实现**　[逐项检查](../../../../../cmd/repopilot/ask_test.go#L207-L241) 同时对齐原始 ID、名称、参数、结果 ID、证据号、路径与清单。异参组预期 `call_001` 对根目录 E1，`call_002` 对子目录 E2。
2. **设计取舍**　集合相等无法识别置换。按位置比较能发现交换和重排，代价是顺序成为明确契约，将来并发也须按原序归集。
3. **其他方案**　[WeKnora 并行分支](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L320-L368) 将结果放回原下标。若协议允许乱序，可按唯一 ID 关联并比对内容与数量，但这会漏掉本项目要求检出的顺序变化。

<a name="q82"></a>

## 82 · 答复中有 E1 能证明真实模型主动查过吗？

1. **答案与实现**　不能。[TestAskLive](../../../../../cmd/repopilot/ask_live_test.go#L29-L39) 要求真实请求、模型自选工具、对应执行和后续回填，再由 [confirmsCompose](../../../../../cmd/repopilot/ask_live_test.go#L378-L401) 检查目标与提交。仅凭答复无法排除固定样本。
2. **设计取舍**　全过程观测能排除没调用工具就直接猜中的情况，无法观察模型内心依据，代价是真实联调有成本且存在波动，必须与回放分列。
3. **其他方案**　[Eino 的模拟生成](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react_test.go#L50-L75) 能验证接收到工具调用后的控制逻辑，却预设了调用决定。强制点名也适合探测协议，但不能证明自主选择。

<a name="q83"></a>

## 83 · 在哪些位置观察返回、执行和回填？

1. **答案与实现**　[runObservedAsk](../../../../../cmd/repopilot/ask_live_test.go#L49-L80) 复用装配函数，包装 `Generate`、`Lookup` 和 `Execute`，记录调用与实际结果，再在 [`RoundTrip`](../../../../../cmd/repopilot/ask_live_test.go#L236-L269) 核对后续请求副本。另跑 CLI 检查进程输出。
2. **设计取舍**　能分辨模型没提议、工具没执行和适配器漏传三种故障。测试临时替换默认传输层，需串行并在退出时恢复。
3. **其他方案**　[eino-ext 的生成回调](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L792) 在请求前后提供观察入口，便于复用。单看模型层回调无法证明 Go 目录工具实际执行。

<a name="q84"></a>

## 84 · 只记录调用总数足以证明严格配对吗？

1. **答案与实现**　不足。[checkHistory](../../../../../cmd/repopilot/ask_live_test.go#L276-L337) 每次从空集合扫描整份历史，检查同轮及跨轮重号，逐项核对执行结果。重发相同历史本身合法。
2. **设计取舍**　两个请求同号且各自结果也同号，数量和逐对相等均能通过。[重号反例](../../../../../cmd/repopilot/ask_proof_test.go#L151) 可查出这种漏检。完整扫描会随历史增长增加工作量。
3. **其他方案**　WeKnora [清理消息时保留被引用的工具请求](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sanitize_messages.go#L32-L51)，可避免合并丢失配对。检查存在性仍弱于证明每次执行的内容与身份完全一致。

<a name="q85"></a>

## 85 · 怎样保留验收依据又不泄露敏感内容？

1. **答案与实现**　[观察器](../../../../../cmd/repopilot/ask_live_test.go#L69-L80) 在内存中用原值核对，日志只给轮次、序号、路径与结果类别，以及[成功摘要](../../../../../cmd/repopilot/ask_live_test.go#L35-L39)里的运行编号、计数和格式修正标记。缺少可读副本或匿名读取携带认证头时，[反例测试](../../../../../cmd/repopilot/ask_proof_test.go#L129)要求阻断。
2. **设计取舍**　保留分类可区分部分故障，无法事后还原未记录的路径或格式错误。需要更多信息时先增加受控类别，不能直接打印会话。
3. **其他方案**　[WeKnora 对敏感工具的追踪](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L83-L107) 只选参数键等摘要并保留调用 ID，利于跨事件定位。这里连模型给出的 ID 也不直接记录，改用本轮序号。

[思考题总表](../questions.md) · [第 86–88 题](02-recovery.md#q86) · [实现追问](../details.md)
