# 03 · 根目录已经查到 compose/，第二项失败还能告诉模型吗？

用户问“查询 Eino 根目录并列出 compose 所在路径”。假设模型一次提出两个请求，第一项列根目录，第二项再进 `compose` 看看。第一项已经找到了 `compose/`。如果第二项漏传路径，还有机会拿第一份清单回答吗？如果第二项访问了未授权的目录呢？

**漏传路径时可以把第一份清单和第二项的错误提示一起发回。越权时立即停止，连第一份清单也不单独发送。** 要解释这两种结果，得看清程序在什么时候接纳请求、什么时候扣掉执行次数，又在什么时候把结果写进历史。

> D03 · FR03、FR07 · RepoPilot `d4fd1d6`，含提示词 `d03-ask-v4`、真实闭环验收与反例测试。沿[章导读](README.md)里的工具分支，从一条 `assistant` 消息走到下一次生成前。下文双调用来自[离线脱敏回放](../../../PROGRESS.md#d03-ask-replay)，真实联调另列。

<a name="batch"></a>

## 第一项为什么要等第二项检查完？

[上一节](02-messages.md)中，模型把想做的动作写进一条助手消息的 `ToolCalls` 数组。下面按[根目录和子目录回放](../../../../cmd/repopilot/ask_replay_test.go#L22-L57)整理这条消息。`Arguments` 一栏展示应用收到的原始 JSON 字节对应的文字。

| 数组下标 | `ToolCall.ID` | `Function.Name` | `Function.Arguments` |
| --- | --- | --- | --- |
| 0 | `call_001` | `list_tree` | `{"path":"."}` |
| 1 | `call_002` | `list_tree` | `{"path": "compose"}` |

两次调用可以落在同一个 Go 对象上。要是按函数名保存结果，第二份清单就会覆盖第一份。改用 ID 之前，再想一步。假如第二项也叫 `call_001`，等第一次 GitHub 请求发出才发现重号，已经花掉的请求就收不回来了。

### 先看参考项目怎样保住一次调用的身份

Eino 的 [genToolCallTasks](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L944) 按工具名寻找执行入口，每一项各有一份任务，保留自己的调用 ID。若未配置未知工具处理器，遇到陌生名称会在这一步失败。选用[串行执行](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1182-L1186)时，普通工具的 [Go 错误先记在对应任务上](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1025-L1035)，[串行遍历](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1079-L1089)结束后，`Invoke` 再[检查错误](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1203-L1209)。成功路径把[同一项的输出和编号](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241)放在同一条消息里。

WeKnora 的普通工具分支完成一批后，[保存执行步骤并调用 appendToolResults](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1355-L1365)。这个方法用步骤里的参数[重新编码助手调用，再逐条追加同号结果](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1085-L1118)。到了协议层，开发参考 eino-ext 的 [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 展示了另一层职责，按调用方给出的角色、正文、调用列表和结果 ID 填写请求。它收到两条写反编号的结果，也没有原始执行记录可供纠正。

RepoPilot 同样按原下标收集结果。这里还要求保留上表第二项冒号后的空格，直接暂存原始助手消息可以避开重新编码。遇到权限拒绝时，循环在当前项就停下，后面的调用不再执行。

### 三种检查各需要什么信息？

[runLoop](../../../../internal/runtime/native/loop.go#L87-L94) 确认本轮允许工具后，进入 [runToolRound](../../../../internal/runtime/native/tool_round.go#L49-L58)。它把整条调用列表交给 [prepareBatch](../../../../internal/runtime/native/tool_batch.go#L41-L88)。假设模型请求已消耗一次，当前还剩五次生成、十二次工具执行。

1. **能启动整轮吗？** 先检查任务是否取消、列表是否为空、有没有查表入口，再比较调用数与工具余额。假如只剩一次额度，两项均不启动，查表次数也是零。
2. **每条结果能找到唯一的请求吗？** [validateToolCallIDs](../../../../internal/runtime/native/call_ids.go#L25-L39) 用去空白后的值判空，按原字符串记录首次出现的下标。`007` 和 `7` 分开保留。[acceptBatch](../../../../internal/runtime/native/call_ids.go#L53-L72) 再查本次任务历轮已经接纳的 ID。新一轮提出相同 ID 会冲突，重发历史中的旧消息无需重新登记。独立提问各有自己的集合。
3. **本轮开放了这个工具，应用也找得到它吗？** 先查本轮声明，再调用 [Registry.Lookup](../../../../internal/tools/registry.go#L70-L76)。未开放的名称不查表。名称已开放却没有实现，要排查装配。两种情形都不会执行第一项，即使它已经查表成功。

Go 的 `map` 直接赋值会共享底层数据。预检先用 `maps.Clone` 复制已有编号，在副本上接纳新编号。各项都绑定好实现、复制实参后，才把副本交给任务。否则第二项查表失败时，第一项的编号可能已经留在原集合中。这个额外副本换来了失败后原集合不变，见 [D03-P05](../../../PROGRESS.md#d03-p05)、[D03-P06](../../../PROGRESS.md#d03-p06) 和[预检拒绝用例](../../../../internal/runtime/native/tool_batch_test.go#L42)。

<a name="tree"></a>

## 第一次查根目录，哪些步骤真的会访问 GitHub？

请跟着 `call_001` 找到第一次 GET。再从目录清单往回走，看看谁能把 `compose/` 交给模型，谁还保留着 `call_001`。

![从整轮预检到目录工具执行，参数和授权通过后查 Git 对象缓存，读取器按需访问 GitHub，循环为过滤后的清单编号并按原调用回填](assets/tool.png)

[图源](assets/tool.svg) · [工具输入和返回值](../../../../internal/tools/list_tree.go#L91-L121) · [读取器查缓存](../../../../internal/source/github/tree.go#L61-L85) · [循环按下标填入结果](../../../../internal/runtime/native/tool_round.go#L65-L92)

[executeTool](../../../../internal/runtime/native/tool_round.go#L138-L155) 在进入工具前扣一次额度，余额从 12 变成 11。`ListTree.Execute` 只收到上下文、本次授权和参数。它从授权里取出仓库与提交，调用命令包[装配时传入的 reader.ReadDir](../../../../cmd/repopilot/ask.go#L60-L65)。调用编号留在循环的 `boundToolCall` 里，等结果沿原路返回。

### 模型能选路径，谁决定能不能读？

模型只提交 `path`。[参数解析器](../../../../internal/tools/list_tree_args.go#L19-L30)只接受一个名为 `path` 的非空字符串字段，拒绝额外字段和重复键。传入 `{}` 会得到 `BAD_ARGS` 与字段提示，Go 错误仍为 `nil`。这时工具已经执行过，读取器还没被调用。

即使字符串合格，也要经过以下检查。

- [allowsRepo](../../../../internal/tools/list_tree.go#L129-L150) 核对任务选中的单个仓库与提交，并要求每条读取规则都受装配时的上限覆盖。`index_include` 只管入库。把模型提示里的文字当作授权，无法阻止模型提出范围外的路径。
- [checkListTreePermission](../../../../internal/tools/list_tree_access.go#L27-L59) 检查目标目录。按 [Eino 的六条授权](../../../../repos.lock#L5-L14)，根目录 `.` 可以列出通往授权项的第一段。比如 `flow/agent/react/` 在这一层只露出 `flow/`。进入 `compose` 时，`compose/` 这条授权覆盖整个目录。
- [ReadDir](../../../../internal/source/github/tree.go#L61-L99) 在查缓存前复核锁定版本和目录上限。向下走时还要看父树里的对象类型，不能沿符号链接或子模块继续读。即使本地规则通过，GitHub 仍可能拒绝访问。

一个实际的分歧就在末尾的斜杠。清单用 `compose/` 表示目录，下一次查询应传 `{"path":"compose"}`。传 `{"path":"compose/"}` 能通过 JSON 检查，末尾的空路径段却过不了[路径校验](../../../../internal/tools/list_tree_access.go#L90-L96)，工具返回 `FORBIDDEN`。若先清理路径再判断，还可能把 `compose/../schema` 里的跳转抹掉。

[真实联调的 v3 复测](../../../PROGRESS.md#d03-live-results)记录到第二项因尾随斜杠被拒，具体目录名没有记录。上面的 `compose/` 来自[单独构造的离线反例](../../../../cmd/repopilot/ask_replay_test.go#L156-L183)。[v4 系统提示](../../../../internal/runtime/native/prompt.go#L72-L76)建议只问位置时先查父目录，路径检查继续生效。两次成功的真实观察都只执行了一次根目录查询。

这也说明预检的边界。调用数和编号在第一项启动前就能算清，远端是否允许读取只能在访问时确认。若未来要求所有本地路径都通过后才能发出第一个 GET，可以考虑由工具提供独立的参数与权限预检方法，避免在循环里再写一套路径规则。执行时仍需处理远端拒绝。见 [D03-P10](../../../PROGRESS.md#d03-p10) 和 [ADR-025](../../../DECISIONS.md#adr-025)。

### 两次工具执行为什么合计发三次 GET？

回到两项都成功的脱敏回放。测试从空缓存开始，两个客户端的 HTTP 请求都由内存中的模拟响应接住。表里只写标识的前八位，实际使用完整值。

| 谁需要这个对象 | 缓存未命中时的 GET | 拿到什么 |
| --- | --- | --- |
| `call_001` 先找锁定提交 | `commits/2a53e467…` | 提交指向根树 `0c804213…` |
| `call_001` 列根目录 | `git/trees/0c804213…` | 25 个直接子项，其中 `compose` 指向子树 `b66406f4…` |
| `call_002` 列 `compose` | `git/trees/b66406f4…` | 子目录 58 项，含 `tool_node.go` |

[第一张表](../../../../internal/source/github/tree_cache.go#L22-L26)用仓库和提交号找根树号，[第二张表](../../../../internal/source/github/tree_cache.go#L34-L38)用仓库和树号找一层目录。第二项仍从提交开始定位，前两次查表都命中，只需再取子树。对象加载失败或树已截断时，[缓存收尾](../../../../internal/source/github/tree_cache.go#L106-L134)会移除该条目。下一次读取仍有机会重新请求。

读取器交出一层条目和截断标记。[treeResult](../../../../internal/tools/list_tree.go#L183-L214) 每次都按本次任务授权过滤，给目录补上 `/`，排序去重后最多留下 100 项。回放的根目录从 25 项变成 6 项，`Evidence[0].Path` 为 `.`，`Text` 里有完整一行 `compose/`。即使缓存命中，收窄授权的任务也只应看见自己获准的项。

若上游或本地截断，已列出的条目仍可证明存在。一个可见项也没找到时，完整清单返回 `EMPTY`，截断清单返回 `UNAVAILABLE`。二者都没有可登记的目录证据。即使完整，也只能说本次范围内没有可见项。

<a name="evidence"></a>

## 两条结果能不能共用一个证据编号？

工具返回的 `ToolResult` 里还没有证据编号。先看第一项从工具返回到写回历史时多了什么。以下按[回放断言](../../../../cmd/repopilot/ask_test.go#L207-L242)摘出关键字段，省略仓库、提交和其他可见项。

```text
原始请求      ToolCall.ID = "call_001"         path = "."
工具返回      Code = "OK"                     Evidence[0].ID = ""
循环暂存      Role = "tool"                   ToolCallID = "call_001"
解码正文      code = "OK"                     evidence[0].id = "E1"
              evidence[0].path = "."          text 中有一整行 compose/
```

[recordEvidenceAndBuildMessage](../../../../internal/runtime/native/evidence.go#L27-L50) 复制工具返回的证据切片和当前登记表，试着分配编号。工具自行预填了 ID 会被拒绝。只有 [buildToolMessage](../../../../internal/runtime/native/tool_message.go#L84-L108) 成功编码，当前工作副本才接受这个编号。正文只选取 `code`、`summary`、`retryable`、`truncated`、`evidence` 五个字段。消息外层的 `ToolCallID` 取自原始请求，后续由[模型适配器](../../../../internal/model/message.go#L114-L123)写入协议字段。

[registerTree](../../../../internal/runtime/native/evidence.go#L58-L69) 在本任务里逐项比对证据类型、仓库、提交、目录、可见文本和截断标记。六项一致即可复用编号。保留文本并逐项比较要付出内存和扫描成本，当前一次提问最多执行十二次工具，直接比较还能看清两份材料究竟差在哪里。

[两组回放](../../../../cmd/repopilot/ask_replay_test.go#L52-L68)刻意换了第二组的编号顺序。按请求先后读每行，看看哪一列可以合并。

| 助手给出的顺序 | 两条工具结果 | GET 总数 | 最终引用 |
| --- | --- | --- | --- |
| `call_001` 查 `.`，`call_002` 查 `compose` | `call_001 → E1`，`call_002 → E2` | 3 | E1 |
| `call_002` 查 `.`，`call_001` 也查 `.` | `call_002 → E1`，`call_001 → E1` | 2 | E1 |

第一组能抓住两份正文互换，第二组能抓住擅自按编号排序。两组结果都要发两条，最终回答都只需要引用根目录。[D03-P09](../../../PROGRESS.md#d03-p09) 把这三个判断分开。缓存键决定哪些 Git 对象值得复用，任务证据表决定哪些材料可以共号，助手请求决定应当回几条消息。

<a name="publish"></a>

## 哪些变化可以留到最后一起写入？

现在换到[串行执行专项](../../../../internal/runtime/native/tool_round_test.go#L24-L103)。为隔离权限分支，测试只授权 `compose/`，读取器由本地函数代替。工具余额从 5 开始，模型还可生成两次，历史只有用户问题，证据表为空。两项都通过预检，首项查 `.` 已取得 `compose/`。此刻暂存的 `E1` 还不能从正式证据表查到。

| 第二项 | 漏传 `path` | 查询未授权的 `schema` |
| --- | --- | --- |
| 工具结果 | `BAD_ARGS`，附字段提示 | `FORBIDDEN`，中止本轮 |
| 已登记的调用 ID | 两个都保留 | 两个都保留 |
| 执行次数、读取次数、剩余额度 | 2、1、3 | 2、1、3 |
| 本轮写入任务历史 | 原助手消息、成功结果和参数提示 | 零条 |
| 正式证据表 | E1 可查，无 E2 | 仍为空 |
| 下一次模型请求 | 可以发，前置当轮 `system` 后共五条 | 不再发 |

[runToolRound](../../../../internal/runtime/native/tool_round.go#L109-L124) 在写入前最后检查一次取消，然后才追加整轮消息、替换证据表并记录读取结果。一次正常读取或确认空集会留下 `OK` 或 `EMPTY`，参数错误没有读取目录，不能冲掉此前的读取故障。这个记录供后面判断任务是否因依赖故障而失败。

**已接纳的 ID、已启动的尝试、可交付的轮次分别记账。** 这就是 [D03-P11](../../../PROGRESS.md#d03-p11)。暂存一份消息切片和一份证据表，可以在中途失败时直接丢弃。它无法撤回已经发出的 GET，也没有让并发读写自动安全。当前由驱动循环的同一个 goroutine 在成功分支依次写入。如果以后允许并发或中断恢复，还要单独处理在途操作，核对恢复时有没有重复执行或把半轮结果发给模型。见 [ADR-026](../../../DECISIONS.md#adr-026)。

<a name="predict"></a>

## 纸上推演 · 第三项根本没有启动

任务上一轮已有 E1，工具余额为 5。新一轮三项均通过预检，第一项得到新材料，第二项被拒绝访问，第三项尚未开始。假设无重试。请写下本轮新增 ID 数、剩余额度、新增历史条数，以及此时从任务表还能查到哪些证据。如果第二项换成与第一项重号，答案会怎样变化？

<details>
<summary>展开核对三个写入时点</summary>

权限拒绝发生在第二项执行中。本轮已经接纳 3 个 ID，实际启动 2 次，还剩 3 次。新增历史为 0，任务表只能查到旧 E1。即便旧证据还在内存，越权时[对外交付](../../../../internal/runtime/native/delivery.go#L37-L58)也会隐藏它的定位。见[保留旧轮次的中止测试](../../../../internal/runtime/native/tool_round_test.go#L197)。

同轮重号在预检就能发现。本轮新增 0 个 ID，工具一次也没启动，额度仍为 5。新增历史为 0，任务表仍只保留旧 E1。两种情况的历史相同，查表和执行次数能区分它们。再把第二项改成可恢复的超时，就需要考虑下一节的预留额度。

</details>

[上一节 · 消息历史与配对](02-messages.md) · [章导读](README.md) · [下一节 · 修正与重试](04-recovery.md)
