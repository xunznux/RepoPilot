# RepoPilot 开发记录

**当前进度**　[D01 · 锁定仓库与模型协议](#d01) · `IN_PROGRESS` · FR01 · 路线 A · 尚无产品版本

**已验证**　`feat/d01-model-protocol` 在 `95c2012` 基础上用本地 HTTP 服务验证了 `Generate` 的普通文本和按名工具调用。确认请求点名 `list_tree`，成功响应保留调用 ID 和参数，缺少 ID 或参数截断时拒绝整条消息。未请求真实模型，未执行工具。

**下一步**　在 `internal/model` 提供按显式配置创建 Chat 模型的构造函数，用两组本地 HTTP 测试配置验证地址、模型 ID 和凭据互相隔离。读取环境变量留给 CLI 装配层。

**阻塞**　真实联调缺 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY`。可继续离线开发。

| 开发日 | 状态 | 快速定位 |
| --- | --- | --- |
| [D01 · 锁定仓库与模型协议](#d01) | IN_PROGRESS | [设计与选型](#d01-design) · [设计问答](#d01-qa) · [验收证据](#d01-tests) · [问题与改进](#d01-fixes) · [阶段复盘](#d01-review) |
| [D00 · 工程准备](#d00) | DONE | [验收证据](#d00-tests) · [问题与改进](#d00-fixes) · [日终复盘](#d00-review) |

D00 单列。D01–D30 计划 150 小时，实际投入未计时。依据 [技术方案](feishu/TECHNICAL_PLAN.md) 修订 150 和 [AI 手册](feishu/AI_GUIDE.md) 修订 29。长期取舍见[工程决策](DECISIONS.md)，更新与交接规则见[协作指南](../AGENTS.md)。用 `git status --short --branch` 和 `git log -1 --oneline` 核对现场。

<a name="d01"></a>

## D01 · 锁定仓库与模型协议

FR01 起点 · 2026-12-25 开工，2026-12-26 续做 · [D01 计划](feishu/TECHNICAL_PLAN.md#d01) · 从 `main` 的 `3a83d71` 新建 `feat/d01-model-protocol` · 计划 5 小时

### 任务与验收标准

**目标**　能从 Go 消息和工具声明推演 HTTP 请求，解释模型如何返回工具调用，用 `doctor` 验证一个真实模型的非流式文本和按名调用能力。

- [x] 固定两个仓库的版本和访问范围，建立消息、工具参数及模型接口。
- [x] 在适配层验证 `tool_choice` 的字段省略、字符串策略和指定函数对象。
- [x] 将两种参数定义转换为 SDK 的 `FunctionParameters`，验证无参、嵌套约束和大整数。
- [x] 将单个 `ToolSpec` 组装为 SDK 函数工具，验证 `list_tree` 完整声明。
- [x] 按 `AllowedToolNames` 过滤工具列表，验证声明顺序、策略组合和转换失败路径。
- [x] 转换单条普通文本请求消息，发送历史回复时排除 `ResponseMeta`。
- [x] 将带 `ToolCalls` 的 assistant 历史消息转为 SDK 请求消息，验证同名调用和参数编码。
- [x] 转换单条工具结果，验证结果正文和调用 ID 的映射。
- [x] 按原顺序组装历史消息列表，验证错误链和消息下标。
- [x] 将非流式普通文本回复转换为 `core.Message`，区分未知用量与明确零用量。
- [x] 将 SDK 返回的函数调用列表转成 `[]core.ToolCall`，验证参数编码和整批失败行为。
- [x] 将调用列表与可选正文、响应元数据组装成一条助手消息，检查结束原因与列表是否一致。
- [x] 组装并离线验证两种完整的 Chat Completions 请求。
- [x] 实现非流式 `Model.Generate`，在本地 HTTP 服务验证文本请求、响应及错误路径。
- [x] 在本地 HTTP 服务验证按名强制调用 `list_tree` 的请求与响应。
- [ ] 按配置装配客户端，实现 `cmd/repopilot doctor`。缺配置时仅显示变量名，非零退出。
- [ ] 执行 `go run ./cmd/repopilot doctor`。显示两份锁定仓库、实际模型 ID 和脱敏结果。真实文本及按名强制调用 `list_tree` 均通过，检查函数名、非空调用 ID 和可解码的参数。
- [ ] 切换第二份配置验证装配。没有第二个真实模型时可用回放，单独标注未联调。
- [ ] 本人独立讲解普通文本与按名调用的协议流程、关键取舍和失败路径。

D01 只验证调用协议。D02 执行工具，D03 编写原生循环。D10 再准备数据库与 Embedding，最近一次检查在 PATH 中未找到 Docker。P1 和 A+ 均未启动。

<a name="d01-design"></a>

### 设计与选型

| 环节 | 选择与理由 | 代价或边界 |
| --- | --- | --- |
| 消息与调用 | 将扁平 `Call` 拆成 `ToolCall` 和 `FunctionCall`。调用 ID 与函数名、实参分开，同名调用仍可逐条关联 | 实参保留 `json.RawMessage`，执行前另行校验。非流式场景暂不引入 `Index`、`Type` 和 `Extra` |
| 响应信息 | [ADR-004](DECISIONS.md) 将实际模型 ID、结束原因和用量放在 `Message.ResponseMeta`，调用方可直接使用返回的消息 | 用量未知与零消耗要区分，响应信息不回传 |
| 参数声明 | [ADR-005](DECISIONS.md) 支持字段简写与完整 Schema，统一由 `ToJSONSchema()` 输出 | 嵌套定义只读共享。完整入口只检查顶层对象类型 |
| 请求选项 | [ADR-006](DECISIONS.md) 用函数式选项把是否调用与候选范围分开，按请求解析，避免并发修改共享客户端 | 只使用 `Message`，第二种消息类型出现后再评估 Eino 的 `BaseModel[M messageType]` |
| 协议转换 | [ADR-007](DECISIONS.md) 在 `internal/model` 复用官方 SDK 的联合类型 | 需要处理协议差异并复测 SDK 升级。见[四种方案对比](#d01-tool-choice) |

**参考源码**　Eino 锁定版本 `2a53e467` 的 [Generate 与工具绑定](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L32-L103)、[FunctionCall 与 ToolCall](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L144)、[消息字段](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L503-L532)。

<a name="d01-tool-choice"></a>

#### `tool_choice` 的四种表示方式

开发者提出用 `any` 或沿用 `ParamsOneOf` 的思路。选择在适配层复用官方 SDK 的联合类型，原因与回退见 [ADR-007](DECISIONS.md)。自己用 `net/http` 可以直接控制请求字节、减少依赖，但也要自行维护协议字段、序列化和错误转换。

| 方案 | 优点 | 代价与适用边界 |
| --- | --- | --- |
| `any` | 可直接编码字符串和对象，适合原型 | 数字、布尔值等错误类型也能编译，调用方需自行校验 |
| `OneOf` 结构体（SDK 采用） | 每个分支有明确类型，统一编码，调用方可复用构造函数 | 仍可同时填写多个字段，需要运行时检查互斥。字符串分支也不能保证枚举合法 |
| 封闭接口 | 非导出标记方法限制包外直接实现，一个接口值只持有一种动态类型，具体值可直接编码 | 包外可通过嵌入获得方法集。若需解码，还要识别 JSON 形状。自建接口需再转换为 SDK 参数 |
| 泛型类型约束 | 编译期限定可接受的类型，适合复用泛型函数 | 约束不能直接用作普通字段。不同类型实参生成不同请求类型，按运行时策略切换较繁琐 |

**协议反例**　只有 list_tree 一个候选时，`"required"` 也可能让模型选中它，但只能证明模型接受强制调用。doctor 必须发送 `{"type":"function","function":{"name":"list_tree"}}`，再检查返回的函数名、调用 ID 和参数。SDK 用 `OfAuto` 表示字符串分支，`OfFunctionToolChoice` 表示指定函数分支，二者同时设置时 `json.Marshal` 返回错误。

#### 设计备忘 · 可选参数与 Go 零值

**何时需要额外状态**　假设将来支持 `Temperature`，省略该字段表示沿用服务端默认值，显式传 `0` 表示请求使用零值。普通 `float64` 无法区分这两种意图，直接加 `omitempty` 还会丢掉显式的零。判断依据是业务能否区分这两种输入。

| 表示方式 | 能表达的状态 | 取舍 |
| --- | --- | --- |
| `T` | 值本身 | 最简单。当前 `MinLength` 省略和设为零都不限制字符串长度 |
| `*T` | 未设置、已设置（含零值） | 适合少量字段。`Usage == nil` 表示未知，`&TokenUsage{}` 表示有记录且各计数为零 |
| 自定义 `Optional[T]` | 用 `value T` 和 `set bool` 区分未设置与已设置 | 可跨字段复用，需维护构造、取值和映射逻辑。两态本身无法独立表达显式 null |
| SDK 的 `param.Opt[T]` | 省略、显式 null、已设置（含零值） | 配合 SDK 的字段标签和编码器使用。仅放在适配层，仍需确认服务是否接受 null 和具体取值 |

**源码与反例**　见锁定版本的 [Opt、NewOpt 和 Valid](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/param/option.go#L11-L43)。`param.Opt[string]{}` 和 `openai.String("")` 的 Value 都是空字符串，后者标记为已设置。`Valid()` 只说明有非 null 值，不能证明空字符串是合法的 `tool_choice`。只有请求中整个联合类型未设置时，SDK 才通过 `omitzero` 省略该字段。

**当前取舍**　D01 保留 `ToolChoice` 的自动默认值和 `Usage` 指针，暂不新增通用类型。将来多个参数需要保留显式零值时，再评估在 core 引入两态 `Optional[T]`，由适配器转换到 SDK。仅当业务还要区分显式 null 时再考虑三态。

<a name="d01-qa"></a>

### 设计问答

#### SDK 最终接收 `map[string]any`，为什么还要先定义 Schema？

**结论**　开发者提出，先用 Schema 可以明确参数结构。RepoPilot 让核心层定义工具接受什么参数，适配层负责把这份定义转换成服务商要求的格式。这样既能让 Go 编译器检查字段写法，也能把 SDK 变化限制在适配层。

- **类型安全**　用 `map[string]any{"tyep": "string", "minLength": "1"}` 声明字段可以通过编译，但键名拼错了，长度也写成了字符串。改用 [ParameterInfo](../internal/core/tool.go) 后，Go 编译器能发现字段名和类型错误。给整数设置 `MinLength` 在 Go 中仍然合法，简写入口会在 `ToJSONSchema()` 转换时拒绝这种组合。
- **分层与复用**　`core.ToolSpec.Params` 支持字段简写和完整 Schema。两种写法都能生成相同的 [list_tree 参数定义](../internal/core/tool_test.go)，例如 `path` 必填且长度至少为 1。只有 `internal/model` 需要了解 SDK 的 `openai.FunctionParameters`。以后更换 SDK 可以沿用工具定义，执行前的实参校验也可复用这份契约。
- **校验边界**　按 [ADR-005](DECISIONS.md)，完整 Schema 入口只检查顶层对象类型。模型仍可能返回 `{"path":""}`，这段 JSON 能解码却违反最小长度约束。D02 执行工具前还要校验实际参数。

**转换方案**　逐字段手写映射容易漏掉嵌套约束和扩展字段，反射还要处理标签和自定义编码。实际采用 [toFunctionParameters](../internal/model/tool.go) 复用 Schema 的 `MarshalJSON`，只拆开顶层对象并遍历赋值。每个值保留为 `json.RawMessage`。代价是一次额外的编解码和分配，换来对布尔 Schema、扩展字段和数字原文的保留。

#### 为什么只用 `UseNumber()` 仍然不够？

最初计划用 `UseNumber()` 避免大整数通过 `float64` 时舍入。它能保住解码时的数字文本，但 openai-go v3.111.0 的编码器把标准库 `json.Number` 当作字符串，连 `minLength` 这样的约束也会改变类型。改为保留原始 JSON 后，测试在 SDK 编码完成后用 `UseNumber()` 读取结果，核对数值及其 JSON 类型。见[嵌套大整数回归测试](../internal/model/tool_test.go)。

#### 为什么按声明顺序先过滤再转换？

`AllowedToolNames` 只限定本轮候选范围，没有优先级含义。[toTools](../internal/model/tool.go) 用 map 查询名称，遍历 `opts.Tools` 保持声明顺序。先过滤可以跳过未入选工具的 Schema 转换。若入选工具转换失败，返回 `nil` 和带工具名的错误，避免调用方拿到不完整的声明列表。

空名单表示保留全部声明。禁止调用时仍保留声明，由 [toToolChoice](../internal/model/tool_choice.go) 发送 `"none"`。没有声明时两个字段都省略。过滤只控制模型能看到的声明，执行工具时仍要独立校验权限。

#### 为什么有正文的消息也可能不能走普通文本转换？

模型可以一边回复“我先查看目录”，一边发起 `list_tree` 调用。只保留正文会丢失调用 ID，后续工具结果就无法与请求对应。[toTextMessage](../internal/model/message.go) 只接受不带调用信息的 system、user 和 assistant 消息。工具调用和结果需要专门转换。按 [ADR-004](DECISIONS.md)，响应元数据只供本地使用，因而直接按角色和正文构造 SDK 请求消息，无需清空原消息上的 `ResponseMeta`。

#### Eino 在哪里把历史消息转成 OpenAI 请求？

主仓库的 [AssistantMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1126-L1132) 构造通用消息。实际请求转换见独立扩展仓库 eino-ext（参考提交 `03db0f5c`）的 [toOpenAIRole](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L261-L274) 和 [Client.genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L689-L723)。该版本用同一个结构体填入正文和工具字段，未知角色透传。RepoPilot 使用官方 SDK 的角色联合类型，普通文本分支拒绝未知角色及工具信息。双方构造请求时都不复制 `ResponseMeta`，扩展在 [buildGenerateResponse](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818) 中填入响应元数据。

#### 为什么 RepoPilot 用 `ChatCompletionMessageParamUnion`，Eino-ext 用 `ChatCompletionMessage`？

两边的核心消息分别是 [core.Message](../internal/core/message.go) 和 Eino 的 `schema.Message`。差异来自适配层依赖的 SDK。eino-ext 的 [go.mod](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/go.mod#L10) 使用 go-openai 的分支版本，按 `Role` 及相关字段构造消息。RepoPilot 使用官方 openai-go v3.111.0，[请求的 Messages](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L3889-L3896) 要求每个元素是一个角色联合类型。单条消息选择一个角色，整个切片可以混合多种角色。与普通结构体相比，各角色的可用字段更明确，代价是需要做分支转换，同时填写多个分支仍要到编码时才报错。

官方 SDK 的 [ChatCompletionMessage](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L2592-L2612) 表示模型返回的助手消息。[ToParam](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion_helpers.go#L51-L58) 可把它转回请求的 `OfAssistant` 分支。RepoPilot 在核心层保存通用历史，再由 [toMessages](../internal/model/message.go) 转换，避免把具体 SDK 类型传给循环层。

#### 为什么调用参数可以直接用 `string(args)`？

已核对本地 Eino `2a53e467`、eino-ext `03db0f5c` 和 WeKnora `3d8a8142`。Eino 的 [FunctionCall.Arguments](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L129) 已是字符串。eino-ext 的 [toOpenAIToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L370-L390) 按序映射调用，再交给 `genRequest` 组装消息。WeKnora 的 [OllamaChat.toolCallFrom](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L383-L409) 则把参数解成 Ollama 的参数对象。协议差异应留在适配器中。

RepoPilot 沿用调用列表与消息分开转换的做法。[toToolCalls](../internal/model/message.go) 检查实参是合法 JSON 对象后，直接把 `json.RawMessage` 的原始字节转为字符串，交给 SDK 编码外层请求。先对字符串做 `json.Marshal` 会多包一层引号。解成通用 map 再编码则可能改变数字精度和格式。检查参数是否符合具体工具的 Schema 留到执行前，整轮 ID 配对留到循环层。

#### `toToolCalls` 处理哪个方向？为什么助手可以省略正文？

发送下一轮请求时，[toToolCalls](../internal/model/message.go) 把已保存在历史里的调用转成 SDK 请求参数。接收模型响应时才从 SDK 提取调用，可对照 eino-ext 的 [toMessageToolCalls 与 toOpenAIToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L390)。两种转换都不执行工具。

Chat Completions 的 [assistant 消息契约](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L718-L731) 允许用 `tool_calls` 完整表达本轮动作。RepoPilot 有正文就保留，空正文则省略。tool 结果需要 `content` 和 `tool_call_id`。参考 Eino [ToolMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1158-L1169)，调用 SDK 时先传正文再传 ID。两个参数都是字符串，传反仍能编译，测试要核对最终 JSON 的值。

#### 为什么 `OfFunction` 分支可以不写 `Type`？

eino-ext 显式设置 `ToolTypeFunction`。RepoPilot 的 SDK v3.111.0 在 [函数调用参数类型](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L2865-L2875) 中规定零值编码为 `"function"`。显式写 `Type: "function"` 便于直接查看 Go 字段，但重复了分支信息。当前沿用默认值，通过[请求序列化测试](../internal/model/message_test.go) 确认请求中始终带有 `type`。

#### 为什么用消息角色和调用列表一起分派？

[toMessages](../internal/model/message.go) 参考 eino-ext 的 `Client.genRequest` 按序逐条转换。assistant 可能只有正文，也可能同时带有正文和调用。只按角色或正文分派会混淆两种情况。tool 角色始终走结果转换，即使缺少 ID 也能给出明确的结果错误。每条输入恰好对应一条输出，因此按输入长度分配切片并按下标写入。RepoPilot 选择在本地拒绝空历史，任一条失败都丢弃整批，并用 `%w` 保留错误类别。跨消息的调用 ID 配对仍由 D03 循环层保证。

#### 为什么响应不能直接取 `Choices[0]`，也不能用数值判断是否返回了用量？

`Model.Generate` 只返回一条回复，参考 eino-ext 的 [buildGenerateResponse](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818)，约定选取服务端编号为 0 的候选。切片可能乱序，缺失的编号也会得到 Go 零值。[fromResponse](../internal/model/response.go) 先检查 `choice.JSON.Index.Valid()`，找不到零号候选时返回错误，不改选其他候选。

排查回复不完整时，检查零号候选的 `finish_reason`。缺少结束原因会报错。有正文时仍可能因 `length` 或 `content_filter` 中断，转换成功只说明拿到了文本，需结合 `ResponseMeta.FinishReason` 判断能否使用。相关判断旁已补充中文注释，后续按[协作指南](../AGENTS.md)记录关键分支的依据和后果。

官方 SDK 的 `Usage` 是值类型，字段缺失与显式零值可能得到相同的计数。按 [ADR-004](DECISIONS.md)，用 [Field.Valid](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/respjson/respjson.go#L63-L66) 检查用量对象和三个计数字段。缺失、null、计数不完整或超出非负 int 范围时，保留文本并将用量记为未知。明确返回三个零时保留非空的 `*core.TokenUsage`。测试从 JSON 解码，直接手填 SDK 结构体无法模拟字段是否出现。

#### 为什么 SDK 已经解码了响应，还要检查函数参数？

参考 eino-ext [toMessageToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L368) 按原顺序转换调用。OpenAI 的 `arguments` 是字符串，SDK 解开外层转义后，字符串内仍可能是截断的 JSON、数组或重复编码的对象。[fromToolCalls](../internal/model/response.go) 先核对原始字段类型，再用收发共用的 [validToolArguments](../internal/model/message.go) 检查内层 JSON 对象。直接转成 `json.RawMessage` 保留参数原文，具体工具的字段校验留给 D02。

WeKnora 的 [OllamaChat.toolCallTo](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L413-L437) 收到参数对象，需要先编码，还允许用下标补 ID。D01 要验证服务端确实返回了调用 ID，缺失时整批失败，错误只标明下标和原因。

#### 结束原因与工具调用列表冲突时怎么办？

参考 eino-ext 的 `buildGenerateResponse`，正文、工具调用和元数据可以同时保存在一条助手消息中。WeKnora 的 [executeToolCalls](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L254-L263) 在执行前拦截被截断的调用。RepoPilot 目前在适配层的 [validateChoice](../internal/model/response.go) 提前检查一致性。

- 仅当 `finish_reason=tool_calls` 且列表非空、各项转换成功时，返回调用。正文可以缺失、为 null 或为空串，有说明文字则保留。
- `length` 或 `content_filter` 可能截掉后续调用，即使眼前的参数能解码，也拒绝整批。没有调用时仍保留非空文本及结束原因。
- `stop` 与非空列表冲突时按协议错误处理。这个选择可能拒绝宽松实现的兼容服务，尚待真实联调。第二个调用转换失败时，也不能把第一个调用或“我先查看目录”这样的说明当作完整结果交给上层。

#### 为什么 `stop` 加空调用列表可以通过？

`stop` 表示本次生成自然结束或命中了指定的停止序列。若有非空正文且没有新调用，[validateChoice](../internal/model/response.go) 可将其视为文本回复。典型例子是上一轮已拿到工具结果，本轮直接回答用户。空调用列表只描述本轮。

响应字段自洽与满足[请求策略](../internal/core/model.go)要分开判断。普通文本、自动选择和禁止调用都允许直接回复。`ToolChoiceForced` 至少要求一次调用，按名强制还要核对函数名。当前转换函数没有请求选项，后续 [D01 doctor](feishu/TECHNICAL_PLAN.md#d01) 的按名探测收到纯文本时必须判失败。

#### 为什么把组装请求和发送 HTTP 分开？

参考 eino-ext `03db0f5c` 的 [Client.genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L565-L576) 与 [Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L760)，以及 WeKnora 的 [OllamaChat.buildChatRequest](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L117-L127)。RepoPilot 的 [buildRequest](../internal/model/request.go) 每次只解析一次选项，`tools` 和 `tool_choice` 共用同一份已校验的候选名单。消息或工具转换失败时返回请求零值并保留错误原因，`Generate` 直接返回错误，避免发送不完整的请求。

例如先声明 `read_file` 和 `list_tree`，再按名强制调用 `list_tree`，发出的请求应与一开始只声明并点名 `list_tree` 完全相同。[完整请求测试](../internal/model/request_test.go) 离线比较 SDK 编码后的 JSON，可以发现多发的声明、遗漏的约束或错误的策略。服务端是否遵守策略仍需真实联调。

#### 已经收到 `list_tree` 调用，为什么还要检查发出的 HTTP 请求？

Eino `2a53e467` 的 [WithToolChoice](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L154-L164) 分开保存策略和候选名单。强制模式下，eino-ext `03db0f5c` 的 [populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1067-L1103) 会根据唯一候选或唯一声明推断函数名。RepoPilot 的 [namedToolChoice](../internal/model/tool_choice.go) 只在显式指定一个名称时生成指定函数对象。只声明一个工具但不点名时发 `"required"`，两种请求都可能得到相同的函数调用。

WeKnora `3d8a8142` 的 [TestOllamaToolCallIDsSurviveAgentRounds](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama_native_id_test.go#L16-L80) 用本地服务模拟两轮流式响应，检查第一轮 ID 是否进入第二轮的助手调用和工具结果。RepoPilot 借鉴它在 HTTP 两端核对数据的做法。[TestGenerateNamedTool](../internal/model/generate_test.go) 只走一轮非流式请求，服务端检查工具声明和指定函数对象，客户端检查返回的 `call_007`、函数名、解开外层转义后的 `{"path":"."}` 和响应元数据。后续真实 doctor 仍须独立核对服务端是否遵守按名策略。

#### 一次非流式生成中，接口、适配器和 SDK 各做什么？

以用户发出“请简短问好”为例。Eino `2a53e467` 的 [BaseModel.Generate](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L31-L39) 约定输入消息历史和选项，等待一条完整消息。eino-ext `03db0f5c` 的 [Client.Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L792) 先让 `genRequest` 转换历史和选项，再由 SDK 的 `CreateChatCompletion` 发请求，最后用 `buildGenerateResponse` 转回通用消息。开始、出错和结束回调让框架能观察这次调用。

WeKnora `3d8a8142` 的 [OllamaChat.Chat](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L159-L218) 关闭流式后，通过 Ollama 的回调读取正文、调用和用量，最终返回一份 `ChatResponse`。即使有正文也保留 `DoneReason`，上层才能区分正常结束与长度截断。这里的回调用来接收响应，和 eino-ext 的调用过程通知用途不同。

RepoPilot 的 [Generate](../internal/model/generate.go) 沿用三段分工。官方 SDK 的 `ChatCompletionService.New` 直接返回整个响应，`fromResponse` 校验候选并保留结束原因和服务端实际返回的模型 ID。本地测试请求别名 `chat-alias`，收到 `chat-v1`，确认上层看到后者。暂不引入框架回调或流式接口。

#### 为什么要关闭 SDK 自动重试？

openai-go v3.111.0 的 [WithMaxRetries](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/option/requestoption.go#L109-L122) 默认最多重试两次。一次 `Generate` 遇到 429 时，上层若只记一次调用，实际网络尝试可能达到三次。D01 选择关闭自动重试，将重试决策留给后续共享预算。单次 HTTP 调用先设 30 秒上限，调用方更早的期限或取消仍然生效。这个值尚未经真实模型验证。`requestError` 用 `Unwrap` 保留错误原因，对外显示取消、超时或 HTTP 状态码等摘要。

### 实现与变更

| 提交 | 实现内容 | 入口 |
| --- | --- | --- |
| `00b550c`、`3803254` | 从干净分支开工复测，按知识点逐步结对，保留开发者独立练习 | [协作指南](../AGENTS.md) |
| `1153cef` | 定义角色、消息、调用 ID 和函数实参 | [message.go](../internal/core/message.go) |
| `496ec08` | 将技术方案和手册纳入 Git，建立 Markdown 与飞书的同步规则 | [原文与本地路径](../README.md) |
| `ce18446` | 补齐响应元数据、工具声明、函数式选项及测试。锁定 `github.com/eino-contrib/jsonschema v1.0.3`，更新 WeKnora 版本 | [tool.go](../internal/core/tool.go) · [model.go](../internal/core/model.go) · [repos.lock](../repos.lock) |
| `9e173a1` | 引入 `github.com/openai/openai-go/v3 v3.111.0`，`namedToolChoice` 处理显式指定一个函数的强制调用 | [依赖](../go.mod) · [校验和](../go.sum) |
| `6823fee` | `toToolChoice` 复用按名分支，无工具时省略字段，通过 `OfAuto` 编码 auto、required 和 none | [tool_choice.go](../internal/model/tool_choice.go) |
| `e7a5005` | 按开发日组织记录，默认由 AI 实现、验证并讲解当前小步 | [协作指南](../AGENTS.md) |
| `bb8e1d9` | 将参数契约转为 SDK 参数对象，保留大整数精度与数值类型 | [tool.go](../internal/model/tool.go) |
| `8d62dc4` | `toTool` 复用参数转换，按需设置描述，由 SDK 构造函数工具。`toTools` 先过滤候选，再逐一转换，失败时保留工具名和错误链 | [tool.go](../internal/model/tool.go) |
| `5bb859b` | 约定先查本地参考实现，讲解时给出源码和设计取舍 | [协作指南](../AGENTS.md) |
| `a7e3346` | `toTextMessage`、`toToolCallMessage` 和 `toToolResultMessage` 分别转换文本、调用和结果。保留可选正文、调用 ID 和参数字符串，拒绝非法字段组合 | [message.go](../internal/model/message.go) |
| `15bafa2` | `toMessages` 分派历史消息并保留顺序，失败时附加消息下标 | [message.go](../internal/model/message.go) |
| `de48fca` | 约定在关键判断旁说明设计依据与处理后果 | [协作指南](../AGENTS.md) |
| `aee769b` | 将 `fromTextResponse` 扩展为 `fromResponse`，选取零号候选，经 `validateChoice` 校验后组装正文、调用、实际模型 ID、结束原因及可选用量 | [response.go](../internal/model/response.go) |
| `aee769b` | `fromToolCalls` 只接受函数调用，检查 ID、函数名和参数，保留顺序。单项失败时保留下标和错误类别，整条消息返回零值 | [response.go](../internal/model/response.go) |
| `386366e` | `buildRequest` 校验模型 ID，复用选项解析、历史消息和工具转换，组装完整的 `openai.ChatCompletionNewParams` | [request.go](../internal/model/request.go) |
| `38972f1` | 引用其他仓库时先讲清其设计和调用链，再说明 RepoPilot 的取舍 | [协作指南](../AGENTS.md) |
| `95c2012` | `chatModel.Generate` 串起请求组装、SDK 调用和响应校验。测试直接装配本地服务，实际配置入口待实现 | [generate.go](../internal/model/generate.go) · [当前能力](../README.md) |
| 本轮 | 组装测试和本地 HTTP 测试共用 `list_tree` 请求预期。验证按名调用的成功与失败路径，测试报错只标明有差异的请求字段 | [generate_test.go](../internal/model/generate_test.go) · [request_test.go](../internal/model/request_test.go) |

<details>
<summary>版本核对与文档同步证据</summary>

- 开工用 lark-cli 核对方案修订 144 的开篇、第 01–03、04（D01）、11 章及手册修订 29 的第 02 章。当时第 02 章清单与本地 `repos.lock` 逐字节一致。
- 按开发者要求，WeKnora 从 `291ca9f5` 更新为本地 HEAD [`3d8a8142`](https://github.com/Tencent/WeKnora/commit/3d8a814284a4622f48c9353df37044d3c8265142)。Eino 版本、读取和索引范围不变。GitHub 提交页与本地 SHA 一致，公开 README 的 Git blob ID 也一致。D02 参考的 `registry.go` 和 `param_validate.go` 两版无差异。
- [修订 145](https://my.feishu.cn/wiki/JHgRwiXceiCvmRkUUA9c4pmBn9c#doxcnwTZsdguxrgQ6wD7GmJVp6b) 同步锁清单、命令和引用，回读 38 个更新块的文字和链接，第 03 章消息类型与实现一致。已同步 AGENTS.md、README 和接手 Skill。修订 147 的 5 个变更块、修订 150 的 3 个变更块均已回读，本地方案第 02–04 章已同步。
- 用 `lark-cli docs +fetch --scope full --doc-format markdown` 复取两份文档，核对 106 个标题、24 个代码块、52 张表格和 36 处文内跳转。手册第 1.4 节白板缺少下载权限，保留飞书直达链接。手册只从飞书同步。

</details>

<a name="d01-tests"></a>

### 验收证据

| 状态 | 命令或入口 | 结果与边界 |
| --- | --- | --- |
| 通过 | `make verify` · `go mod verify` · `go vet ./internal/...` | 开工时无 Go 包，测试跳过。现已执行 core 和 model 两个包的离线测试 |
| 通过 | `go test -count=1 -cover ./internal/core` · `go test -race -count=1 ./internal/core` | [消息](../internal/core/message_test.go)、[选项](../internal/core/model_test.go)及[参数](../internal/core/tool_test.go)测试通过，含并发切片隔离、名单替换、空白及重复名称、未声明工具、嵌套与循环、顶层类型冲突、组合约束和扩展字段 |
| 通过 | `GOPROXY=off go test -count=1 -cover -v ./internal/model` | [请求序列化测试](../internal/model/tool_choice_test.go)含 6 个按名分支用例和 8 个策略映射用例。已验证多分支冲突报错。工具选择阶段该包语句覆盖率 100%，未创建客户端 |
| 通过 | `GOPROXY=off go test -count=1 -cover ./internal/...` | [参数转换测试](../internal/model/tool_test.go)覆盖两种 list_tree 写法、无参与显式空对象、嵌套数组、扩展字段、大整数及错误链。加入转换后 model 语句覆盖率 96.3% |
| 通过 | `go test -count=1 -run '^TestToTool' ./internal/model` | [单工具声明测试](../internal/model/tool_test.go)核对完整 list_tree、无描述无参数时的字段省略和非法 Schema 的错误链 |
| 通过 | `GOPROXY=off go test -count=1 -v ./internal/model -run '^TestToTools'` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [批量转换测试](../internal/model/tool_test.go)含 6 个请求字段组合和 2 个非法 Schema 用例。未入选时跳过，入选时整批返回错误。core 语句覆盖率 100%，model 97.9% |
| 通过 | `GOPROXY=off go test -count=1 -run '^TestToTextMessage' -v ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [文本消息测试](../internal/model/message_test.go)的 3 个角色与 5 个拒绝用例通过。核对完整消息字段、正文空白和引号。core 语句覆盖率 100%，model 98.2% |
| 通过 | `GOPROXY=off go test -count=1 -run '^TestToToolCallMessage' -v ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [工具调用消息测试](../internal/model/message_test.go)含 2 个编码用例和 9 个拒绝用例。覆盖可选正文、同名调用、引号、大整数、重复编码和错误脱敏。core 语句覆盖率 100%，model 98.6% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestToTool(Call\|Result)Message' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [调用和结果转换](../internal/model/message_test.go)共 18 个用例。新增 7 个用例覆盖 JSON 正文、数字形式 ID、显式空正文和 4 种错误。core 语句覆盖率 100%，model 98.7% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestToMessages' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [列表测试](../internal/model/message_test.go)核对混合历史的完整请求字段、空历史和三类中途失败。错误保留消息及调用下标，未泄露正文或参数。core 语句覆盖率 100%，model 98.9% |
| 通过 | `GOPROXY=off go test -count=1 -run '^TestFromResponse' -v ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [统一响应测试](../internal/model/response_test.go)覆盖乱序候选、6 种用量情况、4 种调用正文形式、结束原因冲突和第二项失败。core 语句覆盖率 100%，model 99.4% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestFromToolCalls' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [工具调用列表测试](../internal/model/response_test.go)覆盖同名调用往返、空列表和 13 个失败用例，含参数截断、错误类型及错误脱敏。core 语句覆盖率 100%，model 99.3% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestBuildRequest' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [完整请求测试](../internal/model/request_test.go)核对普通文本、按名强制和多工具筛选。空白模型 ID、强制调用但未声明工具、空历史、非法 Schema 均返回请求零值和可识别的错误。core 语句覆盖率 100%，model 99.4% |
| 通过 · 本地模拟 | `GOPROXY=off go test -count=1 -run '^TestGenerate' -v ./internal/model` · `GOPROXY=off go test -race -count=3 -run '^TestGenerate' ./internal/model` | [HTTP 测试](../internal/model/generate_test.go)验证 POST 路径、完整文本请求、响应元数据、无效选项和已过期上下文不发请求、429 只请求一次、错误脱敏、200 缺少候选、在途取消。竞态检查通过。全包离线复测 `go test -count=1 -cover ./internal/...`，core 语句覆盖率 100%，model 99.5% |
| 通过 · 本地模拟 | `GOPROXY=off go test -count=1 -run '^TestGenerateNamedTool$' -v ./internal/model` | [按名调用测试](../internal/model/generate_test.go)验证完整请求与助手消息。HTTP 200 但缺少调用 ID 或内层 JSON 截断时返回消息零值和 `errInvalidResponse`。上述 Generate 竞态检查和全包覆盖率复测通过，覆盖率不变 |
| 预期失败 | `make doctor` | 离线检查缺少文首三项配置，仅输出缺失变量名并非零退出 |
| 未测 | 第二份配置回放 | CLI 和客户端装配尚未完成 |
| 阻塞 | 真实模型联调 | CLI 未实现，配置未齐。离线序列化与本地模拟均无法证明真实服务支持按名调用 |

<a name="d01-fixes"></a>

### 问题与改进

| 环节 | 现象与原因 | 改进 | 如何确认 |
| --- | --- | --- | --- |
| 接口设计 | 单个 `ToolName` 无法表达“允许多个工具，但只选其中一部分” | 将策略和 `AllowedToolNames` 分开，合并选项后校验最终名单 | 多候选、名单替换和并发复用测试通过。SDK 请求 JSON 已验证只含候选工具且保持声明顺序，真实联调未测 |
| 实现 | 新增 `ToolChoiceForbidden` 后，解析器仍报未知策略 | 补齐禁止模式的校验，替换策略时一并替换名单 | 从强制切到禁止不残留旧名称，有工具时序列化为 `"none"` |
| 验收设计 | 只声明一个工具时，`"required"` 和点名调用可能得到同一结果 | 在本地 HTTP 服务端检查 SDK 发出的 `tool_choice` | 用 `go test -overlay` 临时去掉点名参数，保持模拟响应不变，测试按预期报 `tool_choice` 不符。原用例复测通过，真实 doctor 仍待验证 |
| SDK 编码 | `maximum` 被编码为字符串 `"9007199254740993"` | 用 `json.RawMessage` 保留每个顶层值 | 回归测试检查 SDK 函数定义 JSON 中的 `maximum` 是精确数字 `9007199254740993` |
| SDK 解码 | 数字 ID 和数字函数名被转成字符串，`Field.Valid()` 仍为真，两个反例首次测试失败 | `isJSONString` 同时核对字段的原始 JSON 类型 | 数字 `7` 和 `42` 被拒绝，字符串 ID `"007"` 往返不变 |
| 版本核对 | GitHub 匿名提交 API 返回 403，额度为 0 | 等待重置后重试 `GET /repos/Tencent/WeKnora/commits/{sha}` | 返回 200，完整提交 SHA 和根目录树 SHA 均与本地一致 |

### 学习与自测

开发者已说明 `ToolCalls` 保存调用列表，每条工具结果只关联一个 `ToolCallID`。待独立画出普通文本和指定工具两条请求与响应，标出协议转换点、未知用量处理及失败输入。单次请求隔离、协议映射和实参校验边界仍待独立讲解。

1. HTTP 200 且外层响应能解码，为什么 `function.arguments` 仍可能无效？
2. 为什么 doctor 的第二次请求只传 `tool_choice=required` 无法验证按名称选择函数？

<a name="d01-review"></a>

### 经验与复盘

**阶段经验**　新增禁止模式时，常量已经定义，选项解析仍报错。以后增加策略，要沿着“常量定义 → 选项解析 → 请求 JSON”逐层检查，同时准备一个合法请求和一个策略切换反例。

**协作观察**　开发者选择角色常量、消息结构和函数式选项，新增禁止模式并指出多候选需求。AI 按委托实现类型、策略映射和测试。总耗时、人工核对与返工耗时、完整口述和独立复现情况未知，未评分。

**日终待核对**　真实服务能否接受指定函数对象并返回匹配的调用？哪些设计判断经联调后需要调整？完成验收和本人讲解后，再根据结果归纳保留的做法、需要改进的环节和带到 D02 的检查项。

<a name="d00"></a>

## D00 · 工程准备

2026-12-25 · 准备阶段单独验收 · macOS arm64 · Go 1.27.4 · Git 2.50.1 · GNU Make 3.81

### 任务与验收标准

- [x] 从干净检出建立 Go 模块和离线验证入口，不依赖模型密钥或数据库。
- [x] 锁定两个参考仓库和权限范围，验证错误清单会导致检查失败。
- [x] 建立 Git 工作流、接手流程与项目记忆。独立新会话自动接手仍待实测。

### 设计与选型

| 环节 | 决策与理由 | 分支与提交 |
| --- | --- | --- |
| 工程基线 | [ADR-001](DECISIONS.md) 先保证离线复现，按任务引入 SDK，分开环境检查与真实模型探测 | `chore/d00-bootstrap` 从 `main` 的 `fb499ff` 开始，`28a5f51` 建立基线，`1c0ec86` 修复检查，`502c484` 记录复测 |
| 协作方式 | [ADR-002](DECISIONS.md) 由 AI 维护记忆，以 Git 差异核对遗漏。将 AGENTS.md 命名为《RepoPilot 开发与 AI 协作指南》，同步 README 与 task-bootstrap | `docs/d00-ai-handoff` 从 `502c484` 到 `99030c8` |
| 模块路径 | [ADR-003](DECISIONS.md) 采用个人域名 `xunznux.top/repopilot`，让内部导入路径独立于代码托管平台 | `chore/d00-module-path` 从 `99030c8` 到 `3a83d71` |

<a name="d00-tests"></a>

### 验收证据

| 状态 | 操作 | 观察结果 |
| --- | --- | --- |
| 通过 | `git clone --no-local . <新目录>`，检出 `1c0ec86`，执行 `make setup`、`make verify` | 新目录检查通过，复查工作区干净 |
| 通过 | 关闭代理执行 `go list -m`，在隔离副本测试内部包导入 | 返回新模块路径，内部导入成功。当时仓库尚无 Go 业务代码 |
| 通过 | `cmp` 比对资料包、当时的飞书方案第 02 章和 `repos.lock`，执行 `git check-ignore` | 清单逐字节一致。Eino 继承读取范围，WeKnora 仅索引 README、agent 目录和 service 下的 `knowledgebase_search*.go`，均在 allow 内。环境文件、本地运行记录和 bin 被排除，`.env.example` 可提交 |
| 通过 | Skill 的 `quick_validate.py`、文档链接、README 两条 lark-cli 查询及本地检查 | 格式和查询可用。未验证独立 Codex 新会话的自动触发和中断补记 |
| 跳过 | `make test` | 无 Go 包，显示 SKIP。隔离副本的临时测试用于验证失败传播，不计入产品测试 |
| 预期失败 | `make doctor` | 缺 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY` 时仅报变量名并非零退出。虚拟值重跑成功且未回显值。未安装 SDK、调用模型或访问数据库 |

<a name="d00-fixes"></a>

### 问题与改进

| 环节 | 现象与原因 | 改进与结果 |
| --- | --- | --- |
| 工程路径 | 首次在 `/tmp` 下复测时，路径别名导致目录误判 | 改用文件身份比较，重新从干净目录验证通过 |
| 检查可靠性 | 正常清单和空工程不足以证明检查能拦截错误 | 在隔离副本将 SHA 改为 `bad` 并另放失败测试，两种情况都能阻止 verify。修正后通过，临时测试未入库 |
| 公开安装 | D00 时没有 Git 远端，本机和 Google 公共 DNS 查询 `xunznux.top` 返回 NXDOMAIN，HTTPS 请求失败 | 本地开发不受影响。公开安装前仍需核对真实仓库地址、DNS 和 HTTPS 静态映射 |

### 学习与自测

本人尚未口述，未评分。

1. 为什么 WeKnora 的 `internal/models/api/embeddings.go` 允许读取却不会入库？
2. 怎样证明 A 的可运行性不依赖 Graph？

<a name="d00-review"></a>

### 经验与复盘

**日终复盘 · 依据 D00 留存证据补记**　干净检出暴露了原工作目录里看不出的路径问题。保留“换目录复现”和“故意让检查失败”两种验收方式。前者验证可迁移性，后者确认错误能传递到命令退出码。

**带到 D01 的教训**　当时 `make verify` 成功但业务测试跳过，虚拟配置也能通过离线 doctor。后续要分别报告工程检查、实际执行的测试、回放和真实服务结果。模块远程安装及新会话接手仍待独立验证。实际投入和人工返工耗时未知。
