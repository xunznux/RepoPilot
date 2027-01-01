# D02 · 22 个设计问答，列一次目录时哪些判断会改变结果？

[章导读](README.md) · [思考题](questions.md) · [过程图](figures.md) · [独立复盘](review.md)

两个任务都用 `list_tree` 查 `{"path":"."}`。如果共享一个新读取器，两次执行合计可以只发两个 GET，却仍要分别判断能展示什么。先沿[根目录查询图](README.md#sequence)找出每次调用都要经过的检查，再把目标换成 `flow/agent/react`，观察哪里可以省掉请求。

下列编号按[当天设计问答](../../../PROGRESS.md#d02-qa)的原顺序补排，与自测题号分开。D02 以 `5614c5d` 为准。仓内代码链接指向 D03 收尾版 `d4fd1d6` 的对应位置，行为变化单独说明。[清单](../../../../repos.lock#L5-L19)锁定 Eino `2a53e467` 和 WeKnora `3d8a8142`。eino-ext `03db0f5c` 仅作开发参考。备选方案的适用条件是针对本例的判断。

| 想追踪什么 | 从这里读 |
| --- | --- |
| Go 调用 | [01 注册](#k01) · [02 结果与消息](#k02) · [03 每次授权](#k03) · [04 声明与查找](#k04) |
| 读取前后 | [05 校验入口](#k05) · [06 解码](#k06) · [07 授权重叠](#k07) · [08 可见条目](#k08) · [09 装配](#k09) · [10 数量上限](#k10) · [11 截断](#k11) |
| GitHub 请求 | [12 两种 SHA](#k12) · [13 五次 GET](#k13) · [14 路径缩短](#k14) |
| 复用与验证 | [15 缓存位置](#k15) · [16 两张表](#k16) · [17 等待与取消](#k17) · [18 锁](#k18) · [19 回放](#k19) |
| 授权规则增多后 | [20 首个错误](#k20) · [21 加速比](#k21) · [22 常驻索引](#k22) |

<a name="k01"></a>

## 01 · 注册应该属于单个工具还是注册表？

1. **答案与实现**　应用选择要装配的工具，[Registry.Register](../../../../internal/tools/registry.go#L43-L63) 检查名称是否已被占用。值为 nil 的 `core.Tool`、持有空指针的 `core.Tool` 或空白工具名都不能入表。A 先占用 `list_tree`，登记同名 B 时返回 `ErrDuplicateTool`。随后按名称查找并执行一次，[测试](../../../../internal/tools/registry_test.go#L27-L54)要求声明仍是 A，A、B 的调用次数分别为 1 和 0。
2. **设计取舍**　只有注册表知道哪些名字已占用。如果直接覆盖再从 map 生成声明，表长仍为 1，[ResolveOptions](../../../../internal/core/model.go#L88-L97) 也只看得到一个名字。写入前拒绝能保住原绑定，代价是装配方必须处理冲突。同一对象注册一次后，仍可调用两次 `Execute`。见 [D02-P01](../../../PROGRESS.md#d02-p01)、[D02-P05](../../../PROGRESS.md#d02-p05)。
3. **其他方案**　WeKnora [registerTool](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L57-L82) 为防止同名替换，告警后保留先到的对象，调用方不会收到注册错误。适合能容忍部分工具未加载的场景。若未来要成组装配插件，可让装配函数决定整组去留，仍让注册表统一判重。

<a name="k02"></a>

## 02 · 为什么用 ToolResult 表示工具执行结果？

1. **答案与实现**　[根目录验收](../../../../internal/source/github/tree_acceptance_test.go#L98-L120)直接执行工具，得到 `Code=OK`、摘要、不可重试、未截断和一条含六个名称的 `tree` 证据。D02 的工具调用到这里结束。D01 能[读出调用 ID](../../../../internal/model/response.go#L118-L135) 和[编码已关联的结果](../../../../internal/model/message.go#L114)，两端分别通过仍不能证明中间已经配对。
2. **设计取舍**　[ADR-010](../../../DECISIONS.md#adr-010) 把早期的 `Observation` 改称 `ToolResult`，直调也能看出数据来源。调用方要额外保留原请求的 ID。D03 [同参回放](../../../../cmd/repopilot/ask_replay_test.go#L59-L80)中，助手同轮先列 `call_002` 再列 `call_001`，都查根目录并共用 E1。循环保留原助手消息，再按原顺序回填两条工具消息，[各自的 ToolCallID](../../../../internal/runtime/native/tool_message.go#L102-L108) 对应原请求。[现行结果](../../../../internal/core/tool_execution.go#L21-L31)另有供调度用的 `RetryAfter`，不写入模型正文。
3. **其他方案**　Eino [genToolCallTasks](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L944) 用名称选执行入口，另把 ID 存入每个任务。[ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241) 取同一任务的输出与 ID 组成消息。直接交付消息适合下一站就是模型的节点。RepoPilot 还要在直调中检查证据和截断，保留结构化结果，由 [D03 循环](../../../../internal/runtime/native/tool_round.go#L49-L92)完成配对。

<a name="k03"></a>

## 03 · 同样是查询根目录，为什么每次还要传 Scope？

1. **答案与实现**　`{"path":"."}` 只说明查根目录。[Scope](../../../../internal/core/scope.go#L5-L15) 由应用传入，指定仓库、锁定提交和路径。固定工具和参数，在[契约替身测试](../../../../internal/core/tool_execution_test.go#L57-L89)中切换模拟提交，证据 SHA 随之变化。真实 `list_tree` 还要求该版本已列入工具的授权上限。
2. **设计取舍**　同一工具可以服务不同任务，模型不能靠追加 `"sha":"main"` 换版。核心包也不必依赖 GitHub 的清单类型。代价是装配时要转换类型，每次执行都要核对范围。Go 按值传结构体仍会共享切片底层数组，双方须按只读使用。见 [ADR-011](../../../DECISIONS.md#adr-011)。
3. **其他方案**　可以给每个任务单独创建只认识该任务的工具，调用时只传目录。任务短且隔离优先时更省心，代价是要分离工具实例与可共享的读取器。WeKnora [ListSandboxFilesTool.Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sandbox_ls.go#L164-L190) 从工作区布局解析目标，确认可读根后再按会话列举。它的权限依据是会话布局，本例还要固定提交。

<a name="k04"></a>

## 04 · 注册表如何同时支持模型选工具和应用找实现？

1. **答案与实现**　一次 `Spec()` 产生两份用途不同的记录。[Registry](../../../../internal/tools/registry.go#L25-L84) 把名称映射到执行对象，把声明按注册顺序追加到切片。`Specs` 复制外层切片，嵌套 `Params` 只读共享。`Lookup` 精确匹配原名，未命中返回 `ErrUnknownTool`。[替身先注册 read_file，再注册 list_tree](../../../../internal/tools/registry_test.go#L116-L148)，改前者的后续描述和返回切片，都不会改掉已存声明。
2. **设计取舍**　直接遍历 map 顺序不定。只存名称又得每轮重取声明。多存一份声明可稳定展示，执行时仍由名字唯一选中对象。注册完成后只读，按请求[筛选声明](../../../../internal/model/tool.go#L24)比注销共享对象安全。D03 [先核对本轮开放名称再查表](../../../../internal/runtime/native/tool_batch.go#L64-L85)。若需热更新，须让在途调用继续使用发出声明时的版本。
3. **其他方案**　WeKnora [functionDefinitions](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L139-L174) 每次按名称排序，注释明确希望稳定工具声明的字节顺序，便于服务复用请求前缀。Eino [convTools](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L663-L670) 用同一下标关联多种执行入口。前者适合注册顺序不固定的场合，后者适合同时支持流式等多种入口。D02 只有一种 `Execute`，启动顺序由应用掌握。

<a name="k05"></a>

## 05 · 已声明参数规则，为什么还要在具体工具中校验？

1. **答案与实现**　`{}` 是合法 JSON 对象，能经过[模型响应转换](../../../../internal/model/response.go#L126-L135)，却没指定目录。Go 还可以绕开注册表直接调工具。[Execute](../../../../internal/tools/list_tree.go#L91-L113) 先检查上下文和参数，再检查授权。上下文有效时，`{}` 得 `BAD_ARGS`，有效授权下的 `{"path":"../private"}` 得 `FORBIDDEN`。两者的 Go 错误均为 nil，均须核对读取次数为零。见[上级跳转的临时复测](../../../PROGRESS.md#d02-learning)。
2. **设计取舍**　声明告诉模型怎样填写，注册表只负责找到对象。把必需校验放在[直调与查表调用](../../../../internal/tools/list_tree_test.go#L41-L78)的共同入口，直调也会拒绝非法参数，代价是要让声明和解析规则同步。等第二个工具也需要严格解码，再用两套反例验证能否共用解析器。见 [D02-P06](../../../PROGRESS.md#d02-p06)、[D02-P07](../../../PROGRESS.md#d02-p07)。
3. **其他方案**　eino-ext [NewTool](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/wikipedia/wikipedia.go#L67-L80) 把名字和 `w.Search` 交给工具包装器。Eino [InvokableRun](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/tool/utils/invokable_func.go#L174-L197) 默认解码为目标 Go 类型后调绑定函数，可另给解码器。WeKnora [ToolRegistry.execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L221-L245) 先转换参数，再选自定义或通用校验。统一入口能减少重复，仍需保证直调也经过必要检查。

<a name="k06"></a>

## 06 · 为什么要在 Go 解码成功后再检查 Path？

1. **答案与实现**　直接给[解析器](../../../../internal/tools/list_tree_args.go#L19-L30)传 `{}`、`null`、`{"path":null}` 或 `{"path":""}`，都能在新结构体上成功解码并留下空字符串，随后由非空检查拒绝。空输入、数组或截断的 JSON 在解码阶段就被拒绝。`encoding/json/v2` 默认区分大小写、拒绝重复键，另显式拒绝未知字段。`"path"` 与 `"p\u0061th"` 解码后同名。即使前面已填好路径，遇到错误也只交出零值和固定提示。
2. **设计取舍**　[正反用例](../../../../internal/tools/list_tree_args_test.go#L10-L71)把字符串 `"123"` 与数字 `123` 分开，保留空格与原始路径段。用合法 `path` 加多余 `limit` 才能单独测出未知字段漏检。即便授权 `private/`，[权限检查](../../../../internal/tools/list_tree_access.go#L95-L97)也拒绝 `other/../private`，提前清理会抹去跳转。严格处理会增加改参次数。若未来允许空串，须另记字段是否出现。
3. **其他方案**　WeKnora 的通用路径允许[把数字转字符串](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/param_cast.go#L166-L180)，[忽略额外字段](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/param_validate.go#L67-L72)以容忍模型多传参数。类型转换无歧义且扩展字段可忽略时能减少往返。目录名必须是字符串，自动转换会替调用者把数字解释成路径。见 [ADR-013](../../../DECISIONS.md#adr-013)。

<a name="k07"></a>

## 07 · 同一份 allow 里有多条目录规则，重叠时怎样处理？

1. **答案与实现**　同仓的正向授权取并集。早期版本允许 `flow/` 与 `flow/xx/` 并存，仍能读 `flow/other/`。现在 [LoadLock](../../../../internal/source/github/lock.go#L67-L89) 逐仓校验，重复项与父目录覆盖子项都报原规则下标。两条互换也拒绝。`flow/xx` 是文件，只匹配自身。`flow/xx/` 是目录，覆盖后代，匹配不到 `flow/xx_more/`。不同仓库可以各有 `README.md`。
2. **设计取舍**　[早期反例](../../../PROGRESS.md#d02-allow-tests)中，冲突配置仍让 `doctor` 请求了模拟模型。现在启动即报错，退出码 2、零模型请求。代价是配置者要消除冗余。跨层则检查上限。`allow=["flow/"]` 可搭配更窄的 `index_include=["flow/xx/"]`。[入库规则](../../../../internal/source/github/lock.go#L97-L117)省略时继承，空数组不入库，`null` 无效。入库选择无法扩大读取权。
3. **其他方案**　WeKnora [inspectableRootIn](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/workspace_layout.go#L143-L152) 优先返回最具体的可读根，[测试](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/workspace_layout_test.go#L49-L62)仍允许父根下其他文件。适合需要报告命中哪个工作区的场合。RepoPilot 沿用[分隔符判断](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sandbox_ls.go#L293-L302)，选择[在加载时拒绝重叠](../../../DECISIONS.md#adr-014)，免得把较窄规则误当成撤权。

<a name="k08"></a>

## 08 · 根目录的有效授权范围和 list_tree 的返回结果有什么区别？

1. **答案与实现**　假设只授权 `README.md`、`compose/`、`flow/agent/react/`。查 `.` 时三条规则都相关，[权限函数](../../../../internal/tools/list_tree_access.go#L27-L60)提取本层候选 `README.md`、`compose/`、`flow/`，再与真实条目按名称和类型取交集。查 `flow` 只见 `agent/`，查 `flow/agent` 只见 `react/`。也可直接查 `flow/agent/react`，此时整个目标目录获准列举。授权本身无法证明路径存在。
2. **设计取舍**　[过滤函数](../../../../internal/tools/list_tree_access.go#L67-L87)的 `a.Mode` 表示拒绝、部分可见或完整可见，参数 `mode` 表示这一项的文件类型。[Git 的 040000 和 120000](../../../../internal/source/github/tree.go#L159-L174) 分别映射为 Go 目录和链接，直接强转会误判。即使完整可见也拒绝链接和跨层名称。[文件 a 与路径 a/x.go](../../../../internal/tools/list_tree_access_test.go#L67-L86) 使根候选同时保留 `a`、`a/`。误把 `flow/` 当成新授权会放宽范围。正式清单会挡住这次扩大，若清单更宽，任务却可能看到无关目录。因此每次都要从原规则重算。
3. **其他方案**　Eino [InMemoryBackend.LsInfo](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/filesystem/backend_inmemory.go#L86-L99) 从已有文件路径提取首段并去重。RepoPilot 先从授权提取候选，两条共用 `flow/agent/` 前缀的深层规则，在 `flow` 只产生一个 `agent/`。也能逐项扫描完整规则，省去候选表，但每个子项都得重判祖先关系。见[导航与重复候选实验](../../../PROGRESS.md#d02-list-scope)。

<a name="k09"></a>

## 09 · 从工具名到读目录方法，仓库和权限由谁指定？

1. **答案与实现**　[D02 装配方](../../../../internal/source/github/tree_acceptance_test.go#L98-L109)选定仓库，把绑定了接收者的 `reader.ReadDir` 交给 [NewListTree](../../../../internal/tools/list_tree.go#L31-L38)，后者复制仓库、提交和读取上限。查名取得 `core.Tool` 后，Go 根据具体类型进入 `(*ListTree).Execute`。假设上限含 `compose/`，任务只许 `compose/visible.go`，请求列出 `compose`。[执行时](../../../../internal/tools/list_tree.go#L101-L121) 调用 `t.readDir(ctx, repo.Name, repo.SHA, "compose")` 读取一层，若该文件存在，也只返回它。
2. **设计取舍**　[allowsRepo](../../../../internal/tools/list_tree.go#L129-L150) 逐条核对单仓任务。混入越界 `private/` 或含 `xx/../yy` 的规则，即使只查根也整次拒绝。若跳转在模型的 `path`，由[目录判断](../../../../internal/tools/list_tree_access.go#L27-L35)拒绝。两者都须零读取。把同样的跳转[写进清单](../../../../internal/source/github/lock.go#L123-L128) 会更早导致加载失败。读取器另查[清单上限](../../../../internal/source/github/tree.go#L61-L69)，防止绕过工具直接越界。代价是两处规则要保持一致。D03 [独立装配每次 ask](../../../../cmd/repopilot/ask.go#L24-L66)。
3. **其他方案**　Eino [newLsTool](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/filesystem/filesystem.go#L563-L582) 把目录交给后端，再将名称拼成文本。eino-ext 的[本地后端](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/adk/backend/local/local.go#L286-L306)清理路径后调 `os.ReadDir`。RepoPilot 只需注入一个函数，便于[替换数据源、统计读取](../../../../internal/tools/list_tree_test.go#L79-L112)。若多个工具都需要同一权限检查，可以评估按任务创建受限后端，仍须在清理前识别原始跳转。

<a name="k10"></a>

## 10 · 为什么过滤在前，截断在后？看不到条目时一定是空目录吗？

1. **答案与实现**　[边界测试](../../../../internal/tools/list_tree_test.go#L204-L225)先给一个隐藏链接、一份重复的 `file001.go`，再倒序给出 100 个可见文件。[treeResult](../../../../internal/tools/list_tree.go#L183-L215) 先过滤、给目录加斜杠、排序、去重，最后才取前 100 个。完整输入得到 `file000.go` 到 `file099.go`，未截断。可见文件增至 101 个，这 100 个名字不变，截断变为真。
2. **设计取舍**　先截断会让隐藏项占用名额。[漏掉去重曾挤掉最后一个文件](../../../PROGRESS.md#d02-list-execute-tests)，还误报了截断。现在代价是要排序全部可见项。若一项也没留下，只有上游完整才能报 `EMPTY`，含义限于当前授权下无可见项，物理目录里可能全是无权查看的文件。
3. **其他方案**　WeKnora [列出会话目录](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sandbox_ls.go#L164-L211)先确认工作区可读根，再按路径稳定排序、限制数量，注释说明要让重复分页得到一致结果。若上游已经按同一任务授权、去重并稳定排序，可让上游限制数量。当前 GitHub 返回的是共享原始树，只有工具知道本次哪些项能占名额。

<a name="k11"></a>

## 11 · 已有 ToolResult.Truncated，为什么 TreeListing 还要传截断标记？

1. **答案与实现**　只授权 `flow/agent/react/`，查 `flow/agent`，假设本次只拿到 `multiagent/`。过滤后可见数为零。`TreeListing.Truncated=false` 时返回 `EMPTY`，为真时 `react/` 可能还没返回，工具报 `UNAVAILABLE` 且截断。两种情况都无证据。若截断响应中已有可见的 `react/`，则报 `OK` 并附部分证据。见[同类三分支测试](../../../../internal/tools/list_tree_test.go#L227-L247)。
2. **设计取舍**　[readTree](../../../../internal/source/github/tree.go#L205-L219) 用 `*bool` 区分明确的 `false` 与缺失、`null`，后两者按无效响应拒绝。验证后 [TreeListing](../../../../internal/core/tree.go#L15) 用布尔值传递上游状态，工具再合并可见项超过 100 的情况。权限过滤不算截断。多传一个字段才能保住判断空集的依据，合并后仅凭最终标记无法还原截断发生在哪一层。
3. **其他方案**　Eino [newLsTool](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/filesystem/filesystem.go#L569-L581) 在列表长度为零时直接返回无文件提示。能保证读全的后端可以这样简化。对可能截断的数据源，也可以一律拒绝不完整响应，代价是失去已经核实的可见名称。需要证明某项不存在时，应先补齐范围。见 [D02-P17](../../../PROGRESS.md#d02-p17)。

<a name="k12"></a>

## 12 · 读根目录为什么需要两种 SHA？证据应该用哪一个？

1. **答案与实现**　提交标识一次版本，树标识一层目录内容。Eino [真实根目录查询](../../../PROGRESS.md#d02-live)先 GET `commits/2a53e467…`，[核对提交](../../../../internal/source/github/tree.go#L128-L144)并取得 `commit.tree.sha`。再 GET `git/trees/0c804213…`，[核对树](../../../../internal/source/github/tree.go#L205-L219)。证据保留完整提交 SHA 和 `Path="."`。这里只缩写展示，实际请求使用 40 位标识。
2. **设计取舍**　不同提交可以共享根树。用树号作证据会丢掉本次选定的版本，追随默认分支又可能读到更新后的内容。代价是首次多查一次提交。读取器[固定主机并阻止重定向](../../../../internal/source/github/tree.go#L41-L53)，忽略响应中的 URL。GitHub 的 [recursive 参数](https://docs.github.com/en/rest/git/trees#get-a-tree)只要出现就会递归，必须省略整个参数，传 `recursive=false` 也会递归。[故障注入](../../../PROGRESS.md#d02-github-root-tests)能检出用错编号和多传参数。
3. **其他方案**　WeKnora 的 GitLab [ListResources](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/connector.go#L77-L93) 取项目默认分支，把版本和目录交给后端，适合浏览当前项目。[walkFiles](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/connector.go#L447-L475) 另行递归。这里没有同样的 GitHub 提交到树的调用。若改用按路径读取的服务，仍要证明该路径绑定锁定版本并满足单层读取约束。

<a name="k13"></a>

## 13 · 非递归查询为什么要发五次请求？找到目录名能立刻发下一次吗？

1. **答案与实现**　冷缓存查 `flow/agent/react` 需要一次提交查询，再逐层读根、`flow`、`agent`、`react`。第四次 GET 才拿到 `react` 的树号，第五次才知道里面有没有 `callback.go`。下一次的输入依赖上一次的结果。[五步测试](../../../../internal/source/github/tree_path_test.go#L42-L92)模拟目标层截断，仍能展示已验证的 `callback.go`。这五次是本地 HTTP 模拟。
2. **设计取舍**　[readTree](../../../../internal/source/github/tree.go#L220-L237) 检查返回的全部条目，包括单段名称、对象标识、类型与模式。同名同属性合并，同名目录后又出现链接则拒绝整层。若祖先被截断，即使命中目标也无法排除后续冲突，[ReadDir](../../../../internal/source/github/tree.go#L73-L85) 停止并保留截断，工具报 `UNAVAILABLE`。这会放弃部分可能有效的目录，换来下一跳发出前的完整检查。
3. **其他方案**　[短路径反例](../../../../internal/source/github/tree_path_test.go#L102-L130)中，查 `schema/sub` 时如果看到首个 `sub` 就前进，后面的同名链接还没检查就会多发第四次 GET。本章对照的三个项目中未找到相同的 GitHub 逐层判断。若大目录经常截断，可评估能补齐整层的接口，先验证冲突跨页时仍会停止，再比较请求数和超时率。见 [ADR-018](../../../DECISIONS.md#adr-018)。

<a name="k14"></a>

## 14 · ReadDir 循环里的 dir 为什么越来越短？为什么要单独写 listing？

1. **答案与实现**　授权检查用完整路径。进入[定位循环](../../../../internal/source/github/tree.go#L73-L99)后，`treeSHA` 指当前树，局部 `dir` 存剩余路径。在 `flow` 树中从 `agent/react` 取出 `agent`，下一轮只剩 `react`。`strings.Cut("react", "/")` 返回的 `false` 仅表示没有分隔符，还要查这一段。拿到目标树的 SHA 后，还要再读这棵树。[listing](../../../../internal/source/github/tree.go#L192-L198) 新建只含名称、模式和截断状态的列表，不再联网。
2. **设计取舍**　过早转换会丢掉下一跳的 SHA。查表先看 `ok`，缺失返回 `fs.ErrNotExist`，否则零值模式也会被当普通文件。普通文件返回 `fs.ErrInvalid`，这两类都映射为 `UNAVAILABLE`。链接、子模块返回 `fs.ErrPermission`，工具报 `FORBIDDEN`。[删除普通文件分支的反例](../../../PROGRESS.md#d02-tree-branches)会误报越权。多保留内部结构、到终点再复制，换来明确的失败原因和不受修改的共享树。
3. **其他方案**　WeKnora [walkFiles](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/connector.go#L452-L467) 发现目录后用完整路径递归，适合遍历所有后代。已知单一目标时，也可以先把路径拆成切片再逐项查找，便于保留下标。当前循环只需余下字符串与树号，原始路径一直留在工具层，证据不会变成最后一段或空串。

<a name="k15"></a>

## 15 · 同一个目录在 gitTree、TreeListing 和 ToolResult 中分别保留什么？

1. **答案与实现**　[gitTree](../../../../internal/source/github/tree.go#L178-L198) 按名称保留文件模式和子项 SHA，供定位下一级。目标层转为 `TreeListing`，只剩名称、模式和上游截断状态。`ToolResult` 已按本次授权过滤，成功时证据带仓库、提交、完整目录路径和可见名称。[本地模拟](../../../PROGRESS.md#d02-cache-tests)中，A 可查整个 `flow/agent/react/`，B 只许 `callback.go`。按 A、B、A 查询，可见数为 6、1、6，新增 GET 从 5、5、5 降到 5、0、0。
2. **设计取舍**　缓存完整 `gitTree` 能继续查子目录，也允许每次重新核对授权。每次仍须复制、过滤、排序。若只按仓库、提交和路径缓存答案，先 A 后 B 会多泄露五个文件名，反过来会少给 A 五个。第三次再查 A，可以发现 B 的过滤有没有破坏共享树。见[修改返回切片的测试](../../../../internal/source/github/tree_cache_test.go#L55-L91)。
3. **其他方案**　缓存 `TreeListing` 也可重新过滤，却须防止调用者改写共享切片，继续定位时还要另找 SHA。WeKnora 列举 MCP 工具时先[取得目录快照](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/mcp_catalog.go#L730-L741)，再由 [visibleTools](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/mcp_catalog.go#L337-L359) 按最新策略筛选。这种分工适合原始数据与展示权限可分离的场景。若上游按身份返回不同内容，缓存键也要隔离身份。

<a name="k16"></a>

## 16 · roots 和 trees 两张表怎样配合定位目录？

1. **答案与实现**　[cachedRoot 与 cachedTree](../../../../internal/source/github/tree_cache.go#L12-L39) 分别用仓库加提交 SHA 查根树号，用仓库加树 SHA 查一层树。读完 `flow/agent/react`，正常留下 1 条提交映射和 4 棵树。同仓另一提交指向同一根树，只需多查一次提交。跨仓即使两个 SHA 都相同，也需独立读取。[版本测试](../../../../internal/source/github/tree_cache_test.go#L178-L222)手工装入多个版本，正式清单每仓只选一个。
2. **设计取舍**　少存任一张表都会重复查提交或查树。两表各有一把锁，保存指向条目的指针，加载完成后才读 `value`。每表最多保留 64 个已完成对象，判定表长时也计入在途条目，超限移除本次条目。第 65 个对象[本次仍可读](../../../../internal/source/github/tree_cache_test.go#L295)。表长上限无法限制总字节数或并发数。更换清单要重建读取器。
3. **其他方案**　eino-ext [BingClient.Search](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/bingsearch/internal/bingcore/client.go#L179-L229) 先验参数，再按查询键取结果，未命中才联网并保存成功结果。按完整请求缓存适合重复查询同一组参数，难以复用另一条路径的祖先树。若大树挤占内存或满表后反复请求，再比较按字节限额与淘汰策略，核对峰值、命中率和实际 GET 数。见 [ADR-019](../../../DECISIONS.md#adr-019)。

<a name="k17"></a>

## 17 · 同一棵树尚未读完，第二个调用如何复用第一次请求？

1. **答案与实现**　A 在 [get](../../../../internal/source/github/tree_cache.go#L62-L100) 的锁内登记条目后解锁加载。B 查到同一指针，解锁后等自己的取消信号或 `ready` 关闭。A 在 [fill](../../../../internal/source/github/tree_cache.go#L106-L134) 写入结果，收尾时按需删键并关闭通道。B 醒来复查自己的上下文，再判断是否接手。若 B 持锁等待，A 无法拿锁关闭通道，两者都会卡住。
2. **设计取舍**　[关闭通道](https://go.dev/ref/mem#Channel_communication)能通知所有等待者，并使关闭前的写入对收到关闭信号的 B 可见。仅发送一个值最多唤醒一个接收者。代价是必须区分两件事。`abandoned` 决定 B 能否读本次结果，`keep` 与容量决定后来者 C 能否命中。表中删键不会作废 B 手上的指针。[八个等待者实验](../../../PROGRESS.md#d02-cache-broadcast)区分了下表各分支。
3. **其他方案**　这里的按键接手机制由 RepoPilot 自行设计。也可让加载单独持有带期限的上下文，避免 A 退出后 B 再查，但最后一个等待者离开后可能仍在请求。只有实测频繁接手造成开销，才值得增加等待者计数与取消逻辑。先复测[取消与普通错误](../../../../internal/source/github/tree_cache_test.go#L228-L293)，同时断言业务结果、加载次数和竞态。

下表假设 B 自己仍需结果。B 主动取消时只有 B 退出。A 取消后仍须等加载函数退出并执行收尾，B 才会接到通知。

| A 这次发生了什么 | 已拿到指针的 B | 之后才查表的 C |
| --- | --- | --- |
| 完整成功且容量足够，包括完整空树 | 读本次树 | 命中 |
| 完整成功但收尾时超限 | 读本次树 | 重新加载 |
| 截断 | 读本次部分结果，保留标记 | 重新加载 |
| 普通上游错误，如限流 | 读同一错误，缓存不重试 | 未命中，重新尝试加载 |
| A 的上下文结束，或加载函数 panic | 重新查表，仍未命中才竞争加载权 | 取决于是否已有调用接手。原 panic 仍向外传播 |

**限流在两个版本的差别**　`5614c5d` 的 `tree.go` 第 259–263 行把 429，以及剩余额度为零或带非空 `Retry-After` 的 403 识别为限流，`list_tree.go` 第 158–169 行将它归为 `UNAVAILABLE`。D03 [区分有效限流提示与普通拒绝](../../../../internal/source/github/tree.go#L245-L273)，[同一读取器的等待期限](../../../../internal/source/github/rate_limit_test.go#L177-L211)可能让 C 在实际 GET 前就返回限流，完整缓存命中不受影响。工具[返回 RATE_LIMITED 及等待时长](../../../../internal/tools/list_tree.go#L158-L175)，[循环按预算最多再试一次](../../../../internal/runtime/native/tool_retry.go#L18-L60)。最终仍限流，回填时状态改为 [UNAVAILABLE](../../../../internal/runtime/native/tool_message.go#L55-L63)。

**权限拒绝优先**　未经授权的路径在工具入口就被拒绝。上游 403 且没有有效限流信号时，同样可能得到 `FORBIDDEN`，但这次已经发出 GET。调用方上下文仍有效时，[权限错误同时伴有超时](../../../../internal/tools/list_tree_test.go#L249-L275)也按拒绝处理，不重试。D03 [第二项越权回放](../../../../cmd/repopilot/ask_replay_test.go#L160-L184)中，第一项已成功，整轮仍终止，无第二次模型请求，也不交付第一项证据。

<a name="k18"></a>

## 18 · 每次 get 都加互斥锁会持续占用 CPU 吗？能否用双重检查锁定（DCL）？

1. **答案与实现**　[当前互斥锁](../../../../internal/source/github/tree_cache.go#L69-L98)只保护同一张表的查找、登记和收尾。A 等网络、B 等 `ready` 时都没有持锁，C 可以查询其他键。Go 竞争锁时可能短暂自旋，也可以挂起等唤醒，挂起期间该 goroutine 不持续执行。争抢和唤醒仍有成本。[Go 1.27.4 核对记录](../../../PROGRESS.md#d02-cache-lock)中的 1 ms 是判断饥饿状态的阈值，不能当作自旋时间。
2. **设计取舍**　`Mutex` 在一次加锁内查找并登记，逻辑简单，命中也得串行查表。[全命中实验](../../../PROGRESS.md#d02-lock-tests)中，3 并发下两种 `ReadDir` 的样本范围重叠。10 并发下备选方案吞吐量约高 34%，每次 CPU 时间约少 7%。墙钟总耗时除以操作数可以换算吞吐量，无法推出单请求延迟。3 是计划中的只读并发量，D03 仍[串行执行](../../../../internal/runtime/native/tool_round.go#L65-L72)。等实际混合负载显示表锁是瓶颈再测。
3. **其他方案**　WeKnora [getAccessToken](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/im/dingtalk/adapter.go#L626-L656) 先用读锁检查，释放后拿写锁复查，再持锁刷新单个令牌。改用 `RWMutex` 加双重检查锁定（DCL）时，第一次查普通 map 也要同步，读锁不能直接升级为写锁。两人同时读到缺失，后拿写锁的人若不复查就会覆盖登记、重复 GET。树表有多个独立键，仍要在锁外加载，还需承担读锁计数和未命中时的第二次加锁成本。

<a name="k19"></a>

## 19 · GitHub 已经真实返回了 compose/，为什么还要回放两份响应？

1. **答案与实现**　[D02 真实测试](../../../../internal/source/github/tree_acceptance_test.go#L18-L25)由 `RP_LIVE=1` 启用，匿名请求提交与根树。[离线测试](../../../../internal/source/github/tree_acceptance_test.go#L31-L73)用另一个读取器和本地 HTTP 服务，依次返回[提交样本](../../../../testdata/github/eino_commit.json)与[根树样本](../../../../testdata/github/eino_root_tree.json)。第二次 GET 的预期树号独立取自树样本，逐字检查 URI、方法、匿名请求与总次数。两次测试都直接调用工具，未请求模型。
2. **设计取舍**　只存最终结果会跳过提交解析、类型识别和权限过滤。若只留六个获准名称，删除过滤仍可能通过。[回放](../../../PROGRESS.md#d02-replay)保留另外 19 项的位置、类型和模式，替换名称与对象 SHA。预期六项[独立写出](../../../../internal/source/github/tree_acceptance_test.go#L109-L120)。这能重现过滤错误，但脱敏树无法重算原标识，离线通过也不能证明今天的公网可用。
3. **其他方案**　eino-ext [TestResponsesLive](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/ark/v2/responses_live_test.go#L39-L55) 用显式开关隔离外部调用，[TestDDGS_News](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/duckduckgo/ddgsearch/search_news_test.go#L27-L41) 在本地先发固定标识，再核对后续请求使用它。RepoPilot 借鉴这两种测试方法。只测工具过滤时可注入列表替身，验证版本与请求顺序则必须保留两步数据依赖。

<a name="k20"></a>

## 20 · 排序已经能发现重叠，前缀树解决什么问题？

1. **答案与实现**　输入 `["a/z.go","a/b.go","a/"]`。[排序副本](../../../../internal/source/github/allow.go#L27-L54)中相邻冲突是原下标 2 和 1，但按原顺序第三条最早覆盖的是 0。[前缀树](../../../../internal/source/github/allow.go#L87-L128)只在发现重叠后按原序插入。`a/` 节点记住最早下标 0，第三条在已有子项的节点结束，报 0 与 2。先有父目录则在插入后代时遇到已有叶子。文件 `a` 和目录 `a/` 分开。
2. **设计取舍**　先记下首个格式错误，只对它之前的合法规则排序，更早的重叠仍优先报告。[原顺序测试](../../../../internal/source/github/lock_test.go#L105-L126)防止错误次序改变。目录保留斜杠，后代在排序中连续紧跟父目录。排除重叠后，[查入库规则](../../../../internal/source/github/allow.go#L61-L73)可二分找精确命中，未中只查前一项，因为中间若还有别的授权，已与父目录重叠。代价是出错时可能排序后还要建树。
3. **其他方案**　WeKnora 的 GitLab [collapsePaths](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/types.go#L90-L115) 对已规范化的路径排序、逐级找已选祖先并跳过冗余。`docs-old` 可排在 `docs` 与 `docs/sub` 之间，不能只看前一项。它适合合并选择。RepoPilot 保留目录末尾斜杠后，顺序为 `docs-old/`、`docs/`、`docs/sub/`，能相邻检查，并须让配置者看到原始冲突。见 [ADR-015](../../../DECISIONS.md#adr-015)。

<a name="k21"></a>

## 21 · 校验快 38 倍、查询快 26 倍，一次清单加载能快多少？

1. **答案与实现**　无法直接推算。[1,024 条合成规则的单核基准](../../../PROGRESS.md#d02-allow-bench)中，[整份校验](../../../../internal/source/github/allow_test.go#L104-L158)从 5,124,707 ns 降至 133,543 ns，[预建索引后一次命中查询](../../../../internal/source/github/allow_test.go#L187)从 1,822 ns 降至 70.93 ns。估算这两项要分别计算新旧的「一次校验耗时 + 查询次数 × 单次查询耗时」，再用旧合计除以新合计。
2. **设计取舍**　[正式清单](../../../../repos.lock#L3-L33)中 Eino 有六条授权，省略入库配置，直接复制，查询零次。WeKnora 有五条授权，显式查三次。两份小清单的排序校验各慢约 10–12 ns。大批合法规则省下比较次数，但 1,024 条中第二条就冲突时，逐对比较只花 233 ns，排序后再建树用了 128,446 ns。
3. **其他方案**　没有可直接套用的参考项目加速比。若大量配置在开头就无效，可重评[逐对检查](../../../../internal/source/github/allow_test.go#L13-L29)，用[原序与下标对照](../../../../internal/source/github/allow_test.go#L30-L64)守住行为。判断 CLI 收益要对同一批清单计时完整 `LoadLock`，纳入文件读取、JSON 解码与错误分布。D02 测量未覆盖整次加载。

<a name="k22"></a>

## 22 · 10 万条规则、每秒 5 万次路径检查、每小时更新一次，服务端如何选索引？

1. **答案与实现**　这是服务端推演。每次构建可服务约 1.8 亿次查询。若规则仍互不重叠且目录保留斜杠，先考虑只读有序切片，二分约需 17 次比较，再按需检查前一项。当前 CLI [只在加载期间用排序副本](../../../../internal/source/github/lock.go#L79-L89)，运行时 [allowsRepo](../../../../internal/tools/list_tree.go#L129-L150) 逐条核对。没有常驻索引或在线换版。
2. **设计取舍**　[临时单核实验](../../../PROGRESS.md#d02-resident-bench)中，每五次查询有一次拒绝，有序切片与路径段前缀树分别为 194.7、115.4 ns。差值 79.3 ns 乘每秒 5 万次，约节省每秒 3.97 ms 的单核时间。两者构建分配约 1.61、8.59 MB，分配量不能当作常驻内存。先核实真实路径分布下的 CPU、并发吞吐、P99、垃圾回收与换版峰值。
3. **其他方案**　若查询已成为瓶颈，前缀树可在遇到授权目录叶子时提前通过，缺少路径段或只走到内部节点则拒绝。本章核对的参考代码没有涉及这一负载下的换版。可在后台构建并验证新版本，用 `atomic.Pointer` 一次发布。每个请求只读一次快照，前置检查和返回过滤共用它。构建失败不发布半份规则，是否能沿用旧权限取决于撤权时限。见 [D02-P14](../../../PROGRESS.md#d02-p14)。
