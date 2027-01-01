# 03 · 只提供一个工具，为什么还要点名？

你让模型查询仓库根目录，只告诉它一个函数名 `list_tree`。它恰好返回这个名字，能证明程序确实要求它选中这个函数吗？

**不能。** 要求“至少选一个”和要求“选 `list_tree`”都可能得到相同回复。要分辨程序提了哪个要求，得看它发出的 `tool_choice` 字段。

> D01 · FR01 · 代码快照 `192b08d` · 放大[项目架构图](README.md#architecture)中第二次探测的请求组装过程。

## 先看两份只差一个字段的请求

在 Chat Completions 协议里，`tools` 列出本轮提供的工具，`tool_choice` 规定模型能否调用、是否必须调用、是否指定某个工具。下面固定用户消息和唯一的工具声明，只比较这两种[选择策略](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L4130-L4144)。两行都是构造的请求片段。

| 请求里的字段 | 模型收到的要求 |
| --- | --- |
| `"tool_choice":"required"` | 从可选工具中至少提出一次调用 |
| `"tool_choice":{"type":"function","function":{"name":"list_tree"}}` | 明确指定 `list_tree` |

如果明天再加入一个 `read_file`，第一种策略允许模型选择读文件。即使只读一个文件无法回答目录问题，单看工具选择仍符合这条要求。第二种策略把选择限定到列目录函数。模型是否照做，还要检查它交回的每一项调用。

<a name="request"></a>

## 同一个名字如何进入请求的两个位置

D01 的自检程序 `doctor` 先请模型问好，再单独发起目录查询。第二次探测刚刚定义了工具 `listTree`，里面有名称、用途和参数规则，要求 `path` 是非空字符串。下面摘自[这次探测的 Go 调用](../../../../cmd/repopilot/doctor.go#L84)，省略工具定义和后面的错误处理。

```go
reply, err := chat.Generate(ctx,
    []core.Message{{Role: core.RoleUser, Content: "请查询仓库根目录。"}},
    core.WithTools([]core.ToolSpec{listTree}),
    core.WithToolChoice(core.ToolChoiceForced, listTree.Name),
)
```

`WithTools` 提供一份工具说明。`WithToolChoice` 则指定本轮必须调用，且只允许名称 `list_tree`。沿图找这个名字的两个去向，再看用户消息在哪里单独进入请求。

![第二次探测中，buildRequest 解析工具选项，将查询消息转为 messages，将 list_tree 的参数规则写入 tools，将点名对象写入 tool_choice。组装成功后由 Generate 调用 SDK 发送](assets/request-assembly.png)

[buildRequest](../../../../internal/model/request.go#L15) 只调用一次 `core.ResolveOptions` 整理选项，工具清单和选择策略共用同一份结果。随后它用 `toMessages` 转换单条用户消息，用 `toTools` 生成函数说明，再用 `toToolChoice` 构造点名对象。第一次的问候和回复没有进入第二次的消息列表。

这些字段和模型配置里的名称组成 SDK 的请求对象 `ChatCompletionNewParams`。[Generate](../../../../internal/model/generate.go#L24) 拿到完整对象后，才调用 `m.completions.New` 发送。任一步组装失败，调用方得到消息零值和错误，模型收不到这次请求。

### 服务端实际能收到什么

下面是[本地 HTTP 模拟服务](../../../../cmd/repopilot/doctor_test.go#L82)逐字段检查的第二个请求体，`chat-alias` 是测试别名。先看 `tools` 中的 `name`，再看最下面的 `tool_choice`。只有第一处附带参数规则。

```json
{
  "model": "chat-alias",
  "messages": [{"role":"user","content":"请查询仓库根目录。"}],
  "tools": [{
    "type":"function",
    "function":{
      "name":"list_tree",
      "description":"列出当前授权仓库中指定目录的直接子项，根目录使用点号。",
      "parameters":{
        "type":"object",
        "properties":{"path":{"type":"string","minLength":1}},
        "required":["path"],
        "additionalProperties":false
      }
    }
  }],
  "tool_choice":{"type":"function","function":{"name":"list_tree"}}
}
```

这里也有一个 `required`，它在 `parameters` 里面，意思是“调用时必须提供 `path`”。即使把最下面的策略改成 `"auto"`，这个必填字段依然存在，只是模型现在也可以直接回复文本。**是否提出调用，和提出调用时必须填什么，分别由两处字段表达。**

<a name="candidates"></a>

## 有多个工具时，谁决定名单和顺序

应用声明了哪些工具？这一次允许模型从中选哪些？后者叫候选名单。比如本地有三个声明，某轮只允许其中两个。[早期实现](../../../PROGRESS.md#d01-fixes)只保存第一个允许名称，第二个合法选择就丢了，强制任选也变成了点名调用。

Eino 的 [WithToolChoice](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L154-L164) 把策略和所有允许名称一起写入请求选项。具体到 eino-ext 的 [OpenAI 适配器](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1067-L1103)，强制模式可以从唯一声明推断点名对象。给出多个允许名称时，它还可以用 `allowed_tools` 对象表达选择范围。

RepoPilot 同样在 [AllowedToolNames](../../../../internal/core/model.go#L55) 中保留整份名单，在协议转换时作了两处选择。

- **名单决定哪些声明会发出。** [toTools](../../../../internal/model/tool.go#L14) 按名称判断是否入选，沿原声明顺序输出。先筛选再转换，未入选工具的错误参数定义不会阻塞请求。如果[入选工具的定义有误](../../../../internal/model/tool_test.go#L71)，整个请求组装失败，避免默默缩小选择范围。
- **显式点名才生成指定函数对象。** [namedToolChoice](../../../../internal/model/tool_choice.go#L33) 同时要求策略为强制，且允许名单恰有一个名称。这样就能保留调用方“要求任选”和“要求点名”两种意图。未匹配这个分支时，由 [toToolChoice](../../../../internal/model/tool_choice.go#L11) 处理省略或字符串策略。

| 应用给出的最终选项 | 发出的 `tools` | 发出的 `tool_choice` |
| --- | --- | --- |
| 没有工具，未要求强制调用 | 省略 | 省略 |
| 自动，有工具 | 名单内的声明，空名单保留全部 | `"auto"` |
| 禁止，有工具且未给名单 | 全部声明 | `"none"` |
| 强制，未给名单 | 全部声明，即使只有一个 | `"required"` |
| 强制，明确指定多个候选 | 入选的声明 | `"required"` |
| 强制，明确指定一个候选 | 指定的声明 | 指定函数对象 |

这张表只列通过检查的组合。[ResolveOptions](../../../../internal/core/model.go#L65) 先按顺序应用所有选项，再检查最终状态，所以先点名、再声明也可以。同类选项以后者为准。每次设置策略也会替换名单，后来改成禁止且未给名单，旧名单就会清空。

最初加入 `ToolChoiceForbidden` 常量时，解析器还会报未知策略。补上禁止分支后，既要确认能发出 `"none"`，又要能[拒绝矛盾的选项](../../../../internal/core/model_test.go#L53)。例如禁止时还指定名字、强制时却没有可用工具。声明和候选中的名称也要各自非空、唯一，候选必须已声明。

**换一份名单试试。** 在[本地多候选场景](../../../../internal/model/tool_test.go#L17)中，工具按 `list_tree`、`read_file`、`search_code` 声明。先假设强制调用且不指定名字，再只把允许名单改为 `search_code`、`list_tree`。两次各会发出哪些工具，顺序和策略怎么变？

<details>
<summary>展开看两次请求的差别</summary>

第一次按声明顺序发出全部三个工具。第二次去掉中间的 `read_file`，留下 `list_tree`、`search_code`，顺序仍由声明决定。两次都发送字符串 `"required"`。第二次若模型返回 `read_file`，它就超出了本轮候选。即使应用本来提供这个工具，也不能据此允许执行。

</details>

## Go 怎样表示同一个字段的不同形状

程序需要根据运行时选项决定省略整个字段、写字符串还是写函数对象。工具策略由核心层提供，协议形状留给适配器。这样换一套协议时，业务代码仍然可以使用[按请求设置的工具选项（ADR-006）](../../../DECISIONS.md#adr-006)。

项目选择复用 OpenAI Go SDK 的[联合类型](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L3677-L3691)。它把各个可选形状放到同一个结构体里。保持零值时外层请求省略字段，`OfAuto` 可以装三种字符串策略，`OfFunctionToolChoice` 装指定函数对象。编译器允许同时填两个分支，SDK 在[编码时才会报错](../../../../internal/model/tool_choice_test.go#L127)。

<details>
<summary>为什么没有用 any、封闭接口或泛型？</summary>

`any` 最短，但数字和布尔值也能通过编译。带包内非导出标记方法的封闭接口可以限制其他包直接实现，不过仍要自己写类型和 SDK 映射，包外也能通过嵌入获得方法。泛型约束能限制函数接受的类型，无法直接充当这个会在运行时切换形状的字段。

[复用现成的联合类型（ADR-007）](../../../DECISIONS.md#adr-007)可以少维护一套编码器，代价是升级 SDK 时要重新检查最终请求。字符串是否合法、名字能否选用，仍由应用判断。

</details>

[本节练习的三点解答](questions.md#q11) · [Go 联合类型选型](questions.md#q12) · [继续追问设计](details.md)

<a name="assertion"></a>

## 如果发错了策略，在哪里最先看得出来

开发时曾做过一次[对照实验](../../../PROGRESS.md#d01-fixes)。保留 `list_tree` 声明、强制策略和模拟回复，只去掉显式给出的函数名。适配器随即把点名对象改成 `"required"`。如果只检查回复里的工具名，两次都能看到 `list_tree`。模拟服务核对收到的完整请求，当场就能发现这一处差异。

在[单次生成的本地模拟](../../../../internal/model/generate_test.go#L94)中，客户端还核对了回复里的编号 `call_007` 和参数 `{"path":"."}`。这个编号来自模拟响应。另一次[真实联调](../../../PROGRESS.md#d01-live-probes)确认服务接受点名请求并返回匹配调用，报告隐藏了具体编号和参数。真实探测只提供了一个函数，无法据此推断多个候选时的选择表现。

两种实现可能产生相同结果时，[先找到它们第一次生成不同数据的位置（D01-P07）](../../../PROGRESS.md#d01-p07)。这里可以直接观察发出的请求体。接下来，就要看客户端如何把这份请求送到指定的服务。

[上一节 · 参数定义](02-schema.md) · [章导读](README.md) · [下一节 · 模型客户端](04-client.md)
