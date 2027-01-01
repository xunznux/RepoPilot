# 06 · 怎样证明模型真的查过根目录？

用户问“查询根目录并列出 compose 所在路径”。命令退出 0，结论写着“存在路径「compose/」”，引用也能查到 Eino 的锁定提交。如果应用把根目录和子目录两份结果发反了，光看这份答案，能发现吗？

**有一组测试真的漏过了这个错误。** 原因很简单。测试给模型预先写好了最后一句话，应用核实这句话时用的证据表也没变。要检查模型收到的两份结果，得找一个还看得出两次调用有何不同的位置。

> D03 · FR03、FR07 · RepoPilot 从 `ad8b1a3` 到 `d4fd1d6`，含提示词 `d03-ask-v4`、真实闭环验收与反例测试。以下实测来自[开发记录](../../../PROGRESS.md#d03-tests)。阅读时把[一次 ask](../../../PROJECT_STRUCTURE.md#ask)分成三件可以独立核对的事。

| 要确认什么 | 在哪里看 | 单靠它还看不见什么 |
| --- | --- | --- |
| 同一条助手消息中的两次调用，是否各收到自己的结果 | 离线回放。从命令入口执行，在第二次模型 HTTP 请求中逐项核对 | 固定响应无法说明真实模型会主动查目录 |
| 真实模型是否自主调用、工具实际读取、结果送回并被引用 | 真实联调。在同一次任务里核对生成、执行、发出的请求和最后的结论 | 测试直接调用运行时，未经过命令的输出和进程退出 |
| 用户在终端实际收到了什么 | 单独执行 `go run ./cmd/repopilot ask`，核对标准输出、标准错误和退出结果 | 公开答复省去了调用过程，不能从它反推每次工具执行 |

<a name="replay"></a>

## 在哪里能抓到两条结果互换？

先看[一次临时故障实验](../../../PROGRESS.md#d03-replay-boundary-tests)。在 `0728b61` 上，测试用 `go test -overlay` 临时替换编译输入，在[结果写入历史之前](../../../../internal/runtime/native/tool_round.go#L109-L115)只交换两条 `tool` 消息的一个字段。原始助手调用和证据表都保留。

- 只换 `ToolCallID`。[交付测试](../../../../internal/runtime/native/delivery_test.go#L69)通过，[历史测试](../../../../internal/runtime/native/loop_test.go#L95)失败。两项都查根目录，都拿到 E1，第一条结果却带着第二项的调用编号。
- 只换 `Content`。同一组交付测试仍然通过。[工具轮次测试](../../../../internal/runtime/native/tool_round_test.go#L99)让第二项缺少参数，第一项本应收到 `OK`，却收到了 `BAD_ARGS`。

这和批量 RPC 的响应类似。订单号集合正确，总金额也没变，仍可能把两个人的订单明细发反。还要留意下一层编码。即使 Go 切片内配对正确，[转成 SDK 消息](../../../../internal/model/message.go#L123)时也可能写错编号。于是 [TestAskReplay](../../../../cmd/repopilot/ask_replay_test.go#L22-L94) 把最后一次配对检查放在 SDK 编码之后，读取准备交给模型的 HTTP 请求。

回放从 `runCLI` 读取正式的 [repos.lock](../../../../repos.lock#L5-L14)，使用实际的运行时、模型适配器和目录工具。[interceptAsk](../../../../cmd/repopilot/ask_test.go#L52-L73) 在串行测试中临时替换 `http.DefaultTransport`，两个客户端都把请求交给内存里的模拟服务。模型的回复由测试写定，GitHub 的回复取自[提交](../../../../testdata/github/eino_commit.json)、[根树](../../../../testdata/github/eino_root_tree.json)和 [compose 子树](../../../../testdata/github/eino_compose_tree.json)的目录元数据。没有源码正文。测试检查方法、地址、认证、截止时间、顺序和总数。样本缺失时直接失败，所有请求都留在本地。

第一次 POST 只有 `system、user` 两条消息。模拟模型在同一条 `assistant` 里说“我会核对目录清单。”并发起两次 `list_tree`。下面用两组不同的参数刻意制造差别，每一行都从空缓存开始。

| 助手提出的调用，按原顺序 | 两次 POST 之间的匿名 GET | 第二次 POST 中必须出现的结果 |
| --- | --- | --- |
| `call_001` 查 `.`，`call_002` 查 `compose` | 3 次。读取提交、根树、子树 | `call_001 → E1`，含 `compose/` 的六项根目录清单。`call_002 → E2`，含 `tool_node.go` 的 58 项子目录清单 |
| `call_002` 查 `.`，`call_001` 也查 `.` | 2 次。读取提交和根树，第二项命中缓存 | 先 `call_002 → E1`，再 `call_001 → E1`，每条都含完整的六项清单 |

第一组特意让两份正文不同，调换正文就能发现。第二组故意倒着给编号，哪怕两份正文完全相同，按编号排序也会露出问题。[目录缓存](../../../../internal/source/github/tree_cache.go#L22-L38)省下了 GET，两次工具执行仍各占一次额度。根树原有 25 项，按授权可见的六项是 `README.md`、`adk/`、`components/`、`compose/`、`flow/`、`schema/`。测试把这六项独立列出，避免用同一套过滤代码同时生成实际值和预期值。

两组第二次 POST 都有五条消息。下面按第一组写出[请求检查](../../../../cmd/repopilot/ask_test.go#L188-L241)关心的内容。为便于阅读，只摘出清单中各一项。

```text
system      模型剩余 5 次，工具剩余 10 次。首次请求分别为 6 和 12
user        查询根目录并列出 compose 所在路径
assistant   我会核对目录清单。
            call_001  list_tree  {"path":"."}
            call_002  list_tree  {"path": "compose"}
tool        call_001  OK  E1  .        含 compose/
tool        call_002  OK  E2  compose  含 tool_node.go
```

`call_002` 的参数字符串在冒号后有一个空格。重建 JSON 可能删掉它，工具能照常执行，原始助手消息却变了。测试逐项核对原始参数字符串，再把 `tool.content` 解成 JSON 比对状态、证据和完整清单。最后两组的[命令答复](../../../../cmd/repopilot/ask_replay_test.go#L95-L116)都只展示 E1。根目录直接证明 `compose/` 存在，用户没问子目录里有哪些文件。

[回放建成后的 11 组临时故障](../../../PROGRESS.md#d03-ask-replay)都被发现了。九组改在历史写入前，包括少填、多填、排序、改空白和少扣额度。一组在 SDK 转换时把两个编号写成同一个值。最后一组禁用目录缓存，原本该取子树时又读了根树，被请求地址检查发现。见 [D03-P30](../../../PROGRESS.md#d03-p30) 和 [ADR-042](../../../DECISIONS.md#adr-042)。

<a name="observer"></a>

## 真实模型自己决定怎么查，预期值从哪里来？

回放可以预先写下 `call_001` 和 `E1`。真实模型可能先查别处，也可能用完全不同的编号。要确认下一次请求里的结果属于谁，需要把模型提出的调用和工具实际返回的清单分别记下来。

Eino `2a53e467` 的 [WithMessageFuture](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/option.go#L151-L162) 可以通过回调取得模型结束消息，也能把工具输出、调用编号和工具名组成 `schema.ToolMessage` 交给观察者。这能看到应用中的消息。再看仅作开发参考的 eino-ext `03db0f5c`，[Client.Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L792) 先构造请求并触发开始回调，再调用客户端，解析响应后触发结束回调。两处回调之间还有客户端编码和传输。要核实编码后的请求，可以再向下观察一层。

RepoPilot 在[测试装配](../../../../cmd/repopilot/ask_live_test.go#L49-L85)中沿用 `prepareAsk`、`NewChatModel` 和 `registerAskTools`。`native.NewRuntime(proof, proof)` 两个参数指向同一个 `askProof`。它既能把模型请求交给真实适配器，又能把工具查找交给正式注册表。记录只属于这一次 `Run`，生产接口无需增加日志参数。

| 观察位置 | 当时能确定什么 | 排除哪类误判 |
| --- | --- | --- |
| [Generate](../../../../cmd/repopilot/ask_live_test.go#L127-L154) | 每次成功生成对应一次 POST。发起调用的那次请求允许 `auto`，响应中有 `list_tree` 和非空编号，保存助手正文、编号和实参 | 强制调用，或模型只写了一句“我查过了” |
| [Lookup 和 Execute](../../../../cmd/repopilot/ask_live_test.go#L161-L192) | 按原序给每一项绑定独立记录。进入执行时核对仓库、提交和实参，计入每次尝试，复制最后一次返回的证据切片 | 批量预检只查到工具却没执行，或运行时修改了用来对照的切片 |
| [RoundTrip](../../../../cmd/repopilot/ask_live_test.go#L236-L269) | 匿名 GitHub 请求先成功取得指定提交，再取得对应根树。转发模型请求前，通过 `GetBody` 读取独立副本 | 两次 GET 其实查了同一地址，或检查请求时把原正文读空 |
| [checkHistory 和 matchesResult](../../../../cmd/repopilot/ask_live_test.go#L276-L371) | 逐轮匹配原助手消息及每项结果，核对调用编号、状态、截断标记、证据内容和稳定的证据编号 | 少一项、多一项、同号换正文，或后续重发时改了证据编号 |
| [confirmsCompose](../../../../cmd/repopilot/ask_live_test.go#L378-L403) | 至少两次 POST。成功回填的根目录清单有完整一行 `compose/`，目标结论引用其实际编号，公开定位的仓库、提交、路径一致，结果为 `answered / complete` | 猜中路径、引用另一版本的同号证据，或只回答了同样存在的 `flow/` |

**工具调用数、执行尝试数和 GET 次数可以各不相同。** 一项超时重试会增加尝试数，重复查根目录又可能完全不增加 GET。一次[固定响应对照](../../../../cmd/repopilot/ask_proof_test.go#L16-L51)中，模型生成四次，两轮共发起三项调用，工具执行三次，GitHub 只需两次 GET。三项都用同一份证据。最后一次生成修正格式，历史里的旧调用没有变成新执行。

观察器自己也漏过一种错误。设两次原始调用都叫 `A`，两条结果也都叫 `A`。按位置逐对比，两个位置都能通过。[同轮和跨轮重号反例](../../../../cmd/repopilot/ask_proof_test.go#L151-L177)绕过生产预检，直接构造观察记录和请求，才暴露了问题。现在每次 POST 都从空集合开始扫描这份完整历史，一份历史里两个不同调用不能重号。下一次 POST 重发同一段历史仍合法。这项补强发生在全量联调之后，只用离线反例复测。[生产运行时的任务级查重](../../../../internal/runtime/native/call_ids.go#L53)原本就有。

### 要核对原值，为什么日志里没有原值？

WeKnora `3d8a8142` 的 [buildToolSpanInput](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L83-L104) 在敏感分支保留调用编号和参数键名，省去参数值。RepoPilot 的验收只需要定位到第几轮第几项，连模型生成的调用编号都留在内存中。输出只选取运行编号、次数、[路径类别和已知状态](../../../../cmd/repopilot/ask_live_test.go#L199-L230)等信息。没有请求副本，或者 GitHub 请求意外带有认证头，[检查会阻止转发](../../../../cmd/repopilot/ask_proof_test.go#L102-L146)。

这套做法有边界。它能核对送出的请求和随后返回的结果，不能看见模型内部如何权衡证据。联调只核对工具结果中的关键字段，摘要和重试标志等完整字段由回放覆盖。两种测试都依赖目前两个客户端共用默认传输层，测试结束时恢复原值。将来并行运行测试或更换客户端时，应改用彼此隔离的传输层，重新检查离线用例没有外发请求并做竞态测试。见 [D03-P31](../../../PROGRESS.md#d03-p31) 和 [ADR-043](../../../DECISIONS.md#adr-043)。

<a name="live"></a>

## 根目录已经读到了，为什么有一次连第二次 POST 都没有？

提示词 v3 第一次联调得到 `failed / forbidden`。只有一次模型请求、两次工具执行、两次成功 GET。总数只能告诉我们整轮没有送回。加上每项的路径类别和状态之后再跑一次，才看见第 1 项根目录 `OK`，第 2 项尾随斜杠 `FORBIDDEN`。**第一次失败的具体原因仍未知，复测也没有记录第二项的目录名。**

下图第一行从 v3 复测开始。每行都是一次独立任务。先沿横线数模型请求，再读每个点里的消息条数，最后对照右侧的工具执行和成功 GET 次数。

![v3 复测在第二项被拒绝，v4 专项生成三次且只查一次目录，v4 全量联调中的同题生成两次](assets/live.png)

[图源](assets/live.svg) · [分次实测记录](../../../PROGRESS.md#d03-live-results) · [生成循环与格式修正](../../../../internal/runtime/native/loop.go#L62-L93)

为什么一个斜杠就能中断整轮？在 [allow](../../../../repos.lock#L5-L14) 和根目录清单里，`compose/` 的斜杠表示目录。在 `list_tree` 的实参里，末尾斜杠会产生一个空路径段。要找它在哪里，查父目录 `{"path":"."}` 就够了。要看它里面有什么，才查 `{"path":"compose"}`。

[合成回放](../../../../cmd/repopilot/ask_replay_test.go#L160-L184)特意选用 `.` 和 `compose/` 做两项实参。第二项能解码，[原始路径检查](../../../../internal/tools/list_tree_access.go#L95-L97)却不能通过，[工具返回 FORBIDDEN](../../../../internal/tools/list_tree.go#L105-L108)。它没有进入 `BAD_ARGS` 的修正流程。[循环终止整轮](../../../../internal/runtime/native/tool_round.go#L68-L72)，没有读子树，也没有单独送出第一项。提示词调整前后都只有一次 POST、两次 GET，退出 5，零结论、零定位。这是对同类错误的复现，不能用样本还原真实参数。

v4 在[固定规则](../../../../internal/runtime/native/prompt.go#L14-L18)里区分展示名和实参，在[允许工具的轮次](../../../../internal/runtime/native/prompt.go#L72-L75)建议只问位置时先查父目录。`auto` 和同轮多项调用都保留，权限检查照旧。若直接清理路径，`a/../b` 之类的跳转也可能被悄悄改写。今后若要接受更多写法，应先明确允许的语法，再回归绝对路径、跳转、空段与越权。见 [D03-P32](../../../PROGRESS.md#d03-p32)。

- **v4 专项联调**有三次 POST，消息数为 2 → 4 → 4。只执行过一次目录工具。根据每次成功生成对应一次 POST 和循环分支，可以推断第二次生成的候选需要修正格式。第三次保留原来的四条消息角色，更新系统要求并禁止调用工具。没有留存错误候选，具体格式问题未知。
- **v4 全量联调中的同题**有两次 POST，消息数为 2 → 4。第二次已经能引用回填的根目录证据，无需重写。两次成功都读取了指定提交及根树 `0c8042133737f262f8c767372f5fd8267456ab98`。最终定位写的是提交 SHA。
- **另跑的实际 CLI** 正常退出，得到 `answered / complete`、一条结论、一份根目录定位、零缺口。结论为“存在路径「compose/」”，定位中的提交和命令一致，标准错误与 JSON 的运行编号一致。这次没有采集请求和执行次数。

这些结果不能推算成功率。后来[改问根目录有哪些内容](../../../PROGRESS.md#d03-visible-root)也出现过 `forbidden`。单独查询目录成功，原命令却没有记录具体拒绝位置。[数据源拒绝](../../../../internal/source/github/tree.go#L266)也能产生相同结果。仅凭空证据，既不能推断从未读到根目录，也不能沿用上次复测的解释。

<a name="repeat"></a>

## 如何分别复现三种验收？

在 RepoPilot 仓库根目录使用 Go 1.27.x。先确保本地已有依赖。第一组只运行固定回放和观察器反例，无需配置真实模型。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -v \
  -run '^TestAsk(Replay|Proof)' ./cmd/repopilot
```

要联网时，按[首次配置](../../../../README.md#usage)准备支持工具调用的模型。在 zsh 或 Bash 中只加载自己维护、可信且符合 shell 语法的 `.env`。`source` 会执行文件里的语句。以下检查不请求模型。

```sh
source ./.env &&
  export RP_CHAT_BASE_URL RP_CHAT_MODEL RP_CHAT_KEY &&
  make doctor
```

[chatConfigFromEnv](../../../../cmd/repopilot/config.go#L11) 读取进程环境。`make doctor` 只检查三项配置非空。新终端不会继承另一个终端临时导出的变量。[一次新终端排查](../../../PROGRESS.md#d03-ask-env)中，命令在装配模型之前就以 2 退出，工具还没有机会执行。

下面两条命令各发起一次独立任务，可能产生模型费用。问题和回填的目录资料会发给所配置的模型服务，目录查询匿名访问 GitHub。先在同一终端运行[真实专项](../../../../cmd/repopilot/ask_live_test.go#L29-L40)。

```sh
RP_LIVE=1 go test -count=1 -v -run '^TestAskLive$' ./cmd/repopilot
```

检查 `TestAskLive` 本身显示 `PASS`。没有显式开关或缺少配置会显示 `SKIP`，即使包级测试成功也没有完成联调。若另跑 `RP_LIVE=1 go test -count=1 -v ./...`，还会再次触发该测试及 D02 的真实 GitHub 验收。

最后使用[指定命令](../../../../README.md#ask-cli)检查用户能看到的答复。这条命令无需测试开关。

```sh
go run ./cmd/repopilot ask \
  --repo cloudwego/eino \
  --ref 2a53e467b071335fc9010f829f7a9aae76743668 \
  "查询根目录并列出 compose 所在路径"
```

沿着 `claims[].evidence_ids` 找到同一编号的 `tree` 定位。核对结论中的 `compose/`、定位中的 `.`、仓库和完整提交，再核对两个输出流中的运行编号。脚本需要直接读取程序退出码时，可先用 `go build -o ./bin/repopilot ./cmd/repopilot` 构建，再用相同参数运行二进制文件。

<a name="predict"></a>

## 纸上推演 · 只知道次数，能判定通过吗？

两次模型 POST、两次工具执行、两次成功 GET。最终回答正确，只引用 E1。有人据此判断“两项都查根目录，缓存命中，结果严格配对”。哪些信息还缺？怎样用一组样本发现错误排序，再用另一组样本发现正文互换？

<details>
<summary>展开核对两类反例</summary>

先看两次调用各自的实参和返回状态。首项查根目录成功，第二项参数有误，也可能没有新增 GET。还要核对实际请求地址和顺序，确认取得的确实是指定提交和根树。

同参样本先发 `call_002`，再发 `call_001`。核对下一次 POST 中的助手原顺序和每条结果的调用编号，可以发现按编号重排。两份正文完全相同，互换后没有可观察的差异。再用根目录和子目录各查一次的样本，分别核对 E1 的六项与 E2 的 58 项，就能发现只交换正文的错误。两组的最终结论仍然可以只引用 E1。

</details>

[上一节 · 从候选到交付](05-answer.md) · [章导读](README.md) · [下一节 · 三种参考实现](07-reference.md)
