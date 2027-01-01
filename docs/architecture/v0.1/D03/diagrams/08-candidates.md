# D03 对话图册 · 08 · 候选答案、引用与配对

上一组 [07 · 限流、缓存与系统指令](07-limits.md) · [返回 D03 图册](../diagrams.md) · 下一组 [09 · 目录事实与证明边界](09-facts.md)

从模型的候选正文追到它实际收到的证据，判断引用是否有效。

**对照开发记录中的流程**　[三层校验与四个候选](../../../../PROGRESS.md#d03-answer-check)

<a name="d03-08-candidates"></a>

## 本组 15 张图

| 图号与内容 | 类型 |
| --- | --- |
| [M27 · 四个候选答案分别卡在哪一关](#d03-m27) | 案例 |
| [T120 · 格式修正时重新开放工具的代价](#d03-t120) | 反例 |
| [T121 · 格式修正要重发错误正文吗](#d03-t121) | 阶段记录 |
| [M28 · 怎样识别可解析的候选正文](#d03-m28) | 原理 |
| [T122 · 正常停止后怎样解析候选正文](#d03-t122) | 阶段记录 |
| [M29 · 改用候选对象后谁回填调用 ID](#d03-m29) | 原理 |
| [T123 · 调用编号与证据编号分别写在哪里](#d03-t123) | 案例 |
| [T124 · 两次调用怎样共用一份证据](#d03-t124) | 案例 |
| [T125 · 一份根目录清单能支撑几条结论](#d03-t125) | 案例 |
| [T126 · 猜中路径和编号能通过核验吗](#d03-t126) | 反例 |
| [T127 · 压缩历史后还能引用旧证据吗](#d03-t127) | 推演 |
| [M30 · 混有未知编号的答案如何处理](#d03-m30) | 阶段记录 |
| [T128 · 根目录和子目录分别证明什么](#d03-t128) | 案例 |
| [T129 · 怎样确认模型收到了登记的证据](#d03-t129) | 原理 |
| [T130 · 怎样读根目录证据的三个字段](#d03-t130) | 案例 |

<a name="d03-m27"></a>

### M27 · 四个候选答案分别卡在哪一关

**案例**　沿格式、编号和事实逐层判断。A 能交付，B 引用未知，C 的材料不支持结论，D 先在格式检查处失败。

![M27 四个候选答案分别卡在哪一关](../assets/dialogue/08-candidates/M27-checks.png)

[PNG 原图](../assets/dialogue/08-candidates/M27-checks.png) · [Mermaid 源文件](../assets/dialogue/08-candidates/M27-checks.mmd) · [对应记录](../../../../PROGRESS.md#d03-answer-check) · [本组目录](#d03-08-candidates)

<a name="d03-t120"></a>

### T120 · 格式修正时重新开放工具的代价

**反例**　假设最后一次生成又提出目录查询，即使取得结果也无法再交给模型，当前修正请求会禁用工具。

![T120 格式修正时重新开放工具的代价](../assets/dialogue/08-candidates/T120.png)

[PNG 原图](../assets/dialogue/08-candidates/T120.png) · [对应记录](../../../../PROGRESS.md#d03-format-exercise) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T120 文字图源</summary>

```text
剩余一次模型请求
    ↓
要求模型修正格式
    ↓
模型再次请求 list_tree
    ↓
模型预算耗尽
    ↓
即使执行工具，也没有生成机会处理结果
```

</details>

<a name="d03-t121"></a>

### T121 · 格式修正要重发错误正文吗

> **收尾核对**　仅作候选处理阶段的记录。当前仅对格式错误禁用工具重写一次，不重发旧草稿。引用与路径检查均已接入。 [查看现行流程](../05-answer.md#correction)

**阶段记录**　图中保留错误回答是早期设想，当前仅重发问题与完整工具历史，在系统消息中给出固定格式要求。

![T121 格式修正要重发错误正文吗](../assets/dialogue/08-candidates/T121.png)

[PNG 原图](../assets/dialogue/08-candidates/T121.png) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T121 文字图源</summary>

```text
剩余一次模型请求
    ↓
保留已有证据和错误回答
    ↓
要求模型按指定 JSON 格式重新组织
    ↓
ToolChoiceForbidden
    ↓
重新校验回答
```

</details>

<a name="d03-m28"></a>

### M28 · 怎样识别可解析的候选正文

**原理**　从严格解码走到两个数组的逐项检查。通过这里只能得到候选对象，后续还要查编号与实际目录。

![M28 怎样识别可解析的候选正文](../assets/dialogue/08-candidates/M28-parse.png)

[PNG 原图](../assets/dialogue/08-candidates/M28-parse.png) · [Mermaid 源文件](../assets/dialogue/08-candidates/M28-parse.mmd) · [对应记录](../../../../PROGRESS.md#d03-answer-parse) · [本组目录](#d03-08-candidates)

<a name="d03-t122"></a>

### T122 · 正常停止后怎样解析候选正文

> **收尾核对**　仅作候选处理阶段的记录。当前仅对格式错误禁用工具重写一次，不重发旧草稿。引用与路径检查均已接入。 [查看现行流程](../05-answer.md#correction)

**阶段记录**　图中停在结构解析阶段，当前循环还会核验编号与目录事实，只有结构错误可在预算内重写一次。

![T122 正常停止后怎样解析候选正文](../assets/dialogue/08-candidates/T122.png)

[PNG 原图](../assets/dialogue/08-candidates/T122.png) · [对应记录](../../../../PROGRESS.md#d03-answer-parse) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T122 文字图源</summary>

```text
Model.Generate
    ↓
classifyReply
    判断模型是否正常停止
    ↓
parseAnswerCandidate
    判断正文结构是否合法
    ↓
answerCandidate
    等待后续证据核验
```

</details>

<a name="d03-m29"></a>

### M29 · 改用候选对象后谁回填调用 ID

> **收尾核对**　仅作候选处理阶段的记录。当前仅对格式错误禁用工具重写一次，不重发旧草稿。引用与路径检查均已接入。 [查看现行流程](../05-answer.md#correction)

**原理**　有工具请求时由运行时先配对再生成。正常停止且没有工具请求时才解析 answerCandidate。

![M29 改用候选对象后谁回填调用 ID](../assets/dialogue/08-candidates/M29-pairing.png)

[PNG 原图](../assets/dialogue/08-candidates/M29-pairing.png) · [Mermaid 源文件](../assets/dialogue/08-candidates/M29-pairing.mmd) · [对应记录](../../../../PROGRESS.md#d03-answer-pairing) · [本组目录](#d03-08-candidates)

<a name="d03-t123"></a>

### T123 · 调用编号与证据编号分别写在哪里

**案例**　沿助手调用找到工具消息外层的同一编号，再读正文中的 E1，最终结论用它指向本次目录证据。

![T123 调用编号与证据编号分别写在哪里](../assets/dialogue/08-candidates/T123.png)

[PNG 原图](../assets/dialogue/08-candidates/T123.png) · [对应记录](../../../../PROGRESS.md#d03-answer-pairing) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T123 文字图源</summary>

```text
[0] system
    系统提示词、授权范围、剩余预算

[1] user
    查询根目录并列出 compose 所在路径

[2] assistant
    ToolCalls[0].ID = "call_001"
    Function.Name   = "list_tree"

[3] tool
    ToolCallID = "call_001"
    Content    = {... "evidence":[{"id":"E1",...}]}
```

</details>

<a name="d03-t124"></a>

### T124 · 两次调用怎样共用一份证据

**案例**　两次查询都返回相同的目录清单，各自的工具消息按调用编号配对，最终结论可引用共用的 E1。

![T124 两次调用怎样共用一份证据](../assets/dialogue/08-candidates/T124.png)

[PNG 原图](../assets/dialogue/08-candidates/T124.png) · [对应记录](../../../../PROGRESS.md#d03-evidence) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T124 文字图源</summary>

```text
call_001 ──→ tool 消息① ──→ E1
                               ↑
call_002 ──→ tool 消息② ──────┘

最终结论 ───────────────────→ E1
```

</details>

<a name="d03-t125"></a>

### T125 · 一份根目录清单能支撑几条结论

**案例**　同一份 E1 可分别证明 compose/ 和 schema/ 存在，应用仍要逐条核对路径。

![T125 一份根目录清单能支撑几条结论](../assets/dialogue/08-candidates/T125.png)

[PNG 原图](../assets/dialogue/08-candidates/T125.png) · [对应记录](../../../../PROGRESS.md#d03-citation-exercise) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T125 文字图源</summary>

```text
README.md
compose/
schema/
```

</details>

<a name="d03-t126"></a>

### T126 · 猜中路径和编号能通过核验吗

**反例**　从登记、回填到支持结论要逐项核对，新任务未查目录就引用 E1 会在查表时失败。

![T126 猜中路径和编号能通过核验吗](../assets/dialogue/08-candidates/T126.png)

[PNG 原图](../assets/dialogue/08-candidates/T126.png) · [对应记录](../../../../PROGRESS.md#d03-citation-exercise) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T126 文字图源</summary>

```text
应用程序持有证据
        ↓
证据已通过 tool 消息提供给模型
        ↓
证据能够支持模型生成的结论
```

</details>

<a name="d03-t127"></a>

### T127 · 压缩历史后还能引用旧证据吗

**推演**　假设压缩丢掉 E1，单查证据表就无法确认模型见过它，D03 当前会重发完整工具历史。

![T127 压缩历史后还能引用旧证据吗](../assets/dialogue/08-candidates/T127.png)

[PNG 原图](../assets/dialogue/08-candidates/T127.png) · [对应记录](../../../../PROGRESS.md#d03-p20) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T127 文字图源</summary>

```text
应用证据表：E1、E2、E3、E4
                     ↓
上下文压缩后
                     ↓
模型实际获得：E3、E4
                     ↓
模型回答引用：E1
```

</details>

<a name="d03-m30"></a>

### M30 · 混有未知编号的答案如何处理

> **收尾核对**　仅作候选处理阶段的记录。当前仅对格式错误禁用工具重写一次，不重发旧草稿。引用与路径检查均已接入。 [查看现行流程](../05-answer.md#correction)

**阶段记录**　逐条处理引用有误的结论。图中待实现的材料核验后来已接入，参见 [M32 目录事实核验](09-facts.md#d03-m32)。

![M30 混有未知编号的答案如何处理](../assets/dialogue/08-candidates/M30-citations.png)

[PNG 原图](../assets/dialogue/08-candidates/M30-citations.png) · [Mermaid 源文件](../assets/dialogue/08-candidates/M30-citations.mmd) · [对应记录](../../../../PROGRESS.md#d03-citations) · [本组目录](#d03-08-candidates)

<a name="d03-t128"></a>

### T128 · 根目录和子目录分别证明什么

**案例**　先沿 E1 找到 compose/，再从 E2 的父目录和文件名还原 compose/tool_node.go。

![T128 根目录和子目录分别证明什么](../assets/dialogue/08-candidates/T128.png)

[PNG 原图](../assets/dialogue/08-candidates/T128.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T128 文字图源</summary>

```text
E1
  Path: "."
  Text: "compose/"

E2
  Path: "compose"
  Text: "tool_node.go"
```

</details>

<a name="d03-t129"></a>

### T129 · 怎样确认模型收到了登记的证据

**原理**　每次任务从空表启动，整轮配对成功后一起写入历史和证据，后续请求带上全部已完成轮次。

![T129 怎样确认模型收到了登记的证据](../assets/dialogue/08-candidates/T129.png)

[PNG 原图](../assets/dialogue/08-candidates/T129.png) · [对应记录](../../../../PROGRESS.md#d03-p20) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T129 文字图源</summary>

```text
任务启动
  └─ 必须使用空证据表

工具执行完成
  └─ 消息历史与证据表一起更新

下一次模型请求
  └─ 携带全部已完成的工具历史
```

</details>

<a name="d03-t130"></a>

### T130 · 怎样读根目录证据的三个字段

**案例**　点号指定根目录，正文按换行分隔直接子项，截断标记说明本次返回是否完整。

![T130 怎样读根目录证据的三个字段](../assets/dialogue/08-candidates/T130.png)

[PNG 原图](../assets/dialogue/08-candidates/T130.png) · [对应记录](../../../../PROGRESS.md#d03-tree-support-exercise) · [本组目录](#d03-08-candidates)

<details>
<summary>展开 T130 文字图源</summary>

```text
Path: "."
Text: "README.md\ncompose/\nschema/"
Truncated: false
```

</details>

---

上一组 [07 · 限流、缓存与系统指令](07-limits.md) · [返回 D03 图册](../diagrams.md) · 下一组 [09 · 目录事实与证明边界](09-facts.md)
