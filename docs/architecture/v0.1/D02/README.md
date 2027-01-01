# D02 · 从工具名到目录清单，Go 实际做了什么？

用户想知道 Eino 仓库根目录里有没有 `compose/`。假设模型提出 `list_tree` 和 `{"path":"."}`，D02 的验收程序直接用这两项输入调用工具。一个字符串怎样让 Go 找到方法？如果 GitHub 一次返回了 25 项，为什么用户只能看到 6 项？

**应用按名称查回已经注册的 Go 对象，调用它的 `Execute`。工具先判断能否读，再判断读到的每一项能否展示。** 这次根目录查询得到一条证据，里面确实有 `compose/`。学完这一章，你可以沿着一条请求指出哪个函数有权继续、会发出几次网络请求、结果交给谁，以及哪一步还没接通。

> [第一篇](../README.md) · [FR01 / D02](../../../feishu/TECHNICAL_PLAN.md#L821) · 基线 `17d1f08` → 代码快照 `5614c5d`。[双调用复测](../../../PROGRESS.md#d02-shared-root)使用临时测试，另见[日终复盘](../../../PROGRESS.md#d02-review)。本文中的 `v0.1` 表示阶段目标。

[思考题与变体](questions.md) · [22 个设计追问](details.md) · [过程图与版本对照](figures.md)

[详细工具调用图](#sequence) · [项目技术架构](#architecture) · [一次用户提问与回复](#roundtrip) · [六个小节](#sections) · [单页报告和练习](review.md)

<a name="architecture"></a>

## 从哪个入口能真的读到 GitHub？

在 Go 服务里，能列出路由表，只能说明服务认识这个地址。要知道处理器会返回什么，得给它一次具体的请求。RepoPilot 也有这两步。D01 的 `doctor` 让模型点名一个工具，检查名称、编号和参数格式。D02 先把执行这件事单独做通，入口是 [TestListTreeLive](../../../../internal/source/github/tree_acceptance_test.go#L18)。

看下面的项目架构图。从深蓝色的测试入口出发，沿实线找到发起 HTTP 请求的组件，沿虚线回来。留意注册表把工具交给了谁。

![D02 技术架构。验收方使用 Registry 查回工具，再调用具体的 ListTree。它通过注入的 ReadDir 访问 GitHub，把返回的一层目录过滤后交给验收方。D01 自检和 D03 循环单独标出。](assets/architecture.png)

**调用方做了两次选择。** [lockedEino](../../../../internal/source/github/tree_acceptance_test.go#L79) 从清单选定 `cloudwego/eino` 的版本和读取上限。[checkEinoRoot](../../../../internal/source/github/tree_acceptance_test.go#L98) 绑定本次任务的读取范围，再按名字取回工具。查到对象后就离开了注册表，执行时由 Go 根据接口值里的具体类型进入 `(*ListTree).Execute`。

**工具做两次权限判断。** 在读取之前，`internal/tools` 决定能否列举这个目录。读取之后，它决定能展示哪些文件名。中间调用的 `reader.ReadDir` 是装配时传入的方法值，已经绑定了具体读取器。工具只认识 [ReadDirFunc](../../../../internal/tools/list_tree.go#L17) 和 [TreeListing](../../../../internal/core/tree.go#L15)。查询 GitHub、识别文件类型和缓存都由 `internal/source/github` 负责。

**观察位置**　真实测试在 [checkEinoRoot](../../../../internal/source/github/tree_acceptance_test.go#L98-L120) 断言目录结果。要严格核对请求顺序、路径与次数，另看[脱敏回放](../../../../internal/source/github/tree_acceptance_test.go#L31-L72)。[七张过程图](figures.md#tree-calls)把深层路径、缓存等待和这两种验收方式拆开。

<a name="sequence"></a>

## 详细工具调用图 · 一次请求如何发出、处理和返回？

把一次成功的真实验收放慢。输入是工具名 `list_tree`、原始 JSON `{"path":"."}`，以及调用方绑定的单仓范围 `Scope`。本次使用 [Eino 锁定提交的全部六条授权](../../../../repos.lock#L5-L14)。读取器刚创建，两张表都是空的。

读图时先追踪点号。它一直表示根目录，却没有出现在 GitHub 的请求路径里。再看两个不同的编号，哪个用来找目录，哪个留在回复里？窄屏可[单独放大时序图](assets/tool-sequence.png)或打开[矢量图](assets/tool-sequence.svg)。

![详细调用时序。checkEinoRoot 先注册查表并执行，工具解码 path、核对单仓范围、判断目录权限。ReadDir 复查上限，roots 和 trees 分别未命中，依次请求提交和根树。校验后返回 25 项，工具按权限筛成 6 项，最终交回 ToolResult。工具在读取前拒绝额外字段或越界路径时，不调用 ReadDir。](assets/tool-sequence.png)

### 01–02 · 第一次 GET 前，哪些检查已经结束？

1. [Register](../../../../internal/tools/registry.go#L43) 从 `Spec().Name` 取到 `list_tree`。重名时不覆盖旧对象。[Lookup](../../../../internal/tools/registry.go#L70) 按精确名称返回 `core.Tool`，未知名称在这里停止。调用方才是执行 `tool.Execute(ctx, scope, raw)` 的一方。
2. [Execute](../../../../internal/tools/list_tree.go#L91) 先检查调用方是否取消。[parseListTreeArgs](../../../../internal/tools/list_tree_args.go#L19) 严格解码出点号。传入额外的 `limit` 会收到 `BAD_ARGS`，不再查权限。
3. [allowsRepo](../../../../internal/tools/list_tree.go#L129) 核对单仓任务的仓库、提交和所有授权规则。[checkListTreePermission](../../../../internal/tools/list_tree_access.go#L27) 再看完整的目标路径。`../private` 在这里得到 `FORBIDDEN`。根目录则是部分可见，先算出允许展示的直接子项候选。此时还不知道哪几个实际存在。
4. 通过后才调用 [ReadDir](../../../../internal/source/github/tree.go#L61)。它按仓库与提交复查清单上限，给整个查询设置最长 15 秒的期限。调用方原有的更短期限仍生效。若 GitHub 在收到请求后返回普通 403，工具也会给出 `FORBIDDEN`。要判断有没有发过 GET，得看拒绝发生在哪一步。

### 03–04 · 两次 HTTP 往返各自解决什么问题？

Git 用 SHA 标识对象。本例中的提交记录了根目录树的标识，根目录树又记录着各个直接子项的名称、类型和对象标识。以下是[真实验收记录](../../../PROGRESS.md#d02-live)中的完整请求路径。两次均匿名访问 `https://api.github.com`。

| 第几次 | 实际的 GET 路径 | 读取器从 200 响应中确认了什么 |
| --- | --- | --- |
| 1 | `/repos/cloudwego/eino/commits/2a53e467b071335fc9010f829f7a9aae76743668` | 响应顶层的 `sha` 与提交一致，`commit.tree.sha` 给出下一行的树号 |
| 2 | `/repos/cloudwego/eino/git/trees/0c8042133737f262f8c767372f5fd8267456ab98` | 树号一致，`tree` 有 25 项，`truncated=false`。请求没有 `recursive` 参数 |

第一步由 [cachedRoot](../../../../internal/source/github/tree_cache.go#L22) 查 `roots`。需要加载时，[rootTreeSHA](../../../../internal/source/github/tree.go#L128) 取出根树号。第二步由 [cachedTree](../../../../internal/source/github/tree_cache.go#L34) 查 `trees`。需要加载时，[readTree](../../../../internal/source/github/tree.go#L205) 检查整层名称、对象标识、类型和同名冲突。两处都由 [getJSON](../../../../internal/source/github/tree.go#L245) 创建 GET 请求，调用 `http.Client.Do`，检查状态码、8 MiB 上限和 JSON 格式。提交号不符时，第二次 GET 根本不会发出。

同一个读取器再次查同一根目录，完整命中两张表就能省掉两个 GET。若第二次调用恰好遇到加载尚未完成，会在锁外等这次加载结束。每个键各有一个 `ready`，具体分工见[并发图](05-cache.md#waiters)。

### 05 · GitHub 回复之后，为什么还不能直接返回？

这次目标就是根。[tree.listing](../../../../internal/source/github/tree.go#L192) 为当前请求创建一份列表，留下名称、Go 文件类型和截断标记。工具确认调用方仍在等待，才通过 [treeResult](../../../../internal/tools/list_tree.go#L183) 逐项调用 `allowsChild`。例如看到 `flow` 是目录，且通往获准访问的 `flow/agent/react/`，就展示 `flow/`。这个判断不会授权其他分支。

跟踪“根目录里有没有 `compose/`”这个问题时，最容易看错的是响应里的 `sha`。把[第二份回放样本中的这一项](../../../../testdata/github/eino_root_tree.json#L82-L87)单独拿出来，观察哪几个值能一直传到调用方。

```json
{
  "path": "compose",
  "type": "tree",
  "mode": "040000",
  "sha": "b66406f45460291bb32ebd6bb104c817c76dcf71"
}
```

| 处理位置 | 这条记录现在是什么样 | 保留它的理由 |
| --- | --- | --- |
| [readTree](../../../../internal/source/github/tree.go#L219-L236) | 映射的键为 `compose`，值包含 `fs.ModeDir` 和 `b66406f4…` | 这个 SHA 指向 **compose 子树**，以后进入目录才用得上 |
| [listing](../../../../internal/source/github/tree.go#L192-L197) | `TreeEntry{Name: "compose", Mode: fs.ModeDir}` | 工具只需知道名字和真实类型，子树号留在读取器里 |
| [allowsChild](../../../../internal/tools/list_tree_access.go#L67-L85) | 用目录标记拼出 `compose/`，匹配本层候选 | 同名普通文件不会误中这条目录授权 |
| [treeResult](../../../../internal/tools/list_tree.go#L183-L214) | `compose/` 成为结果正文的一行，证据路径仍是 `.` | 请求要列出根目录，这次不会发第三次 GET 去查子树 |

工具排序、去重、应用 100 项上限，把可见名称用换行符连接。下面是[共同断言](../../../../internal/source/github/tree_acceptance_test.go#L109)核对的整段 `Evidence[0].Text`。

```text
README.md
adk/
components/
compose/
flow/
schema/
```

返回给 Go 调用方的是 `ToolResult` 和 `nil`。这份结果的 `Code` 是 `OK`，`Truncated` 为假，只有一条 `Kind=tree` 的证据。证据把开头那个点号写进 `Path`，把提交号写进 `SHA`。所以可以断言“在该提交的根目录看见了 `compose/`”，仍然不知道这个目录里有哪些文件。

<a name="roundtrip"></a>

## 如果由用户发起，回复怎样回到用户手里？

下面保留 **D02 收尾时对 D03 的设计推演**。假设模型第一轮要求列目录，第二轮直接回答。把上一幅详细调用图放进第 ⑤ 步，再观察 `call_001` 在第 ③ 步出现后由谁保存，怎样进入第 ⑥ 步。

![从用户提问到回复的设计时序。应用请求模型，保留含 call_001 的助手消息，调用 D02 的受限目录工具，追加对应的工具消息后再请求模型，拿到最终回答再交还用户。完整循环尚未接入。](assets/roundtrip.png)

第 ⑤ 步返回的 [ToolResult](../../../../internal/core/tool_execution.go#L21) 没有调用 ID。应用要把原 [ToolCall.ID](../../../../internal/core/message.go#L29) 填到结果消息的 [ToolCallID](../../../../internal/core/message.go#L65)。例如第 ⑦ 步的历史按顺序包含用户的提问、带 `call_001` 的助手调用、带相同 `ToolCallID` 的工具回复。模型据此可以回答“在 Eino 提交 `2a53e467…` 的根目录下找到了 `compose/`”。这是示意答复。同一轮两个请求即使共用一次目录加载，仍要各自交回结果。D01 已有[消息转换](../../../../internal/model/message.go#L114)，D02 验证了工具执行，**当时尚缺 [D03 计划中的循环](../../../feishu/TECHNICAL_PLAN.md#L829)**。

**接入后的两处补充**　现在调试 [D03 完整时序](../D03/README.md#sequence)，请在模型请求里加上当轮系统消息，在交付前加上引用与目录事实检查。图中第二次请求只列了历史里的三条消息。真实请求还会临时放入 `system`，共四条。若同轮有两项调用，正常回填后是五条。第二项越权时，整轮不发布，也就没有第二次请求。见[两组回放与拒绝路径](questions.md#q11)。

<a name="sections"></a>

## 逐个拆开这次请求

| 学习顺序 | 带走的判断 |
| --- | --- |
| [01 · 工具分派](01-dispatch.md) | 分清声明、接口值和方法值，解释注册表为什么不负责执行。 |
| [02 · 参数校验](02-arguments.md) | 同是零次读取，区分额外字段、缺少路径和路径越界。 |
| [03 · 授权与导航](03-scope.md) | 手算三级授权在每层露出什么，解释清单冲突为何既用排序又用前缀树。 |
| [04 · Git 目录树](04-trees.md) | 沿三段路径定位树，判断遇到链接、重名或截断时该停在哪里。 |
| [05 · 缓存与并发](05-cache.md) | 选出可复用的对象，推演两个调用怎样等待、取消或接手。 |
| [06 · 结果与回放](06-results.md) | 分清调用次数、请求次数、证据数量和消息数量。 |
| [本章独立复盘](review.md) | 从同一输入重走成功和失败路径，完成两道闭卷题和一次综合推演。 |

<details>
<summary>源码对照版本与阅读边界</summary>

D02 行为以 `5614c5d` 为准。仓内链接随检出版本变化，行号对照 D03 收尾版 `d4fd1d6`。各节用本地只读源码核对架构和调用点，外部链接固定到对应提交。Eino 和 WeKnora 的产品读取范围仍以 [repos.lock](../../../../repos.lock) 为准，开发对照不扩大工具权限。

| 项目 | 提交 | 借鉴的问题 |
| --- | --- | --- |
| Eino | `2a53e467b071335fc9010f829f7a9aae76743668` | 名称怎样对应不同执行入口，结果怎样保留原调用编号 |
| eino-ext | `03db0f5c5bdf69f798db7ca6418fa499cf86a228` | 怎样绑定具体方法、适配后端、选择缓存键。仅供开发参考 |
| WeKnora | `3d8a814284a4622f48c9353df37044d3c8265142` | 应用怎样防止同名覆盖、校验参数和隔离可见范围 |

</details>

[全书目录](../../README.md) · [第一篇](../README.md) · [上一章](../D01/README.md) · [下一节 · 工具分派](01-dispatch.md)
