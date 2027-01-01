# D03 对话图册 · 04 · 消息转换与证据编号

上一组 [03 · 调用编号、并发与会话](03-identity.md) · [返回 D03 图册](../diagrams.md) · 下一组 [05 · 整轮预检、串行执行与预算](05-round.md)

跟踪工具的 Go 返回值怎样变成 tool 消息，分清调用编号与证据编号。

**对照开发记录中的流程**　[调用编号与证据编号](../../../../PROGRESS.md#d03-tool-message) · [两条消息如何复用证据](../../../../PROGRESS.md#d03-evidence)

<a name="d03-04-evidence"></a>

## 本组 14 张图

| 图号与内容 | 类型 |
| --- | --- |
| [M09 · 命令、运行时和适配器怎样分工](#d03-m09) | 阶段记录 |
| [M10 · 从工具结果到下一次模型请求](#d03-m10) | 原理 |
| [T069 · WeKnora 怎样写回一轮工具结果](#d03-t069) | 原理 |
| [T070 · 目录清单何时标记截断](#d03-t070) | 原理 |
| [M11 · 模型怎样修正缺失的 path](#d03-m11) | 案例 |
| [T071 · 单条工具消息转换完成时的进度](#d03-t071) | 阶段记录 |
| [M12 · 哪些证据字段会发给模型](#d03-m12) | 原理 |
| [T072 · 根目录里的隐藏项去了哪里](#d03-t072) | 案例 |
| [M13 · call_001 和 E7 分别指向哪里](#d03-m13) | 案例 |
| [T073 · 两次根目录查询要几个编号](#d03-t073) | 推演 |
| [T074 · 工具各自从 E1 编号会怎样](#d03-t074) | 反例 |
| [M14 · 两次同参查询能否复用 E1](#d03-m14) | 案例 |
| [T075 · 证据编号何时正式生效](#d03-t075) | 原理 |
| [T076 · 根目录与子目录能否一起启动](#d03-t076) | 推演 |

<a name="d03-m09"></a>

### M09 · 命令、运行时和适配器怎样分工

> **收尾核对**　本图保留绘图时的进度。ask 分发、装配、命令输出和同轮双调用回放现已验收。 [查看现行流程](../README.md#entry)

**阶段记录**　虚线保留当时尚待接入的部分。当时运行入口已离线验证，命令分发尚未接入。底部契约由多层共同使用。

![M09 命令、运行时和适配器怎样分工](../assets/dialogue/04-evidence/M09-layers.png)

[PNG 原图](../assets/dialogue/04-evidence/M09-layers.png) · [Mermaid 源文件](../assets/dialogue/04-evidence/M09-layers.mmd) · [对应记录](../../../../PROGRESS.md#d03-tool-message) · [本组目录](#d03-04-evidence)

<a name="d03-m10"></a>

### M10 · 从工具结果到下一次模型请求

**原理**　运行时先把原始调用与 Go 结果组合成 tool 消息，模型适配器再转换为服务商的请求格式。

![M10 从工具结果到下一次模型请求](../assets/dialogue/04-evidence/M10-translation.png)

[PNG 原图](../assets/dialogue/04-evidence/M10-translation.png) · [Mermaid 源文件](../assets/dialogue/04-evidence/M10-translation.mmd) · [对应记录](../../../../PROGRESS.md#d03-tool-message) · [本组目录](#d03-04-evidence)

<a name="d03-t069"></a>

### T069 · WeKnora 怎样写回一轮工具结果

**原理**　沿普通工具分支看执行记录如何重建助手消息，RepoPilot 在相同位置保留原始助手消息并按原编号配对。

![T069 WeKnora 怎样写回一轮工具结果](../assets/dialogue/04-evidence/T069.png)

[PNG 原图](../assets/dialogue/04-evidence/T069.png) · [对应记录](../../../../PROGRESS.md#d03-tool-round) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T069 文字图源</summary>

```text
执行本轮工具
    ↓
保存本轮执行记录
    ↓
追加 assistant 调用消息
    ↓
遍历本轮工具调用
    ↓
转换成模型可见的结果正文
    ↓
用原调用 ID 构造 tool 消息
    ↓
追加到消息历史
```

</details>

<a name="d03-t070"></a>

### T070 · 目录清单何时标记截断

**原理**　可见子项排序去重后最多保留一百项，上游已截断时即使只剩一项也要保留截断标记。

![T070 目录清单何时标记截断](../assets/dialogue/04-evidence/T070.png)

[PNG 原图](../assets/dialogue/04-evidence/T070.png) · [对应记录](../../../../PROGRESS.md#d03-tool-message) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T070 文字图源</summary>

```text
权限过滤
    ↓
排序
    ↓
去重
    ↓
最多保留 100 项
    ↓
设置 Truncated
```

</details>

<a name="d03-m11"></a>

### M11 · 模型怎样修正缺失的 path

**案例**　第一次参数为空，应用按 call_001 回填字段提示。模型另发 call_002，成功查证后才可以引用材料。

![M11 模型怎样修正缺失的 path](../assets/dialogue/04-evidence/M11-bad-args.png)

[PNG 原图](../assets/dialogue/04-evidence/M11-bad-args.png) · [Mermaid 源文件](../assets/dialogue/04-evidence/M11-bad-args.mmd) · [对应记录](../../../../PROGRESS.md#d03-correction) · [本组目录](#d03-04-evidence)

<a name="d03-t071"></a>

### T071 · 单条工具消息转换完成时的进度

**阶段记录**　勾选项记录单条转换刚完成的阶段，随后已接入整轮预检、串行执行、证据登记和答案核验。

![T071 单条工具消息转换完成时的进度](../assets/dialogue/04-evidence/T071.png)

[PNG 原图](../assets/dialogue/04-evidence/T071.png) · [对应记录](../../../../PROGRESS.md#d03-tool-message-tests) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T071 文字图源</summary>

```text
模型返回 assistant 消息
    ↓
✅ 单轮回复分类
    ↓
✅ 同轮调用 ID 校验
    ↓
✅ 跨轮调用 ID 校验
    ↓
⬜ Registry 查找与串行执行
    ↓
⬜ 任务级证据登记
    ↓
✅ ToolResult 转换为 tool 消息 ← 本步完成
    ↓
⬜ 更新完整消息历史
    ↓
⬜ 再次调用模型
    ↓
⬜ 最终回答与证据校验
```

</details>

<a name="d03-m12"></a>

### M12 · 哪些证据字段会发给模型

**原理**　沿白名单分支找目录定位与正文。工具消息不携带内部排名、源码符号或链接。

![M12 哪些证据字段会发给模型](../assets/dialogue/04-evidence/M12-fields.png)

[PNG 原图](../assets/dialogue/04-evidence/M12-fields.png) · [Mermaid 源文件](../assets/dialogue/04-evidence/M12-fields.mmd) · [对应记录](../../../../PROGRESS.md#d03-tool-message) · [本组目录](#d03-04-evidence)

<a name="d03-t072"></a>

### T072 · 根目录里的隐藏项去了哪里

**案例**　图中三项来自模拟读取器，按本例授权过滤后，模型只能看到 compose/ 和 schema/。

![T072 根目录里的隐藏项去了哪里](../assets/dialogue/04-evidence/T072.png)

[PNG 原图](../assets/dialogue/04-evidence/T072.png) · [对应记录](../../../../PROGRESS.md#d03-tool-message-tests) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T072 文字图源</summary>

```text
schema/
hidden/
compose/
```

</details>

<a name="d03-m13"></a>

### M13 · call_001 和 E7 分别指向哪里

**案例**　外层编号定位助手发起的调用，正文编号供答案引用。E7 是转换示例中预先给定的值。

![M13 call_001 和 E7 分别指向哪里](../assets/dialogue/04-evidence/M13-two-ids.png)

[PNG 原图](../assets/dialogue/04-evidence/M13-two-ids.png) · [Mermaid 源文件](../assets/dialogue/04-evidence/M13-two-ids.mmd) · [对应记录](../../../../PROGRESS.md#d03-answer-pairing) · [本组目录](#d03-04-evidence)

<a name="d03-t073"></a>

### T073 · 两次根目录查询要几个编号

**推演**　同一任务内两个调用分别回填，仓库、版本、目录、可见内容和截断状态相同的目录证据可共用 E1。

![T073 两次根目录查询要几个编号](../assets/dialogue/04-evidence/T073.png)

[PNG 原图](../assets/dialogue/04-evidence/T073.png) · [对应记录](../../../../PROGRESS.md#d03-evidence) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T073 文字图源</summary>

```text
call_001 → list_tree({"path":"."})
call_002 → list_tree({"path":"."})
```

</details>

<a name="d03-t074"></a>

### T074 · 工具各自从 E1 编号会怎样

**反例**　假设三个工具各自编号，同一任务的 E1 将指向三份材料，当前由任务统一给目录证据编号。

![T074 工具各自从 E1 编号会怎样](../assets/dialogue/04-evidence/T074.png)

[PNG 原图](../assets/dialogue/04-evidence/T074.png) · [对应记录](../../../../PROGRESS.md#d03-evidence) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T074 文字图源</summary>

```text
list_tree      → E1 → 根目录清单
read_file      → E1 → 源码内容
search_issues  → E1 → Issue 记录
```

</details>

<a name="d03-m14"></a>

### M14 · 两次同参查询能否复用 E1

**案例**　图中两支表示两项请求，D03 串行执行，分别按原调用编号回填。来源、可见内容和截断状态都相同时才复用 E1。

![M14 两次同参查询能否复用 E1](../assets/dialogue/04-evidence/M14-reuse.png)

[PNG 原图](../assets/dialogue/04-evidence/M14-reuse.png) · [Mermaid 源文件](../assets/dialogue/04-evidence/M14-reuse.mmd) · [对应记录](../../../../PROGRESS.md#d03-evidence) · [本组目录](#d03-04-evidence)

<a name="d03-t075"></a>

### T075 · 证据编号何时正式生效

> **收尾核对**　图中单项成功后的登记只发生在本轮副本。正式证据表与完整消息在整轮通过后才一起更新。 [查看现行流程](../review.md#timing)

**原理**　图中成功只更新当前工作副本，整轮所有消息均可回填且任务仍有效时才更新正式证据表。

![T075 证据编号何时正式生效](../assets/dialogue/04-evidence/T075.png)

[PNG 原图](../assets/dialogue/04-evidence/T075.png) · [对应记录](../../../../PROGRESS.md#d03-state-timing) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T075 文字图源</summary>

```text
复制现有状态
    ↓
尝试分配编号
    ↓
校验结果并编码消息
    ├── 失败 → 丢弃副本
    └── 成功 → 更新正式证据表
```

</details>

<a name="d03-t076"></a>

### T076 · 根目录与子目录能否一起启动

**推演**　假设模型同轮提出这两项，先核对整批额度、调用编号和工具可用性，目录权限留到逐项执行时检查。

![T076 根目录与子目录能否一起启动](../assets/dialogue/04-evidence/T076.png)

[PNG 原图](../assets/dialogue/04-evidence/T076.png) · [对应记录](../../../../PROGRESS.md#d03-batch) · [本组目录](#d03-04-evidence)

<details>
<summary>展开 T076 文字图源</summary>

```text
call_001 → list_tree({"path":"."})
call_002 → list_tree({"path":"compose"})
```

</details>

---

上一组 [03 · 调用编号、并发与会话](03-identity.md) · [返回 D03 图册](../diagrams.md) · 下一组 [05 · 整轮预检、串行执行与预算](05-round.md)
