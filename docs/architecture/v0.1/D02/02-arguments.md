# 02 · 模型多传一个 `limit`，还要去读目录吗？

你要看 Eino 仓库的根目录。工具名 `list_tree` 已经查到，模型给的 `{"path":".","limit":10}` 也能解析成 JSON 对象。假设 Go 程序悄悄忽略 `limit`，只用 `path` 去读。这个根目录按本次授权只能看见 6 项，返回 6 项容易让人误以为上限生效了。换成有 11 个可见项的目录，程序就会把第 11 项也交出来。

**这次应该在读目录前返回 `BAD_ARGS`。** 列目录只接收一个非空字符串字段 `path`。调用方要先去掉多余的字段，再由工具检查这个目录能不能读。

> D02 · FR01 · 代码快照 `5614c5d` · 在[项目架构图](README.md#architecture)中找到 `ListTree.Execute` 的入口。下面从同一个根目录请求出发，每次只改一处。

从 D01 接着学时，可先看[四份实参在两个入口的对照](../D01/figures.md#arguments)。只有把原始参数独立交给 `Execute`，才能看见本节的严格字段检查。

<a name="entry"></a>

## 一份参数，谁已经检查过什么

写 Go 服务时，HTTP 层能把请求体读完，业务方法仍要判断调用者填了哪些字段。这里也有两层。模型服务用字符串装入函数参数。SDK 解开外层转义后，[fromToolCalls](../../../../internal/model/response.go#L126-L134) 检查里面是否为 JSON 对象，把这些字节放进 `Function.Arguments`。这个字段的类型叫 `json.RawMessage`，让后面选中的工具自己解释内容。

[D01 的转换测试](../../../../internal/model/response_test.go#L217)甚至特意保留了额外的 `limit` 和一个很大的整数，验证转换时没有改写数字。这里把数值简化成 10，观察工具会怎样处理这份输入。另一个容易漏掉的入口是普通 Go 调用者，它可以直接构造字节交给 `Execute`，完全跳过模型适配器。

### 参考项目各在哪一步做判断

**Eino 先把 JSON 解到 Go 类型。** eino-ext 的 [Wikipedia 工具](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/wikipedia/wikipedia.go#L67-L80)把搜索方法交给 `InferTool`。对照 Eino 的[同名构造函数](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/tool/utils/invokable_func.go#L38-L53)，它从输入类型推导参数声明。执行时，[InvokableRun](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/tool/utils/invokable_func.go#L174-L197) 默认解码到这个类型，出错就返回，成功才调用预存的函数。包装器也允许自定义解码。默认分支没有逐条执行声明里的 JSON Schema 约束。例如空字符串能赋给 Go 的 `string`，是否要求至少一个字符还要另查。

**WeKnora 的注册表还负责组织执行。** [ToolRegistry.execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L221-L245) 先尝试按声明转换类型，再选择工具自定义校验或通用校验。目标类型为字符串时，[castValue](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/param_cast.go#L166-L180) 可以把数字转换成字符串。通用的 [ValidateParams](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/param_validate.go#L67-L72) 遇到未声明的字段会跳过，注释说明这是为了容忍模型多给参数。自定义校验仍可另定规则。

[RepoPilot 的验收约定](../../../feishu/TECHNICAL_PLAN.md#L825)要求拒绝额外字段。[注册表的 Lookup](../../../../internal/tools/registry.go#L70) 只按名找对象。若只在查表时拦截，持有 `*ListTree` 的调用者就能绕过去。两条路径都会进入 [Execute](../../../../internal/tools/list_tree.go#L91)，所以由它保证检查完成后才读目录。[两条路径的测试](../../../../internal/tools/list_tree_test.go#L41)都传入 `{}`，都得到 `BAD_ARGS`，读取次数都为零。**必需的校验应该放在所有调用路径都会经过的位置。** 见 [D02-P06](../../../PROGRESS.md#d02-p06)。

<a name="arguments"></a>

## 两次都没读目录，怎样分辨失败原因

假设上下文仍然有效，应用已装配好读取器，任务使用 [Eino 锁定提交的全部六条授权](../../../../repos.lock#L5-L14)。沿图分别找出 `limit` 和 `../private` 第一次被拒绝的位置。重点看两条失败路径有没有走到同一个判断。

![按 Eino 的六条授权读取样本中的根目录，可见六项。增加 limit 等于 10 触发 BAD_ARGS，改为上级路径 ../private 触发 FORBIDDEN，两次都没有读取目录](assets/arguments.png)

正常的 `{"path":"."}` 解码成路径 `.`。工具核对应用给定的仓库、提交和可读范围后，允许列举根目录中可见的部分，接着调用 `readDir`。[验收函数](../../../../internal/source/github/tree_acceptance_test.go#L98)从 Go 直接传入这份参数，[真实请求](../../../PROGRESS.md#d02-live)查到了包含 `compose/` 的六项内容。六项取决于这份根树和本次授权。用[同一份根目录回放](../../../PROGRESS.md#d02-blog)，只把任务授权收窄到 `flow/agent/react/`，就只能看到 `flow/`。

回到图中的六条授权，另外两路各改一处实参。

- **加一个字段** `{"path":".","limit":10}`。解析器读到未声明的 `limit` 就失败。按 [Execute 的提前返回](../../../../internal/tools/list_tree.go#L95) 可知，工具返回 `BAD_ARGS`，并用 `Retryable=true` 表示允许修正。工具自己不会重试。
- **只改路径** `{"path":"../private"}`。这个字符串非空，解码能通过。[目录权限检查](../../../../internal/tools/list_tree_access.go#L27)看到独立的 `..` 路径段，[validTreePath](../../../../internal/tools/list_tree_access.go#L95) 拒绝上级跳转。工具返回 `FORBIDDEN`。[临时离线复测](../../../PROGRESS.md#d02-learning)确认这个输入没有触发目录读取或 HTTP 请求。

两次的 Go `error` 都是 `nil`。调用者仍要看 `ToolResult.Code` 才知道该提示修正参数，还是停止这次访问。若调用前上下文已经取消，最先返回的是上下文错误，上面这两项检查都不会执行。

<a name="strict"></a>

## 为什么解码成功要再查一次，解码失败反而要清空结果

[工具声明](../../../../internal/tools/list_tree.go#L46)把 `path` 标成必填、字符串、最短一个字符。[parseListTreeArgs](../../../../internal/tools/list_tree_args.go#L19) 将这些要求落实到一次调用。下面摘取两个返回分支，省略注释。局部变量 `args` 从全新的零值开始。

```go
if err := json.Unmarshal(raw, &args, json.RejectUnknownMembers(true)); err != nil {
    return listTreeArgs{}, errInvalidListTreeArgs
}
if args.Path == "" {
    return listTreeArgs{}, errInvalidListTreeArgs
}
```

第一处使用 Go 1.27 的 `encoding/json/v2`，默认区分字段大小写并拒绝重复键，还要显式拒绝未知字段。读完 `path` 再遇到 `limit` 时，局部变量可能已有 `.`。若把它连同错误一起交出去，后续代码一旦忽略错误，就可能真的去查根目录。这里丢弃已填的值，只给固定提示，也避免把陌生字段名或路径带进错误文本。

第二处抓住另一种情况。`{}` 没提供字段，`{"path":null}` 把字段置零，`{"path":""}` 则明确给出空串。直接调用还可能传入顶层 `null`。这四种输入都能走完解码，留下相同的空字符串。它们都应失败，当前用一次空值判断就够了。若以后空串有独立含义，就要保留字段是否出现的信息。见 [ADR-013](../../../DECISIONS.md#adr-013) 和 [D02-P08](../../../PROGRESS.md#d02-p08)。

[通过解析的样例](../../../../internal/tools/list_tree_args_test.go#L10)中还有 `"123"` 和一个空格。数字 `123` 会因类型错误失败，字符串中的空格则原样保留。路径 `other/../compose` 也要原样交出，提前清理成 `compose` 会抹去授权检查所需的跳转痕迹。

<a name="counterexample"></a>

## 怎样发现一个偷偷忽略额外字段的实现

只测 `{"limit":10}` 有个漏洞。即使解码器忽略了 `limit`，后面仍会因为缺少路径而报错。[拒绝用例](../../../../internal/tools/list_tree_args_test.go#L54)刻意保留合法的 `"path":"."`，还检查失败时拿到的是零值。这样才能单独测出程序是否拒绝额外字段。见 [D02-P09](../../../PROGRESS.md#d02-p09)。

[临时改变解析器](../../../PROGRESS.md#d02-args-tests)后，忽略未知字段、跳过空值检查、出错仍交出部分结果这三种改动分别让 4、4、8 个用例失败。恢复原实现后复测通过。这里观察的是解析器的返回值，目录读取次数由执行层测试另查。

目前只有一个工具要这样解码，声明和解析函数要同步维护。将来若 `read_file` 也要求拒绝重复键和额外字段，就能考虑提取共同的解码步骤。仍要各自判断路径含义，点号能指定要列举的根目录，却无法指定要读的文件。[D02-P07](../../../PROGRESS.md#d02-p07) 把提取条件概括成一句话。**等第二个工具出现相同的解码需求时，再提取公共函数，避免过早抽象。**

<a name="practice"></a>

## 纸上推演 · 两个字段看起来不一样

保持图中前提，改传 `{"path":".","p\u0061th":"compose"}`。预测解析器会交出哪个路径，工具会返回什么状态，读目录方法会被调用几次。

<details>
<summary>展开核对</summary>

`\u0061` 解码为字母 `a`，两个键都叫 `path`。重复键让解码失败，解析器返回零值和固定错误。工具返回 `BAD_ARGS`，读取次数为零。即使第二个值也改成点号，重复键依然存在。对应[转义后重名用例](../../../../internal/tools/list_tree_args_test.go#L60)。

</details>

[本节练习的三点解答](questions.md#q04) · [继续追问设计](details.md)

[上一节 · 按名分派](01-dispatch.md) · [本章目录](README.md) · [下一节 · 怎样限定读取范围](03-scope.md)
