# 04 · 换模型，哪些代码应该跟着变？

假设你已经能向一个模型发送“请查询仓库根目录。”，现在要把同一句话发给另一家服务。要把用户消息、工具声明和目录查询的判断都重写一遍吗？

**先看新服务能否读懂同一份请求。** 如果它使用相同的 Chat Completions 协议，也支持按名称指定 `list_tree`，先换地址、模型名和凭据，重新创建客户端。只有数据格式或行为出现差异时，才有理由改转换逻辑。

> RepoPilot D01 · `192b08d` · 先跟一次真实入口中的调用，再用两个本地模拟服务解释配置隔离。第二个真实模型尚未联调。

## 工具声明已经写好了，谁把它送出去？

RepoPilot 的自检命令 `doctor` 用同一个客户端先问候，再查询目录。沿图找到第二次探测 `probeNamedTool`，追踪它交出去的用户消息和工具选项。留意真正发生网络通信的地方，以及回复最后回到谁手里。

![run 创建模型并检查清单，probeChat 依次调用两项探测。两者都通过同一份 Generate 实现构造请求、调用 SDK、转换响应，探测成功后返回模型标识供命令输出报告](assets/doctor-architecture.png)

[目录探测](../../../../cmd/repopilot/doctor.go#L75)交出一条用户消息“请查询仓库根目录。”，另传两个选项。一个说明 `list_tree` 接受哪些参数，另一个要求明确选择这个函数。三者各有自己的位置，工具选项不会拼到用户写的句子里。

调用方只看见 [`core.Model` 的一个方法](../../../../internal/core/model.go#L13)。下面摘出接口中的签名，省略包和类型声明。

```go
Generate(ctx context.Context, messages []Message, opts ...Option) (Message, error)
```

这里的 `ctx` 让调用方可以中途叫停，`messages` 是本次要发送的对话，`opts` 是本轮可选规则。Go 根据接口里实际保存的对象，直接执行 [`(*chatModel).Generate`](../../../../internal/model/generate.go#L24)。**图中的接口和实现指向同一次调用**。这个方法按顺序做三件事。

| 动作 | 目录查询发生了什么 | 出错时停在哪里 |
| --- | --- | --- |
| [`buildRequest`](../../../../internal/model/request.go#L15) 组装 | 把消息和选项转换为官方 Go 客户端库（SDK）能接受的 `ChatCompletionNewParams` | 点名却没声明工具时立即返回错误，服务收到零次请求 |
| `m.completions.New` 发送 | SDK 编码请求体，向配置的地址发出一次 HTTP POST，等待完整响应 | 网络失败、取消或被限流时返回请求错误，跳过响应转换 |
| [`fromResponse`](../../../../internal/model/response.go#L19) 转换 | 从模型回复中提取一条助手消息，保留调用列表、模型标识和结束原因 | 遇到截断的函数参数，交回消息零值和错误 |

三个动作都由 `Generate` 发起。成功时，目录探测拿到的是一条 `core.Message`。它还要核对工具名等条件，通过后只把模型标识交还给 `probeChat`。这里没有人去读取仓库。

<a name="lifetimes"></a>

## 为什么复用一个客户端，第二次请求却没有上轮问候？

把客户端想成 Go 服务里长期复用的 HTTP 客户端。连接目的地可以固定下来，每次要发的正文由调用方提供。RepoPilot 把两类信息的有效期分开。

| 信息由谁提供 | 保存到哪里 | 下一次调用会怎样 |
| --- | --- | --- |
| 命令入口读出地址、模型名和凭据 | [`NewChatModel`](../../../../internal/model/client.go#L29) 按值接收 `ChatConfig`。地址和凭据交给 `ChatCompletionService`，模型名保存在 `chatModel` 上 | 复用该实例的配置。构造本身不发请求 |
| 每次探测提供用户消息、工具列表、选择策略 | `Generate` 收到参数后为本次组装请求 | 下次重新提供。客户端不会自动把上一轮问候或回复加入历史 |

在[本地模拟服务收到的请求](../../../../cmd/repopilot/doctor_test.go#L82)中，两次都发往 `/compatible/v1/chat/completions`。前缀 `/compatible/v1` 来自基地址，末尾的 `/chat/completions` 由 SDK 追加。第一次只有问候，第二次只带目录问题和对应的工具字段。这也解释了为什么配置中不能再写一遍完整的接口路径。

### 共享切片会带来什么问题？

Go 复制切片时，两个切片仍可能指向同一块底层数组。假如调用方先决定点名 `list_tree`，稍后把原名单的第一项改成 `read_file`，已经创建的选项会跟着变吗？

[`WithTools` 和 `WithToolChoice`](../../../../internal/core/model.go#L44) 在创建选项时先复制声明或名单切片，把当时的决定固定下来。每次应用选项时再复制一次，让并发请求可以分别修改自己的列表。[八个并发子用例](../../../../internal/core/model_test.go#L78)分别修改解析结果，其他调用仍保留原名单。代价是多分配切片，深层的参数定义仍须只读共享。并发修改里面的 Schema 并不安全。

### 换到另一个服务，怎样知道凭据没有发错？

再换一个场景。为了单独检查配置隔离，[双实例实验](../../../../internal/model/client_test.go#L17)创建两个客户端，并发向两个本地服务发送相同的问候。进程中还故意留着另一套 `OPENAI_*` 设置。构造函数直接创建所需的 SDK 服务，避免顶层客户端自动合入这些地址、凭据或附加请求头。

| 本地服务 | 实际收到的路径 | 请求中的模型名 | 服务返回的模型标识 |
| --- | --- | --- | --- |
| A | `/v1/chat/completions` | `alias-a` | `actual-a` |
| B | `/compatible-mode/v1/chat/completions` | `alias-b` | `actual-b` |

两个服务各收到一次请求，认证信息分别匹配各自的配置，没有多余请求头。即使所有请求都用了同一个错误地址，也可能没有数据竞争。所以还要看每个接收端实际拿到什么。这是 [D01-P03](../../../PROGRESS.md#d01-p03) 和 [ADR-008](../../../DECISIONS.md#adr-008) 在这次调用里的含义。

还有一个容易忽略的出口。HTTP 307 重定向能让客户端把原有的 POST 正文重新送到另一个路径。同一主机的两个路径也可能属于不同服务。RepoPilot [拒绝跟随重定向](../../../../internal/model/client_test.go#L114)，要求调用方直接提供可信的最终基地址。

<details>
<summary>保持 B 的请求不变，只让 B 返回同主机 307。两个路径各会收到几次请求？</summary>

B 的原路径收到一次，跳转目标收到零次。调用方得到检查基地址的提示。使用者需要先核实真正的服务地址，再按该地址创建实例。这样的保护无法替用户判断最初提供的地址是否可信。

</details>

[本节练习的三点解答](questions.md#q13) · [继续追问设计](details.md)

<a name="attempts"></a>

## 一次调用最多等多久，会不会自动重试？

下面是 [`Generate` 发请求前的片段](../../../../internal/model/generate.go#L31)。此时组装已经成功，`req` 是准备发出的 SDK 请求对象。省略了后面的错误处理。

```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()

resp, err := m.completions.New(ctx, req, option.WithMaxRetries(0))
```

**30 秒是这一次发送的上限。** 两次探测各自设置期限。若上游只剩两秒，这次也只有两秒。一次[本地超时实验](../../../PROGRESS.md#d01-skill-checks)让模拟服务一直等待，上游的两秒期限一到，调用方收到超时，服务也观察到请求取消。上下文[在发送前已经过期](../../../../internal/model/generate_test.go#L154)时，服务收不到请求。[发送途中取消](../../../../internal/model/generate_test.go#L217)能终止等待，无法撤回已经传出的内容。

**一次生成能消耗多少次请求额度？** SDK v3.111.0 [默认最多重试两次](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/option/requestoption.go#L109-L122)。如果上层只计算一次生成，遇到可重试的错误时，实际尝试可能达到三次。关闭自动重试后，[本地服务返回 HTTP 429](../../../../internal/model/generate_test.go#L172) 时只收到一次请求。代价是短暂限流也会立即报错。将来若要重试，需要由了解剩余时间和总额度的一层决定，D01 还没有共享预算机制。见 [D01-P09](../../../PROGRESS.md#d01-p09)。

出错时，[`requestError`](../../../../internal/model/generate.go#L45) 对外只显示状态码、取消或超时等摘要。它通过 `Unwrap` 保留错误原因，供程序用 `errors.Is` 或 `errors.AsType` 分辨具体类别。若日志直接打印底层错误原文，就可能把 URL、响应头或正文重新暴露出来。

<a name="architecture"></a>

## 如果下一家服务需要不同的协议，架构该怎么变？

先看三个参考项目各自解决的变化。把目录问题交给模型时，调用方希望继续传同一类消息。厂商却可能要求增加一个开关，甚至更换整个请求格式。两种变化分别发生在不同位置。

**先固定调用者的接口。** Eino 的 [`BaseModel`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L36-L39) 用同一个类型参数表示输入和输出消息，既能返回完整消息，也能逐段返回。[`AgenticModel`](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L105-L109) 是选定 `*schema.AgenticMessage` 后的别名。RepoPilot 也把生成接口和实现分开。现阶段一种 `core.Message` 就能表达问候、调用和结果，等出现第二套需要共用生成接口的消息类型再评估泛型。流式分片合并和过程回调同样要等到有实际消费者。

**同一协议，厂商多了专属参数。** eino-ext 的 [Qwen 组件](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/qwen/chatmodel.go#L221-L230)收到思考开关后，先把 `enable_thinking` [写入顶层和嵌套配置](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/qwen/chatmodel.go#L285-L307)，再委托[共享协议客户端](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L792)组装请求、调用 SDK、转换回复。专属参数的写法留在组件，其他组件仍能复用公共的转换逻辑。

**连消息协议也变了。** WeKnora 的 [`NewRemoteChat`](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/chat.go#L198-L234)先解析配置，再根据所选 API 创建 Chat Completions 或 Responses 等不同实现。仅凭品牌名无法判断该用哪种协议。

**一个好的架构，应该让未来的重构成本足够低。** RepoPilot 今天就要维护双向消息转换，换来的好处是上层无需保存某家 SDK 的对象。现在再加一层共享客户端，却还没有第二套实现来说明哪些转换真的相同。过早抽象会把猜测写进公共接口，晚做则会在首次遇到差异时多一次迁移。可以按[当日选型](../../../PROGRESS.md#d01-provider-design)逐条判断。

| 看到的具体差异 | 先改哪里 | 怎样判断改得合适 |
| --- | --- | --- |
| 仅地址、模型名和凭据不同 | 换配置，重建客户端 | 问候和点名查询都应继续通过 |
| 一家服务有专属开关 | 在对应适配器定义具名字段 | 核对发出的 JSON 类型和位置，避免通用 `Extra` 把厂商约定带给业务 |
| 两个组件都有专属规则，底下的消息转换重复 | 先保留两份请求样例，再提取共享客户端 | 迁移前后，同一输入的请求和响应含义应保持一致 |
| 消息协议不同 | 入口选择独立的 `core.Model` 实现 | 比较文本、调用、错误与取消。记录哪些包被迫一起改，业务语义也变了再调整核心接口 |

动态注册表还需要处理重名、注册时机和未知名称。只有组件需要独立接入时，这笔成本才值得重新评估。双实例实验能证实配置隔离，跨协议重构成本仍需真正接入后才能衡量。见 [D01-P01](../../../PROGRESS.md#d01-p01) 和 [D01-P02](../../../PROGRESS.md#d01-p02)。

回到目录查询。换一家服务，即使它碰巧也回复了 `list_tree`，如果只接受“任选一个工具”，仍然没有通过“按名称选择”的要求。就算它接受点名、返回 HTTP 200，里面的调用也可能只写了一半。接下来要判断的就是这条消息能否交给调用方。

[上一节 · 工具策略](03-tool-choice.md) · [章导读](README.md) · [下一节 · 响应校验](05-response.md)
