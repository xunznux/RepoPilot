# D03 对话图册 · 01 · 从提问到工具回填

[返回 D03 图册](../diagrams.md) · 下一组 [02 · 循环判断与模型回复](02-reply.md)

从一次根目录查询出发，看第二次请求怎样带上第一轮的调用和返回值。

**对照开发记录中的流程**　[原请求和工具结果如何配对](../../../../PROGRESS.md#d03-answer-pairing)

<a name="d03-01-start"></a>

## 本组 30 张图

| 图号与内容 | 类型 |
| --- | --- |
| [T001 · D02 收尾后从哪里开出 D03 分支](#d03-t001) | 阶段记录 |
| [T002 · 目录请求怎样到达 GitHub](#d03-t002) | 原理 |
| [T003 · Eino 根目录可见的六个条目](#d03-t003) | 实测 |
| [T004 · 模型发出调用后还缺哪一步](#d03-t004) | 原理 |
| [M01 · 一次提问怎样进入 ReAct 循环](#d03-m01) | 推演 |
| [T005 · D03 开工时的职责划分](#d03-t005) | 阶段记录 |
| [T006 · 库存查询结束后谁继续执行](#d03-t006) | 案例 |
| [T007 · 一次模型请求在哪里结束](#d03-t007) | 原理 |
| [M02 · 工具已经返回，模型看见了吗](#d03-m02) | 原理 |
| [T008 · Eino 的工具节点怎样回到模型](#d03-t008) | 原理 |
| [T009 · eino-ext 如何完成一次模型通信](#d03-t009) | 原理 |
| [T010 · WeKnora 在哪一步接收工具结果](#d03-t010) | 原理 |
| [T011 · 第一次请求需要哪些消息](#d03-t011) | 推演 |
| [T012 · 谁发起了根目录查询](#d03-t012) | 推演 |
| [T013 · 工具查到的目录证据长什么样](#d03-t013) | 推演 |
| [T014 · 第二次请求如何填满四个位置](#d03-t014) | 推演 |
| [T015 · 谁应当说出目录查询结果](#d03-t015) | 案例 |
| [T016 · 首次生成前如何组装两条消息](#d03-t016) | 案例 |
| [T017 · 助手有正文时还能请求工具吗](#d03-t017) | 案例 |
| [T018 · 第二次请求中的两处同号字段](#d03-t018) | 案例 |
| [T019 · 工具结果怎样取得原调用编号](#d03-t019) | 原理 |
| [T020 · 助手消息误带工具结果编号](#d03-t020) | 反例 |
| [T021 · 两轮工具历史应在哪处分组](#d03-t021) | 原理 |
| [T022 · 从工具结果开始裁剪会丢失什么](#d03-t022) | 反例 |
| [T023 · 保留原请求后怎样还原查询](#d03-t023) | 案例 |
| [T024 · 只回传工具结果会缺少什么](#d03-t024) | 反例 |
| [T025 · 同轮两次目录查询如何区分](#d03-t025) | 案例 |
| [T026 · 两份目录结果如何找回各自的请求](#d03-t026) | 案例 |
| [T027 · 用待处理请求表理解调用配对](#d03-t027) | 原理 |
| [T028 · 一次工具调用怎样进入下轮输入](#d03-t028) | 原理 |

<a name="d03-t001"></a>

### T001 · D02 收尾后从哪里开出 D03 分支

**阶段记录**　图中是开工时的分支建议，八处审稿意见后来已处理，D03 从合并后的主线 ad8b1a3 开出。

![T001 D02 收尾后从哪里开出 D03 分支](../assets/dialogue/01-start/T001.png)

[PNG 原图](../assets/dialogue/01-start/T001.png) · [对应记录](../../../../PROGRESS.md#d02-report-final) · [本组目录](#d03-01-start)

<details>
<summary>展开 T001 文字图源</summary>

```text
feat/d02-tool-registry
        │
        ├── 修订八处审稿意见
        ├── 独立复查图文、源码、链接和渲染
        ├── make verify
        ├── 经确认后提交
        └── 经确认后推送、合并
                    │
                    ▼
                  main
                    │
                    ├── 合并后复测
                    │
                    ▼
          feat/d03-react-loop
```

</details>

<a name="d03-t002"></a>

### T002 · 目录请求怎样到达 GitHub

**原理**　沿一次成功查询看注册表如何找到工具，工具核对参数和授权后才查缓存，未命中时再向 GitHub 取数。

![T002 目录请求怎样到达 GitHub](../assets/dialogue/01-start/T002.png)

[PNG 原图](../assets/dialogue/01-start/T002.png) · [对应记录](../../../../PROGRESS.md#d03-batch) · [本组目录](#d03-01-start)

<details>
<summary>展开 T002 文字图源</summary>

```text
list_tree
    ↓
Registry.Lookup
    ↓
ListTree.Execute
    ↓
参数校验
    ↓
Scope 权限检查
    ↓
目录树缓存
    ↓
GitHub API（缓存未命中时）
    ↓
过滤、排序、去重、截断
    ↓
ToolResult
```

</details>

<a name="d03-t003"></a>

### T003 · Eino 根目录可见的六个条目

**实测**　锁定提交的脱敏回放返回六个可见项，末尾斜杠标识目录，授权范围外的名称不会出现在清单中。

![T003 Eino 根目录可见的六个条目](../assets/dialogue/01-start/T003.png)

[PNG 原图](../assets/dialogue/01-start/T003.png) · [对应记录](../../../../PROGRESS.md#d02-replay) · [本组目录](#d03-01-start)

<details>
<summary>展开 T003 文字图源</summary>

```text
README.md
adk/
components/
compose/
flow/
schema/
```

</details>

<a name="d03-t004"></a>

### T004 · 模型发出调用后还缺哪一步

**原理**　D01 交出调用请求，D02 交出工具结果，D03 负责按原调用编号配对并把完整历史发给模型。

![T004 模型发出调用后还缺哪一步](../assets/dialogue/01-start/T004.png)

[PNG 原图](../assets/dialogue/01-start/T004.png) · [对应记录](../../../../PROGRESS.md#d03-qa) · [本组目录](#d03-01-start)

<details>
<summary>展开 T004 文字图源</summary>

```text
D01

用户问题 ──→ 模型 ──→ ToolCall


D02

工具名称和参数 ──→ Go 工具 ──→ ToolResult
```

</details>

<a name="d03-m01"></a>

### M01 · 一次提问怎样进入 ReAct 循环

**推演**　从 D01 的生成走到 D02 的执行，找出工具结果回到模型前缺少的一步。图中 ask 是当时的目标路线，命令尚未接通。

![M01 一次提问怎样进入 ReAct 循环](../assets/dialogue/01-start/M01-react.png)

[PNG 原图](../assets/dialogue/01-start/M01-react.png) · [Mermaid 源文件](../assets/dialogue/01-start/M01-react.mmd) · [对应记录](../../../../PROGRESS.md#d03-qa) · [本组目录](#d03-01-start)

<a name="d03-t005"></a>

### T005 · D03 开工时的职责划分

> **收尾核对**　本图保留绘图时的进度。ask 分发、装配、命令输出和同轮双调用回放现已验收。 [查看现行流程](../README.md#entry)

**阶段记录**　图中列的是初始开发范围，当时已实现原生运行入口，尚待验收命令装配和端到端回放。

![T005 D03 开工时的职责划分](../assets/dialogue/01-start/T005.png)

[PNG 原图](../assets/dialogue/01-start/T005.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-01-start)

<details>
<summary>展开 T005 文字图源</summary>

```text
cmd/repopilot/
    ask 命令与依赖装配

internal/runtime/native/
    唯一的原生 ReAct 循环

internal/core/
    优先复用已有契约

testdata/
    脱敏模型与工具回放

docs/
    项目进度、设计问答、原则与工程决策
```

</details>

<a name="d03-t006"></a>

### T006 · 库存查询结束后谁继续执行

**案例**　假设库存服务告知某款商品还剩十件，订单服务随后继续处理订单，同样的控制权交接也发生在工具返回时。

![T006 库存查询结束后谁继续执行](../assets/dialogue/01-start/T006.png)

[PNG 原图](../assets/dialogue/01-start/T006.png) · [对应记录](../../../../PROGRESS.md#d03-qa) · [本组目录](#d03-01-start)

<details>
<summary>展开 T006 文字图源</summary>

```text
订单服务                         库存服务
    │                               │
    │ ───── 查询商品库存 ──────────→ │
    │                               │
    │ ←──── 剩余库存 10 件 ───────── │
    │                               │
    │  获得 Go 返回值                │
    │  继续执行业务逻辑              │
    ▼
```

</details>

<a name="d03-t007"></a>

### T007 · 一次模型请求在哪里结束

**原理**　沿 D01 的非流式请求读到响应转换，Generate 返回助手消息后，是否执行工具由调用方判断。

![T007 一次模型请求在哪里结束](../assets/dialogue/01-start/T007.png)

[PNG 原图](../assets/dialogue/01-start/T007.png) · [对应记录](../../../../PROGRESS.md#d03-branch) · [本组目录](#d03-01-start)

<details>
<summary>展开 T007 文字图源</summary>

```text
Generate
    │
    ├── buildRequest
    │       └── toMessages
    │
    ├── completions.New
    │       └── HTTP 请求模型服务
    │
    └── fromResponse
            └── 返回 core.Message
```

</details>

<a name="d03-m02"></a>

### M02 · 工具已经返回，模型看见了吗

**原理**　沿 call_001 读到应用取得目录的时刻。下一次生成要把原始助手调用和带同号的工具消息一起发出。

![M02 工具已经返回，模型看见了吗](../assets/dialogue/01-start/M02-observation.png)

[PNG 原图](../assets/dialogue/01-start/M02-observation.png) · [Mermaid 源文件](../assets/dialogue/01-start/M02-observation.mmd) · [对应记录](../../../../PROGRESS.md#d03-qa) · [本组目录](#d03-01-start)

<a name="d03-t008"></a>

### T008 · Eino 的工具节点怎样回到模型

**原理**　图示 Eino 的常规路径，执行结果随图状态进入下一轮，配置工具直接返回时还可提前结束。

![T008 Eino 的工具节点怎样回到模型](../assets/dialogue/01-start/T008.png)

[PNG 原图](../assets/dialogue/01-start/T008.png) · [对应记录](../../../../PROGRESS.md#d03-loop) · [本组目录](#d03-01-start)

<details>
<summary>展开 T008 文字图源</summary>

```text
                ┌──────────────┐
                │  ChatModel   │
                └──────┬───────┘
                       │
                 是否需要工具
                  /         \
                是           否
                ↓             ↓
           ToolsNode         END
                │
                └────→ ChatModel
```

</details>

<a name="d03-t009"></a>

### T009 · eino-ext 如何完成一次模型通信

**原理**　沿 OpenAI 适配器看输入消息怎样组成请求，服务响应随后被转换成含正文、工具调用和结束原因的消息。

![T009 eino-ext 如何完成一次模型通信](../assets/dialogue/01-start/T009.png)

[PNG 原图](../assets/dialogue/01-start/T009.png) · [对应记录](../../../../PROGRESS.md#d03-reply-errors) · [本组目录](#d03-01-start)

<details>
<summary>展开 T009 文字图源</summary>

```text
ChatModel.Generate
        ↓
Client.Generate
        ↓
genRequest
        ↓
CreateChatCompletion
        ↓
buildGenerateResponse
```

</details>

<a name="d03-t010"></a>

### T010 · WeKnora 在哪一步接收工具结果

**原理**　图中四个英文词概括一次迭代的职责，普通工具分支执行后会把结果追加到消息历史。

![T010 WeKnora 在哪一步接收工具结果](../assets/dialogue/01-start/T010.png)

[PNG 原图](../assets/dialogue/01-start/T010.png) · [对应记录](../../../../PROGRESS.md#d03-reply-errors) · [本组目录](#d03-01-start)

<details>
<summary>展开 T010 文字图源</summary>

```text
executeLoop
    │
    └── runReActIteration
            │
            ├── Think      请求模型
            ├── Analyze    分析返回内容
            ├── Act        执行工具
            └── Observe    接收执行结果
```

</details>

<a name="d03-t011"></a>

### T011 · 第一次请求需要哪些消息

**推演**　假设本次提问要定位 compose 目录，模型先收到系统要求和用户问题，任务历史此时只存用户问题。

![T011 第一次请求需要哪些消息](../assets/dialogue/01-start/T011.png)

[PNG 原图](../assets/dialogue/01-start/T011.png) · [对应记录](../../../../PROGRESS.md#d03-prompt) · [本组目录](#d03-01-start)

<details>
<summary>展开 T011 文字图源</summary>

```text
messages
├── [0] system    你是只读的开源代码研究助手……
└── [1] user      查询 Eino 根目录并列出 compose 所在路径。
```

</details>

<a name="d03-t012"></a>

### T012 · 谁发起了根目录查询

**推演**　假设模型给出编号 call_001，函数名称选中目录工具，参数中的点号指定仓库根目录。

![T012 谁发起了根目录查询](../assets/dialogue/01-start/T012.png)

[PNG 原图](../assets/dialogue/01-start/T012.png) · [对应记录](../../../../PROGRESS.md#d03-call-ids) · [本组目录](#d03-01-start)

<details>
<summary>展开 T012 文字图源</summary>

```text
assistant
└── ToolCalls
    └── ID          call_001
        Name        list_tree
        Arguments   {"path":"."}
```

</details>

<a name="d03-t013"></a>

### T013 · 工具查到的目录证据长什么样

**推演**　图中缩写了提交号并简写清单，实际工具按行列出可见子项，运行时在回填时分配证据编号。

![T013 工具查到的目录证据长什么样](../assets/dialogue/01-start/T013.png)

[PNG 原图](../assets/dialogue/01-start/T013.png) · [对应记录](../../../../PROGRESS.md#d03-evidence) · [本组目录](#d03-01-start)

<details>
<summary>展开 T013 文字图源</summary>

```text
ToolResult
├── Code         OK
├── Truncated    false
└── Evidence
    ├── Kind     tree
    ├── Repo     cloudwego/eino
    ├── SHA      2a53e467…
    ├── Path     .
    └── Text     README.md、adk/、components/、
                 compose/、flow/、schema/
```

</details>

<a name="d03-t014"></a>

### T014 · 第二次请求如何填满四个位置

**推演**　假设根目录查询成功，依次填入系统指令、用户问题、携带调用的助手消息和引用原编号的工具结果。

![T014 第二次请求如何填满四个位置](../assets/dialogue/01-start/T014.png)

[PNG 原图](../assets/dialogue/01-start/T014.png) · [对应记录](../../../../PROGRESS.md#d03-qa) · [本组目录](#d03-01-start)

<details>
<summary>展开 T014 文字图源</summary>

```text
messages
├── [0] ...
├── [1] ...
├── [2] ...
└── [3] ...
```

</details>

<a name="d03-t015"></a>

### T015 · 谁应当说出目录查询结果

**案例**　角色对话示意调用与结果的归属，实际助手还须提交带证据编号的候选答案供应用核验。

![T015 谁应当说出目录查询结果](../assets/dialogue/01-start/T015.png)

[PNG 原图](../assets/dialogue/01-start/T015.png) · [对应记录](../../../../PROGRESS.md#d03-tool-message) · [本组目录](#d03-01-start)

<details>
<summary>展开 T015 文字图源</summary>

```text
用户：      帮我查一下 Eino 根目录有没有 compose。

助手：      我需要查询根目录。
            请求编号 call_001。

工具：      call_001 执行完成。
            查到了 README.md、adk/、compose/ 等目录项。

助手：      已确认 compose 位于仓库根目录下。
```

</details>

<a name="d03-t016"></a>

### T016 · 首次生成前如何组装两条消息

**案例**　应用把本轮系统指令放在用户问题之前，后续生成会根据剩余预算和工具策略重新组装该指令。

![T016 首次生成前如何组装两条消息](../assets/dialogue/01-start/T016.png)

[PNG 原图](../assets/dialogue/01-start/T016.png) · [对应记录](../../../../PROGRESS.md#d03-prompt) · [本组目录](#d03-01-start)

<details>
<summary>展开 T016 文字图源</summary>

```text
messages
├── [0] system
│       你是只读的开源代码研究助手……
│
└── [1] user
        查询 Eino 根目录并列出 compose 所在路径。
```

</details>

<a name="d03-t017"></a>

### T017 · 助手有正文时还能请求工具吗

**案例**　助手可以先说明要查根目录，再附上工具调用，应用还要检查结束原因与调用列表是否一致。

![T017 助手有正文时还能请求工具吗](../assets/dialogue/01-start/T017.png)

[PNG 原图](../assets/dialogue/01-start/T017.png) · [对应记录](../../../../PROGRESS.md#d03-branch) · [本组目录](#d03-01-start)

<details>
<summary>展开 T017 文字图源</summary>

```text
assistant
├── Content      "我先查询仓库根目录。"
└── ToolCalls
    └── [0]
        ├── ID          "call_001"
        └── Function
            ├── Name       "list_tree"
            └── Arguments  {"path":"."}
```

</details>

<a name="d03-t018"></a>

### T018 · 第二次请求中的两处同号字段

**案例**　沿箭头核对助手请求和工具消息中的 call_001，简写的结果正文在实际请求中还会携带证据编号。

![T018 第二次请求中的两处同号字段](../assets/dialogue/01-start/T018.png)

[PNG 原图](../assets/dialogue/01-start/T018.png) · [对应记录](../../../../PROGRESS.md#d03-answer-pairing) · [本组目录](#d03-01-start)

<details>
<summary>展开 T018 文字图源</summary>

```text
messages
│
├── [0] system
│       你是只读的开源代码研究助手……
│
├── [1] user
│       查询 Eino 根目录并列出 compose 所在路径。
│
├── [2] assistant
│       ├── Content     "我先查询仓库根目录。"
│       └── ToolCalls
│           └── [0]
│               ├── ID          "call_001" ──────┐
│               ├── Name        "list_tree"      │
│               └── Arguments   {"path":"."}     │
│                                               │
└── [3] tool                                    │
        ├── ToolCallID  "call_001" ◀─────────────┘
        └── Content
            ├── code        "OK"
            ├── truncated   false
            └── evidence
                └── README.md、adk/、components/、
                    compose/、flow/、schema/
```

</details>

<a name="d03-t019"></a>

### T019 · 工具结果怎样取得原调用编号

**原理**　运行时保留原调用编号，把工具结果编码为正文，再将编号写到工具消息外层供下一次请求配对。

![T019 工具结果怎样取得原调用编号](../assets/dialogue/01-start/T019.png)

[PNG 原图](../assets/dialogue/01-start/T019.png) · [对应记录](../../../../PROGRESS.md#d03-p08) · [本组目录](#d03-01-start)

<details>
<summary>展开 T019 文字图源</summary>

```text
模型返回的 ToolCall
        │
        ├── ID ──────────────────────┐
        │                            │
        └── Function                 │
                │                    │
                ▼                    │
           Tool.Execute              │
                │                    │
                ▼                    ▼
           ToolResult        原始 ToolCall.ID
                │                    │
                └─────────┬──────────┘
                          ▼
                     Message
                     ├── Role = tool
                     ├── ToolCallID
                     └── Content
```

</details>

<a name="d03-t020"></a>

### T020 · 助手消息误带工具结果编号

**反例**　反例把工具执行结果写成助手消息并填入结果编号，D01 转换请求时会拒绝这种角色与字段组合。

![T020 助手消息误带工具结果编号](../assets/dialogue/01-start/T020.png)

[PNG 原图](../assets/dialogue/01-start/T020.png) · [对应记录](../../../../PROGRESS.md#d03-qa) · [本组目录](#d03-01-start)

<details>
<summary>展开 T020 文字图源</summary>

```text
Role         = assistant
ToolCallID   = call_001
Content      = 工具执行结果
ToolCalls    = nil
```

</details>

<a name="d03-t021"></a>

### T021 · 两轮工具历史应在哪处分组

**原理**　图中每条助手调用都带着自己的工具结果，未来裁剪上下文时应整组处理，D03 仍保留完整历史。

![T021 两轮工具历史应在哪处分组](../assets/dialogue/01-start/T021.png)

[PNG 原图](../assets/dialogue/01-start/T021.png) · [对应记录](../../../../PROGRESS.md#d03-p02) · [本组目录](#d03-01-start)

<details>
<summary>展开 T021 文字图源</summary>

```text
[0] system
[1] user
[2] assistant   ToolCalls=[call_001]
[3] tool        ToolCallID=call_001
[4] assistant   ToolCalls=[call_002]
[5] tool        ToolCallID=call_002
```

</details>

<a name="d03-t022"></a>

### T022 · 从工具结果开始裁剪会丢失什么

**反例**　反例只保留末尾三条消息，第一条结果仍写着 call_001，发起该请求的助手消息却已被删除。

![T022 从工具结果开始裁剪会丢失什么](../assets/dialogue/01-start/T022.png)

[PNG 原图](../assets/dialogue/01-start/T022.png) · [对应记录](../../../../PROGRESS.md#d03-p02) · [本组目录](#d03-01-start)

<details>
<summary>展开 T022 文字图源</summary>

```text
[3] tool        ToolCallID=call_001
[4] assistant   ToolCalls=[call_002]
[5] tool        ToolCallID=call_002
```

</details>

<a name="d03-t023"></a>

### T023 · 保留原请求后怎样还原查询

**案例**　顺着 call_001 回查助手的函数名和路径参数，就能看出这条工具结果对应根目录查询。

![T023 保留原请求后怎样还原查询](../assets/dialogue/01-start/T023.png)

[PNG 原图](../assets/dialogue/01-start/T023.png) · [对应记录](../../../../PROGRESS.md#d03-p01) · [本组目录](#d03-01-start)

<details>
<summary>展开 T023 文字图源</summary>

```text
[0] system
[1] user
[2] assistant
    ToolCalls = [
        {
            ID: "call_001",
            Name: "list_tree",
            Arguments: {"path":"."}
        }
    ]
[3] tool
    ToolCallID = "call_001"
    Content = 工具执行结果
```

</details>

<a name="d03-t024"></a>

### T024 · 只回传工具结果会缺少什么

**反例**　反例删掉了原始助手请求，仅凭结果编号无法还原工具名和路径，单条消息转换也无法补齐这段历史。

![T024 只回传工具结果会缺少什么](../assets/dialogue/01-start/T024.png)

[PNG 原图](../assets/dialogue/01-start/T024.png) · [对应记录](../../../../PROGRESS.md#d03-p01) · [本组目录](#d03-01-start)

<details>
<summary>展开 T024 文字图源</summary>

```text
[0] system
[1] user
[2] tool
    ToolCallID = "call_001"
    Content = 工具执行结果
```

</details>

<a name="d03-t025"></a>

### T025 · 同轮两次目录查询如何区分

**案例**　假设同一条助手消息分别请求 compose 与 schema，两个调用编号分别标记各自的目录参数。

![T025 同轮两次目录查询如何区分](../assets/dialogue/01-start/T025.png)

[PNG 原图](../assets/dialogue/01-start/T025.png) · [对应记录](../../../../PROGRESS.md#d03-call-ids) · [本组目录](#d03-01-start)

<details>
<summary>展开 T025 文字图源</summary>

```text
assistant
└── ToolCalls
    ├── call_001
    │   ├── Name: list_tree
    │   └── Arguments: {"path":"compose"}
    │
    └── call_002
        ├── Name: list_tree
        └── Arguments: {"path":"schema"}
```

</details>

<a name="d03-t026"></a>

### T026 · 两份目录结果如何找回各自的请求

**案例**　按原编号把两份示意清单连回各自的目录参数，实际工具正文还包含执行状态和结构化证据。

![T026 两份目录结果如何找回各自的请求](../assets/dialogue/01-start/T026.png)

[PNG 原图](../assets/dialogue/01-start/T026.png) · [对应记录](../../../../PROGRESS.md#d03-tool-message) · [本组目录](#d03-01-start)

<details>
<summary>展开 T026 文字图源</summary>

```text
tool
├── ToolCallID: call_001
└── Content: ["tool_node.go", "graph.go", ...]

tool
├── ToolCallID: call_002
└── Content: ["message.go", "tool.go", ...]
```

</details>

<a name="d03-t027"></a>

### T027 · 用待处理请求表理解调用配对

**原理**　图中借用 RPC 请求表解释编号的用途，RepoPilot 在助手消息中保留原始调用，查重集合只存编号。

![T027 用待处理请求表理解调用配对](../assets/dialogue/01-start/T027.png)

[PNG 原图](../assets/dialogue/01-start/T027.png) · [对应记录](../../../../PROGRESS.md#d03-p01) · [本组目录](#d03-01-start)

<details>
<summary>展开 T027 文字图源</summary>

```text
pendingRequests

┌────────────┬──────────────────────────┐
│ RequestID  │ 原始请求                  │
├────────────┼──────────────────────────┤
│ call_001   │ list_tree("compose")     │
│ call_002   │ list_tree("schema")      │
└────────────┴──────────────────────────┘
```

</details>

<a name="d03-t028"></a>

### T028 · 一次工具调用怎样进入下轮输入

> **收尾核对**　system 只在发送前临时拼入。原始 assistant 与全部结果在整轮可用后才进入任务历史。 [查看现行流程](../02-messages.md#history)

**原理**　图中逐步展开请求内容，当前实现先暂存助手调用和结果，整轮完成才一起追加到任务历史。

![T028 一次工具调用怎样进入下轮输入](../assets/dialogue/01-start/T028.png)

[PNG 原图](../assets/dialogue/01-start/T028.png) · [对应记录](../../../../PROGRESS.md#d03-state-timing) · [本组目录](#d03-01-start)

<details>
<summary>展开 T028 文字图源</summary>

```text
初始历史
[system, user]

保存模型调用请求
[system, user, assistant]

加入工具执行结果
[system, user, assistant, tool]

再次请求模型
                 ↓
             新的 assistant
```

</details>

---

[返回 D03 图册](../diagrams.md) · 下一组 [02 · 循环判断与模型回复](02-reply.md)
