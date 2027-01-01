# D03 对话图册 · 03 · 调用编号、并发与会话

上一组 [02 · 循环判断与模型回复](02-reply.md) · [返回 D03 图册](../diagrams.md) · 下一组 [04 · 消息转换与证据编号](04-evidence.md)

区分一次提问、一次模型请求和一条 HTTP 连接，定位查重集合的生命周期。

**对照开发记录中的流程**　[调用 ID 的检查顺序](../../../../PROGRESS.md#d03-call-ids)

<a name="d03-03-identity"></a>

## 本组 35 张图

| 图号与内容 | 类型 |
| --- | --- |
| [T038 · 先执行首项再查重有什么代价](#d03-t038) | 反例 |
| [M05 · 何时能启动第一项工具](#d03-m05) | 原理 |
| [T039 · 共用目录缓存为何还要回两条结果](#d03-t039) | 案例 |
| [T040 · 同一次查询能否跨轮复用编号](#d03-t040) | 推演 |
| [T041 · 两个独立任务能否从同一编号开始](#d03-t041) | 推演 |
| [T042 · 同一编号指向两个目录怎么办](#d03-t042) | 反例 |
| [T043 · 同名同参的两个调用如何计数](#d03-t043) | 案例 |
| [T044 · 工具结果为何沿用本轮请求编号](#d03-t044) | 案例 |
| [T045 · 下一轮再次发出旧编号会怎样](#d03-t045) | 反例 |
| [T046 · 两次提问各自拥有哪几类状态](#d03-t046) | 原理 |
| [T047 · 批末出现旧编号会占用前面的新号吗](#d03-t047) | 推演 |
| [T048 · 同一个服务方法怎样隔离三次请求](#d03-t048) | 推演 |
| [T049 · 局部变量怎样指向各自的表](#d03-t049) | 原理 |
| [T050 · 多个任务共用服务字段会怎样](#d03-t050) | 反例 |
| [T051 · 局部变量为什么仍会共享数据](#d03-t051) | 反例 |
| [T052 · 任务内新建的表何时需要同步](#d03-t052) | 反例 |
| [T053 · 复用运行时怎样隔离跨轮编号](#d03-t053) | 原理 |
| [M06 · 工具并行后谁维护查重表](#d03-m06) | 推演 |
| [T054 · 分别查重和登记为何仍可能撞号](#d03-t054) | 反例 |
| [T055 · 一个协程如何驱动两次生成](#d03-t055) | 原理 |
| [T056 · 等待模型响应时谁还能运行](#d03-t056) | 原理 |
| [M07 · 一次提问可以包含几次 HTTP 请求](#d03-m07) | 推演 |
| [T057 · 两次模型请求能否复用一条连接](#d03-t057) | 实测 |
| [T058 · 换一条连接会丢失工具结果吗](#d03-t058) | 实测 |
| [T059 · 一次用户提问为何需要两次生成](#d03-t059) | 案例 |
| [T060 · 相隔五分钟的追问如何理解](#d03-t060) | 推演 |
| [T061 · 新请求怎样找回上一次问答](#d03-t061) | 推演 |
| [T062 · 会话、任务和模型轮次如何嵌套](#d03-t062) | 推演 |
| [T063 · 第二次提问何时可以重新用号](#d03-t063) | 推演 |
| [T064 · 重发旧工具历史会引入什么歧义](#d03-t064) | 反例 |
| [T065 · 一次查询的任务边界在哪里](#d03-t065) | 原理 |
| [T066 · 同轮和跨轮查重各需保存什么](#d03-t066) | 原理 |
| [M08 · 先检查整批，再登记跨轮编号](#d03-m08) | 原理 |
| [T067 · 第一批调用通过后留下什么](#d03-t067) | 推演 |
| [T068 · 第二批的新号为何不能提前写入](#d03-t068) | 反例 |

<a name="d03-t038"></a>

### T038 · 先执行首项再查重有什么代价

**反例**　反例中首项已访问 GitHub 才发现第二项重号，整批预检可在任何工具执行前排除这种冲突。

![T038 先执行首项再查重有什么代价](../assets/dialogue/03-identity/T038.png)

[PNG 原图](../assets/dialogue/03-identity/T038.png) · [对应记录](../../../../PROGRESS.md#d03-p05) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T038 文字图源</summary>

```text
检查第一个调用
    ↓
ID 合法
    ↓
执行 list_tree(".")
    ↓
访问 GitHub，获取根目录
    ↓
检查第二个调用
    ↓
发现 ID 重复
    ↓
当前轮次无法正确配对
```

</details>

<a name="d03-m05"></a>

### M05 · 何时能启动第一项工具

**原理**　图中聚焦编号检查。完整预检先看整批额度，再核对编号、开放名称与实现。第二项缺号或重号，第一项也不能执行。

![M05 何时能启动第一项工具](../assets/dialogue/03-identity/M05-batch-ids.png)

[PNG 原图](../assets/dialogue/03-identity/M05-batch-ids.png) · [Mermaid 源文件](../assets/dialogue/03-identity/M05-batch-ids.mmd) · [对应记录](../../../../PROGRESS.md#d03-call-ids) · [本组目录](#d03-03-identity)

<a name="d03-t039"></a>

### T039 · 共用目录缓存为何还要回两条结果

**案例**　两次同参请求可以复用底层读取，应用仍按两个原始编号各回填一次，证据内容与完整性相同才可共号。

![T039 共用目录缓存为何还要回两条结果](../assets/dialogue/03-identity/T039.png)

[PNG 原图](../assets/dialogue/03-identity/T039.png) · [对应记录](../../../../PROGRESS.md#d03-p09) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T039 文字图源</summary>

```text
call_001 ──→ list_tree(".") ──┐
                              ├── 共享目录缓存
call_002 ──→ list_tree(".") ──┘

tool 消息 1 → ToolCallID = call_001
tool 消息 2 → ToolCallID = call_002
```

</details>

<a name="d03-t040"></a>

### T040 · 同一次查询能否跨轮复用编号

**推演**　假设首轮已接纳 call_001，下一轮用同号查询 schema 会触发历史冲突，第二批工具不会启动。

![T040 同一次查询能否跨轮复用编号](../assets/dialogue/03-identity/T040.png)

[PNG 原图](../assets/dialogue/03-identity/T040.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T040 文字图源</summary>

```text
第一轮
call_001 → list_tree(".")

第二轮
call_001 → list_tree("schema")
```

</details>

<a name="d03-t041"></a>

### T041 · 两个独立任务能否从同一编号开始

**推演**　假设两次请求各有独立历史和查重集合，即使查询不同目录，也都能首次接纳 call_001。

![T041 两个独立任务能否从同一编号开始](../assets/dialogue/03-identity/T041.png)

[PNG 原图](../assets/dialogue/03-identity/T041.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T041 文字图源</summary>

```text
用户请求 A
call_001 → list_tree(".")

用户请求 B
call_001 → list_tree("schema")
```

</details>

<a name="d03-t042"></a>

### T042 · 同一编号指向两个目录怎么办

**反例**　反例中两个请求共用编号，应用在执行前拒绝整轮并报告两个冲突下标，两个目录都不会读取。

![T042 同一编号指向两个目录怎么办](../assets/dialogue/03-identity/T042.png)

[PNG 原图](../assets/dialogue/03-identity/T042.png) · [对应记录](../../../../PROGRESS.md#d03-call-ids) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T042 文字图源</summary>

```text
call_001 → list_tree(".")
call_001 → list_tree("schema")
```

</details>

<a name="d03-t043"></a>

### T043 · 同名同参的两个调用如何计数

**案例**　两项请求编号不同，通过预检并各执行一次时会消耗两次工具额度，即使第二次使用了缓存。

![T043 同名同参的两个调用如何计数](../assets/dialogue/03-identity/T043.png)

[PNG 原图](../assets/dialogue/03-identity/T043.png) · [对应记录](../../../../PROGRESS.md#d03-state-timing) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T043 文字图源</summary>

```text
call_001 → list_tree(".")
call_002 → list_tree(".")
```

</details>

<a name="d03-t044"></a>

### T044 · 工具结果为何沿用本轮请求编号

**案例**　同号字段出现在助手调用和工具结果中时表示正常配对，只有发起新调用时才需要登记编号。

![T044 工具结果为何沿用本轮请求编号](../assets/dialogue/03-identity/T044.png)

[PNG 原图](../assets/dialogue/03-identity/T044.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T044 文字图源</summary>

```text
[0] system
[1] user
[2] assistant
    └── call_001 → list_tree(".")
[3] tool
    └── call_001 → 根目录查询结果
```

</details>

<a name="d03-t045"></a>

### T045 · 下一轮再次发出旧编号会怎样

**反例**　承接上轮根目录查询，新助手请求再次使用 call_001，即使路径已改为 schema 也会被拒绝。

![T045 下一轮再次发出旧编号会怎样](../assets/dialogue/03-identity/T045.png)

[PNG 原图](../assets/dialogue/03-identity/T045.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T045 文字图源</summary>

```text
[4] assistant
    └── call_001 → list_tree("schema")
```

</details>

<a name="d03-t046"></a>

### T046 · 两次提问各自拥有哪几类状态

**原理**　每次运行独立维护消息、已接纳编号、预算与证据，即使复用模型和工具注册表也不会继承上次消耗。

![T046 两次提问各自拥有哪几类状态](../assets/dialogue/03-identity/T046.png)

[PNG 原图](../assets/dialogue/03-identity/T046.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T046 文字图源</summary>

```text
Ask 请求 A                 Ask 请求 B
├── messages A             ├── messages B
├── seenIDs A              ├── seenIDs B
├── budget A               ├── budget B
└── evidence A             └── evidence B
```

</details>

<a name="d03-t047"></a>

### T047 · 批末出现旧编号会占用前面的新号吗

**推演**　假设已登记 call_001，第二项与历史冲突会使整批被拒，排在前面的 call_002 仍未被占用。

![T047 批末出现旧编号会占用前面的新号吗](../assets/dialogue/03-identity/T047.png)

[PNG 原图](../assets/dialogue/03-identity/T047.png) · [对应记录](../../../../PROGRESS.md#d03-task-id-tests) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T047 文字图源</summary>

```text
call_002 → list_tree("compose")
call_001 → list_tree("schema")
```

</details>

<a name="d03-t048"></a>

### T048 · 同一个服务方法怎样隔离三次请求

**推演**　图中假设三个请求各自新建一张表并独占访问，当前运行入口在首次接纳调用时才分配底层表。

![T048 同一个服务方法怎样隔离三次请求](../assets/dialogue/03-identity/T048.png)

[PNG 原图](../assets/dialogue/03-identity/T048.png) · [对应记录](../../../../PROGRESS.md#d03-map-access) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T048 文字图源</summary>

```text
                 同一个 Go 服务进程
                         │
                AgentService 实例
                  /      │      \
                 /       │       \
          goroutine A    B        C
               │         │        │
             Ask()     Ask()    Ask()
               │         │        │
             make()    make()   make()
               │         │        │
             map A     map B    map C
               │         │        │
           call_001  call_001  call_001
```

</details>

<a name="d03-t049"></a>

### T049 · 局部变量怎样指向各自的表

**原理**　示意图强调三次调用拥有不同的底层表，变量和表实际分配在栈或堆上由 Go 编译器决定。

![T049 局部变量怎样指向各自的表](../assets/dialogue/03-identity/T049.png)

[PNG 原图](../assets/dialogue/03-identity/T049.png) · [对应记录](../../../../PROGRESS.md#d03-map-access) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T049 文字图源</summary>

```text
进程内存
┌──────────────────────────────────────┐
│ 代码区                               │
│   AgentService.Ask 的机器指令        │
├──────────────────────────────────────┤
│ goroutine A 的调用栈                 │
│   seenIDs ────────────────→ map A    │
│                                      │
│ goroutine B 的调用栈                 │
│   seenIDs ────────────────→ map B    │
│                                      │
│ goroutine C 的调用栈                 │
│   seenIDs ────────────────→ map C    │
└──────────────────────────────────────┘
```

</details>

<a name="d03-t050"></a>

### T050 · 多个任务共用服务字段会怎样

**反例**　反例把查重表放在共享服务上，多个任务可能互相误拒同号请求，给表加锁也无法消除这种误判。

![T050 多个任务共用服务字段会怎样](../assets/dialogue/03-identity/T050.png)

[PNG 原图](../assets/dialogue/03-identity/T050.png) · [对应记录](../../../../PROGRESS.md#d03-p07) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T050 文字图源</summary>

```text
         goroutine A ──────┐
                           │
         goroutine B ──────┼──→ 同一个 seenIDs
                           │
         goroutine C ──────┘
```

</details>

<a name="d03-t051"></a>

### T051 · 局部变量为什么仍会共享数据

**反例**　反例中各次调用复制了同一张表的引用，若多个协程同时读写底层表，仍可能发生数据竞争。

![T051 局部变量为什么仍会共享数据](../assets/dialogue/03-identity/T051.png)

[PNG 原图](../assets/dialogue/03-identity/T051.png) · [对应记录](../../../../PROGRESS.md#d03-map-access) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T051 文字图源</summary>

```text
goroutine A 的局部变量 seenIDs ──┐
                                 │
goroutine B 的局部变量 seenIDs ──┼──→ 同一张底层 map
                                 │
goroutine C 的局部变量 seenIDs ──┘
```

</details>

<a name="d03-t052"></a>

### T052 · 任务内新建的表何时需要同步

**反例**　假设三个协程同时写入本次任务创建的同一张表，仍需同步，D03 由驱动循环的协程独占读写。

![T052 任务内新建的表何时需要同步](../assets/dialogue/03-identity/T052.png)

[PNG 原图](../assets/dialogue/03-identity/T052.png) · [对应记录](../../../../PROGRESS.md#d03-p07) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T052 文字图源</summary>

```text
             Ask()
               │
             make()
               │
            seenIDs
          /    │    \
         /     │     \
       G1      G2     G3
       写入    写入    写入
```

</details>

<a name="d03-t053"></a>

### T053 · 复用运行时怎样隔离跨轮编号

**原理**　每次 Run 都有自己的编号集合，同一次运行的后续轮次持续检查此前接纳的编号，结束后运行时不保留该表。

![T053 复用运行时怎样隔离跨轮编号](../assets/dialogue/03-identity/T053.png)

[PNG 原图](../assets/dialogue/03-identity/T053.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T053 文字图源</summary>

```text
Runtime 实例（可复用）
│
├── Run 请求 A
│   ├── seenIDs A
│   ├── 第一轮
│   ├── 第二轮
│   └── 第三轮
│
└── Run 请求 B
    ├── seenIDs B
    ├── 第一轮
    ├── 第二轮
    └── 第三轮
```

</details>

<a name="d03-m06"></a>

### M06 · 工具并行后谁维护查重表

**推演**　图中多个执行协程是 D05 的讨论方案。D03 同一批仍串行，编号由本次循环统一登记。

![M06 工具并行后谁维护查重表](../assets/dialogue/03-identity/M06-workers.png)

[PNG 原图](../assets/dialogue/03-identity/M06-workers.png) · [Mermaid 源文件](../assets/dialogue/03-identity/M06-workers.mmd) · [对应记录](../../../../PROGRESS.md#d03-map-access) · [本组目录](#d03-03-identity)

<a name="d03-t054"></a>

### T054 · 分别查重和登记为何仍可能撞号

**反例**　假设两方都在写入前查到编号可用，逐次加锁仍可能重复接纳，检查与登记需要作为整体保护。

![T054 分别查重和登记为何仍可能撞号](../assets/dialogue/03-identity/T054.png)

[PNG 原图](../assets/dialogue/03-identity/T054.png) · [对应记录](../../../../PROGRESS.md#d03-map-access) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T054 文字图源</summary>

```text
G1：检查 call_001，不存在
G2：检查 call_001，不存在
G1：登记 call_001
G2：登记 call_001
```

</details>

<a name="d03-t055"></a>

### T055 · 一个协程如何驱动两次生成

**原理**　图中 Ask 表示一次查询，当前入口为 Runtime.Run，第一次生成返回后仍在同一任务内执行工具并更新历史。

![T055 一个协程如何驱动两次生成](../assets/dialogue/03-identity/T055.png)

[PNG 原图](../assets/dialogue/03-identity/T055.png) · [对应记录](../../../../PROGRESS.md#d03-round-connection) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T055 文字图源</summary>

```text
goroutine A
│
├── 进入 Ask()
│
├── 创建 seenIDs
├── 创建 messages
│
├── 第一轮循环
│   ├── Generate()
│   │   ├── 发起 HTTP 请求
│   │   ├── 等待模型响应
│   │   └── 返回 ToolCall
│   │
│   ├── 更新 seenIDs
│   ├── 执行 list_tree
│   └── 更新 messages
│
├── 第二轮循环
│   ├── Generate()
│   │   ├── 发起新的 HTTP 请求
│   │   ├── 等待模型响应
│   │   └── 返回最终回答
│   │
│   └── 校验最终回答
│
└── Ask() 返回
```

</details>

<a name="d03-t056"></a>

### T056 · 等待模型响应时谁还能运行

**原理**　网络等待期间 Go 调度器可以运行其他协程，原协程恢复后继续本次循环，已有任务状态仍可使用。

![T056 等待模型响应时谁还能运行](../assets/dialogue/03-identity/T056.png)

[PNG 原图](../assets/dialogue/03-identity/T056.png) · [对应记录](../../../../PROGRESS.md#d03-round-connection) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T056 文字图源</summary>

```text
goroutine A
    │
    ├── 发起模型请求
    │
    ├── 等待网络 I/O
    │       │
    │       └── Go 调度其他 goroutine 执行
    │
    ├── 收到响应，恢复执行
    │
    └── 继续处理下一轮
```

</details>

<a name="d03-m07"></a>

### M07 · 一次提问可以包含几次 HTTP 请求

> **收尾核对**　图适合区分一次提问与多次 HTTP。实际在整批预检通过时登记 ID，早于工具执行和 GET。 [查看现行流程](../review.md#session)

**推演**　假设将来提供 HTTP 服务。模型先后接收两个独立请求，第二次靠消息历史获得上下文。实际编号在工具执行前登记。

![M07 一次提问可以包含几次 HTTP 请求](../assets/dialogue/03-identity/M07-http.png)

[PNG 原图](../assets/dialogue/03-identity/M07-http.png) · [Mermaid 源文件](../assets/dialogue/03-identity/M07-http.mmd) · [对应记录](../../../../PROGRESS.md#d03-round-connection) · [本组目录](#d03-03-identity)

<a name="d03-t057"></a>

### T057 · 两次模型请求能否复用一条连接

**实测**　本机 HTTP 实验中第二次请求可以复用连接，若只重发开场消息，服务端仍收不到工具结果。

![T057 两次模型请求能否复用一条连接](../assets/dialogue/03-identity/T057.png)

[PNG 原图](../assets/dialogue/03-identity/T057.png) · [对应记录](../../../../PROGRESS.md#d03-connection-test) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T057 文字图源</summary>

```text
TCP 连接建立
    │
    ├── HTTP Request 1
    ├── HTTP Response 1
    │
    ├── 空闲等待，期间应用执行工具
    │
    ├── HTTP Request 2
    ├── HTTP Response 2
    │
TCP 连接关闭或继续复用
```

</details>

<a name="d03-t058"></a>

### T058 · 换一条连接会丢失工具结果吗

**实测**　本机模拟服务关闭首条连接后，仍从第二次请求中读到四条消息，调用与结果靠请求正文保持关联。

![T058 换一条连接会丢失工具结果吗](../assets/dialogue/03-identity/T058.png)

[PNG 原图](../assets/dialogue/03-identity/T058.png) · [对应记录](../../../../PROGRESS.md#d03-connection-test) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T058 文字图源</summary>

```text
TCP 连接 A
    ├── HTTP Request 1
    └── HTTP Response 1
连接关闭

应用执行工具

TCP 连接 B
    ├── HTTP Request 2
    └── HTTP Response 2
连接关闭
```

</details>

<a name="d03-t059"></a>

### T059 · 一次用户提问为何需要两次生成

**案例**　假设首轮请求列举根目录，应用执行工具并补齐历史，第二轮才可根据实际结果生成候选答案。

![T059 一次用户提问为何需要两次生成](../assets/dialogue/03-identity/T059.png)

[PNG 原图](../assets/dialogue/03-identity/T059.png) · [对应记录](../../../../PROGRESS.md#d03-round-connection) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T059 文字图源</summary>

```text
用户：查询 Eino 根目录并列出 compose 所在路径。

一次 Ask()
    │
    ├── 模型第 1 轮
    ├── 工具执行
    ├── 模型第 2 轮
    └── 返回最终回答
```

</details>

<a name="d03-t060"></a>

### T060 · 相隔五分钟的追问如何理解

**推演**　假设聊天服务允许用户稍后追问，前一次任务可能已经结束，D03 尚未提供跨提问的会话存储。

![T060 相隔五分钟的追问如何理解](../assets/dialogue/03-identity/T060.png)

[PNG 原图](../assets/dialogue/03-identity/T060.png) · [对应记录](../../../../PROGRESS.md#d03-round-connection) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T060 文字图源</summary>

```text
用户：查询 Eino 根目录。
助手：根目录包含 compose/、schema/ ...

（用户思考了 5 分钟）

用户：那 compose 目录下面有什么？
助手：……
```

</details>

<a name="d03-t061"></a>

### T061 · 新请求怎样找回上一次问答

**推演**　图中推演未来服务按会话编号恢复历史的做法，当前每次 Run 只从本次用户问题启动。

![T061 新请求怎样找回上一次问答](../assets/dialogue/03-identity/T061.png)

[PNG 原图](../assets/dialogue/03-identity/T061.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T061 文字图源</summary>

```text
第一次用户请求
    │
    └── goroutine A
        ├── Ask()
        ├── 执行 ReAct 循环
        ├── 保存会话历史
        └── 返回并结束本次任务

            间隔 5 分钟

第二次用户请求
    │
    └── goroutine B（可能不同）
        ├── 根据 sessionID 获取历史
        ├── Ask()
        ├── 执行新的 ReAct 循环
        └── 返回结果
```

</details>

<a name="d03-t062"></a>

### T062 · 会话、任务和模型轮次如何嵌套

**推演**　假设一个会话先后接收两次提问，每个任务内部又可多次生成，D03 只维护单个任务的跨轮状态。

![T062 会话、任务和模型轮次如何嵌套](../assets/dialogue/03-identity/T062.png)

[PNG 原图](../assets/dialogue/03-identity/T062.png) · [对应记录](../../../../PROGRESS.md#d03-summary-figure) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T062 文字图源</summary>

```text
                  Session
                 会话级状态
                     │
          ┌──────────┴──────────┐
          │                     │
        Task A                Task B
      第一次提问              第二次提问
          │                     │
    ┌─────┴─────┐         ┌─────┴─────┐
    │           │         │           │
  Round 1    Round 2    Round 1    Round 2
```

</details>

<a name="d03-t063"></a>

### T063 · 第二次提问何时可以重新用号

**推演**　假设新任务不携带旧工具历史，它可以重新使用 call_001，首个任务内部的编号仍需跨轮唯一。

![T063 第二次提问何时可以重新用号](../assets/dialogue/03-identity/T063.png)

[PNG 原图](../assets/dialogue/03-identity/T063.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T063 文字图源</summary>

```text
Session 001（同一个会话）
│
├── Task 001（用户第一次提问）
│   用户：查询 Eino 根目录。
│   │
│   ├── Round 1
│   │   └── call_001 → list_tree(".")
│   │
│   ├── Round 2
│   │   └── call_002 → list_tree("compose")
│   │
│   └── Round 3
│       └── 模型返回最终回答
│
│   Task 001 结束，释放 seenIDs
│
└── Task 002（用户第二次提问）
    用户：再帮我查一下 schema 目录。
    │
    ├── Round 1
    │   └── call_001 → list_tree("schema")
    │
    └── Round 2
        └── 模型返回最终回答
```

</details>

<a name="d03-t064"></a>

### T064 · 重发旧工具历史会引入什么歧义

**反例**　假设两次提问的工具记录出现在同一请求中，任务各自查重仍可能留下同号调用，须核对服务商协议。

![T064 重发旧工具历史会引入什么歧义](../assets/dialogue/03-identity/T064.png)

[PNG 原图](../assets/dialogue/03-identity/T064.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T064 文字图源</summary>

```text
user        第一次提问
assistant   ToolCall ID = call_001
tool        ToolCallID = call_001
assistant   第一次最终回答

user        第二次提问
assistant   ToolCall ID = call_001
tool        ToolCallID = call_001
```

</details>

<a name="d03-t065"></a>

### T065 · 一次查询的任务边界在哪里

**原理**　一次提问启动一个任务，模型按需请求零次或多次工具调用，最终由应用核验候选并给出答复或失败原因。

![T065 一次查询的任务边界在哪里](../assets/dialogue/03-identity/T065.png)

[PNG 原图](../assets/dialogue/03-identity/T065.png) · [对应记录](../../../../PROGRESS.md#d03-loop) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T065 文字图源</summary>

```text
一次用户提问
    ↓
一个 Agent 任务
    ↓
多次模型交互
    ↓
多次工具执行
    ↓
一次最终回答
```

</details>

<a name="d03-t066"></a>

### T066 · 同轮和跨轮查重各需保存什么

**原理**　每批工具预检用 firstIndex 记录首次下标，任务级 seenIDs 累积已接纳的编号，无调用的生成无需建表。

![T066 同轮和跨轮查重各需保存什么](../assets/dialogue/03-identity/T066.png)

[PNG 原图](../assets/dialogue/03-identity/T066.png) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T066 文字图源</summary>

```text
一次 Agent 任务
│
├── seenIDs（跨轮保留）
│
├── Round 1
│   └── firstIndex（临时创建）
│
├── Round 2
│   └── firstIndex（重新创建）
│
└── Round 3
    └── firstIndex（重新创建）
```

</details>

<a name="d03-m08"></a>

### M08 · 先检查整批，再登记跨轮编号

**原理**　同轮先查缺号和重号，再检查任务内已用编号。整轮预检在副本上操作，查表也通过后才发布。

![M08 先检查整批，再登记跨轮编号](../assets/dialogue/03-identity/M08-cross-round.png)

[PNG 原图](../assets/dialogue/03-identity/M08-cross-round.png) · [Mermaid 源文件](../assets/dialogue/03-identity/M08-cross-round.mmd) · [对应记录](../../../../PROGRESS.md#d03-id-scope) · [本组目录](#d03-03-identity)

<a name="d03-t067"></a>

### T067 · 第一批调用通过后留下什么

**推演**　假设根目录请求通过整批预检，任务集合从此记住 call_001，工具执行失败也不会撤销登记。

![T067 第一批调用通过后留下什么](../assets/dialogue/03-identity/T067.png)

[PNG 原图](../assets/dialogue/03-identity/T067.png) · [对应记录](../../../../PROGRESS.md#d03-state-timing) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T067 文字图源</summary>

```text
call_001 → list_tree(".")
```

</details>

<a name="d03-t068"></a>

### T068 · 第二批的新号为何不能提前写入

**反例**　接续已接纳 call_001 的场景，若见到 call_002 就登记，随后发现第二项冲突时会留下错误占用。

![T068 第二批的新号为何不能提前写入](../assets/dialogue/03-identity/T068.png)

[PNG 原图](../assets/dialogue/03-identity/T068.png) · [对应记录](../../../../PROGRESS.md#d03-task-id-tests) · [本组目录](#d03-03-identity)

<details>
<summary>展开 T068 文字图源</summary>

```text
call_002 → list_tree("compose")
call_001 → list_tree("schema")
```

</details>

---

上一组 [02 · 循环判断与模型回复](02-reply.md) · [返回 D03 图册](../diagrams.md) · 下一组 [04 · 消息转换与证据编号](04-evidence.md)
