# 02 · Go 拿到了目录清单，模型从哪里读到它？

用户问“查询根目录并列出 compose 所在路径”。程序查完 Eino，调试器里已经能看到 `compose/`。如果此时复用同一个客户端，把第一次的请求原样再发一遍，模型能从第二份请求里读到这行目录吗？

**不能。清单还在 Go 的返回值里。** 应用要把模型原先提出的调用和对应结果成组写入历史，再用这份历史发起下一次生成。即使 HTTP 连接复用、目录缓存命中，这一步也不能省。

> D03 · FR03、FR07 · 基线 `ad8b1a3`，截至 `d4fd1d6`，含提示词 `d03-ask-v4`、真实闭环验收与反例测试。从[生成循环](01-loop.md#loop)的工具分支出发，跟踪一个调用编号，直到下一份模型请求与最终引用。

## 为什么回传结果还要带着原问题和原调用

只拿到 `call_001`，你能判断它请求的是根目录 `.` 还是子目录 `compose` 吗？编号能把两端连起来，操作含义仍在原请求中。再拿走用户问题，即使看到了六个目录项，也不知道应该挑哪一个回答。

先把这件事放回三个参考项目。它们分别展示了消息结构、协议转换和应用如何保存历史。

**Eino 把一对多的关系写在消息上。** [`schema.Message`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L522-L528) 让一条助手消息携带一组 `ToolCalls`，而每条工具结果用一个 `ToolCallID` 指回其中一项。工具节点[按名称选实现并单独保存调用 ID](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L944)。普通同步工具完成后，[`Invoke`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241) 把各项输出和原编号交给 `schema.ToolMessage`，结果仍放回原下标。这样同一个工具可以接两份请求。

**eino-ext 把已有的关系写进模型请求。** 开发参考版本 `03db0f5c` 的 OpenAI 适配器 [`genRequest`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L689-L723) 遍历传入消息。普通文本路径复制角色、正文、结果编号，调用列表另交给 [`toOpenAIToolCalls`](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L370-L389) 逐项转换。传入时如果两份结果已经换错编号，单看各自字段仍能完成转换。

**WeKnora 从执行记录重建历史。** [`appendToolResults`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1065-L1118) 先把步骤里的参数对象重新编码，拼成一条带调用列表的助手消息，再遍历工具执行记录，按编号追加结果。这样能从步骤重建消息，但 JSON 里的原始空白可能改变。RepoPilot 手里已经有本次生成返回的完整消息，直接保留它，连 `{"path": "compose"}` 里冒号后面的空格也能检查。代价是消息需要留在内存里。

<a name="wire"></a>

## 一次根目录调用，经过两次模型请求

下面按[单调用测试的字段](../../../../cmd/repopilot/ask_test.go#L21-L28)和[正式锁定样本](../../../../cmd/repopilot/ask_replay_test.go#L25-L44)拼出一个脱敏示例。先只取根目录调用 `call_001`。模型别名、助手正文和编号来自教学用固定值，未摘录真实会话。四份 JSON 分别展示两次往返的关键字段，系统正文缩写成余额，工具声明只展示名称，均不能直接用作完整 API 报文。

### 第一次发出什么

[`Runtime.Run`](../../../../internal/runtime/native/runtime.go#L72-L88) 把问题放进 `taskState.messages`，此时只有一条 `user`。[`buildAskPrompt`](../../../../internal/runtime/native/prompt.go#L32-L59) 写入应用授权的仓库、完整提交、可读路径和查证规则，循环再临时加上本轮余额及工具策略。第一次请求的结构如下。

```json
{
  "model": "test-chat",
  "messages": [
    {"role": "system", "content": "模型请求剩余 6 次（含本次），工具执行剩余 12 次。"},
    {"role": "user", "content": "查询根目录并列出 compose 所在路径"}
  ],
  "tools": [{"type": "function", "function": {"name": "list_tree"}}],
  "tool_choice": "auto"
}
```

`auto` 允许模型自己决定要不要查证。完整的 [`ToolSpec`](../../../../internal/tools/list_tree.go#L46-L54) 还要求 `path` 是非空字符串。[`buildRequest`](../../../../internal/model/request.go#L15-L41) 把工具声明和选择策略放在 `messages` 旁边。声明提供可用动作，授权限定能去哪里，二者都不能证明目录存在。

### 第一次返回的实参为什么有反斜杠

模型决定先看根目录。注意下面的 `arguments` 在响应里是字符串，里面才是参数对象。

```json
{
  "model": "test-chat",
  "choices": [{
    "index": 0, "finish_reason": "tool_calls",
    "message": {
      "role": "assistant", "content": "我会核对目录清单。",
      "tool_calls": [{
        "id": "call_001", "type": "function",
        "function": {"name": "list_tree", "arguments": "{\"path\":\".\"}"}
      }]
    }
  }]
}
```

SDK 解开外层字符串后，[`fromResponse`](../../../../internal/model/response.go#L19-L53) 选取明确标为零号的候选，[`fromToolCalls`](../../../../internal/model/response.go#L105-L134) 检查函数名、编号和 JSON 对象格式。此时在 Go 里可以看到下面这些值。这里按 [`core.Message`](../../../../internal/core/message.go#L57-L69) 构造等价的局部示例，省略包声明和导入。

```go
reply := core.Message{
    Role:    core.RoleAssistant,
    Content: "我会核对目录清单。",
    ToolCalls: []core.ToolCall{{
        ID: "call_001",
        Function: core.FunctionCall{
            Name:      "list_tree",
            Arguments: json.RawMessage(`{"path":"."}`),
        },
    }},
    ResponseMeta: &core.ResponseMeta{ModelID: "test-chat", FinishReason: "tool_calls"},
}
```

这里的编号在 `reply.ToolCalls[0].ID`，顶层 `reply.ToolCallID` 仍为空。原生循环用 `FinishReason` [识别工具分支](01-loop.md#reply)，保留这条消息。等到下一次生成，模型适配器会重新发送助手正文和完整的调用列表，把 `ResponseMeta` 留在本地。

### 第二次发出什么，才能让模型用上清单

[`prepareBatch`](../../../../internal/runtime/native/tool_batch.go#L59-L87) 按 `Function.Name` 查注册表，把原调用与取得的工具对象放在一起。执行时，[工具只接收](../../../../internal/core/tool_execution.go#L9-L17)上下文、应用绑定的 `Scope` 和 `Arguments`。经参数与权限检查、读取和过滤，[工具返回](../../../../internal/tools/list_tree.go#L209-L214) `ToolResult{Code: "OK", …}`，其中 `Evidence[0].Path` 是 `.`，`Text` 有六行，证据编号仍为空。这个 Go 返回值里没有 `call_001`，它独立于模型对话也能使用。

手里同时有调用与结果的 [`runToolRound`](../../../../internal/runtime/native/tool_round.go#L65-L92) 把二者交给 [`recordEvidenceAndBuildMessage`](../../../../internal/runtime/native/evidence.go#L27-L50)。后者复制证据切片，给首份清单分配 `E1`，再由 [`buildToolMessage`](../../../../internal/runtime/native/tool_message.go#L84-L108) 把结果编码到 `Content`，同时写入 `RoleTool` 和 `ToolCallID="call_001"`。如果只发摘要“已列出可见的直接子项”，模型仍然读不到 `compose/`。

第二次请求仍携带相同的工具声明。下面省略模型名称和工具声明，保留完整的工具正文，方便对照解码前后的值。

```json
{
  "tool_choice": "auto",
  "messages": [
    {"role": "system", "content": "模型请求剩余 5 次（含本次），工具执行剩余 11 次。"},
    {"role": "user", "content": "查询根目录并列出 compose 所在路径"},
    {"role": "assistant", "content": "我会核对目录清单。", "tool_calls": [{
      "id": "call_001", "type": "function",
      "function": {"name": "list_tree", "arguments": "{\"path\":\".\"}"}
    }]},
    {"role": "tool", "tool_call_id": "call_001",
     "content": "{\"code\":\"OK\",\"summary\":\"已列出可见的直接子项\",\"retryable\":false,\"truncated\":false,\"evidence\":[{\"id\":\"E1\",\"kind\":\"tree\",\"repo\":\"cloudwego/eino\",\"sha\":\"2a53e467b071335fc9010f829f7a9aae76743668\",\"path\":\".\",\"text\":\"README.md\\nadk/\\ncomponents/\\ncompose/\\nflow/\\nschema/\"}]}"}
  ]
}
```

前一个 `call_001` 标记助手提出的请求，后一个指向同一项。[`toToolCallMessage`](../../../../internal/model/message.go#L66-L105) 把原始参数转回字符串，[`toToolResultMessage`](../../../../internal/model/message.go#L113-L123) 把正文和编号交给 SDK。外层 JSON 里的反斜杠由 SDK 处理。把第四条消息的完整 `content` 字符串按 JSON 解析一次，应得到下面这个对象。

```json
{
  "code": "OK", "summary": "已列出可见的直接子项",
  "retryable": false, "truncated": false,
  "evidence": [{
    "id": "E1", "kind": "tree", "repo": "cloudwego/eino",
    "sha": "2a53e467b071335fc9010f829f7a9aae76743668",
    "path": ".",
    "text": "README.md\nadk/\ncomponents/\ncompose/\nflow/\nschema/"
  }]
}
```

其中 `path` 表示实际列举的目录，`text` 里那一整行 `compose/` 才是要找的子项。证据里的 `sha` 指向提交，内部缓存使用的根树标识没有传给模型。消息只挑选这些约定字段，日后工具结构体新增内部数据也不会自动发出去。见 [ADR-023](../../../DECISIONS.md#adr-023) 和 [D03-P08](../../../PROGRESS.md#d03-p08)。

### 第二次返回的答案引用哪个编号

现在把两层编号摆在一起。助手已经通过 `call_001` 收到了结果，最后这份候选要引用的是支持结论的材料。

```json
{
  "model": "test-chat",
  "choices": [{
    "index": 0, "finish_reason": "stop",
    "message": {
      "role": "assistant",
      "content": "{\"claims\":[{\"text\":\"存在路径「compose/」\",\"evidence_ids\":[\"E1\"]}],\"unknowns\":[]}"
    }
  }]
}
```

这次没有新调用。应用解析正文，用 `E1` 查[本次任务的证据表](../../../../internal/runtime/native/citation.go#L32-L60)，核对目录和结论后，再给用户附上[应用生成的提交与目录定位](../../../../internal/runtime/native/delivery.go#L83-L103)。如果把 `E1` 改成 `call_001`，哪怕路径写对了，唯一结论也会因引用未知编号而失败。

<a name="history"></a>

## 同一轮调用两次，为什么第二份请求只有五条消息

从这里切换到[双根目录离线回放](../../../../cmd/repopilot/ask_replay_test.go#L59-L65)。它有意把 `call_002` 排在 `call_001` 前面。沿图左列数应用保留的历史，再看右列找出每次发送时多出来的那条消息。

![同一条助手消息先请求 call_002 再请求 call_001。两份 tool 结果加入后，历史由一条变为四条，加上本次 system 后请求由两条变为五条](assets/history.png)

左列多了**一条助手消息和两条工具消息**。两个调用是同一条助手消息里的两个元素。右列最前面多一条 `system`，每次都按当前状态生成。这里余额从 6 / 12 变成 5 / 10，重新判断后仍允许 `auto`。如果把上一次的系统指令也存进历史，下一次就会出现两组互相冲突的余额。

[图源](assets/history.svg) · [`runToolRound` 整轮写入](../../../../internal/runtime/native/tool_round.go#L109-L115) · [`requestMessages` 组装请求](../../../../internal/runtime/native/prompt.go#L67-L80) · [`TestAskPromptHistory` 保留并复查两次输入](../../../../internal/runtime/native/prompt_test.go#L75-L96)

这也解释了两种不同的“复制”。[`requestMessages`](../../../../internal/runtime/native/prompt.go#L77-L80) 为本次生成另建顶层切片，内部的 `ToolCalls` 与实参仍按只读共享。[工具预检](../../../../internal/runtime/native/tool_batch.go#L84-L85)则给待执行项复制实参字节，保留原消息的参数。若未来允许适配器改写嵌套数据，光复制顶层就不够了。见 [D03-P17](../../../PROGRESS.md#d03-p17)。

历史只接纳完整轮次。第一项已经查到 `compose/`，第二项却把展示名 `compose/` 当作目录实参而被拒绝，应用会丢弃本轮暂存的消息与证据，既不发送孤立的第一项，也不假装前面的读取没发生。[尾随斜杠回放](../../../../cmd/repopilot/ask_replay_test.go#L160-L183)只发出一次模型请求。已完成的历史也不会任意截取最后几条，否则可能从一条失去原请求的 `tool` 开始。WeKnora 的 [`isCutPointMessage`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/compaction/cutpoint.go#L21-L32) 明确排除这种切分点。D03 接受输入随轮次增长的成本，等 [D16 的小窗口实验](../../../PROGRESS.md#d03-p02)再检验如何压缩而不拆散配对。

<a name="pair"></a>

## 同一份根目录清单，能否只回填一次

从图中两个调用编号各往下读一次。找出第二项少做了哪一步，又保留了哪一个编号。

![call_002 首次取得根目录，call_001 再次执行时命中缓存。两条结果分别沿用原调用 ID，共同指向根目录证据 E1](assets/pair.png)

`call_002` 先查提交再查根树，两次 GET。`call_001` 仍执行同一个 Go 工具，参数和权限仍要检查，只是这次命中缓存，没有新 GET。两条结果各指回自己的请求。最后的结论只需引用一次 `E1`。

[图源](assets/pair.svg) · [`registerTree` 判断能否复用](../../../../internal/runtime/native/evidence.go#L58-L69) · [回放的第二次 POST 断言](../../../../cmd/repopilot/ask_test.go#L207-L241) · [两组实测记录](../../../PROGRESS.md#d03-ask-replay)

| 要回答的问题 | 比较什么 | 这个例子的结果 |
| --- | --- | --- |
| 应调用哪个实现 | 工具注册名 | 同一个 `list_tree` |
| 某条结果要回给谁 | 原始 `ToolCall.ID` 与 `ToolCallID` | 两个不同编号，两条结果，按原顺序 |
| 能否复用已读的树 | 数据源缓存中的仓库与树标识 | 第二次不再读取根树 |
| 能否沿用同一份证据 | 类型、仓库、提交、目录、可见正文和截断标记 | 两份材料相同，共用 `E1` |

这四个问题各有自己的判断依据。即使两份清单文字一样，只要一份被截断、另一份完整，证据也会分别编号。反过来，工具超时后若原生循环安排重试，执行次数变了，却仍属于原来的请求，只回填一次最终结果。见 [D03-P01](../../../PROGRESS.md#d03-p01)、[D03-P09](../../../PROGRESS.md#d03-p09) 和 [ADR-024](../../../DECISIONS.md#adr-024)。

**重复出现的编号，什么时候才算冲突？** 模型在同一批新请求里两次使用 `call_001`，应用无法靠编号区分两项，[首次执行前就会拒绝整批](../../../../internal/runtime/native/call_ids.go#L25-L39)。若下一轮又把它当成新编号，[`acceptBatch`](../../../../internal/runtime/native/call_ids.go#L53) 也会拒绝。另一次独立提问有自己的集合，可以从头使用这个编号。这是本项目选择的查重范围，见 [ADR-022](../../../DECISIONS.md#adr-022)。

把旧历史原样再发一遍却完全合法。例如答案需要修正格式，第三次请求仍会携带前两项调用和结果。运行时每轮只接收**新增调用**，所以跨轮保留已见编号。联调观察器每次检查的是**完整请求**，要[每份请求从空集合重新检查](../../../../cmd/repopilot/ask_live_test.go#L313-L332)。如果它也跨请求累计，反而会把合法重发当成新冲突。见 [D03-P06](../../../PROGRESS.md#d03-p06) 和[重号反例](../../../../cmd/repopilot/ask_proof_test.go#L151)。

<a name="practice"></a>

## 纸上推演 · 交换两条结果，哪个检查会先发现

继续用双调用回放。假设应用保留了两条消息的角色与编号，只把两条 `tool.Content` 互换。两次都查根目录时能检出吗？若只改变第二个查询的目录，让两份清单不同，应在哪一步观察？假设模拟模型仍会给出同一份引用 `E1` 的合格答案。

<details>
<summary>展开核对两组回放能证明什么</summary>

双根样例的正文完全相同，只换正文没有可见差别。保留原来两个 ID 的先后顺序，把第二个查询改成 `compose`，预期第一条带有根目录 `E1`，第二条带有子目录 `E2`。这时要在第二次模型 POST 解开每条 `content`，按原项检查目录、证据编号和可见清单，单看 ID 仍会漏掉错误。

仓库里的[另一组回放](../../../../cmd/repopilot/ask_replay_test.go#L53-L58)也用了根目录和子目录，编号顺序另设为 `call_001`、`call_002`。两组回放都核对实际请求。[错配实验](../../../PROGRESS.md#d03-replay-boundary-tests)中，交换结果正文并未改变应用的证据表，单看交付的测试依然通过。由此才能解释[为什么配对要在第二次请求上检查](../../../DECISIONS.md#adr-042)。回放能检出客户端错配，真实模型会不会主动查证还需[单独联调](../../../PROGRESS.md#d03-live-results)。

</details>

[上一节 · 从 RPC 到 ReAct](01-loop.md) · [本章目录](README.md) · [下一节 · 工具执行](03-tools.md)
