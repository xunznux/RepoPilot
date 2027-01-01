# D03 对话图册 · 05 · 整轮预检、串行执行与预算

上一组 [04 · 消息转换与证据编号](04-evidence.md) · [返回 D03 图册](../diagrams.md) · 下一组 [06 · 参数修正、超时与重试](06-retry.md)

对照第二项参数错误和越权两条路径，逐项核对额度、编号、消息与证据。

**对照开发记录中的流程**　[整轮预检](../../../../PROGRESS.md#d03-batch) · [四类状态的更新时间](../../../../PROGRESS.md#d03-state-timing)

<a name="d03-05-round"></a>

## 本组 16 张图

| 图号与内容 | 类型 |
| --- | --- |
| [T077 · 第二项工具未知时首项能执行吗](#d03-t077) | 反例 |
| [T078 · 只回填未知工具会漏掉哪项](#d03-t078) | 反例 |
| [M15 · 为什么执行前后都可能拒绝访问](#d03-m15) | 原理 |
| [T079 · 整轮调用如何生成有序执行计划](#d03-t079) | 原理 |
| [T080 · 第二项失败会影响哪些状态](#d03-t080) | 推演 |
| [T081 · 第二项在读取前失败为何仍扣费](#d03-t081) | 案例 |
| [M16 · 一批结果何时写入正式历史](#d03-m16) | 原理 |
| [T082 · 漏传路径后模型收到哪五条消息](#d03-t082) | 实测 |
| [T083 · 第二项越权后保留什么](#d03-t083) | 案例 |
| [T084 · 从手动串联到再次请求模型](#d03-t084) | 阶段记录 |
| [T085 · 第六次生成若继续查目录](#d03-t085) | 反例 |
| [T086 · 工具额度归零后还能回答吗](#d03-t086) | 推演 |
| [M17 · 末轮生成还能调用工具吗](#d03-m17) | 阶段记录 |
| [T087 · 两次根目录查询如何共用 E1](#d03-t087) | 实测 |
| [T088 · 连续两次参数错误后还能再查吗](#d03-t088) | 推演 |
| [T089 · 原生循环怎样走到候选答案](#d03-t089) | 阶段记录 |

<a name="d03-t077"></a>

### T077 · 第二项工具未知时首项能执行吗

**反例**　第二项名称未开放或注册表缺少实现都会使整批预检失败，第一项也不会进入执行。

![T077 第二项工具未知时首项能执行吗](../assets/dialogue/05-round/T077.png)

[PNG 原图](../assets/dialogue/05-round/T077.png) · [对应记录](../../../../PROGRESS.md#d03-batch) · [本组目录](#d03-05-round)

<details>
<summary>展开 T077 文字图源</summary>

```text
call_001 → list_tree(".")
call_002 → unknown_tool()
```

</details>

<a name="d03-t078"></a>

### T078 · 只回填未知工具会漏掉哪项

**反例**　图中只给第二项回了错误，第一项失去对应结果，当前预检直接拒绝整批并停止发送。

![T078 只回填未知工具会漏掉哪项](../assets/dialogue/05-round/T078.png)

[PNG 原图](../assets/dialogue/05-round/T078.png) · [对应记录](../../../../PROGRESS.md#d03-p02) · [本组目录](#d03-05-round)

<details>
<summary>展开 T078 文字图源</summary>

```text
assistant
    tool_calls:
        call_001
        call_002

tool
    tool_call_id: call_002
    content: 工具不存在
```

</details>

<a name="d03-m15"></a>

### M15 · 为什么执行前后都可能拒绝访问

> **收尾核对**　格式和授权可以提前判断。检查各层目录项类型时可能先从缓存或 GitHub 读取祖先树。 [查看现行流程](../03-tools.md#tree)

**原理**　先看本地可判断的授权，再看逐段定位和远端响应。图中省略了缓存命中时无需发起新 GET 的分支。

![M15 为什么执行前后都可能拒绝访问](../assets/dialogue/05-round/M15-authorization.png)

[PNG 原图](../assets/dialogue/05-round/M15-authorization.png) · [Mermaid 源文件](../assets/dialogue/05-round/M15-authorization.mmd) · [对应记录](../../../../PROGRESS.md#d03-batch) · [本组目录](#d03-05-round)

<a name="d03-t079"></a>

### T079 · 整轮调用如何生成有序执行计划

**原理**　沿调用顺序核对开放名称与工具实现，全部通过才登记新编号，实际进入工具前才扣额度。

![T079 整轮调用如何生成有序执行计划](../assets/dialogue/05-round/T079.png)

[PNG 原图](../assets/dialogue/05-round/T079.png) · [对应记录](../../../../PROGRESS.md#d03-batch) · [本组目录](#d03-05-round)

<details>
<summary>展开 T079 文字图源</summary>

```text
检查 context
    ↓
检查整轮预算
    ↓
复制历史 ID 集合
    ↓
校验同轮和跨轮 ID
    ↓
逐项检查候选名称和 Registry
    ↓
绑定原始调用与工具实现
    ↓
全部成功后更新正式 ID 集合
    ↓
返回有序执行计划
```

</details>

<a name="d03-t080"></a>

### T080 · 第二项失败会影响哪些状态

**推演**　假设根目录查询成功，分别让第二项漏传路径或越权，观察已扣额度、调用编号和暂存证据的去向。

![T080 第二项失败会影响哪些状态](../assets/dialogue/05-round/T080.png)

[PNG 原图](../assets/dialogue/05-round/T080.png) · [对应记录](../../../../PROGRESS.md#d03-state-exercise) · [本组目录](#d03-05-round)

<details>
<summary>展开 T080 文字图源</summary>

```text
call_001 → list_tree(".")
call_002 → list_tree(...)
```

</details>

<a name="d03-t081"></a>

### T081 · 第二项在读取前失败为何仍扣费

**案例**　两项都已进入工具执行，第二项在参数或权限检查时失败，剩余三次额度，目录实际只读了一次。

![T081 第二项在读取前失败为何仍扣费](../assets/dialogue/05-round/T081.png)

[PNG 原图](../assets/dialogue/05-round/T081.png) · [对应记录](../../../../PROGRESS.md#d03-state-timing) · [本组目录](#d03-05-round)

<details>
<summary>展开 T081 文字图源</summary>

```text
初始额度                    5
    ↓
执行 call_001               4
    ↓
执行 call_002               3
    ↓
发现参数非法或越权           3
```

</details>

<a name="d03-m16"></a>

### M16 · 一批结果何时写入正式历史

**原理**　预检通过即登记整批 ID，每次执行前扣额度。整轮完成才一起更新历史与证据。中途终止会丢弃暂存结果，已登记的 ID 和已扣额度保留。

![M16 一批结果何时写入正式历史](../assets/dialogue/05-round/M16-publish.png)

[PNG 原图](../assets/dialogue/05-round/M16-publish.png) · [Mermaid 源文件](../assets/dialogue/05-round/M16-publish.mmd) · [对应记录](../../../../PROGRESS.md#d03-state-timing) · [本组目录](#d03-05-round)

<a name="d03-t082"></a>

### T082 · 漏传路径后模型收到哪五条消息

**实测**　本地模拟请求中第一项带回 E1，第二项按原编号给出参数提示，系统消息只在发请求时加入。

![T082 漏传路径后模型收到哪五条消息](../assets/dialogue/05-round/T082.png)

[PNG 原图](../assets/dialogue/05-round/T082.png) · [对应记录](../../../../PROGRESS.md#d03-tool-round-tests) · [本组目录](#d03-05-round)

<details>
<summary>展开 T082 文字图源</summary>

```text
messages[0]  system
messages[1]  user
messages[2]  assistant
               call_001 → list_tree({"path":"."})
               call_002 → list_tree({})

messages[3]  tool
               ToolCallID = call_001
               Code       = OK
               Evidence   = E1

messages[4]  tool
               ToolCallID = call_002
               Code       = BAD_ARGS
               Retryable  = true
               Evidence   = []
```

</details>

<a name="d03-t083"></a>

### T083 · 第二项越权后保留什么

**案例**　图中两条消息是首个请求，当前任务历史只留用户问题，两次扣费与编号保留，本轮证据全部丢弃。

![T083 第二项越权后保留什么](../assets/dialogue/05-round/T083.png)

[PNG 原图](../assets/dialogue/05-round/T083.png) · [对应记录](../../../../PROGRESS.md#d03-state-exercise) · [本组目录](#d03-05-round)

<details>
<summary>展开 T083 文字图源</summary>

```text
messages[0]  system
messages[1]  user

剩余工具额度：3
已登记调用 ID：2
正式证据数量：0
模型请求次数：1
```

</details>

<a name="d03-t084"></a>

### T084 · 从手动串联到再次请求模型

**阶段记录**　当时由测试手工触发后续请求，现由原生循环在整轮历史和证据更新后自动发起下一次生成。

![T084 从手动串联到再次请求模型](../assets/dialogue/05-round/T084.png)

[PNG 原图](../assets/dialogue/05-round/T084.png) · [对应记录](../../../../PROGRESS.md#d03-loop) · [本组目录](#d03-05-round)

<details>
<summary>展开 T084 文字图源</summary>

```text
Model.Generate
      ↓
classifyReply
      ↓
prepareBatch
      ↓
executeTool
      ↓
toolMessage
      ↓
更新消息历史和证据表
      ↓
再次 Model.Generate    ← 下一步
```

</details>

<a name="d03-t085"></a>

### T085 · 第六次生成若继续查目录

**反例**　假设六次生成已用完，刚取得的 E1 就无法再交给模型，当前最后一次生成会禁用工具。

![T085 第六次生成若继续查目录](../assets/dialogue/05-round/T085.png)

[PNG 原图](../assets/dialogue/05-round/T085.png) · [对应记录](../../../../PROGRESS.md#d03-model-budget) · [本组目录](#d03-05-round)

<details>
<summary>展开 T085 文字图源</summary>

```text
第六次 Generate
    ↓
模型请求 list_tree
    ↓
工具执行成功，取得 E1
    ↓
需要第七次 Generate 才能利用 E1
    ↓
模型预算不足
```

</details>

<a name="d03-t086"></a>

### T086 · 工具额度归零后还能回答吗

**推演**　假设已有 E1 且尚余两次生成，循环禁用工具，允许模型依据已有目录清单给出候选答案。

![T086 工具额度归零后还能回答吗](../assets/dialogue/05-round/T086.png)

[PNG 原图](../assets/dialogue/05-round/T086.png) · [对应记录](../../../../PROGRESS.md#d03-budget-exercise) · [本组目录](#d03-05-round)

<details>
<summary>展开 T086 文字图源</summary>

```text
工具余额 = 0
模型余额 = 2
已有证据 = E1，包含 compose/

        ↓ 禁用工具

Generate(messages)

        ↓

生成基于 E1 的候选答案
```

</details>

<a name="d03-m17"></a>

### M17 · 末轮生成还能调用工具吗

**阶段记录**　模型只剩一次或工具耗尽时保留生成机会。图中停在返回候选的阶段，后续还增加了引用核验和格式修正。

![M17 末轮生成还能调用工具吗](../assets/dialogue/05-round/M17-budget.png)

[PNG 原图](../assets/dialogue/05-round/M17-budget.png) · [Mermaid 源文件](../assets/dialogue/05-round/M17-budget.mmd) · [对应记录](../../../../PROGRESS.md#d03-loop) · [本组目录](#d03-05-round)

<a name="d03-t087"></a>

### T087 · 两次根目录查询如何共用 E1

**实测**　本地模拟服务收到五条消息，两条工具结果按各自调用编号回填，相同的根目录证据只登记一次。

![T087 两次根目录查询如何共用 E1](../assets/dialogue/05-round/T087.png)

[PNG 原图](../assets/dialogue/05-round/T087.png) · [对应记录](../../../../PROGRESS.md#d03-loop-tests) · [本组目录](#d03-05-round)

<details>
<summary>展开 T087 文字图源</summary>

```text
messages[0] system
messages[1] user
messages[2] assistant
              ├─ call_001 → list_tree(".")
              └─ call_002 → list_tree(".")
messages[3] tool → call_001 → OK → E1
messages[4] tool → call_002 → OK → E1
```

</details>

<a name="d03-t088"></a>

### T088 · 连续两次参数错误后还能再查吗

**推演**　假设第三次调用终于传对路径，前两次错误已用尽修正机会，此时即使模型提出新调用也会被拒绝。

![T088 连续两次参数错误后还能再查吗](../assets/dialogue/05-round/T088.png)

[PNG 原图](../assets/dialogue/05-round/T088.png) · [对应记录](../../../../PROGRESS.md#d03-correction-exercise) · [本组目录](#d03-05-round)

<details>
<summary>展开 T088 文字图源</summary>

```text
第一轮
call_001 → list_tree({})
返回 BAD_ARGS，缺少 path

第二轮
call_002 → list_tree({"path":123})
返回 BAD_ARGS，path 类型错误

第三轮
call_003 → list_tree({"path":"."})
```

</details>

<a name="d03-t089"></a>

### T089 · 原生循环怎样走到候选答案

**阶段记录**　图中流程停在取得候选的阶段，当前还要解析结构、反查引用并核实清单能否直接证明所写路径。

![T089 原生循环怎样走到候选答案](../assets/dialogue/05-round/T089.png)

[PNG 原图](../assets/dialogue/05-round/T089.png) · [对应记录](../../../../PROGRESS.md#d03-loop) · [本组目录](#d03-05-round)

<details>
<summary>展开 T089 文字图源</summary>

```text
模型生成
    ↓
判断回复类型
    ↓
整轮调用预检
    ↓
串行执行工具
    ↓
登记证据
    ↓
回填完整消息
    ↓
再次请求模型
    ↓
获得候选答案
```

</details>

---

上一组 [04 · 消息转换与证据编号](04-evidence.md) · [返回 D03 图册](../diagrams.md) · 下一组 [06 · 参数修正、超时与重试](06-retry.md)
