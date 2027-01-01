# 06 · 两次查询共用一棵树，模型应该收到几条结果？

假设一条助手消息里有两项请求，编号分别为 `call_001` 和 `call_002`。它们都想执行 `list_tree({"path":"."})`，应用为两项绑定了同一份 [Eino 锁定提交和六条读取授权](../../../../repos.lock#L5-L14)。两次拿到的目录完全一样，能只回复一条吗？

**每个调用 ID 都需要一条对应的结果消息。** 共享缓存能减少 GitHub 请求，两个调用仍各有一次执行、一个结果。先看结果里有什么，再看谁负责把它交还给原来的请求。

> D02 · FR01 · RepoPilot `5614c5d` · 在[项目架构图](README.md#architecture)上从 `ListTree.Execute` 沿返回方向走。D02 实测到 `ToolResult` 为止。两个编号用于讲解，回填消息并再次请求模型是 D03 的设计。

<a name="result"></a>

## 从返回值里能读出什么？

如果写过 Go 的 HTTP handler，你可能习惯先判断 `err != nil`。这里还要再看一眼 [ToolResult.Code](../../../../internal/core/tool_execution.go#L25)。比如模型漏掉 `path` 时，[Execute](../../../../internal/tools/list_tree.go#L91) 已经能明确解释失败，返回 `BAD_ARGS`、修正提示和 nil 错误。调用方却仍然没有目录可用。

先沿成功路径读一遍。真实验收通过注册表查到工具，传入[清单中的全部读取授权](../../../../internal/source/github/tree_acceptance_test.go#L98-L109)和根目录参数。[treeResult](../../../../internal/tools/list_tree.go#L183) 从 25 个真实条目中筛出 6 个可见项，按路径排序、去重，把下列名称用换行符连起来，放入**一条**证据的 `Text`。下表按[共同断言](../../../../internal/source/github/tree_acceptance_test.go#L109)和返回结构整理，SHA 只展示前八位。

| 读取位置 | 根目录这次得到什么 | 能回答的问题 |
| --- | --- | --- |
| `Code`、`Summary` | `OK`，已列出可见的直接子项 | 工具完成了哪一步 |
| `Retryable`、`Truncated` | 均为 `false` | 是否提示重试，列表是否已知不完整 |
| `Evidence[0].Kind`、`Repo`、`SHA`、`Path` | `tree`、`cloudwego/eino`、`2a53e467`、`.` | 到哪个仓库的哪个版本回查哪个目录 |
| `Evidence[0].Text` | `README.md`、`adk/`、`components/`、`compose/`、`flow/`、`schema/` | 当前授权下能看到哪些直接子项 |

证据记录提交号。根树号 `0c804213` 在 GitHub 读取器中用于定位目录。把这两个值写反，文件名仍然全对，但读者拿到的版本就错了。`flow/` 也只说明这里有一条通向授权目标的路，继续往下仍要核对权限。

再改一个条件。上游截断时，工具若已看到 `compose/`，可以返回 `OK` 和 `Truncated=true`。这足以说明它出现了，却无法断言没列出的目录不存在。若截断后一个可见项都没找到，则返回 `UNAVAILABLE`。只有完整列表过滤后没有可见项，才是 `EMPTY`。调用方取消则走 [Go 错误分支](../../../../internal/tools/list_tree.go#L113)，丢弃在途结果。

<a name="pairing"></a>

## 两份内容一样的结果靠什么区分？

先看看三个参考项目把调用编号留在了哪里。

- Eino 的 [genToolCallTasks](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L944) 用名字找工具入口，把每项原始 ID 存入自己的任务。[Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1177-L1189) 可以顺序或并发执行。正常完成时，[写入第 i 条消息](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241)用的仍是第 i 个任务的输出和编号。
- 开发参考 eino-ext 的 OpenAI 适配器在 [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L706-L714) 的普通消息分支分别复制正文、调用列表和结果编号。到这里，外层已经决定每份结果属于谁。
- WeKnora 在 [executeToolCallsParallel](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L310-L380) 中让并发读任务把结果写到原下标，等待这一批完成再依次追加。遇到会修改数据的操作，还要先等前面的读任务结束，保持操作顺序。

回到 RepoPilot。请沿图追踪 `call_002`，特别留意两个查询共用的那段读取过程里，哪里还存着这个编号。

![两次调用使用 Eino 的六条授权，共用两次 GET，各自得到一份 ToolResult。D03 计划保留助手消息，按 call_001、call_002 回填两条工具消息后再请求模型。](assets/results.png)

编号始终由持有[原始调用列表](../../../../internal/core/message.go#L64)的外层保管。[Tool.Execute](../../../../internal/core/tool_execution.go#L10) 只接收上下文、权限和实参，脱离模型也能使用。缓存索引里同样没有调用编号。同一个键谁先登记谁就负责加载，先拿到提交的调用也可能在读取根树时成为等待者。

[两次并发查询实验](../../../PROGRESS.md#d02-shared-root)让两个 `Execute` 共用空缓存。先暂停提交响应，等另一个调用拿到同一个未完成条目，再放行。读根树时重复这个动作。两处暂停时分别累计 1 次、2 次 GET，两个调用都还没完成。最终两份结果逐份核对，均为 `OK`、未截断、提交相同且各有上述 6 项。这个本地回放通过了 20 轮竞态检测，全程没有创建工具消息。

按 [D03 计划](../../../feishu/TECHNICAL_PLAN.md#L829)，外层要先保留这条助手消息，校验全轮 ID，执行时带着原下标收集结果，再按[原请求顺序](../../../feishu/TECHNICAL_PLAN.md#L616)追加两条 `RoleTool` 消息。第二条的 [ToolCallID](../../../../internal/core/message.go#L65) 应为 `call_002`，`Content` 承载第二次执行的结果正文。

**实现回看**　上图假设请求按 001、002 排列。D03 [同参回放](../../../../cmd/repopilot/ask_replay_test.go#L59-L114)故意先给 `call_002`，再给 `call_001`。回填沿用此顺序，不按编号排序。两条消息都有独立的调用 ID，只有材料相同时才共用 E1。

D01 的 [toToolResultMessage](../../../../internal/model/message.go#L114) 能把正文和非空编号编码到请求中。[转换测试](../../../../internal/model/message_test.go#L236)还检查了 `007` 的两个前导零。但两条消息互换编号也可能各自编码成功。跨消息是否配对正确，得由循环检查。

这就是 [D02-P02](../../../PROGRESS.md#d02-p02) 和 [D02-P21](../../../PROGRESS.md#d02-p21) 的交点。工具名选择实现，缓存键识别可共享的只读数据，调用 ID 指向一次请求。把这三个问题分开，就能在减少网络访问的同时保留两份答复。

<a name="replay"></a>

## 有了真实结果，为什么还要存两份回放样本？

[真实测试](../../../../internal/source/github/tree_acceptance_test.go#L18)显式开启联网，用全新的读取器匿名访问 GitHub。[当时的两次 GET](../../../PROGRESS.md#d02-live) 均返回 200，证实锁定提交可以定位到根树，实际根目录含 `compose/`。本次没有联网验证子目录、WeKnora 或真实限流。

如果只保存过滤后的 6 个名字，后来有人删掉权限检查，测试仍可能通过。[回放测试](../../../../internal/source/github/tree_acceptance_test.go#L31)让本地服务分两次返回[提交样本](../../../../testdata/github/eino_commit.json)和[根树样本](../../../../testdata/github/eino_root_tree.json)。制作根树样本时保留了 25 个位置，提前替换了 19 个不可见项的名称和对象 SHA，保留它们的类型和模式。[回放服务](../../../../internal/source/github/tree_acceptance_test.go#L58-L68)核对请求后原样返回样本。这样既能测试过滤，也不需要保留整份原始响应。

观察两个位置。服务端按第二份样本的树号检查第二次请求的完整路径，连多写 `recursive=false` 都会失败。工具出口用独立列出的 6 项核对全部内容，多出一个名字也会失败。临时[故障注入](../../../PROGRESS.md#d02-replay)证实这两种错误都能检出。[D02-P22](../../../PROGRESS.md#d02-p22) 要求样本留下足以暴露错误的输入。回放能反复检查处理逻辑，当前网络是否可用仍需单独实测。

<a name="predict"></a>

## 纸上推演 · 第二项先被拒绝

只把 `call_002` 的路径改成 `../private`。暂停 `call_001` 的第一次 GET，等第二项返回再放行。两次执行各发几次 GET？若拿完成顺序依次分配给原调用，哪一项会收到错误结果？

<details>
<summary>展开核对请求数、完成顺序和编号</summary>

`call_002` 先返回 `FORBIDDEN`，发出 0 次 GET。`call_001` 放行后完成提交和根树两次 GET，返回 `OK`。若按完成顺序分配，根目录会收到拒绝，越界请求会拿到根目录结果，两项都配错了。[离线反例](../../../PROGRESS.md#d02-learning)已核对先后顺序和请求次数。这次仅测两个独立的工具执行。D03 [按原请求顺序串行执行](../D03/03-tools.md#publish)，不产生本题的逆序。若第二项越权，整轮暂存结果都不发布。

</details>

[本节练习的三点解答](questions.md#q08) · [继续追问设计](details.md)

[上一节 · 目录树缓存](05-cache.md) · [章导读](README.md) · [本章复盘](review.md)
