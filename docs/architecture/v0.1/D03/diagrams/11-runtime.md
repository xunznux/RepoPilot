# D03 对话图册 · 11 · 入口授权与任务隔离

上一组 [10 · 格式修正、停止与交付](10-delivery.md) · [返回 D03 图册](../diagrams.md)

沿输入授权和 Runtime.Run 追到一次任务的私有状态，对照两个任务重叠运行和一次查询从装配到交付的离线实验。沿 [M50](#d03-m50) 看命令怎样报告运行结果，再从 [T184](#d03-t184) 进入双调用回放，检查第二次模型请求里的两条结果。

**对照开发记录中的流程**　[命令输入与授权](../../../../PROGRESS.md#d03-ask-scope) · [共享依赖与任务状态](../../../../PROGRESS.md#d03-dialogue-runtime) · [双调用回放设计](../../../../PROGRESS.md#d03-replay-boundary)

<a name="d03-11-runtime"></a>

## 本组 22 张图

| 图号与内容 | 类型 |
| --- | --- |
| [M41 · 仓库名和提交号为何必须一起匹配](#d03-m41) | 原理 |
| [M42 · 工具服务两仓，任务能访问几仓](#d03-m42) | 案例 |
| [M43 · 常驻服务能复用哪些对象](#d03-m43) | 推演 |
| [M44 · 在本地拒绝哪些 ask 输入](#d03-m44) | 阶段记录 |
| [T176 · 收窄本次授权会改动锁记录吗](#d03-t176) | 原理 |
| [T177 · 命令包如何进入原生循环](#d03-t177) | 阶段记录 |
| [T178 · 任务用完工具额度会影响下次提问吗](#d03-t178) | 案例 |
| [T179 · 同一工具服务两仓怎样分配权限](#d03-t179) | 推演 |
| [M45 · 从 CLI 到任务状态的设计边界](#d03-m45) | 推演 |
| [M46 · 同一个运行时能否隔离两份余额](#d03-m46) | 原理 |
| [M47 · 公共契约与原生运行时如何连接](#d03-m47) | 阶段记录 |
| [T180 · 三个运行方法各自负责什么](#d03-t180) | 原理 |
| [M48 · A 用完工具额度，B 还能查吗](#d03-m48) | 实测 |
| [T181 · 接通命令还需怎样装配依赖](#d03-t181) | 推演 |
| [M49 · 从装配到查证，四次请求分别做了什么](#d03-m49) | 实测 |
| [T182 · 命令结果、诊断和退出码分别交给谁](#d03-t182) | 推演 |
| [T183 · 怎样把任务答复写成公开 JSON](#d03-t183) | 阶段记录 |
| [M50 · ask 怎样写出答复并决定退出码](#d03-m50) | 阶段记录 |
| [T184 · 双调用回放在哪一层模拟 HTTP](#d03-t184) | 推演 |
| [T185 · 交换结果 ID 后谁拿错了清单](#d03-t185) | 反例 |
| [T186 · 四条任务历史怎样变成五条消息](#d03-t186) | 案例 |
| [T187 · 编号集合相同还要逐项核对什么](#d03-t187) | 原理 |

<a name="d03-m41"></a>

### M41 · 仓库名和提交号为何必须一起匹配

**原理**　两项必须同时属于一条锁记录。匹配后用清单中的仓库、提交和权限构建本次范围。

![M41 仓库名和提交号为何必须一起匹配](../assets/dialogue/11-runtime/M41-lock.png)

[PNG 原图](../assets/dialogue/11-runtime/M41-lock.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M41-lock.mmd) · [对应记录](../../../../PROGRESS.md#d03-ask-scope) · [本组目录](#d03-11-runtime)

<a name="d03-m42"></a>

### M42 · 工具服务两仓，任务能访问几仓

**案例**　工具上限可覆盖两仓，当前调用只给一个仓库。实际读取还要验证提交与路径。

![M42 工具服务两仓，任务能访问几仓](../assets/dialogue/11-runtime/M42-ceiling.png)

[PNG 原图](../assets/dialogue/11-runtime/M42-ceiling.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M42-ceiling.mmd) · [对应记录](../../../../PROGRESS.md#d03-ask-scope) · [本组目录](#d03-11-runtime)

<a name="d03-m43"></a>

### M43 · 常驻服务能复用哪些对象

**推演**　这是常驻服务的推演。只读注册表和可安全复用的依赖可以共享，消息、编号、证据及授权分别属于各自任务。

![M43 常驻服务能复用哪些对象](../assets/dialogue/11-runtime/M43-service.png)

[PNG 原图](../assets/dialogue/11-runtime/M43-service.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M43-service.mmd) · [重排版 SVG](../assets/dialogue/11-runtime/M43-service.svg) · [对应记录](../../../../PROGRESS.md#d03-ask-scope-exercise) · [本组目录](#d03-11-runtime)

<a name="d03-m44"></a>

### M44 · 在本地拒绝哪些 ask 输入

> **收尾核对**　本图保留绘图时的进度。ask 分发、装配、命令输出和同轮双调用回放现已验收。 [查看现行流程](../README.md#entry)

**阶段记录**　实线到 askInput 为止。虚线表示待接通的命令装配，运行时本身后来已经能独立调用。

![M44 在本地拒绝哪些 ask 输入](../assets/dialogue/11-runtime/M44-prepare.png)

[PNG 原图](../assets/dialogue/11-runtime/M44-prepare.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M44-prepare.mmd) · [对应记录](../../../../PROGRESS.md#d03-ask-scope) · [本组目录](#d03-11-runtime)

<a name="d03-t176"></a>

### T176 · 收窄本次授权会改动锁记录吗

**原理**　直接赋值会共享底层数组，准备输入时分别复制读取与入库规则，任务修改路径不会改写授权上限。

![T176 收窄本次授权会改动锁记录吗](../assets/dialogue/11-runtime/T176.png)

[PNG 原图](../assets/dialogue/11-runtime/T176.png) · [对应记录](../../../../PROGRESS.md#d03-ask-scope) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T176 文字图源</summary>

```text
直接赋值

locked.Allow   ────┐
                   ├──→ 同一个底层数组
taskRepo.Allow ────┘


使用 slices.Clone

locked.Allow   ───────→ 原始授权数组

taskRepo.Allow ───────→ 本次任务授权数组
```

</details>

<a name="d03-t177"></a>

### T177 · 命令包如何进入原生循环

> **收尾核对**　保留旧入口名。当前调用链为 Runtime.Run → runAndBuildAnswer → runLoop，命令层也已接通。 [查看现行流程](../README.md#architecture)

**阶段记录**　图中待定入口后来实现为 Runtime.Run。绘图时命令包已能准备问题与授权，尚未接通 ask 命令。

![T177 命令包如何进入原生循环](../assets/dialogue/11-runtime/T177.png)

[PNG 原图](../assets/dialogue/11-runtime/T177.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T177 文字图源</summary>

```text
cmd/repopilot
    │
    ├── 已取得 question
    ├── 已取得 scope
    ├── 后续装配 Model
    ├── 后续装配 Registry
    │
    ▼
    ？？？
    │
    ▼
internal/runtime/native
    │
    ├── taskState
    ├── run
    └── runLoop
```

</details>

<a name="d03-t178"></a>

### T178 · 任务用完工具额度会影响下次提问吗

**案例**　图中余额是假设值，运行时每次都为新提问分配六次模型请求和十二次工具执行。

![T178 任务用完工具额度会影响下次提问吗](../assets/dialogue/11-runtime/T178.png)

[PNG 原图](../assets/dialogue/11-runtime/T178.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T178 文字图源</summary>

```text
任务 A    剩余模型次数 2    剩余工具次数 0
任务 B    剩余模型次数 6    剩余工具次数 12
```

</details>

<a name="d03-t179"></a>

### T179 · 同一工具服务两仓怎样分配权限

**推演**　假设工具上限包含两个仓库，每次提问只绑定选中的单仓范围，执行前仍须检查提交和路径。

![T179 同一工具服务两仓怎样分配权限](../assets/dialogue/11-runtime/T179.png)

[PNG 原图](../assets/dialogue/11-runtime/T179.png) · [对应记录](../../../../PROGRESS.md#d03-ask-scope) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T179 文字图源</summary>

```text
工具授权上限
├── Eino
└── WeKnora

任务 A 的 Scope
└── Eino

任务 B 的 Scope
└── WeKnora
```

</details>

<a name="d03-m45"></a>

### M45 · 从 CLI 到任务状态的设计边界

> **收尾核对**　保留旧入口名。当前调用链为 Runtime.Run → runAndBuildAnswer → runLoop，命令层也已接通。 [查看现行流程](../README.md#architecture)

**推演**　图中按职责展示输入。当前 NewRuntime 接收模型和注册表，再取出声明与查找方法。CLI 分发待接入。

![M45 从 CLI 到任务状态的设计边界](../assets/dialogue/11-runtime/M45-entry.png)

[PNG 原图](../assets/dialogue/11-runtime/M45-entry.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M45-entry.mmd) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<a name="d03-m46"></a>

### M46 · 同一个运行时能否隔离两份余额

> **收尾核对**　A、B 要按同一时点比较。各自第二次生成前，A 余 5/0，B 余 5/11。图中 B 的 12 是启动值。 [查看现行流程](../README.md#layers)

**原理**　两份任务都可使用 call_001。B 的 12 是执行前额度，成功执行一次后剩 11。实际保存的注册表能力为声明与查找方法。

![M46 同一个运行时能否隔离两份余额](../assets/dialogue/11-runtime/M46-isolation.png)

[PNG 原图](../assets/dialogue/11-runtime/M46-isolation.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M46-isolation.mmd) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<a name="d03-m47"></a>

### M47 · 公共契约与原生运行时如何连接

> **收尾核对**　保留旧入口名。当前调用链为 Runtime.Run → runAndBuildAnswer → runLoop，命令层也已接通。 [查看现行流程](../README.md#architecture)

**阶段记录**　沿 Runtime.Run 进入唯一循环，再分别追踪生成与查表。虚线明确标出尚未接入的命令及接口实现关系。

![M47 公共契约与原生运行时如何连接](../assets/dialogue/11-runtime/M47-architecture.png)

[PNG 原图](../assets/dialogue/11-runtime/M47-architecture.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M47-architecture.mmd) · [重排版 SVG](../assets/dialogue/11-runtime/M47-architecture.svg) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<a name="d03-t180"></a>

### T180 · 三个运行方法各自负责什么

> **收尾核对**　保留旧入口名。当前调用链为 Runtime.Run → runAndBuildAnswer → runLoop，命令层也已接通。 [查看现行流程](../README.md#architecture)

**原理**　沿一次查询看 Runtime.Run 建立任务状态，run 确定编号并组装答复，runLoop 驱动查证和核验。

![T180 三个运行方法各自负责什么](../assets/dialogue/11-runtime/T180.png)

[PNG 原图](../assets/dialogue/11-runtime/T180.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T180 文字图源</summary>

```text
Runtime.Run
│
├── 复制本次 Scope
├── 创建 taskState
├── 初始化预算和用户消息
│
└── taskState.run
    │
    ├── 确定 RunID
    │
    ├── taskState.runLoop
    │   │
    │   ├── Generate
    │   ├── classifyReply
    │   ├── runToolRound
    │   ├── 更新历史
    │   ├── Generate
    │   └── 核验候选答案
    │
    ├── 判断停止原因
    ├── 筛选证据
    └── 返回 Answer
```

</details>

<a name="d03-m48"></a>

### M48 · A 用完工具额度，B 还能查吗

**实测**　离线实验让 A 暂停在第二次生成，B 完成后才放行。图中模型与工具的余额 5/0、5/11 包含本次生成，进入 Generate 时已扣至 4/0、4/11。两份任务各有自己的 E1。

![M48 A 用完工具额度，B 还能查吗](../assets/dialogue/11-runtime/M48-overlap.png)

[PNG 原图](../assets/dialogue/11-runtime/M48-overlap.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M48-overlap.mmd) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<a name="d03-t181"></a>

### T181 · 接通命令还需怎样装配依赖

> **收尾核对**　当前装配先建空注册表，再建读取器和工具，注册成功之后才取声明快照。 [查看现行流程](../README.md#entry)

**推演**　图中是最初的装配推演。[M49](#d03-m49) 已在命令包内验证先建空表、注册目录工具，再由运行时取得工具声明的顺序。

![T181 接通命令还需怎样装配依赖](../assets/dialogue/11-runtime/T181.png)

[PNG 原图](../assets/dialogue/11-runtime/T181.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T181 文字图源</summary>

```text
prepareAsk
NewChatModel
NewTreeReader
NewListTree
NewRegistry
NewRuntime
Runtime.Run
```

</details>

<a name="d03-m49"></a>

### M49 · 从装配到查证，四次请求分别做了什么

**实测**　从命令包内的 `executeAsk` 开始，先装配再运行。编号 ①–④ 标记两个客户端发出的 HTTP 请求，全部由测试在内存中拦截。这里的两个 GET 属于同一个 `call_001`，只消耗一次工具执行额度。

![M49 从装配到查证，四次请求分别做了什么](../assets/dialogue/11-runtime/M49-assembly.png)

[PNG 原图](../assets/dialogue/11-runtime/M49-assembly.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M49-assembly.mmd) · [对应记录](../../../../PROGRESS.md#d03-assembly-tests) · [本组目录](#d03-11-runtime)

**如何核对过滤结果**　临时锁记录允许 `compose/` 和 `schema/`。合成的根树只包含 `compose/` 和 `private/`。前者既获准又实际存在，后者被过滤。`schema/` 没有出现在这份清单中。第二次模型请求中，工具消息的证据列表仅含 `E1`，清单正文仅含 `compose/`。这次实验止于命令包取得答复，后续的输出处理见 [T182](#d03-t182) 和 [T183](#d03-t183)。

<a name="d03-t182"></a>

### T182 · 命令结果、诊断和退出码分别交给谁

> **收尾核对**　本图保留绘图时的进度。ask 分发、装配、命令输出和同轮双调用回放现已验收。 [查看现行流程](../README.md#entry)

**推演**　任务启动后，下游程序从标准输出读取一份含 `run_id` 的 JSON，排障人员从标准错误查看同一编号和脱敏诊断，Shell 或 CI 根据退出码决定下一步。此时命令分发、诊断和退出码仍待接入。

![T182 命令结果、诊断和退出码分别交给谁](../assets/dialogue/11-runtime/T182.png)

[PNG 原图](../assets/dialogue/11-runtime/T182.png) · [对应记录](../../../../PROGRESS.md#d03-cli-output-exercise) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T182 文字图源</summary>

```text
                  CLI
                   │
       ┌───────────┼───────────┐
       ▼           ▼           ▼
    stdout       stderr      exit code
       │           │           │
   结构化结果    运行诊断     进程执行状态
       │           │           │
    下游程序      排障人员     Shell / CI
```

</details>

<a name="d03-t183"></a>

### T183 · 怎样把任务答复写成公开 JSON

> **收尾核对**　本图保留绘图时的进度。ask 分发、装配、命令输出和同轮双调用回放现已验收。 [查看现行流程](../README.md#entry)

**阶段记录**　命令包内已实现 [`writeAskAnswer(w io.Writer, answer core.Answer) error`](../../../../../cmd/repopilot/ask_output.go#L45)。图中的 CLI Response DTO 对应 `askAnswerJSON`。函数选出公开字段后，将 JSON 写入 `w`。查询根目录时，结论可以写明 `compose/`，证据只给出回查定位，完整目录清单留在内部。[离线测试](../../../../../cmd/repopilot/ask_output_test.go#L18)用内存缓冲区接收输出，`ask` 命令入口仍待接通。

![T183 怎样把任务答复写成公开 JSON](../assets/dialogue/11-runtime/T183.png)

[PNG 原图](../assets/dialogue/11-runtime/T183.png) · [对应记录](../../../../PROGRESS.md#d03-ask-json) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T183 文字图源</summary>

```text
内部领域对象 core.Answer
          │
          ▼
    显式选择公开字段
          │
          ▼
     CLI Response DTO
          │
          ▼
      JSON Encoder
```

</details>

<a name="d03-m50"></a>

### M50 · ask 怎样写出答复并决定退出码

**阶段记录**　本轮接通了 [T182](#d03-t182) 推演的三个输出通道。沿 [M49](#d03-m49) 的根目录查询往下读，`executeAsk` 返回后，[finishAsk](../../../../../cmd/repopilot/ask_command.go#L17) 先看 `Answer.RunID`。有运行编号时，[askExitCode](../../../../../cmd/repopilot/ask_command.go#L49) 先确定退出码。即使任务失败，命令也会向标准错误报告编号和脱敏提示，再调用一次 [T183](#d03-t183) 的编码函数。标准输出中的 JSON 同样带有 `run_id`。

![M50 ask 怎样写出答复并决定退出码](../assets/dialogue/11-runtime/M50-ask-exit.png)

[PNG 原图](../assets/dialogue/11-runtime/M50-ask-exit.png) · [Mermaid 源文件](../assets/dialogue/11-runtime/M50-ask-exit.mmd) · [对应记录](../../../../PROGRESS.md#d03-ask-cli) · [本组目录](#d03-11-runtime)

**怎样查原退出码**　没有运行编号时，标准输出留空。输入或配置有误返回 2，其他装配失败返回 3。任务启动后，先按下表确定退出码。

| 任务结果 | 原退出码 |
| --- | --- |
| 完整回答 `answered` 或正常缺证 `abstained` | 0 |
| 部分回答 `partial`，或因 `timeout`、`cancelled`、`budget_exhausted` 停止 | 4 |
| 越权 `forbidden` 或引用核验错误 `core.ErrInvalidCitation` | 5 |
| 依赖故障、修正后答复格式仍不合法等其他失败 | 3 |

**写入失败时为什么保留 5**　例如，模型只引用了从未返回的 `E9`，引用核验失败。假设输出端接收了一半 JSON 才返回错误，重发会把残缺的前半段和新答复拼在一起。命令只向标准错误补充脱敏诊断，保留退出码 5，让调用脚本知道应停止自动操作。其他原退出码在写入失败时一律改为 3。

<a name="d03-t184"></a>

### T184 · 双调用回放在哪一层模拟 HTTP

**推演**　T184–T187 是同轮两次 `list_tree` 的回放设计示意，后续[端到端离线回放](../../../../PROGRESS.md#d03-ask-replay)已验证两组调用。先沿左支发出模型 POST，收到两项调用后沿右支串行查询 `.` 和 `compose`，缓存未命中时发出 GitHub GET。整轮回填后再看左支的第二次 POST。两端的请求都由测试的内存传输层核对并返回固定响应。直接指定 `Runtime.Run` 的返回值会跳过整段查证与回填。

![T184 双调用回放在哪一层模拟 HTTP](../assets/dialogue/11-runtime/T184.png)

[PNG 原图](../assets/dialogue/11-runtime/T184.png) · [对应记录](../../../../PROGRESS.md#d03-replay-boundary) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T184 文字图源</summary>

```text
         ask → Runtime.Run → runAndBuildAnswer
                           ↓
                        runLoop
                           │
         ┌─────────────────┴─────────────────┐
         ▼                                   ▼
    模型适配层                        Registry.Lookup
         │                                   ↓
         │                               list_tree
         │                                   ↓
         │                            参数与权限检查
         │                                   ↓
         │                          GitHub 读取器查缓存
         │                                   ↓ 未命中
     HTTP POST                           HTTP GET
         ▼                                   ▼
   模拟模型服务                       模拟 GitHub 服务
```

</details>

<a name="d03-t185"></a>

### T185 · 交换结果 ID 后谁拿错了清单

**反例**　保持助手的两项请求和两份清单原文不变，只交换工具消息外层的 `tool_call_id`。下图按原调用编号查找结果，根目录查询会拿到子目录清单。证据表中的 `E1` 仍能证明 `compose/` 存在，最终答案可能碰巧正确。

![T185 交换结果 ID 后谁拿错了清单](../assets/dialogue/11-runtime/T185.png)

[PNG 原图](../assets/dialogue/11-runtime/T185.png) · [对应记录](../../../../PROGRESS.md#d03-replay-boundary-tests) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T185 文字图源</summary>

```text
正确配对
原调用      查询目录        按调用 ID 找到的结果
call_001    .          →    E1   根目录    compose/
call_002    compose    →    E2   子目录    tool_node.go

只交换两条结果的 ID
原调用      查询目录        按调用 ID 找到的结果
call_001    .          →    E2   子目录    tool_node.go
call_002    compose    →    E1   根目录    compose/
```

</details>

<a name="d03-t186"></a>

### T186 · 四条任务历史怎样变成五条消息

**案例**　假设同一条助手消息请求查询 `.` 和 `compose`，两项都成功。任务历史保留问题、原助手消息和两条工具结果。第二次生成前，`requestMessages` 在请求开头加上当轮的 `system`，任务历史仍是四条。

![T186 四条任务历史怎样变成五条消息](../assets/dialogue/11-runtime/T186.png)

[PNG 原图](../assets/dialogue/11-runtime/T186.png) · [对应记录](../../../../PROGRESS.md#d03-replay-boundary) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T186 文字图源</summary>

```text
                            requestMessages
                                   ↓
任务历史（4 条）         第二次模型请求（5 条）
                         [0] system      当轮指令与预算
[0] user           →     [1] user        查询问题
[1] assistant      →     [2] assistant   两项调用
[2] tool           →     [3] tool        call_001  .        E1
[3] tool           →     [4] tool        call_002  compose  E2
```

</details>

<a name="d03-t187"></a>

### T187 · 编号集合相同还要逐项核对什么

**原理**　收到第二次模型请求时，先按预期值核对助手原始调用及 `function.arguments` 字符串，再解码每项的 `tool.content`，检查顺序并确保每个调用只收到一条结果。仅交换正文时，编号和顺序都正确，路径和可见项仍会暴露错配。

![T187 编号集合相同还要逐项核对什么](../assets/dialogue/11-runtime/T187.png)

[PNG 原图](../assets/dialogue/11-runtime/T187.png) · [对应记录](../../../../PROGRESS.md#d03-replay-boundary-tests) · [本组目录](#d03-11-runtime)

<details>
<summary>展开 T187 文字图源</summary>

```text
请求与结果的 ID 集合相同 {call_001, call_002}

逐项核对                 第一项            第二项
原始调用
├── 调用 ID              call_001          call_002
├── 工具名称             list_tree         list_tree
└── 参数 path            .                 compose

工具结果（各一条）
├── tool_call_id         call_001          call_002
├── 状态                 OK                OK
├── 证据编号             E1                E2
├── 证据路径             .                 compose
└── 清单中的可见项       compose/          tool_node.go
```

</details>

---

上一组 [10 · 格式修正、停止与交付](10-delivery.md) · [返回 D03 图册](../diagrams.md)
