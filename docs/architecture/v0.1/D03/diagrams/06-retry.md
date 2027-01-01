# D03 对话图册 · 06 · 参数修正、超时与重试

上一组 [05 · 整轮预检、串行执行与预算](05-round.md) · [返回 D03 图册](../diagrams.md) · 下一组 [07 · 限流、缓存与系统指令](07-limits.md)

比较改参数后发起新调用和超时后重试原调用，核对两者各消耗哪份预算。

**对照开发记录中的流程**　[连续两次参数错误](../../../../PROGRESS.md#d03-correction-case) · [一次调用内的重试](../../../../PROGRESS.md#d03-tool-retry)

<a name="d03-06-retry"></a>

## 本组 19 张图

| 图号与内容 | 类型 |
| --- | --- |
| [T090 · 同轮两项参数都错怎么算](#d03-t090) | 推演 |
| [T091 · 两项参数怎样在同一轮改正](#d03-t091) | 案例 |
| [M18 · 参数修正机会何时消耗](#d03-m18) | 原理 |
| [T092 · 首项超时会挤掉子目录查询吗](#d03-t092) | 推演 |
| [T093 · 过早扣减修正机会的后果](#d03-t093) | 反例 |
| [T094 · 只在参数改对后计次会怎样](#d03-t094) | 反例 |
| [T095 · 第三次请求如何禁止继续查证](#d03-t095) | 实测 |
| [T096 · 双目录查询怎样预留重试额度](#d03-t096) | 案例 |
| [T097 · 同一调用重试成功后回填几条](#d03-t097) | 案例 |
| [M19 · 单项超时后还能重试吗](#d03-m19) | 原理 |
| [T098 · 重试耗尽余额后如何更新前项提示](#d03-t098) | 案例 |
| [T099 · 旧版工具在哪一步丢失限流原因](#d03-t099) | 阶段记录 |
| [M20 · 谁负责重试，谁负责回填](#d03-m20) | 原理 |
| [T100 · 两次查询还剩几次重试机会](#d03-t100) | 原理 |
| [T101 · 退避两百毫秒时取消任务](#d03-t101) | 推演 |
| [T102 · 重试如何获得独立的超时时限](#d03-t102) | 原理 |
| [T103 · 三次额度如何分给两个目录](#d03-t103) | 案例 |
| [M21 · 三次额度怎样留给两个调用](#d03-m21) | 案例 |
| [T104 · 重试成功后两条结果怎样配对](#d03-t104) | 实测 |

<a name="d03-t090"></a>

### T090 · 同轮两项参数都错怎么算

**推演**　两项分别回填字段提示，这时模型尚未根据反馈采取行动，任务共享的参数修正机会仍然保留。

![T090 同轮两项参数都错怎么算](../assets/dialogue/06-retry/T090.png)

[PNG 原图](../assets/dialogue/06-retry/T090.png) · [对应记录](../../../../PROGRESS.md#d03-correction-exercise) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T090 文字图源</summary>

```text
第一轮模型请求
    ├── call_001 → list_tree({})
    └── call_002 → list_tree({"path":123})

执行结果
    ├── BAD_ARGS
    └── BAD_ARGS
```

</details>

<a name="d03-t091"></a>

### T091 · 两项参数怎样在同一轮改正

**案例**　模型用两个新编号重提查询，预检通过后第一项实际启动时消耗一次修正机会，整轮共用。

![T091 两项参数怎样在同一轮改正](../assets/dialogue/06-retry/T091.png)

[PNG 原图](../assets/dialogue/06-retry/T091.png) · [对应记录](../../../../PROGRESS.md#d03-correction) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T091 文字图源</summary>

```text
第二轮模型请求
    ├── call_003 → list_tree({"path":"."})
    └── call_004 → list_tree({"path":"compose"})
```

</details>

<a name="d03-m18"></a>

### M18 · 参数修正机会何时消耗

**原理**　首次 BAD_ARGS 可修正且预算充足时进入等待。下一批首项启动才消耗机会，修正轮再错则回填错误并禁用后续工具。

![M18 参数修正机会何时消耗](../assets/dialogue/06-retry/M18-correction.png)

[PNG 原图](../assets/dialogue/06-retry/M18-correction.png) · [Mermaid 源文件](../assets/dialogue/06-retry/M18-correction.mmd) · [重排版 SVG](../assets/dialogue/06-retry/M18-correction.svg) · [对应记录](../../../../PROGRESS.md#d03-correction-case) · [本组目录](#d03-06-retry)

<a name="d03-t092"></a>

### T092 · 首项超时会挤掉子目录查询吗

**推演**　假设只有两次工具额度，根目录查询超时后仅剩一次，必须留给尚未启动的子目录查询。

![T092 首项超时会挤掉子目录查询吗](../assets/dialogue/06-retry/T092.png)

[PNG 原图](../assets/dialogue/06-retry/T092.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry-exercise) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T092 文字图源</summary>

```text
call_001 → list_tree(".")
call_002 → list_tree("compose")
```

</details>

<a name="d03-t093"></a>

### T093 · 过早扣减修正机会的后果

**反例**　图中修正请求因重号被拒，工具从未启动，当前实现等整批预检通过并启动首项才扣减。

![T093 过早扣减修正机会的后果](../assets/dialogue/06-retry/T093.png)

[PNG 原图](../assets/dialogue/06-retry/T093.png) · [对应记录](../../../../PROGRESS.md#d03-correction) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T093 文字图源</summary>

```text
模型返回修正后的参数
    ↓
扣减修正次数
    ↓
发现 ToolCallID 重复
    ↓
拒绝执行
```

</details>

<a name="d03-t094"></a>

### T094 · 只在参数改对后计次会怎样

**反例**　图中每次改错都保留机会，修正上限随之失效，当前实现在修正轮首项启动时计次。

![T094 只在参数改对后计次会怎样](../assets/dialogue/06-retry/T094.png)

[PNG 原图](../assets/dialogue/06-retry/T094.png) · [对应记录](../../../../PROGRESS.md#d03-p13) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T094 文字图源</summary>

```text
第一次修正 → 参数错误 → 不扣减
第二次修正 → 参数错误 → 不扣减
第三次修正 → 参数错误 → 不扣减
```

</details>

<a name="d03-t095"></a>

### T095 · 第三次请求如何禁止继续查证

**实测**　本机模拟服务收到六条消息，两次参数错误的可修正标记从真变假，第三次保留工具声明并禁用调用。

![T095 第三次请求如何禁止继续查证](../assets/dialogue/06-retry/T095.png)

[PNG 原图](../assets/dialogue/06-retry/T095.png) · [对应记录](../../../../PROGRESS.md#d03-correction-tests) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T095 文字图源</summary>

```text
messages[0] system
messages[1] user
messages[2] assistant → call_001
messages[3] tool      → BAD_ARGS, retryable=true
messages[4] assistant → call_002
messages[5] tool      → BAD_ARGS, retryable=false

tools       = [list_tree]
tool_choice = none
```

</details>

<a name="d03-t096"></a>

### T096 · 双目录查询怎样预留重试额度

**案例**　根目录查询首次超时后，先给子目录保留一次执行机会，仍有余量且时间允许时才重试。

![T096 双目录查询怎样预留重试额度](../assets/dialogue/06-retry/T096.png)

[PNG 原图](../assets/dialogue/06-retry/T096.png) · [对应记录](../../../../PROGRESS.md#d03-p14) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T096 文字图源</summary>

```text
call_001 → list_tree({"path":"."})
call_002 → list_tree({"path":"compose"})
```

</details>

<a name="d03-t097"></a>

### T097 · 同一调用重试成功后回填几条

**案例**　首次超时与重试成功各扣一次额度，最终只按原调用编号回填一条成功消息并登记 E1。

![T097 同一调用重试成功后回填几条](../assets/dialogue/06-retry/T097.png)

[PNG 原图](../assets/dialogue/06-retry/T097.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T097 文字图源</summary>

```text
call_001
    ├── 第一次 Execute → TIMEOUT
    └── 第二次 Execute → OK → E1
                              ↓
                       tool(call_001, OK, E1)
```

</details>

<a name="d03-m19"></a>

### M19 · 单项超时后还能重试吗

**原理**　先给后续每项留下首次执行额度，再查是否有时间退避。重试保留原调用 ID，等待中取消会停止整轮。

![M19 单项超时后还能重试吗](../assets/dialogue/06-retry/M19-timeout.png)

[PNG 原图](../assets/dialogue/06-retry/M19-timeout.png) · [Mermaid 源文件](../assets/dialogue/06-retry/M19-timeout.mmd) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<a name="d03-t098"></a>

### T098 · 重试耗尽余额后如何更新前项提示

**案例**　第二项重试用完最后一次额度，发布整轮消息前要把第一项参数错误的可修正标记改为假。

![T098 重试耗尽余额后如何更新前项提示](../assets/dialogue/06-retry/T098.png)

[PNG 原图](../assets/dialogue/06-retry/T098.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry-tests) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T098 文字图源</summary>

```text
第一项 BAD_ARGS        剩余 2
第二项 TIMEOUT         剩余 1
第二项重试成功          剩余 0
```

</details>

<a name="d03-t099"></a>

### T099 · 旧版工具在哪一步丢失限流原因

> **收尾核对**　这里展示旧行为。当前内部保留 RATE_LIMITED 和等待时长，回填时再向模型归为 UNAVAILABLE。 [查看现行流程](../04-recovery.md#rate)

**阶段记录**　早期工具将限流并入不可用，当前先把限流类别和等待时长交给循环，最终失败时才向模型报告不可用。

![T099 旧版工具在哪一步丢失限流原因](../assets/dialogue/06-retry/T099.png)

[PNG 原图](../assets/dialogue/06-retry/T099.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T099 文字图源</summary>

```text
GitHub API
    ↓
getJSON
    ↓ errRateLimited
treeReadFailure
    ↓
ToolResult{
    Code:      "UNAVAILABLE",
    Retryable: false,
}
    ↓
Native 循环
```

</details>

<a name="d03-m20"></a>

### M20 · 谁负责重试，谁负责回填

**原理**　沿一次可重试超时看两个执行尝试如何合成一条最终消息。固定一秒适用于本例，限流还需比较服务端提示。

![M20 谁负责重试，谁负责回填](../assets/dialogue/06-retry/M20-retry-chain.png)

[PNG 原图](../assets/dialogue/06-retry/M20-retry-chain.png) · [Mermaid 源文件](../assets/dialogue/06-retry/M20-retry-chain.mmd) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<a name="d03-t100"></a>

### T100 · 两次查询还剩几次重试机会

**原理**　在根目录查询首次扣费后，用剩余额度减去尚未启动的项数，才能判断是否还有重试余量。

![T100 两次查询还剩几次重试机会](../assets/dialogue/06-retry/T100.png)

[PNG 原图](../assets/dialogue/06-retry/T100.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T100 文字图源</summary>

```text
call_001 → 查询根目录
call_002 → 查询 compose
```

</details>

<a name="d03-t101"></a>

### T101 · 退避两百毫秒时取消任务

**推演**　图中一秒是原定等待终点，假设任务在两百毫秒时取消，循环立即退出并免去第二次扣费。

![T101 退避两百毫秒时取消任务](../assets/dialogue/06-retry/T101.png)

[PNG 原图](../assets/dialogue/06-retry/T101.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T101 文字图源</summary>

```text
0ms     第一次工具超时
        开始等待重试

200ms   用户取消任务

1000ms  等待结束
```

</details>

<a name="d03-t102"></a>

### T102 · 重试如何获得独立的超时时限

**原理**　首次尝试超时后，循环从父任务重新创建子上下文，每次最多十秒，父任务可以更早截止。

![T102 重试如何获得独立的超时时限](../assets/dialogue/06-retry/T102.png)

[PNG 原图](../assets/dialogue/06-retry/T102.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T102 文字图源</summary>

```text
任务 ctx
│
├── 第一次 callCtx
│     └── 10 秒超时，已失效
│
├── 等待 1 秒
│
└── 第二次 callCtx
      └── 新的 10 秒上限
```

</details>

<a name="d03-t103"></a>

### T103 · 三次额度如何分给两个目录

**案例**　假设根目录首次超时，三次额度足够它再试一次，并给后面的 compose 查询留一次机会。

![T103 三次额度如何分给两个目录](../assets/dialogue/06-retry/T103.png)

[PNG 原图](../assets/dialogue/06-retry/T103.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T103 文字图源</summary>

```text
call_001 → list_tree(".")
call_002 → list_tree("compose")
```

</details>

<a name="d03-m21"></a>

### M21 · 三次额度怎样留给两个调用

**案例**　第一项超时后重试成功，第二项仍能执行。图中 tool_001、tool_002 表示两条工具结果，实际配对沿用 call_001、call_002。

![M21 三次额度怎样留给两个调用](../assets/dialogue/06-retry/M21-reserve.png)

[PNG 原图](../assets/dialogue/06-retry/M21-reserve.png) · [Mermaid 源文件](../assets/dialogue/06-retry/M21-reserve.mmd) · [对应记录](../../../../PROGRESS.md#d03-tool-retry) · [本组目录](#d03-06-retry)

<a name="d03-t104"></a>

### T104 · 重试成功后两条结果怎样配对

**实测**　本地模拟读取依次查询根目录、根目录和子目录，下一次模型请求只收到两条结果，依次引用 E1 和 E2。

![T104 重试成功后两条结果怎样配对](../assets/dialogue/06-retry/T104.png)

[PNG 原图](../assets/dialogue/06-retry/T104.png) · [对应记录](../../../../PROGRESS.md#d03-tool-retry-tests) · [本组目录](#d03-06-retry)

<details>
<summary>展开 T104 文字图源</summary>

```text
messages[0] system

messages[1] user
            查询 Eino 根目录并列出 compose 所在路径

messages[2] assistant
            ToolCalls:
              call_001 → list_tree(".")
              call_002 → list_tree("compose")

messages[3] tool
            ToolCallID: call_001
            Code: OK
            Evidence: [E1]

messages[4] tool
            ToolCallID: call_002
            Code: OK
            Evidence: [E2]
```

</details>

---

上一组 [05 · 整轮预检、串行执行与预算](05-round.md) · [返回 D03 图册](../diagrams.md) · 下一组 [07 · 限流、缓存与系统指令](07-limits.md)
