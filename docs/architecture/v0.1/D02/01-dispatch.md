# 01 · 收到 `list_tree`，Go 怎么知道该调用哪个方法？

你请程序列出 Eino 仓库的根目录。模型回了一项调用，名字叫 `list_tree`，参数是 `{"path":"."}`。搜遍 Go 代码却找不到一个叫 `list_tree` 的函数。接下来谁去读目录？

**应用用名字找回预先登记的对象，再调用它的 `Execute` 方法。** 写过 Go HTTP 服务就见过类似的做法。启动时把路径和处理器交给路由器，请求到来时用路径选中处理器。这里用工具名选对象，选中以后还有参数和权限两道检查。

> D02 · FR01 · 代码快照 `5614c5d` · 在[项目架构图](README.md#architecture)中找到注册表和列目录工具。模型返回调用这一段用来推演，真实验收从 Go 测试直接进入注册表。

当日入口由测试直接查表。[今天的 ask](../../../../cmd/repopilot/ask.go#L24-L65)在启动时装配具体依赖。真正执行前，[运行时](../../../../internal/runtime/native/tool_batch.go#L59-L88)还检查这个名字是否出现在本轮候选中。工具已经注册，也可能在这一轮不可用。

## 怎样把一个公开的名字连到本地代码

先把列目录的需求代入三个参考项目，看看开发者要提前准备什么。以下是三处独立的源码对照。

**Eino 把同一组工具交给两个使用者。** [`NewAgent`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L312-L326) 通过 `Info` 收集名称、说明和参数定义，让模型知道能选什么。另一边，工具节点拿到可执行对象。假设列目录工具排在第二位，[convTools](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L663-L670) 就把 `list_tree` 映射到下标 1，普通、流式等执行入口分别放到各自切片的同一下标。

Eino 的检查器识别到工具调用后，[分支才转到工具节点](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L369-L378)。流式回复要留意片段顺序。[默认检查器](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L218-L240)跳过开头既无正文也无调用的片段。遇到 `ToolCalls` 就选工具分支，若先遇到只有正文的片段就结束判断，后面才出现的调用会被漏掉。应用可以[换用自己的检查器](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L280-L289)。

进入工具分支后，节点[按名称找到下标](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L944)，取出执行入口，另存本次编号。以普通同步工具为例，入口会[调用对象的 InvokableRun](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L682-L698)。两次请求可以共用下标 1，各自的编号仍随[结果消息](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241)返回。

**eino-ext 展示了怎样交出一个具体方法。** 看开发参考 [Wikipedia 的 NewTool](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/wikipedia/wikipedia.go#L67-L90)。它先创建搜索客户端 `w`，再把公开名和 `w.Search` 交给 `InferTool`。这里没有括号。Go 会把接收者 `w` 连同方法保存成一个可调用的值，这叫**方法值**。等参数齐了再调用，仍由那个客户端处理搜索。借这个例子就能读懂后面的 `reader.ReadDir`。

**WeKnora 还要处理两个工具争用同一个名字的情况。** [registerTool](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L57-L82) 发现重名会告警并保留先注册的对象，注释明确说明要防止调用被同名工具接管。[给模型列声明](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L139-L174)时按名字排序，让请求前缀稳定。[ExecuteTool](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L176-L215) 则按名字取回对象，交给统一的执行方法。

<a name="dispatch"></a>

## 查声明和查执行对象，为什么要存两份数据

回到 RepoPilot。模型提出的一项调用在 Go 里叫 [ToolCall](../../../../internal/core/message.go#L29)。沿图中的 `list_tree` 找到两次使用这个名字的地方。再追踪示意编号 `call_001`，看看它在哪一步和实参分开。

![注册时按顺序保存声明并按名保存对象。调用方保留 call_001，按 Function.Name 找到工具，将 Arguments 和应用提供的 Scope 交给 Execute](assets/dispatch.png)

图中的编号 `ToolCall.ID` 留在调用方。注册表只需要 `Function.Name`，工具收到的 JSON 来自 `Function.Arguments`。RepoPilot 只有一种执行入口。[Register](../../../../internal/tools/registry.go#L43) 调一次 `Spec()` 取得 D01 定义的 `ToolSpec`，检查名称后把同一份信息用于两个方向。

| 调用方要做的事 | 注册表保存什么 | 取出来会得到什么 |
| --- | --- | --- |
| 准备给模型看的工具清单 | 按注册顺序追加到 `[]core.ToolSpec` | `Specs()` 返回切片副本，能交给 `WithTools`，嵌套参数定义只读共享 |
| 处理点名调用 | 用 `map[string]core.Tool` 把名称关联到对象 | `Lookup("list_tree")` 返回工具，拼成 `LIST_TREE` 则返回 `ErrUnknownTool`，到此停止 |

直接遍历 Go 的 map 无法保证顺序。只存名字再逐次调用 `Spec()` 又可能把后改的描述发出去。现在多留一份注册时的声明，装配方就能控制展示顺序。[逆字典序测试](../../../../internal/tools/registry_test.go#L116)先登记两个替身 `read_file`、`list_tree`，即使前者排第一，按名查找仍取回第二个。展示顺序和执行选择各有依据，见 [D02-P04](../../../PROGRESS.md#d02-p04) 与 [ADR-012](../../../DECISIONS.md#adr-012)。

<a name="binding"></a>

## 在真实验收里，哪一行才会进入工具

下面摘自 [checkEinoRoot](../../../../internal/source/github/tree_acceptance_test.go#L98)，省略了前面构造任务范围和后面核对结果的部分。留意 `Lookup` 成功时，目录读取次数仍为零。

```go
registry := tools.NewRegistry()
if err := registry.Register(tools.NewListTree(scope.Repos, reader.ReadDir)); err != nil {
    t.Fatal(err)
}
tool, err := registry.Lookup("list_tree")
if err != nil {
    t.Fatal(err)
}
got, err := tool.Execute(t.Context(), scope, json.RawMessage(`{"path":"."}`))
```

[`NewListTree`](../../../../internal/tools/list_tree.go#L31) 把绑定了 GitHub 读取器的**方法值**存进 `*ListTree`。`Lookup` 取回一个**接口值**。变量 `tool` 的静态类型是 [core.Tool](../../../../internal/core/tool_execution.go#L10)，编译器据此知道能调用 `Spec` 和 `Execute`。它此刻装着刚登记的 `*ListTree`，所以最后一行会进入 [`(*ListTree).Execute`](../../../../internal/tools/list_tree.go#L91)。这就是接口分派。方法内部通过检查后，才会调用保存的 [readDir](../../../../internal/tools/list_tree.go#L113)。

这里有两份来源不同的输入。点号表示要查根目录，应用提供的 `Scope` 决定这个根属于哪个仓库、哪个提交，任务获准读取哪些路径。把它们分开传，同一工具就能服务多个任务。[D02-P03](../../../PROGRESS.md#d02-p03) 和 [ADR-011](../../../DECISIONS.md#adr-011) 记录了这个边界。

[真实验收](../../../PROGRESS.md#d02-live)直接给出名字和参数，没有模型或调用编号，得到一条含六个可见项的目录证据，其中有 `compose/`。离开对话仍然成立的返回类型是 `ToolResult`。这也是从 `Observation` 改名的理由，见 [D02-P02](../../../PROGRESS.md#d02-p02) 与 [ADR-010](../../../DECISIONS.md#adr-010)。接上模型后，保留 `call_001` 并把它写回结果消息是 D03 外层循环的工作。

<a name="duplicate"></a>

## 第二次注册报错，为什么还要再执行一次

假设工具 A 和 B 都叫 `list_tree`。只有注册表能看到这个名字是否已占用，必须在写入前拒绝 B。若先覆盖再报错，表里仍只有一个名字，模型选项层也查不到重复。见 [D02-P01](../../../PROGRESS.md#d02-p01)。

[重名测试](../../../../internal/tools/registry_test.go#L27)让两个替身返回不同标记。第二次注册返回 `ErrDuplicateTool` 后，查回执行应得到“原工具”，A、B 分别执行 1 次、0 次。[临时注入覆盖错误](../../../PROGRESS.md#d02-tests)后，次数恰好反了。**写入失败时，再从使用者的入口看一次原行为是否还在。** 这是 [D02-P05](../../../PROGRESS.md#d02-p05) 的判据。当前只支持串行注册、装配完成后并发读取。如果某一轮只想让模型使用部分工具，可以单独筛选该轮的声明，执行前还需由调用方确认候选。直接从共享表注销对象，另一轮已发出的声明就可能找不到实现。若以后要热更新，还得保证在途请求能找到原声明对应的实现。

<a name="practice"></a>

## 纸上推演 · 两次查询都叫同一个名字

表里只登记一次 `list_tree`。假设模型接着给出 `call_001` 和 `call_002`，两次都查根目录，第二次先完成。写下查表用的键、每次选中的对象和外层应为先完成的结果保留的编号。

<details>
<summary>展开核对</summary>

两次都用 `list_tree` 查表，都选中同一个 `*ListTree`。外层应把先完成的结果关联到 `call_002`。名称和参数完全相同，只有各自的编号能区分它们。重名冲突发生在注册时，同一对象允许多次执行。这里推演的是将来的消息配对，D02 的[并发回放](../../../PROGRESS.md#d02-shared-root)只验证了两份执行结果和读取次数。

</details>

[本节练习的三点解答](questions.md#q03) · [继续追问设计](details.md)

[本章目录](README.md) · [下一节 · 参数校验](02-arguments.md)
