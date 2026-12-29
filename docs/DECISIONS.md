# 工程决策

按时间倒序记录工程取舍。每条包含当时的问题、选择依据、已知结果和重评条件。结果可包含决策之后的复测，历史提交用 `git log --oneline -- docs/DECISIONS.md` 追踪。标为「回看」的内容是根据现有代码和证据补充的分析。

<a name="adr-014"></a>

## ADR-014 · D02 · 加载清单时拒绝同仓重复和相互覆盖的 allow 规则

- **问题**　`416aeed` 允许 `flow/` 与 `flow/xx/` 并存，`flow/other/` 仍能通过入库范围检查。子项容易让配置者误以为已经收窄授权。若自动取最窄范围，删除子项后权限又会扩大。选择在 [LoadLock](../internal/source/github/lock.go#L74) 中拒绝整份冲突清单，由配置者明确保留哪条授权。
- **选择**　[validateAllow](../internal/source/github/lock.go#L87) 在单个仓库内逐对比较，任一方覆盖另一方就报告两个下标。文件只按全名匹配，目录按含末尾 `/` 的前缀匹配。`flow/` 覆盖 `flow/a.go`，与 `flow_extra/` 可并存。不同仓库独立检查。[入库规则](../internal/source/github/lock.go#L125) 复用同一覆盖判断，只要求有一条读取授权覆盖它。
- **影响与证据**　旧配置若存在重叠需先消除歧义。正式清单无需修改。[清单测试](../internal/source/github/lock_test.go#L65)覆盖重复、父子互换和相似名称，[命令测试](../cmd/repopilot/doctor_test.go#L38)确认第二个仓库授权冲突时退出 2，模型请求数为零。运行时路径权限另验。
- **代价与重评**　每个仓库有 n 条规则，最多检查 n(n−1)/2 对。当前两仓分别只有 6 条和 5 条，逐对检查可保留顺序与原下标。若规则量增长且实测加载变慢，再评估对携带下标的副本排序，复测相同配置、诊断位置和继承顺序。若需回退到旧加载器，先确认清单无重叠，避免旧版静默接受宽泛授权。

<a name="adr-013"></a>

## ADR-013 · D02 · list_tree 严格解码实参，失败时丢弃部分结果

- **问题**　[D01 的模型适配器](../internal/model/response.go#L126)会保留 `{"path":".","limit":10}` 这样的调用原文。执行时 [list_tree 的声明](../cmd/repopilot/doctor.go#L76)只允许一个非空字符串字段 `path`。若静默忽略 `limit` 或将数字转成路径，执行内容可能偏离调用方的请求。
- **选择**　[parseListTreeArgs](../internal/tools/list_tree_args.go#L15) 直接接收原始字节，用标准库 `encoding/json/v2` 解码到专用结构体，保留严格大小写和拒绝重复键的默认行为，显式拒绝未知字段。再检查 `Path` 非空。失败时丢弃已填入的字段，用固定错误提示参数规则，避免回显解码错误中的外部文本。
- **代价与边界**　严格拒绝会让部分可猜测的实参也要由调用方修正。参数声明和解析逻辑需要同步维护。[解析测试](../internal/tools/list_tree_args_test.go#L10)区分字符串 `"123"` 与数字 `123`，保留空格和上级路径段供授权检查。解析成功只说明格式符合要求。接入 `Execute`、返回 `BAD_ARGS` 和验证越权时零请求均待完成。
- **重评与回退**　若第二个工具也要求相同的严格解码行为，再按 [D02-P07](PROGRESS.md#d02-p07) 提取公共函数，保留各工具的业务检查。提取前后分别复测未知字段、重复键和各自的路径语义。若差异需要靠工具名分支处理，可退回各自的私有解析函数。

<a name="adr-012"></a>

## ADR-012 · D02 · 注册时按名称绑定工具，按注册顺序保存声明

- **问题与选择**　发送请求时要列出工具声明，收到 `list_tree` 时要找到唯一的执行对象。[Registry](../internal/tools/registry.go#L25) 在装配时取一次 `Spec()`，检查名称后才写入 `map[string]core.Tool` 和 `[]core.ToolSpec`。重名返回可识别的错误，保留原工具。未知名称查找失败，不回显模型输入。工具选择和资源授权仍由调用方与工具检查。
- **取舍**　直接遍历 map 无法保证顺序，按名称排序会改变装配顺序。最初考虑保存名称切片，但每次列举都要重新调用各工具的 `Spec()`。保存声明会多占用描述和参数指针的空间，换来每轮都能使用注册时的声明。[Specs](../internal/tools/registry.go#L70) 复制外层切片，沿用 [WithTools](../internal/core/model.go#L42) 的嵌套参数只读约定。
- **证据与边界**　[重名测试](../internal/tools/registry_test.go#L27)查回并执行第一个对象，[声明测试](../internal/tools/registry_test.go#L114)验证逆字典序注册和返回切片隔离。启动时串行注册，完成后支持并发读取。未提供并发写入、注销或优先级，注册表也不保证具体工具的执行线程安全。
- **重评与回退**　若需要在两次模型请求之间刷新工具，先验证在途调用能否继续使用原声明对应的对象。可按任务重建注册表，保留旧表直到该轮结束。若改用名称列表按需生成声明，需要复测工具方法的并发安全、名称一致性和输出顺序。

<a name="adr-011"></a>

## ADR-011 · D02 · 工具声明复用 ToolSpec，执行时分开传入授权范围和实参

- **场景与选择**　`list_tree` 收到 `{"path":"."}` 时，只有应用知道要读哪个提交。把仓库和 SHA 也放在模型参数里会混淆授权来源，绑定在工具实例里又要随任务切换实例。[Tool](../internal/core/tool_execution.go#L9) 用 `Spec()` 提供 D01 的声明，每次执行单独接收上下文、应用指定的 [Scope](../internal/core/scope.go) 和本次 JSON 实参。调用方保留名称与调用 ID，执行结果用 [ToolResult](#adr-010) 表示。
- **代价与边界**　`core.Repo` 表达任务范围，GitHub 的 [Repository](../internal/source/github/lock.go#L23) 表达已解析的清单。后续装配时需要显式转换，换来核心包不依赖 GitHub。按值传递仍会共享切片，调用双方要只读使用。工具还须在访问前校验范围和实参。
- **证据与重评**　[包外测试](../internal/core/tool_execution_test.go#L57)中同一工具声明可交给模型选项，固定实参切换模拟提交后证据 SHA 随之改变。尚未验证真实授权。如果后续实现需要修改范围，先在装配边界复制嵌套切片，复测不同任务间的隔离与竞态。

<a name="adr-010"></a>

## ADR-010 · D02 · 工具执行结果命名为 ToolResult

- **选择与依据**　技术方案修订 150 的 `Observation` 沿用 ReAct 术语。D02 还要求脱离模型直接调用 `list_tree`，此时 `ToolResult` 能直接说明返回值来自工具执行。开发者确认在 [Tool.Execute](feishu/TECHNICAL_PLAN.md#chapter-02) 和[结果定义](feishu/TECHNICAL_PLAN.md#chapter-03)中统一使用这个名字。
- **影响与边界**　修订 151 只改类型名，保留字段、错误语义和 JSON 示例。结果描述本次目录查询，外层再用调用 ID 组装 [RoleTool 消息](../internal/core/message.go#L56)。改名时尚无 Go 实现，无需迁移调用方。若以后引入其他来源的观察数据，再按实际共用字段评估是否抽象。

<a name="adr-009"></a>

## ADR-009 · D01 · 在模型请求前校验仓库清单，按用途选择输出字段

- **场景与风险**　`make verify` 能检查项目中的清单，但用户可以直接运行二进制。清单损坏时仍发请求会消耗模型额度。若忽略拼错的 `index_include`，本想限制索引的配置还会被当成省略字段而继承全部读取范围。
- **选择与代价**　按[方案第 02 章](feishu/TECHNICAL_PLAN.md#chapter-02)将 [LoadLock](../internal/source/github/lock.go) 放在 `internal/source/github`。Go 1.27 标准库 `encoding/json/v2` 严格解码，拒绝重复键和未知字段。只接受首版两个仓库，版本从文件读取。入口在两项探测前校验整份清单，报告只取 `Revision` 中的仓库名和 SHA。新增字段或仓库时必须同步修改校验和测试。
- **结果与边界**　[命令测试](../cmd/repopilot/doctor_test.go)覆盖清单缺失、损坏、第二个 SHA 无效和索引越权，均退出 2 且模型请求数为零。成功时按文件顺序展示两份版本。检查覆盖格式和声明范围，提交存在性、实际读取权限与展开后的文件筛选还要在访问时验证。
- **重评与回退**　若未来版本允许增减授权仓库，再调整首版集合约束，补测新旧版本清单及未授权仓库。配置更新失败时恢复已验证的清单，重新运行 `make verify` 和 `doctor`，不回退到默认分支。

<a name="adr-008"></a>

## ADR-008 · D01 · 显式配置 Chat 实例，隔离凭据

- **场景与风险**　D01 要切换配置复测同一套对话能力。同一进程下，[SDK 顶层客户端](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/client.go#L70-L118) 默认合并环境中的地址、凭据和附加请求头。即使模型名正确，请求也可能带上另一项服务的配置。同主机的两个路径也可能属于不同服务，307 重定向可转发原请求正文。
- **选择与时机**　让 [NewChatModel](../internal/model/client.go) 按值接收具名的 `ChatConfig`，校验后用基地址、模型 ID 和凭据创建独立的 `ChatCompletionService`，返回 `core.Model`。构造不发请求，HTTP 客户端拒绝重定向，调用方须直接提供可信的最终基地址。工具和策略按 [ADR-006](#adr-006) 逐次传入。配置隔离今天就能检验，新增厂商会带来哪些协议差异仍未知，暂缓拆分共享客户端，详见[多厂商取舍](PROGRESS.md#d01-provider-design)。
- **结果与影响**　[本地测试](../internal/model/client_test.go) 中两个服务并发时各自只收到预期请求，12 个无效配置在构造时被拒绝，307 的目标未收到请求。需要配置正确的最终路径，无法依赖网关自动跳转。[CLI 配置检查](../cmd/repopilot/main_test.go) 覆盖环境变量缺项和格式错误。二进制切换两组本地配置后，均通过[文本与按名探测](../cmd/repopilot/doctor_test.go)。两次请求各自记录服务端返回的模型 ID，避免按别名合并不同响应。开发者[实测](PROGRESS.md#d01-live-probes)两项均通过，两次响应的模型 ID 均为 `MiniMax-M3.1-Flash`。第二个真实模型未联调。
- **重评与回退**　若需要 SDK 的其他服务，可在适配层换用关闭环境默认值的客户端，保留显式配置与重定向保护。复跑双实例及重定向测试，再用真实 doctor 验证文本和按名调用。

<a name="adr-007"></a>

## ADR-007 · D01 · 在适配层复用官方 SDK 的 tool_choice 联合类型

- **场景与问题**　Chat Completions 的 `tool_choice` 可以省略、传字符串或传指定函数对象。当只声明 `list_tree` 时，`"required"` 也可能返回它。只核对回复会把“至少调用一个”误当成“能指定函数”。
- **选择与代价**　按技术方案第 02 章锁定 `github.com/openai/openai-go/v3 v3.111.0`。在 `internal/model` 将逐请求策略映射为 [ChatCompletionToolChoiceOptionUnionParam](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L3659-L3691)，仅强制且显式指定一个名称时构造函数对象。`any` 允许错误类型通过编译，自建联合类型要重复维护编码。复用 SDK 增加版本依赖，[MarshalUnion](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/param/encoder.go#L151-L176) 只在编码时检查分支互斥，策略取值、候选与响应仍由应用检查。见 [D01 选型对比](PROGRESS.md#d01-tool-choice)。
- **结果与影响**　[序列化测试](../internal/model/tool_choice_test.go) 覆盖省略、字符串、对象和分支冲突。[HTTP 测试](../internal/model/generate_test.go) 同时核对请求与响应。曾用 `go test -overlay` 去掉点名参数，模拟回复不变，测试仍检出 `tool_choice` 错误。本地测试证明请求按预期编码。开发者用 `MiniMax-M3.1-Flash` [实测点名请求](PROGRESS.md#d01-live-probes)，收到符合要求的 `list_tree` 调用。该次只声明一个工具，未验证多工具场景。
- **重评与回退**　若服务协议无法用 SDK 表达，可在适配层改用 `net/http` 和私有请求结构，保留 `core.Model`。复测请求 JSON、错误处理和超时取消，再用真实 doctor 验证按名调用。

<a name="adr-006"></a>

## ADR-006 · 2026-12-26 · Model.Generate 按请求接收函数式选项

- **场景与问题**　同一个客户端要先回答普通文本，再强制调用 `list_tree`。若把工具策略写进共享实例，并发请求可能覆盖彼此的选择。仅传 `[]ToolSpec` 表达不了是否必须调用，单个 `ToolName` 又会丢掉多个候选中的其余名称。
- **选择与代价**　参考 Eino [Option、WithTools 和 WithToolChoice](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L60-L166)，使用 `Generate(ctx, messages, opts...)`。每次由 [ResolveOptions](../internal/core/model.go) 按顺序合并，同类选项以后者为准，最后校验，允许先写策略再声明工具。构造和应用时各复制一次声明与名单切片，增加分配，嵌套参数仍须只读共享。
- **行为与结果**　有工具时默认自动选择。自动与强制模式的空名单表示全部工具，名单中的名称须已声明、非空且唯一。强制至少要声明一个工具。禁止模式拒绝候选名单，保留声明并发送 `"none"`。无工具的合法请求省略两个协议字段。非法选项返回 `ErrInvalidModelOptions`，Schema 转换错误单独处理。[选项测试](../internal/core/model_test.go) 验证了多候选、强制切到禁止时清除旧名单，以及 8 个并发子用例独立修改结果。竞态检查通过，未覆盖调用方并发修改共享参数树。
- **重评与回退**　若选项间的约束难以从调用处看清，可改传显式 `Options`，保留逐请求校验并迁移调用方、适配器与测试。当前文本、调用与结果都能用 `Message` 表达。回看 Eino 的 `BaseModel[M messageType]`，若引入第二套独立消息结构且两者确实共用生成接口，再评估泛型。仅增加服务商不会产生第二种消息类型。

<a name="adr-005"></a>

## ADR-005 · 2026-12-26 · ToolSpec 支持两种参数声明

- **场景与问题**　`list_tree` 要求 `path` 为非空字符串。直接用原始 JSON 声明时，拼错 `minLength` 或把数值写成字符串不会触发 Go 编译错误。只提供简写又难以表达 `anyOf` 等组合约束，每加一个关键字都要修改项目自己的类型与转换逻辑。
- **选择与代价**　参考 Eino [ParamsOneOf](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L250-L334)，[ToolSpec.Params](../internal/core/tool.go) 接受字段简写或完整 `*jsonschema.Schema`，无参时可省略。简写支持必填、枚举、嵌套和最小长度，生成的对象禁止额外字段。适配器统一调用 `ToJSONSchema()`。核心层因此依赖服务商无关的基础库 `github.com/eino-contrib/jsonschema v1.0.3`，无需引入 Agent 框架运行时或模型 SDK。
- **结果与边界**　[参数测试](../internal/core/tool_test.go) 中两种入口生成相同的 `list_tree` 参数定义，简写拒绝整数的 `MinLength` 和循环引用，完整入口保留组合约束。完整入口只检查顶层对象类型，返回共享指针，调用方须只读。模型仍可能返回 `{"path":""}`，D01 用 `json.RawMessage` 保存实参，D02 执行前仍要单独校验。
- **重评与回退**　简写缺少某项约束时先用完整入口。若需移除该依赖，可恢复方案修订 146 的原始 JSON 入口和返回类型，复测两种声明序列化后的等价性及适配器对嵌套约束和数字类型的保留。

<a name="adr-004"></a>

## ADR-004 · 2026-12-26 · 模型响应信息跟随 Message

- **场景与问题**　一次非流式请求只取一条助手消息，doctor 要核对服务返回的模型 ID，调用方还要判断回复是否完整并统计用量。请求别名可能与返回的模型 ID 不同。若把未上报的三个计数直接读为 Go 零值，统计会把未知消耗算成零。
- **选择与代价**　方案修订 144 用 `Turn` 包装消息和用量。参考 Eino [ResponseMeta](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L452-L461)，约定 `Model.Generate` 返回 `(Message, error)`。将实际模型 ID、结束原因和可选的 `*TokenUsage` 附在响应消息上，调用方可直接保留该消息。普通输入与工具结果无需填充，发送历史时适配器要主动排除元数据。当前没有使用概率或细分用量的验收项，提前加入会增加各适配器需要映射的可选字段，暂不保存。
- **结果与影响**　[本地 HTTP 测试](../internal/model/generate_test.go) 请求 `chat-alias`，调用方读到 `chat-v1`。[响应测试](../internal/model/response_test.go) 区分 `Usage == nil` 和显式三个零，[历史转换测试](../internal/model/message_test.go) 确认请求不携带响应元数据。拿到正文仍需检查结束原因，`length` 可能表示截断。
- **重评与回退**　若一次请求要返回多条消息且共享一份用量，把统计复制给每条消息可能导致重复计数。届时可恢复请求级包装，迁移接口、适配器及回放测试，验证同一请求只计一次。

<a name="adr-003"></a>

## ADR-003 · 2026-12-25 · Go Module 使用 xunznux.top/repopilot

- **场景与选择**　D00 尚无 Git 远端，`example.com/repopilot` 只是占位路径。开发者选择个人域名，`3a83d71` 将模块改为 `xunznux.top/repopilot`，同一域名可用其他路径区分项目。迁移托管平台时可以保持包导入路径稳定。
- **时机与结果**　回看这次迁移，当时还没有业务包，改路径无需批量更新内部 import。关闭代理后 `go list -m` 返回新路径，隔离副本的临时内部包导入通过。D00 本机和 Google 公共 DNS 查询返回 NXDOMAIN，HTTPS 请求失败。该观察只反映当时的环境，本地导入成功不能证明可公开安装。
- **代价与回退**　公开分发需持续维护域名和 HTTPS，让 `/repopilot?go-get=1` 和包子路径返回匹配的 [go-import 元数据](https://go.dev/ref/mod#vcs-find)。发布前核对真实远端和映射并从干净环境验证安装。若无法长期维护域名，在首次发布前改用实际托管路径并同步 import。

<a name="adr-002"></a>

## ADR-002 · 2026-12-25 · AI 负责维护项目记忆

- **场景与问题**　结对开发可能停在实现中途。提交记录能还原已提交的代码，却无法说明未提交修改归属、哪些用例真的跑过、开发者是否独立讲解过。只靠提交钩子生成结论，容易把提交完成误记为验收完成。
- **选择与代价**　`99030c8` 将记录维护交给 AI，开发者无需手填。收尾、暂停或受阻时按 [协作指南](../AGENTS.md) 更新进度，长期取舍写入本文件。中断后按 [接手流程](../.agents/skills/task-bootstrap/SKILL.md) 对照 Git 差异和复测补记。只读检查不写入。代价是每次交接都要查证，无法从 Git 推断的口述与耗时须保留未知。
- **结果与纠偏**　D00 的 Skill 格式、文档链接和本地检查通过，独立新会话自动触发与中断补记仍未实测。D01 回看发现有些变更行只列动作和提交，单独阅读难以解释设计时机。已补充场景、原因、结果和影响，要求今后单条核对。若记录与证据冲突，保留原始证据，按 Git 差异、复现结果或开发者确认纠正对应条目。

<a name="adr-001"></a>

## ADR-001 · 2026-12-25 · D00 本地工程基线

- **场景与问题**　D00 从空目录开始，尚无远端和 Go 业务包。技术方案修订 144 第 02 章建议 Go 1.27.x，开发手册修订 28 要求首周先建最小可复现流程。猜测 GitHub 路径可能指向错误仓库，若本地检查依赖模型凭据，新的检出环境也无法独立验证工程。
- **选择与时机**　`fb499ff` 初始化 `example.com/repopilot`，当时 `go.mod` 写的是 `go 1.27.4`。`28a5f51` 将最低版本设为 `1.27.0`，加入清单、协作文件和离线检查。回看版本差异，这避免把本机补丁版本写成最低要求，实测环境仍为 1.27.4。模块名随后由 [ADR-003](#adr-003) 替代。有代码使用时再引入 SDK、go.sum 和包目录。
- **结果与影响**　`1c0ec86` 修复路径别名误判后，干净检出的 `make setup`、`make verify` 通过。隔离副本的错误 SHA 和故意失败的测试分别能阻止验收。D00 正式仓库没有 Go 包，测试明确跳过，`make doctor` 只检查变量非空。详见 [D00 验收](PROGRESS.md#d00-tests)。
- **重评与回退**　D01 增加真实探测时保留独立的离线检查，避免每次本地验证调用付费服务。若 jq 成为环境负担，等 Go 清单读取测试能覆盖现有错误输入后再替换。

## 方案约束 · A 与 A+

- **场景与时机**　路线 A 要能独立调试、交付和评测。若在检索结果尚未验证时同时引入图调度、取消和汇聚，出现漏召回时很难区分检索错误与分支未完成。按[技术方案](feishu/TECHNICAL_PLAN.md)第 01–03、07 章，A 的原生循环直接调用检索函数，D11 再定义 Retriever 接口。
- **影响与重评**　当前只是计划，尚无运行时验证。推迟图化保留独立基线，代价是本月可能只交付 A。仅当 D24 五项通过、`v1.0-a` 可独立检出运行、扣除 D29–D30 收尾后还剩完整 20 小时，才在独立分支评估 A+。A+ 只替换单次检索的内部调度，用同题对照验证，回退至 native 时保持模型循环、证据格式和评测输入不变。
