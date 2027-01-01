# 01 · 一条助手消息为什么能带多个调用？

你请程序查仓库根目录，模型一口气提出两次 `list_tree` 查询。假设先拿到第二次的结果，按函数名能知道该回给哪一次吗？

**靠调用编号。** 函数名说明要做什么，编号标识哪一次。哪怕两次的路径也相同，结果仍要分别关联各自的请求。

> D01 · `192b08d` · [在项目架构图中定位](README.md#architecture)到 `fromResponse` 返回消息的地方。这里讲的结果消息只用于说明历史格式，D01 尚未执行工具。

## 模型交给 Go 程序的是什么

HTTP 响应包含一条由模型发出的消息，协议称它为助手消息。助手可以先说一句话，同时提出一个或多个调用。下面从本章**本地模拟响应**中取出消息对象，省去了外层候选信息。跟着第二项 `call_008` 看。

```json
{
  "role": "assistant",
  "content": "我先查看目录。",
  "tool_calls": [
    {"id":"call_007","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\".\"}"}},
    {"id":"call_008","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\"schema\"}"}}
  ]
}
```

`role` 表明谁在说话。`content` 是给人看的说明，两项 `tool_calls` 才是程序可以逐项检查的请求。`arguments` 在协议外层是字符串，解开引号和转义后，第二项的参数是 `{"path":"schema"}`。模型拿到的是工具说明，它无法凭一个函数名直接运行本地 Go 函数。

<a name="identity"></a>

## 哪些字段放在一起，哪些只靠编号关联

在图中找到绿色的第二项。先看大框里套了几层，再沿绿线找到下面那条独立的消息。这条线只表示编号相等。图里单独画出第二项方便追踪，若要在 D03 回填这整轮，两项都须有结果。

![助手的 core.Message 包含两个 ToolCall，各自有 ID 和 FunctionCall。示意工具结果用单个 ToolCallID 关联 call_008。通用消息允许省略 ResponseMeta，成功的模型回复携带元数据，用量可以未知](assets/message-structure.png)

[响应转换](../../../../internal/model/response.go#L38)创建一条 [core.Message](../../../../internal/core/message.go#L58)。`ToolCalls` 是切片，`ToolCalls[1].ID` 为 `"call_008"`。同一项的 `Function` 是一个 `FunctionCall`，里面装 `Name` 和参数字节 `Arguments`。`ResponseMeta` 可选，记录服务报告的模型标识、结束原因和可选用量，供本地判断。

把一项调用和一份结果分开看，就能知道为什么助手有列表，结果只需要一个编号。假设程序以后拿到了第二份结果，它会另建一条 `RoleTool` 消息，把 `ToolCallID` 设为 `"call_008"`。结果正文可以为空。结果即使先到，仍能找到它属于哪项请求。真正处理重复编号、缺失结果和跨轮配对的循环留到 D03。

### 为什么拆成两层

Eino 的 [ToolCall 和 FunctionCall](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L144) 把一次调用的身份放在外层，函数名与参数放在内层。它还留了用于合并流式片段的 `Index`。一个扁平结构同样能保存这三个值。RepoPilot 采用嵌套写法，让负责配对的代码只需读 `ID`，负责理解工具输入的代码再进入 `Function`，代价是多一层字段访问。

这里暂时只收完整的函数调用。适配器负责识别 `type="function"`，核心层用 `json.RawMessage` 保留实参的 JSON 字节。将来选择具体工具后，才知道应该把这些字节解成哪种 Go 参数。这个分工来自 [D01-P06](../../../PROGRESS.md#d01-p06)。

<a name="roundtrip"></a>

## 把同一条调用写回历史，哪些值必须原样回来？

现在**单独换一组输入**，专门观察编号会不会丢掉前导零。上例的 `call_008` 带字母，不容易暴露把编号当数字的错误。这里两项的 ID 是 `"call_b"` 和 `"007"`，第二项的路径还含有引号。这组[局部转换测试](../../../../internal/model/response_test.go#L217)直接拿 SDK 已解码的列表开始，只构造下一轮的历史消息。

沿着图中“第二项 ID”这一列从上往下看，再看最右侧的参数类型。哪一个在三行里始终没有变化？

![第二项字符串编号 007 经过 fromToolCalls、核心对象、toToolCallMessage 和 toToolCalls 后保留前导零，参数从字符串转成原始 JSON 字节再转回字符串](assets/id-roundtrip.png)

[接收时](../../../../internal/model/response.go#L106)，SDK 已解掉外层字符串的转义。`fromToolCalls` 检查每项参数是否为对象，按原顺序保留字节和编号。[构造历史时](../../../../internal/model/message.go#L67)，`toToolCallMessage` 调用 `toToolCalls` 把这些字节转回字符串，外层引号交给 SDK。若此时主动给字符串再做一次 JSON 编码，下一次解开后仍得到字符串，读不到对象里的 `path`。

本地对照结果中，`"007"` 的三个字符、两项的顺序、带引号的路径以及第一项参数中的大整数都保留下来。这份输入没有 `model`。若直接交给完整的 `fromResponse`，它会在检查调用列表前就报缺少模型标识。**列表能往返**只证明两种表示能互转。

### 如果编号看起来一样，类型还重要吗？

仍用这组输入，先补上 `model="chat-v1"`。从这份有效响应分别出发，第二项 ID 一次写成字符串 `"7"`，一次写成数字 `7`。其余字段都保持不变。假设 SDK 最终给 Go 的值都显示为 `"7"`，该放行哪一个？

<details>
<summary>看两次输入最早在哪里不同</summary>

只放行字符串。当前 SDK 可能把数字读成字符串，连字段有效标记也为真。适配器还要[检查原始 JSON 类型](../../../../internal/model/response.go#L141)，发现数字就拒绝整批。这个对照只改变类型。先前的 `"007"` 例子专门检查前导零，回答的是另一个问题。

</details>

[本节练习的三点解答](questions.md#q09) · [继续追问设计](details.md)

如果服务根本没给编号呢？WeKnora 的 [Ollama 转换器](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L413-L437)用 `toolCallTo` 逐项转换，优先保留原编号，缺失时取函数的 `Index` 转成字符串。RepoPilot 此时在检查 Chat Completions 服务能否交回可配对的请求。自行填入下标会掩盖服务缺失编号的问题，也没有证据说明对端认得这个新编号，所以直接拒绝。

## 重发历史时，程序怎样决定写哪些字段？

回到目录查询的 `call_008`。想象将来程序要让模型知道刚才发生了什么。它得把历史按顺序传给 `Generate`。每条消息先由 [toMessages](../../../../internal/model/message.go#L23) 看角色和调用列表，再选择 SDK 请求消息 `ChatCompletionMessageParamUnion` 的一个分支。这个联合类型让同一个列表能存放不同形状的消息。

| 这条历史是什么 | 交给谁 | 发给模型的字段 |
| --- | --- | --- |
| 系统指令、用户问题或普通助手文本 | `toTextMessage` | 角色与正文。未知角色或混入调用信息会失败 |
| 助手提出的两项调用 | `toToolCallMessage` | 完整列表和可选的说明。空正文可以省略，响应元数据留在本地 |
| 一条工具结果 | `toToolResultMessage` | 正文与一个 `tool_call_id`。空正文仍发送，编号不能为空 |

有调用时，助手已经能用结构化字段表达要做的事，[协议允许省略正文](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L718-L731)。若看到一段正文就当成普通文本，两次调用都会消失。写回调用列表时，`toToolCalls` 选中 SDK 的 `OfFunction` 分支。这个分支的 [Type 零值](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L2865-L2875)会被编码为 `"function"`，省掉一次 Go 赋值，线上字段仍然存在。

结果分支调用 `openai.ToolMessage(正文, 编号)`，两个字符串传反仍能编译。看下面这条**假设的空结果消息**，空字符串应该出现在哪里？

```json
{"role":"tool","content":"","tool_call_id":"call_008"}
```

空的是 `content`。即使没有结果正文，`tool_call_id` 仍要保留，让对端知道这条结果属于哪次调用。

[WeKnora 的两轮模拟](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama_native_id_test.go#L16-L80)让服务先发一个编号，再观察下一次 HTTP 请求中助手调用和工具结果有没有带回同一个编号。RepoPilot 的[历史转换用例](../../../../internal/model/message_test.go#L15)在本地核对六条消息的顺序，任一条错误会丢弃整段并指出位置。当前 doctor 每次只发一条用户消息，没有重发这段历史。

知道 `call_008` 属于哪一次之后，还有一个问题。`Arguments` 中确实是个对象，怎样才能确定它包含工具需要的路径？

[章导读](README.md) · [下一节 · 参数定义](02-schema.md)
