# D03 对话图册 · 09 · 目录事实与证明边界

上一组 [08 · 候选答案、引用与配对](08-candidates.md) · [返回 D03 图册](../diagrams.md) · 下一组 [10 · 格式修正、停止与交付](10-delivery.md)

用根目录的一行记录判断能证明哪条路径，区分截断、不可见和不存在。

**对照开发记录中的流程**　[目录证据的覆盖范围](../../../../PROGRESS.md#d03-tree-support) · [从候选正文到路径事实](../../../../PROGRESS.md#d03-tree-fact)

<a name="d03-09-facts"></a>

## 本组 22 张图

| 图号与内容 | 类型 |
| --- | --- |
| [T131 · 三行清单能确认哪些路径](#d03-t131) | 案例 |
| [T132 · 可见条目超过一百项会怎样](#d03-t132) | 推演 |
| [M31 · 目录证据为何可能不完整](#d03-m31) | 原理 |
| [T133 · 未截断时能排除隐藏目录吗](#d03-t133) | 反例 |
| [T134 · 为什么只匹配路径会误判](#d03-t134) | 反例 |
| [T135 · 应用怎样从目录证据生成结论](#d03-t135) | 阶段记录 |
| [T136 · 查证子目录文件该引用哪份清单](#d03-t136) | 案例 |
| [M32 · 什么证据足以确认路径存在](#d03-m32) | 原理 |
| [T137 · 相同路径为何会得出相反结论](#d03-t137) | 反例 |
| [T138 · 第二次生成格式出错后还剩什么](#d03-t138) | 案例 |
| [T139 · 两层查询怎样关联调用和证据](#d03-t139) | 案例 |
| [M33 · 从候选结论追到一行目录记录](#d03-m33) | 原理 |
| [T140 · 怎样逐层核验一条路径结论](#d03-t140) | 原理 |
| [T141 · 移除第二条结论后怎样保留顺序](#d03-t141) | 案例 |
| [T142 · 为什么先给空切片预留容量](#d03-t142) | 案例 |
| [T143 · 不同仓库有同名目录能共用证据吗](#d03-t143) | 反例 |
| [T144 · 多段调用关系能否拼成一条证据](#d03-t144) | 推演 |
| [T145 · 逐行匹配会读完整份清单吗](#d03-t145) | 案例 |
| [T146 · 根目录的一行能表示几层路径](#d03-t146) | 原理 |
| [T147 · 旧版根目录表述怎样通过核验](#d03-t147) | 阶段记录 |
| [T148 · 截断清单还能证明哪些事实](#d03-t148) | 推演 |
| [T149 · 从候选正文到已核验的路径](#d03-t149) | 原理 |

<a name="d03-t131"></a>

### T131 · 三行清单能确认哪些路径

**案例**　从可见条目能确认 compose/ 位于根目录，核实其中的文件还要读取下一层目录。

![T131 三行清单能确认哪些路径](../assets/dialogue/09-facts/T131.png)

[PNG 原图](../assets/dialogue/09-facts/T131.png) · [对应记录](../../../../PROGRESS.md#d03-tree-support-exercise) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T131 文字图源</summary>

```text
Path: "."
Text:
    README.md
    compose/
    schema/

Truncated: false
```

</details>

<a name="d03-t132"></a>

### T132 · 可见条目超过一百项会怎样

**推演**　假设授权过滤、排序和去重后还剩一百五十项，工具保留前一百项并标记截断。

![T132 可见条目超过一百项会怎样](../assets/dialogue/09-facts/T132.png)

[PNG 原图](../assets/dialogue/09-facts/T132.png) · [对应记录](../../../../PROGRESS.md#d03-tree-support) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T132 文字图源</summary>

```text
原始数据（150 项）
        │
        ├── 前 100 项 → ToolResult → 模型可见
        │
        └── 后 50 项  → 被截断 → 模型不可见
```

</details>

<a name="d03-m31"></a>

### M31 · 目录证据为何可能不完整

**原理**　图中假设过滤后有可见项。若一项也没有，完整清单返回 EMPTY，截断清单返回 UNAVAILABLE，两者都不产生证据。

![M31 目录证据为何可能不完整](../assets/dialogue/09-facts/M31-truncate.png)

[PNG 原图](../assets/dialogue/09-facts/M31-truncate.png) · [Mermaid 源文件](../assets/dialogue/09-facts/M31-truncate.mmd) · [对应记录](../../../../PROGRESS.md#d03-tree-support) · [本组目录](#d03-09-facts)

<a name="d03-t133"></a>

### T133 · 未截断时能排除隐藏目录吗

**反例**　假设只授权图中三项，原始目录有无 workflow/ 都会返回同一份清单。

![T133 未截断时能排除隐藏目录吗](../assets/dialogue/09-facts/T133.png)

[PNG 原图](../assets/dialogue/09-facts/T133.png) · [对应记录](../../../../PROGRESS.md#d03-tree-support) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T133 文字图源</summary>

```text
README.md
compose/
schema/

Truncated = false
```

</details>

<a name="d03-t134"></a>

### T134 · 为什么只匹配路径会误判

> **收尾核对**　语义上提到了正确路径仍可能因措辞不匹配而被移除。现行核验要求可由清单构造的完整句子。 [查看现行流程](../05-answer.md#fact)

**反例**　三句话都包含相同路径，仅 A 的存在判断有据，应用还会核对完整句式。

![T134 为什么只匹配路径会误判](../assets/dialogue/09-facts/T134.png)

[PNG 原图](../assets/dialogue/09-facts/T134.png) · [对应记录](../../../../PROGRESS.md#d03-tree-support-exercise) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T134 文字图源</summary>

```text
A：根目录存在 compose/。
B：根目录不存在 compose/。
C：根目录存在 compose/，其内部采用 DAG 并发调度。
```

</details>

<a name="d03-t135"></a>

### T135 · 应用怎样从目录证据生成结论

**阶段记录**　图中的设计已落地，应用从被引清单还原标准句，匹配成功后再附上锁定版本和证据定位。

![T135 应用怎样从目录证据生成结论](../assets/dialogue/09-facts/T135.png)

[PNG 原图](../assets/dialogue/09-facts/T135.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T135 文字图源</summary>

```text
模型提出候选结论
        ↓
应用获取本次引用的真实目录证据
        ↓
确定能够核实的目录事实
        ↓
根据已核实事实组织回答
        ↓
附上应用绑定的仓库、SHA 和证据
```

</details>

<a name="d03-t136"></a>

### T136 · 查证子目录文件该引用哪份清单

**案例**　确认 compose/tool_node.go 存在要引用 E2，同时附上无法直接证明该文件的 E1 会使整条结论被移除。

![T136 查证子目录文件该引用哪份清单](../assets/dialogue/09-facts/T136.png)

[PNG 原图](../assets/dialogue/09-facts/T136.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T136 文字图源</summary>

```text
E1
Path: .
Text:
    README.md
    compose/
    schema/

E2
Path: compose
Text:
    tool_node.go
```

</details>

<a name="d03-m32"></a>

### M32 · 什么证据足以确认路径存在

**原理**　逐份核对版本、父目录和直接子项。若有结论且每条都含未知编号，返回引用错误。编号可查但材料不足时，移除对应结论并说明缺口。

![M32 什么证据足以确认路径存在](../assets/dialogue/09-facts/M32-facts.png)

[PNG 原图](../assets/dialogue/09-facts/M32-facts.png) · [Mermaid 源文件](../assets/dialogue/09-facts/M32-facts.mmd) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<a name="d03-t137"></a>

### T137 · 相同路径为何会得出相反结论

**反例**　否定句也包含完整的肯定句，应用从真实条目构造标准句，再与候选整句匹配。

![T137 相同路径为何会得出相反结论](../assets/dialogue/09-facts/T137.png)

[PNG 原图](../assets/dialogue/09-facts/T137.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T137 文字图源</summary>

```text
存在路径「compose/」

不存在路径「compose/」
```

</details>

<a name="d03-t138"></a>

### T138 · 第二次生成格式出错后还剩什么

**案例**　假设已查根目录一次并生成两次，任务还剩四次生成和十一次执行，完整配对与 E1 继续保留。

![T138 第二次生成格式出错后还剩什么](../assets/dialogue/09-facts/T138.png)

[PNG 原图](../assets/dialogue/09-facts/T138.png) · [对应记录](../../../../PROGRESS.md#d03-format-exercise) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T138 文字图源</summary>

```text
初始模型预算：6
剩余模型预算：4
剩余工具预算：11

消息历史：
user → assistant(call_001) → tool(call_001, E1)
```

</details>

<a name="d03-t139"></a>

### T139 · 两层查询怎样关联调用和证据

**案例**　先按调用编号找到各自的工具结果，再沿 E1 和 E2 分别回查根目录与子目录。

![T139 两层查询怎样关联调用和证据](../assets/dialogue/09-facts/T139.png)

[PNG 原图](../assets/dialogue/09-facts/T139.png) · [对应记录](../../../../PROGRESS.md#d03-answer-pairing) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T139 文字图源</summary>

```text
call_001 → list_tree(".")       → E1
call_002 → list_tree("compose") → E2
```

</details>

<a name="d03-m33"></a>

### M33 · 从候选结论追到一行目录记录

**原理**　追踪一条引用合法的结论，逐份检查材料，逐行构造路径。命中后由应用输出标准句。

![M33 从候选结论追到一行目录记录](../assets/dialogue/09-facts/M33-fact-chain.png)

[PNG 原图](../assets/dialogue/09-facts/M33-fact-chain.png) · [Mermaid 源文件](../assets/dialogue/09-facts/M33-fact-chain.mmd) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<a name="d03-t140"></a>

### T140 · 怎样逐层核验一条路径结论

**原理**　逐条检查结论，对其中每份不重复的引用逐行查找，任一来源无法支持该路径就移除结论。

![T140 怎样逐层核验一条路径结论](../assets/dialogue/09-facts/T140.png)

[PNG 原图](../assets/dialogue/09-facts/T140.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T140 文字图源</summary>

```text
遍历所有结论
    └── 遍历当前结论引用的所有证据
            └── 遍历当前证据中的所有目录条目
```

</details>

<a name="d03-t141"></a>

### T141 · 移除第二条结论后怎样保留顺序

**案例**　核验后第一条和第三条仍按原序排列，应用在原有缺口后补充第二条被移除的原因。

![T141 移除第二条结论后怎样保留顺序](../assets/dialogue/09-facts/T141.png)

[PNG 原图](../assets/dialogue/09-facts/T141.png) · [对应记录](../../../../PROGRESS.md#d03-citations) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T141 文字图源</summary>

```text
candidate                    checked
模型提交的候选                 应用核验后的候选

Claim 1  ✓                   Claim 1
Claim 2  ✗                   Claim 3
Claim 3  ✓
                             Unknowns
Unknowns                     原始缺口
原始缺口                      Claim 2 的问题
```

</details>

<a name="d03-t142"></a>

### T142 · 为什么先给空切片预留容量

**案例**　假设有十条候选，核验结果先预留十个位置，长度从零开始，仅追加通过核验的结论。

![T142 为什么先给空切片预留容量](../assets/dialogue/09-facts/T142.png)

[PNG 原图](../assets/dialogue/09-facts/T142.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T142 文字图源</summary>

```text
len = 0
cap = 10
```

</details>

<a name="d03-t143"></a>

### T143 · 不同仓库有同名目录能共用证据吗

**反例**　图中假设两仓都有 compose/，程序仍逐份核对仓库名和锁定提交，防止跨仓误引。

![T143 不同仓库有同名目录能共用证据吗](../assets/dialogue/09-facts/T143.png)

[PNG 原图](../assets/dialogue/09-facts/T143.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T143 文字图源</summary>

```text
cloudwego/eino
    └── compose/

Tencent/WeKnora
    └── compose/
```

</details>

<a name="d03-t144"></a>

### T144 · 多段调用关系能否拼成一条证据

**推演**　图示是假设的源码核验场景，若要说明间接调用须逐段核对，D03 只核验目录路径的存在。

![T144 多段调用关系能否拼成一条证据](../assets/dialogue/09-facts/T144.png)

[PNG 原图](../assets/dialogue/09-facts/T144.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T144 文字图源</summary>

```text
E1 → A 函数调用 B
E2 → B 函数调用 C
```

</details>

<a name="d03-t145"></a>

### T145 · 逐行匹配会读完整份清单吗

**案例**　图中列出可能读到的三行，若第二行已匹配 compose/ 的完整结论，函数会立即返回。

![T145 逐行匹配会读完整份清单吗](../assets/dialogue/09-facts/T145.png)

[PNG 原图](../assets/dialogue/09-facts/T145.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T145 文字图源</summary>

```text
第一次 entry = "README.md"
第二次 entry = "compose/"
第三次 entry = "schema/"
```

</details>

<a name="d03-t146"></a>

### T146 · 根目录的一行能表示几层路径

**原理**　根目录证据每行只允许一个直接子项，含多层路径的条目会在核验时跳过。

![T146 根目录的一行能表示几层路径](../assets/dialogue/09-facts/T146.png)

[PNG 原图](../assets/dialogue/09-facts/T146.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T146 文字图源</summary>

```text
list_tree(".")

允许返回
├── README.md
├── compose/
└── schema/
```

</details>

<a name="d03-t147"></a>

### T147 · 旧版根目录表述怎样通过核验

**阶段记录**　当前仍兼容图中两种旧写法，只有与根目录实际条目完整匹配时才转换为标准路径句。

![T147 旧版根目录表述怎样通过核验](../assets/dialogue/09-facts/T147.png)

[PNG 原图](../assets/dialogue/09-facts/T147.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T147 文字图源</summary>

```text
根目录有 compose/

compose 位于根目录下的 compose/
```

</details>

<a name="d03-t148"></a>

### T148 · 截断清单还能证明哪些事实

**推演**　假设 workflow/ 落在截断部分，已列出的 compose/ 仍可核实，缺失条目的存在性仍未知。

![T148 截断清单还能证明哪些事实](../assets/dialogue/09-facts/T148.png)

[PNG 原图](../assets/dialogue/09-facts/T148.png) · [对应记录](../../../../PROGRESS.md#d03-tree-support-exercise) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T148 文字图源</summary>

```text
实际目录
├── README.md
├── compose/
├── schema/
├── ...
└── workflow/

返回清单
├── README.md
├── compose/
├── schema/
└── ...

Truncated = true
```

</details>

<a name="d03-t149"></a>

### T149 · 从候选正文到已核验的路径

**原理**　沿调用顺序检查正文结构、任务内编号、每份材料的来源，再逐项匹配清单能直接证明的路径。

![T149 从候选正文到已核验的路径](../assets/dialogue/09-facts/T149.png)

[PNG 原图](../assets/dialogue/09-facts/T149.png) · [对应记录](../../../../PROGRESS.md#d03-tree-fact) · [本组目录](#d03-09-facts)

<details>
<summary>展开 T149 文字图源</summary>

```text
模型生成候选答案
        │
        ▼
parseAnswerCandidate
结构是否合法？
        │
        ▼
checkCitations
引用来源是否真实存在？
        │
        ▼
treeFactText
所有引用能否支持同一事实？
        │
        ▼
matchTreeEntry
单份材料能否直接证明路径？
        │
        ▼
经过应用核验的候选答案
```

</details>

---

上一组 [08 · 候选答案、引用与配对](08-candidates.md) · [返回 D03 图册](../diagrams.md) · 下一组 [10 · 格式修正、停止与交付](10-delivery.md)
