# D03 对话图册 · 10 · 格式修正、停止与交付

上一组 [09 · 目录事实与证明边界](09-facts.md) · [返回 D03 图册](../diagrams.md) · 下一组 [11 · 入口授权与任务隔离](11-runtime.md)

对照三次请求检查重写前后保留的历史，再看正常和故障时分别能交付什么。

**对照开发记录中的流程**　[只修正一次格式](../../../../PROGRESS.md#d03-format-role) · [最终回答和停止原因](../../../../PROGRESS.md#d03-delivery)

<a name="d03-10-delivery"></a>

## 本组 33 张图

| 图号与内容 | 类型 |
| --- | --- |
| [T150 · 保留错误草稿再追加指令会怎样](#d03-t150) | 推演 |
| [T151 · 怎样用原有证据重写一次正文](#d03-t151) | 原理 |
| [T152 · 格式错误还能回填一条工具消息吗](#d03-t152) | 反例 |
| [T153 · 用库存查询理解请求与结果配对](#d03-t153) | 案例 |
| [T154 · 工具失败和格式出错分别怎样反馈](#d03-t154) | 原理 |
| [M34 · 格式修正时怎样阻止再次读工具](#d03-m34) | 原理 |
| [T155 · 重写后引用未知编号该怎样处理](#d03-t155) | 案例 |
| [T156 · 还有重写机会能修复未知引用吗](#d03-t156) | 反例 |
| [M35 · 参数修正和格式修正各用在哪里](#d03-m35) | 案例 |
| [T157 · 两类修正怎样共用任务预算](#d03-t157) | 原理 |
| [M36 · 格式错误能再生成几次](#d03-m36) | 原理 |
| [T158 · 每轮重置格式修正标记会怎样](#d03-t158) | 反例 |
| [T159 · 最后一次生成仍查工具会怎样](#d03-t159) | 反例 |
| [T160 · 最后一次生成能用来重写吗](#d03-t160) | 案例 |
| [T161 · 首次请求如何说明可用预算](#d03-t161) | 实测 |
| [T162 · 第二次请求怎样带回根目录结果](#d03-t162) | 实测 |
| [T163 · 第三次请求为什么仍是四条消息](#d03-t163) | 实测 |
| [T164 · 三份证据都要附在回答里吗](#d03-t164) | 推演 |
| [T165 · 任务证据表为何保留未引用的清单](#d03-t165) | 案例 |
| [T166 · 两条结论如何选出对外证据](#d03-t166) | 案例 |
| [M37 · 前两次查证成功，第三次生成超时](#d03-m37) | 案例 |
| [T167 · 两次运行都能使用同一个编号吗](#d03-t167) | 推演 |
| [T168 · 取得两份材料能算部分回答吗](#d03-t168) | 案例 |
| [T169 · 先核验一部分再遇到故障怎么办](#d03-t169) | 推演 |
| [M38 · 回答和错误怎样一起返回](#d03-m38) | 原理 |
| [M39 · run 与 runLoop 如何分工](#d03-m39) | 原理 |
| [T170 · 查一次根目录怎样得到最终回答](#d03-t170) | 实测 |
| [T171 · 目录正常返回空集怎样结束](#d03-t171) | 实测 |
| [T172 · 服务不可用时为何还要检查读取状态](#d03-t172) | 实测 |
| [T173 · 第三次生成失败还能保留什么](#d03-t173) | 实测 |
| [T174 · 最后一次额度用完还算成功吗](#d03-t174) | 案例 |
| [M40 · 正式表有三份材料，最终交付几份](#d03-m40) | 案例 |
| [T175 · 怎样从循环结果组装最终答复](#d03-t175) | 原理 |

<a name="d03-t150"></a>

### T150 · 保留错误草稿再追加指令会怎样

**推演**　图中是未采用的修正方案，当前会省略错误候选，只更新本次请求开头唯一的系统指令。

![T150 保留错误草稿再追加指令会怎样](../assets/dialogue/10-delivery/T150.png)

[PNG 原图](../assets/dialogue/10-delivery/T150.png) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T150 文字图源</summary>

```text
system     系统提示词
user       查询根目录并列出 compose 所在路径
assistant  ToolCall(call_001)
tool       ToolResult(call_001, E1)
assistant  查询成功，compose 位于根目录下。
system     上一次回答格式错误，请按照规定的 JSON 格式重新输出。
```

</details>

<a name="d03-t151"></a>

### T151 · 怎样用原有证据重写一次正文

**原理**　保留原问题、助手发起的调用及其结果，在本次系统指令中说明格式要求并禁用工具。

![T151 怎样用原有证据重写一次正文](../assets/dialogue/10-delivery/T151.png)

[PNG 原图](../assets/dialogue/10-delivery/T151.png) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T151 文字图源</summary>

```text
system     原始提示词 + 本次格式修正要求
user       查询根目录并列出 compose 所在路径
assistant  ToolCall(call_001)
tool       ToolResult(call_001, E1)
```

</details>

<a name="d03-t152"></a>

### T152 · 格式错误还能回填一条工具消息吗

> **收尾核对**　错误反馈是反例。助手侧原调用用 ToolCalls 中的 ID，tool 侧才有 ToolCallID，E1 在结果 JSON 内。 [查看现行流程](../02-messages.md#wire)

**反例**　图中助手的编号应写作 ToolCall.ID，结果用 ToolCallID 与它配对，末条助手消息没有新调用。

![T152 格式错误还能回填一条工具消息吗](../assets/dialogue/10-delivery/T152.png)

[PNG 原图](../assets/dialogue/10-delivery/T152.png) · [对应记录](../../../../PROGRESS.md#d03-format-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T152 文字图源</summary>

```text
assistant
    ToolCallID = call_001
    Function   = list_tree

tool
    ToolCallID = call_001
    Content    = E1

assistant
    Content    = 查询成功，compose 位于根目录下。
    ToolCalls  = []
```

</details>

<a name="d03-t153"></a>

### T153 · 用库存查询理解请求与结果配对

**案例**　把一次目录查询类比成一次库存请求，收到结果后发现答案格式错误，应用没有新的工具调用可供配对。

![T153 用库存查询理解请求与结果配对](../assets/dialogue/10-delivery/T153.png)

[PNG 原图](../assets/dialogue/10-delivery/T153.png) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T153 文字图源</summary>

```text
订单服务 → 库存服务 → 返回库存查询结果
```

</details>

<a name="d03-t154"></a>

### T154 · 工具失败和格式出错分别怎样反馈

**原理**　允许回填的工具失败按调用编号回复，越权立即终止，正文格式错误则可在预算内更新系统指令。

![T154 工具失败和格式出错分别怎样反馈](../assets/dialogue/10-delivery/T154.png)

[PNG 原图](../assets/dialogue/10-delivery/T154.png) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T154 文字图源</summary>

```text
模型
  │
  ├── 请求执行工具
  │       │
  │       └── 工具执行失败
  │               └── tool 消息反馈
  │
  └── 返回候选答案
          │
          └── 应用解析失败
                  └── system 修正指令
```

</details>

<a name="d03-m34"></a>

### M34 · 格式修正时怎样阻止再次读工具

**原理**　提示要求重写、协议禁用工具、运行时拒绝违规调用。即使模型不遵循指令也不能继续读取。

![M34 格式修正时怎样阻止再次读工具](../assets/dialogue/10-delivery/M34-forbid.png)

[PNG 原图](../assets/dialogue/10-delivery/M34-forbid.png) · [Mermaid 源文件](../assets/dialogue/10-delivery/M34-forbid.mmd) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<a name="d03-t155"></a>

### T155 · 重写后引用未知编号该怎样处理

**案例**　图中假定每条结论都含未知编号，应用返回引用错误，若仍有可核实的结论则逐条筛选。

![T155 重写后引用未知编号该怎样处理](../assets/dialogue/10-delivery/T155.png)

[PNG 原图](../assets/dialogue/10-delivery/T155.png) · [对应记录](../../../../PROGRESS.md#d03-format-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T155 文字图源</summary>

```text
parseAnswerCandidate
    │
    └── JSON 结构合法
            │
            ▼
checkCitations
    │
    └── lookup("E9")
            │
            └── 未找到
                    │
                    ▼
             errInvalidCitation
```

</details>

<a name="d03-t156"></a>

### T156 · 还有重写机会能修复未知引用吗

**反例**　图中假设首次候选就引用了未知编号，格式修正机会仍在，引用错误本身不会触发重写。

![T156 还有重写机会能修复未知引用吗](../assets/dialogue/10-delivery/T156.png)

[PNG 原图](../assets/dialogue/10-delivery/T156.png) · [对应记录](../../../../PROGRESS.md#d03-format-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T156 文字图源</summary>

```text
格式修正次数 = 0
剩余修正机会 = 1
```

</details>

<a name="d03-m35"></a>

### M35 · 参数修正和格式修正各用在哪里

> **收尾核对**　箭头省略了应用登记的步骤。list_tree 返回无编号的证据，运行时为它分配 E1。 [查看现行流程](../05-answer.md#correction)

**案例**　第二次生成重新提交工具参数，第四次生成只修正文。两种修正分别受限，共用模型请求预算。

![M35 参数修正和格式修正各用在哪里](../assets/dialogue/10-delivery/M35-two-repairs.png)

[PNG 原图](../assets/dialogue/10-delivery/M35-two-repairs.png) · [Mermaid 源文件](../assets/dialogue/10-delivery/M35-two-repairs.mmd) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<a name="d03-t157"></a>

### T157 · 两类修正怎样共用任务预算

**原理**　参数修正按整轮限制一次，格式重写也限一次，两者都沿用本次任务的剩余额度和截止时间。

![T157 两类修正怎样共用任务预算](../assets/dialogue/10-delivery/T157.png)

[PNG 原图](../assets/dialogue/10-delivery/T157.png) · [对应记录](../../../../PROGRESS.md#d03-format-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T157 文字图源</summary>

```text
任务级总预算
├── 模型请求额度：6 次
├── 工具执行额度：12 次
├── 工具参数修正机会：1 次
├── 答案格式修正机会：1 次
└── 任务截止时间：共享
```

</details>

<a name="d03-m36"></a>

### M36 · 格式错误能再生成几次

**原理**　正常停止后首次正文格式错误且有生成余额时可重写一次。再次格式错误或没有重写额度时，保留格式错误，停止原因为 invalid_output。

![M36 格式错误能再生成几次](../assets/dialogue/10-delivery/M36-format.png)

[PNG 原图](../assets/dialogue/10-delivery/M36-format.png) · [Mermaid 源文件](../assets/dialogue/10-delivery/M36-format.mmd) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<a name="d03-t158"></a>

### T158 · 每轮重置格式修正标记会怎样

**反例**　图中错误写法会反复重写直至耗尽额度，当前把标记放在循环外，第二次格式错误立即停止。

![T158 每轮重置格式修正标记会怎样](../assets/dialogue/10-delivery/T158.png)

[PNG 原图](../assets/dialogue/10-delivery/T158.png) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T158 文字图源</summary>

```text
第一次格式错误
    repairingFormat = true
    continue

下一轮
    repairingFormat = false
    再次格式错误
    repairingFormat = true
    continue
```

</details>

<a name="d03-t159"></a>

### T159 · 最后一次生成仍查工具会怎样

**反例**　图中假设末轮仍允许查证，结果将无法交回模型使用，当前会禁用工具并在查表前拒绝违规调用。

![T159 最后一次生成仍查工具会怎样](../assets/dialogue/10-delivery/T159.png)

[PNG 原图](../assets/dialogue/10-delivery/T159.png) · [对应记录](../../../../PROGRESS.md#d03-model-budget) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T159 文字图源</summary>

```text
剩余 1 次
    ↓
模型请求工具
    ↓
剩余 0 次
    ↓
工具执行完成
    ↓
没有机会让模型使用结果
```

</details>

<a name="d03-t160"></a>

### T160 · 最后一次生成能用来重写吗

**案例**　还有一次额度即可凭已有证据重写，调用前扣至零，返回的候选通过核验后仍能正常交付。

![T160 最后一次生成能用来重写吗](../assets/dialogue/10-delivery/T160.png)

[PNG 原图](../assets/dialogue/10-delivery/T160.png) · [对应记录](../../../../PROGRESS.md#d03-format-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T160 文字图源</summary>

```text
剩余 1 次
    ↓
模型根据已有证据重新生成
    ↓
获得正确答案
    ↓
剩余 0 次，正常结束
```

</details>

<a name="d03-t161"></a>

### T161 · 首次请求如何说明可用预算

**实测**　本机模拟服务收到系统指令和用户问题，提示中的六次生成包含本次请求，另有十二次工具执行。

![T161 首次请求如何说明可用预算](../assets/dialogue/10-delivery/T161.png)

[PNG 原图](../assets/dialogue/10-delivery/T161.png) · [对应记录](../../../../PROGRESS.md#d03-format-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T161 文字图源</summary>

```text
messages[0] system
    模型剩余 6 次，工具剩余 12 次
    允许调用工具

messages[1] user
    查询根目录并列出 compose 所在路径
```

</details>

<a name="d03-t162"></a>

### T162 · 第二次请求怎样带回根目录结果

**实测**　本机实验中只查了一次目录，第二次请求保留助手调用与匹配的工具消息，模型可据 E1 确认路径。

![T162 第二次请求怎样带回根目录结果](../assets/dialogue/10-delivery/T162.png)

[PNG 原图](../assets/dialogue/10-delivery/T162.png) · [对应记录](../../../../PROGRESS.md#d03-format-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T162 文字图源</summary>

```text
messages[0] system
    模型剩余 5 次，工具剩余 11 次
    允许调用工具

messages[1] user
    查询根目录并列出 compose 所在路径

messages[2] assistant
    ToolCall(call_001)

messages[3] tool
    ToolCallID = call_001
    Evidence = E1
    Text = compose/
```

</details>

<a name="d03-t163"></a>

### T163 · 第三次请求为什么仍是四条消息

**实测**　本机重写实验仅更新系统指令并禁用工具，沿用前一轮的调用与 E1，生成后还剩三次模型请求。

![T163 第三次请求为什么仍是四条消息](../assets/dialogue/10-delivery/T163.png)

[PNG 原图](../assets/dialogue/10-delivery/T163.png) · [对应记录](../../../../PROGRESS.md#d03-format-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T163 文字图源</summary>

```text
messages[0] system
    模型剩余 4 次，工具剩余 11 次
    禁止调用工具
    上次回答格式有误，本轮只修正格式……

messages[1] user
    查询根目录并列出 compose 所在路径

messages[2] assistant
    ToolCall(call_001)

messages[3] tool
    ToolCallID = call_001
    Evidence = E1
    Text = compose/
```

</details>

<a name="d03-t164"></a>

### T164 · 三份证据都要附在回答里吗

**推演**　假设三份目录材料都已登记，先筛选通过核验的结论，再查看它们实际引用了哪些编号。

![T164 三份证据都要附在回答里吗](../assets/dialogue/10-delivery/T164.png)

[PNG 原图](../assets/dialogue/10-delivery/T164.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T164 文字图源</summary>

```text
E1 根目录
E2 compose 目录
E3 schema 目录
```

</details>

<a name="d03-t165"></a>

### T165 · 任务证据表为何保留未引用的清单

**案例**　正常回答只附上已核实结论引用的证据定位，图中未被引用的 E3 仍留在任务表里。

![T165 任务证据表为何保留未引用的清单](../assets/dialogue/10-delivery/T165.png)

[PNG 原图](../assets/dialogue/10-delivery/T165.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T165 文字图源</summary>

```text
taskEvidence
├── E1  根目录
├── E2  compose 目录
└── E3  schema 目录
```

</details>

<a name="d03-t166"></a>

### T166 · 两条结论如何选出对外证据

**案例**　假设保留的结论只引用 E1 和 E2，正常回答按登记顺序附上两份定位并保留原编号。

![T166 两条结论如何选出对外证据](../assets/dialogue/10-delivery/T166.png)

[PNG 原图](../assets/dialogue/10-delivery/T166.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T166 文字图源</summary>

```text
Answer
├── Claims
│   ├── Claim1 → E1
│   └── Claim2 → E2
├── Evidence
│   ├── E1
│   └── E2
└── Unknowns
```

</details>

<a name="d03-m37"></a>

### M37 · 前两次查证成功，第三次生成超时

**案例**　从首次请求前确定的 RunID 追到超时出口。两份材料已经登记，尚无核验后的结论。

![M37 前两次查证成功，第三次生成超时](../assets/dialogue/10-delivery/M37-run-id.png)

[PNG 原图](../assets/dialogue/10-delivery/M37-run-id.png) · [Mermaid 源文件](../assets/dialogue/10-delivery/M37-run-id.mmd) · [对应记录](../../../../PROGRESS.md#d03-delivery-exercise) · [本组目录](#d03-10-delivery)

<a name="d03-t167"></a>

### T167 · 两次运行都能使用同一个编号吗

**推演**　会话层是后续设想，当前每次运行独立登记调用编号和证据，跨任务的 E1 可以指向不同材料。

![T167 两次运行都能使用同一个编号吗](../assets/dialogue/10-delivery/T167.png)

[PNG 原图](../assets/dialogue/10-delivery/T167.png) · [对应记录](../../../../PROGRESS.md#d03-dialogue-runtime) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T167 文字图源</summary>

```text
Session_001
│
├── Run_001
│   ├── call_001 → E1
│   ├── call_002 → E2
│   └── call_003 → E1
│
└── Run_002
    ├── call_001 → E1
    └── call_002 → E2
```

</details>

<a name="d03-t168"></a>

### T168 · 取得两份材料能算部分回答吗

**案例**　只有目录材料时还没有核验通过的结论，若生成失败，答复可保留已完成轮次的证据定位。

![T168 取得两份材料能算部分回答吗](../assets/dialogue/10-delivery/T168.png)

[PNG 原图](../assets/dialogue/10-delivery/T168.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T168 文字图源</summary>

```text
E1 已取得
E2 已取得

Claims 尚未生成
```

</details>

<a name="d03-t169"></a>

### T169 · 先核验一部分再遇到故障怎么办

**推演**　图中分阶段核验属于后续设想，D03 在收尾时核验候选，生成失败时返回空结论和允许保留的定位。

![T169 先核验一部分再遇到故障怎么办](../assets/dialogue/10-delivery/T169.png)

[PNG 原图](../assets/dialogue/10-delivery/T169.png) · [对应记录](../../../../PROGRESS.md#d03-delivery) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T169 文字图源</summary>

```text
E1 已取得
Claim1 已核验

E2 已取得
Claim2 尚未核验

后续模型请求失败
```

</details>

<a name="d03-m38"></a>

### M38 · 回答和错误怎样一起返回

> **收尾核对**　保留旧入口名。当前调用链为 Runtime.Run → runAndBuildAnswer → runLoop，命令层也已接通。 [查看现行流程](../README.md#architecture)

**原理**　正常和异常路径都要组装最终回答。即使循环正常返回，外层仍要查看是否每次目录读取都失败，再决定交付状态。

![M38 回答和错误怎样一起返回](../assets/dialogue/10-delivery/M38-delivery.png)

[PNG 原图](../assets/dialogue/10-delivery/M38-delivery.png) · [Mermaid 源文件](../assets/dialogue/10-delivery/M38-delivery.mmd) · [对应记录](../../../../PROGRESS.md#d03-delivery) · [本组目录](#d03-10-delivery)

<a name="d03-m39"></a>

### M39 · run 与 runLoop 如何分工

> **收尾核对**　保留旧入口名。当前调用链为 Runtime.Run → runAndBuildAnswer → runLoop，命令层也已接通。 [查看现行流程](../README.md#architecture)

**原理**　循环负责生成与核验，外层负责运行编号、交付状态和证据筛选。公开 Run 还会在最前面创建任务状态。

![M39 run 与 runLoop 如何分工](../assets/dialogue/10-delivery/M39-run-loop.png)

[PNG 原图](../assets/dialogue/10-delivery/M39-run-loop.png) · [Mermaid 源文件](../assets/dialogue/10-delivery/M39-run-loop.mmd) · [对应记录](../../../../PROGRESS.md#d03-delivery) · [本组目录](#d03-10-delivery)

<a name="d03-t170"></a>

### T170 · 查一次根目录怎样得到最终回答

**实测**　本机模拟服务先请求根目录，再依据已回填的 E1 生成路径结论，应用核验通过后交付。

![T170 查一次根目录怎样得到最终回答](../assets/dialogue/10-delivery/T170.png)

[PNG 原图](../assets/dialogue/10-delivery/T170.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T170 文字图源</summary>

```text
第一次 Generate
    ↓
call_001 → list_tree(".")
    ↓
取得 E1，包含 compose/
    ↓
第二次 Generate
    ↓
模型生成最终回答
    ↓
解析和核验通过
```

</details>

<a name="d03-t171"></a>

### T171 · 目录正常返回空集怎样结束

**实测**　离线用例中 EMPTY 表示查证成功且没有可见项，模型说明缺口后任务以正常缺证结束。

![T171 目录正常返回空集怎样结束](../assets/dialogue/10-delivery/T171.png)

[PNG 原图](../assets/dialogue/10-delivery/T171.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T171 文字图源</summary>

```text
模型请求 list_tree
    ↓
工具返回 EMPTY
    ↓
回填 tool 消息
    ↓
模型回答缺少证据
    ↓
runLoop 返回 nil error
```

</details>

<a name="d03-t172"></a>

### T172 · 服务不可用时为何还要检查读取状态

**实测**　离线用例中循环正常返回，外层仍根据全程读取不可用判定依赖故障，保留失败原因。

![T172 服务不可用时为何还要检查读取状态](../assets/dialogue/10-delivery/T172.png)

[PNG 原图](../assets/dialogue/10-delivery/T172.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T172 文字图源</summary>

```text
模型请求 list_tree
    ↓
GitHub 服务不可用
    ↓
工具返回 UNAVAILABLE
    ↓
回填 tool 消息
    ↓
模型回答缺少证据
    ↓
runLoop 返回 nil error
```

</details>

<a name="d03-t173"></a>

### T173 · 第三次生成失败还能保留什么

**实测**　离线测试模拟第三次生成遇到网络错误，失败答复保留 E1 和 E2 的定位，结论保持为空。

![T173 第三次生成失败还能保留什么](../assets/dialogue/10-delivery/T173.png)

[PNG 原图](../assets/dialogue/10-delivery/T173.png) · [对应记录](../../../../PROGRESS.md#d03-delivery-tests) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T173 文字图源</summary>

```text
第一轮成功 → E1
第二轮成功 → E2
第三次生成 → 网络错误
```

</details>

<a name="d03-t174"></a>

### T174 · 最后一次额度用完还算成功吗

**案例**　假设仅剩两次生成，第二次返回的答案通过核验后即可交付，余额归零不会覆盖成功结果。

![T174 最后一次额度用完还算成功吗](../assets/dialogue/10-delivery/T174.png)

[PNG 原图](../assets/dialogue/10-delivery/T174.png) · [对应记录](../../../../PROGRESS.md#d03-budget-exercise) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T174 文字图源</summary>

```text
第一次 Generate → 查询目录
第二次 Generate → 返回正确答案
```

</details>

<a name="d03-m40"></a>

### M40 · 正式表有三份材料，最终交付几份

**案例**　三条结论只引用 E1、E2，正常返回时去重并保留原编号。失败分支使用独立的定位保留规则。

![M40 正式表有三份材料，最终交付几份](../assets/dialogue/10-delivery/M40-locations.png)

[PNG 原图](../assets/dialogue/10-delivery/M40-locations.png) · [Mermaid 源文件](../assets/dialogue/10-delivery/M40-locations.mmd) · [对应记录](../../../../PROGRESS.md#d03-delivery) · [本组目录](#d03-10-delivery)

<a name="d03-t175"></a>

### T175 · 怎样从循环结果组装最终答复

**原理**　沿五个阶段先确定运行编号，再检查循环错误和读取状态，依据核验结果选出答复状态与证据定位。

![T175 怎样从循环结果组装最终答复](../assets/dialogue/10-delivery/T175.png)

[PNG 原图](../assets/dialogue/10-delivery/T175.png) · [对应记录](../../../../PROGRESS.md#d03-delivery) · [本组目录](#d03-10-delivery)

<details>
<summary>展开 T175 文字图源</summary>

```text
第一阶段    初始化任务标识和返回对象
                ↓
第二阶段    调用 runLoop 执行业务
                ↓
第三阶段    判断任务是否真正正常结束
                ↓
第四阶段    根据核验结果确定回答状态
                ↓
第五阶段    筛选证据，组装最终 Answer
```

</details>

---

上一组 [09 · 目录事实与证明边界](09-facts.md) · [返回 D03 图册](../diagrams.md) · 下一组 [11 · 入口授权与任务隔离](11-runtime.md)
