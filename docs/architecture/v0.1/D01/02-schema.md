# 02 · 声明了 path，为什么还会收到空对象？

你请程序查询仓库根目录。它告诉模型，列目录的函数叫 `list_tree`，必须提供路径 `path`，根目录写成点号。假如模型提出调用，却只给了 `{}`，自检程序 `doctor` 会报错吗？

**只要其他条件都满足，这一步仍能通过。** 发给模型的规则描述一次合法调用需要什么。D01 收到回复时只查参数能否解成 JSON 对象。空对象通过了格式检查，依然缺少执行所需的路径。

> D01 · FR01 · 代码快照 `192b08d` · 在[项目架构图](README.md#architecture)中，从按名探测走到模型适配器，跟踪 `path` 的定义如何进入请求。

<a name="types"></a>

## 程序发出参数规则，模型返回参数值

写 Go 接口时，你可能会给请求体里的路径加上“必填”标签。标签记录规则，还需要一段程序在收到数据时应用规则。模型的工具调用也有这两件事，先看它们分别出现在哪里。

| 方向 | 协议字段 | 目录查询中装的内容 |
| --- | --- | --- |
| 程序发给模型 | `tools[0].function.parameters` | 参数定义，要求 `path` 是非空字符串 |
| 模型发给程序 | `tool_calls[0].function.arguments` | 本次实参，外层是字符串，解开后可能是 `{"path":"."}`，也可能是 `{}` |

### 程序如何写出这条规则

[按名探测](../../../../cmd/repopilot/doctor.go#L75)创建一份工具说明 `core.ToolSpec`。`Name` 给出名字，`Description` 解释用途和“根目录使用点号”的约定，`Params` 描述输入。下面只摘出构造 `Params` 的 Go 表达式。

```go
core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
    "path": {Type: core.TypeString, MinLength: 1, Required: true},
})
```

这里的 map 用字段名作键，值只需说明这个字段有哪些限制。转换时，程序把 `Type` 和 `MinLength` 写到 `path` 自己的规则里，却把 `Required` 交给外层对象。原因在于缺字段时根本没有值可查。校验者需要先从外层知道哪些字段必须出现。

下面是[本地 HTTP 模拟服务检查的请求](../../../../cmd/repopilot/doctor_test.go#L82)中的 `parameters` 对象。这种用 JSON 描述数据结构和约束的写法叫 JSON Schema。

```json
{
  "type": "object",
  "properties": {"path": {"type": "string", "minLength": 1}},
  "required": ["path"],
  "additionalProperties": false
}
```

`properties` 列出已知字段，`required` 列出必须出现的名字，`additionalProperties: false` 禁止额外字段。非空字符串可以是 `"."`，也可以是 `"schema"`。要查根目录这个意图来自用户消息和函数说明，长度约束本身选不出点号。

### 同一份规则能挡住哪些输入

假设调用 ID、函数名、结束原因等都正确。下面是构造的实参，均已解开外层字符串。中间两列分别判断当前程序实际检查了什么，以及完整应用上述规则会得到什么。

| 实参 | D01 的对象格式检查 | 按声明检查字段 | 对目录查询的影响 |
| --- | --- | --- | --- |
| `{"path":"."}` | 通过 | 通过 | 表达了根目录，仍需绑定仓库与权限 |
| `{}` | 通过 | 缺少必填字段 | 不知道查哪里 |
| `{"path":""}` | 通过 | 长度不足 | 空串不能代替点号 |
| `{"path":".","repo":"other"}` | 通过 | 多了字段 | 模型无权另选仓库 |
| `{"path":".."}` | 通过 | 通过 | 上级路径可能越界，读取前必须拦截 |
| `[]` | 拒绝 | 顶层类型错误 | 适配器已停止转换 |

[适配器](../../../../internal/model/message.go#L109)先查语法和对象形状，[按名探测](../../../../cmd/repopilot/doctor.go#L104)再逐项检查名称、编号和参数对象。两处都没有按上面的规则逐字段验证。当前自检到这里就结束，D02 执行工具前还要分别处理实参和访问权限。

**只改一条规则试试。** 如果删掉 `required` 数组，保留其余字段，`{}` 和 `{"path":""}` 会得到相同的判断吗？

<details>
<summary>展开看省略和空串的区别</summary>

按修改后的声明，省略路径合法。显式传空串时，字段已经出现，仍要满足至少一个字符的要求。两者在 D01 自检中都能通过对象格式检查。声明的变化没有改变探测程序所做的检查。

</details>

[本节练习的三点解答](questions.md#q10) · [继续追问设计](details.md)

## 同一份参数定义为什么允许两种写法

对 `path` 来说，一行字段描述已经够用。换一个更复杂的[组合约束](../../../../internal/core/tool_test.go#L66)，假设条数上限可以是 1 到 100 的整数，也可以是 null。JSON Schema 能用 `anyOf` 列出两种合法取值。如果每次遇到这样的条件都给 `ParameterInfo` 加字段，项目就得长期维护另一套规则语言。

Eino 的 [ParamsOneOf](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L250-L334) 让工具作者二选一。常见字段按名称整理，递归生成 Schema。复杂场景可直接提供完整 Schema，后续代码统一取定义。RepoPilot 沿用这一分工，在核心层引入独立的 `github.com/eino-contrib/jsonschema` 基础库，无需加载 Eino 运行时。

[ToJSONSchema](../../../../internal/core/tool.go#L73) 把两种入口接到同一个出口。用同一条目录规则对照，两种写法的区别在于谁填哪些字段。

| 写法 | 工具作者提供什么 | 程序处理什么 |
| --- | --- | --- |
| `NewParamsOneOfByParams` | `path` 的类型、最小长度和必填标记 | 创建顶层对象，收集必填名，禁止额外字段，检查嵌套定义 |
| `NewParamsOneOfByJSONSchema` | 自行写全上面的对象，包括 `required` 与 `additionalProperties` | 只检查顶层明确为对象，原样返回只读定义，保留组合条件等细节 |

[两种写法](../../../../internal/core/tool_test.go#L12)在这个例子中生成相同的 JSON，但完整入口不会自动补齐省略的限制。两条路径都要维护和测试，见 [ADR-005](../../../DECISIONS.md#adr-005)。另有一个容易漏掉的区别，`Params == nil` 会[省略整个参数定义](../../../../internal/model/tool_test.go#L219)，显式传入空的字段表则会声明一个不接受任何字段的对象。

### 简写为什么还需要递归检查

如果直接用 `map[string]any` 声明参数，把 `minLength` 拼错或把长度写成字符串 `"1"` 仍能编译。换成 [ParameterInfo](../../../../internal/core/tool.go#L34) 后，Go 编译器能发现这两种错误，却允许给整数字段设置 `MinLength: 1`。如果程序一看到整数就直接生成整数定义，原来写下的限制会悄悄消失。

[简写转换](../../../../internal/core/tool.go#L96)在按类型处理前先检查约束是否匹配。只有对象能带子字段，数组必须给出元素定义，枚举和长度限制只适用于字符串。遇到错配就返回参数定义错误，这次请求不会发出。

嵌套输入还会遇到两类指针。比如[两个字段共用同一份枚举](../../../../internal/core/tool_test.go#L41)，转换完第一个就可以复用这份定义。如果数组的元素[又指向数组自己](../../../../internal/core/tool_test.go#L93)，继续展开会没完没了。程序只记录当前递归路径上的指针，离开时就移除，既放行同级复用，又拦住循环。字段按名称排序，也让多次生成的必填列表顺序保持一致。

## 规则写对了，为什么还要看发出的数字

OpenAI 的 Go 客户端库（SDK）最终接收一张通用字段表。直接遍历赋值可行，关键在于中间把每个值解成了什么。以 `minLength` 为例，数字 `1` 和带引号的字符串 `"1"` 会让接收端读到两种类型。

再看[开发中遇到的数值问题](../../../PROGRESS.md#d01-fixes)。为了让舍入也能看出来，回归样例换用了数组元素的上限 `9007199254740993`。

| 中间处理 | 最终 JSON 的风险或结果 |
| --- | --- |
| 把数字解成 `float64` | 这个整数超出连续精确表示的范围，可能被舍入 |
| 使用 `UseNumber()` 解码 | 保住数字文本，但 openai-go v3.111.0 又把 `json.Number` 编成了字符串 |
| 保留各字段的原始 JSON | [编码后的上限](../../../../internal/model/tool_test.go#L227)仍是数字 `9007199254740993`，没有引号，也没有舍入 |

因此，适配器的 [toFunctionParameters](../../../../internal/model/tool.go#L57) 先让 Schema 库编码整个定义，只拆开顶层对象，把每个值保留为 `json.RawMessage` 再逐项赋给 SDK 的 `openai.FunctionParameters`。这样多做一次编解码和内存分配，却能保留数字、布尔值和嵌套扩展字段。将来更换客户端库时，工具作者可以沿用原来的声明，只需在适配层处理新格式。

回到 `list_tree`，Go 类型约束声明的写法，最终 JSON 决定服务收到的规则，执行前的检查决定某次传值能否使用。这也是[用类型表达含义，在协议边界检查真实数据（D01-P04）](../../../PROGRESS.md#d01-p04)的原因。接下来把这份声明放进[完整请求](03-tool-choice.md#request)，看看怎样要求模型选中它。

[上一节 · 消息](01-messages.md) · [章导读](README.md) · [下一节 · 工具策略](03-tool-choice.md)
