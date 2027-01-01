# D03 对话图册 · 07 · 限流、缓存与系统指令

上一组 [06 · 参数修正、超时与重试](06-retry.md) · [返回 D03 图册](../diagrams.md) · 下一组 [08 · 候选答案、引用与配对](08-candidates.md)

跟着一次 GitHub 限流检查等待期限和缓存，再看最后一轮的系统指令。

**对照开发记录中的流程**　[限流错误传递](../../../../PROGRESS.md#d03-rate-limit) · [限流期间的缓存命中](../../../../PROGRESS.md#d03-rate-limit-detail) · [系统消息重建](../../../../PROGRESS.md#d03-prompt)

<a name="d03-07-limits"></a>

## 本组 20 张图

| 图号与内容 | 类型 |
| --- | --- |
| [M22 · 收到 GitHub 429 后怎样回填](#d03-m22) | 案例 |
| [T105 · 更换调用编号能绕过限流吗](#d03-t105) | 推演 |
| [T106 · 两项工具如何共用一百二十秒](#d03-t106) | 实测 |
| [T107 · 首轮系统提示需要哪些信息](#d03-t107) | 阶段记录 |
| [M23 · 限流信息穿过哪些层](#d03-m23) | 原理 |
| [T108 · 怎样把重试日期换成等待秒数](#d03-t108) | 案例 |
| [T109 · 等待五秒还是等额度重置](#d03-t109) | 案例 |
| [M24 · 403 一定表示权限不足吗](#d03-m24) | 原理 |
| [T110 · 为何两个调用要共享限流期限](#d03-t110) | 推演 |
| [T111 · 只让首项退避会漏掉什么](#d03-t111) | 反例 |
| [T112 · 较短的限流提示能提前解限吗](#d03-t112) | 推演 |
| [T113 · 三次响应如何更新共享期限](#d03-t113) | 案例 |
| [T114 · 限流开始十秒后还要等多久](#d03-t114) | 推演 |
| [M25 · 共享读取器为什么需要同步](#d03-m25) | 原理 |
| [T115 · 限流期间缓存为何仍可读取](#d03-t115) | 原理 |
| [T116 · 如何沿错误链取回等待时长](#d03-t116) | 原理 |
| [T117 · 从服务端限流到应用决定重试](#d03-t117) | 原理 |
| [M26 · 每轮更新哪些系统指令](#d03-m26) | 原理 |
| [T118 · 还剩两次生成时模型能做什么](#d03-t118) | 实测 |
| [T119 · 最后一次生成为何还有十次工具额度](#d03-t119) | 实测 |

<a name="d03-m22"></a>

### M22 · 收到 GitHub 429 后怎样回填

**案例**　例中服务端要求等待五秒。时间或次数不足、重试后仍限流时，整轮完成才按原 ID 回填一次 UNAVAILABLE。等待中取消会终止整轮。

![M22 收到 GitHub 429 后怎样回填](../assets/dialogue/07-limits/M22-rate-limit.png)

[PNG 原图](../assets/dialogue/07-limits/M22-rate-limit.png) · [Mermaid 源文件](../assets/dialogue/07-limits/M22-rate-limit.mmd) · [对应记录](../../../../PROGRESS.md#d03-rate-limit) · [本组目录](#d03-07-limits)

<a name="d03-t105"></a>

### T105 · 更换调用编号能绕过限流吗

**推演**　若服务端给出正等待时长，同一读取器会在期限内拦住新网络请求，已授权的缓存命中仍可返回。

![T105 更换调用编号能绕过限流吗](../assets/dialogue/07-limits/T105.png)

[PNG 原图](../assets/dialogue/07-limits/T105.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T105 文字图源</summary>

```text
call_001 → 查询根目录 → 429

call_002 → 查询 compose
```

</details>

<a name="d03-t106"></a>

### T106 · 两项工具如何共用一百二十秒

**实测**　虚拟时钟下第一项等待九十秒后重试得到空集，第二项只剩三十秒，跳过另一次九十秒等待。

![T106 两项工具如何共用一百二十秒](../assets/dialogue/07-limits/T106.png)

[PNG 原图](../assets/dialogue/07-limits/T106.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-tests) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T106 文字图源</summary>

```text
任务开始               剩余 120 秒
    │
第一项等待 90 秒
    │
第一项重试成功          剩余 30 秒
    │
第二项要求等待 90 秒
    │
跳过第二项重试          剩余 30 秒
```

</details>

<a name="d03-t107"></a>

### T107 · 首轮系统提示需要哪些信息

> **收尾核对**　早期指令摘录仅用于说明预算。v4 在允许工具时另提示定位直接子项先查父目录。 [查看现行流程](../06-proof.md#live)

**阶段记录**　图中是早期简写，当前固定段含完整提交和授权路径，每轮另写包含本次生成在内的剩余额度。

![T107 首轮系统提示需要哪些信息](../assets/dialogue/07-limits/T107.png)

[PNG 原图](../assets/dialogue/07-limits/T107.png) · [对应记录](../../../../PROGRESS.md#d03-prompt) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T107 文字图源</summary>

```text
你是只读的开源代码研究助手。

当前仓库：cloudwego/eino
授权提交：2a53e467...
可用工具：list_tree
剩余模型请求次数：6
剩余工具调用次数：12
```

</details>

<a name="d03-m23"></a>

### M23 · 限流信息穿过哪些层

**原理**　沿执行顺序找出读取器、工具和循环各自处理的内容。箭头包含错误逐层返回和后续处理，不全是直接函数调用。

![M23 限流信息穿过哪些层](../assets/dialogue/07-limits/M23-rate-chain.png)

[PNG 原图](../assets/dialogue/07-limits/M23-rate-chain.png) · [Mermaid 源文件](../assets/dialogue/07-limits/M23-rate-chain.mmd) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<a name="d03-t108"></a>

### T108 · 怎样把重试日期换成等待秒数

**案例**　假设两个时刻处于同一天和同一时区，用允许重试时间减去接收时间，本例得到五秒。

![T108 怎样把重试日期换成等待秒数](../assets/dialogue/07-limits/T108.png)

[PNG 原图](../assets/dialogue/07-limits/T108.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T108 文字图源</summary>

```text
当前时间      12:00:00
允许重试时间  12:00:05
```

</details>

<a name="d03-t109"></a>

### T109 · 等待五秒还是等额度重置

**案例**　剩余额度为零时要核对重置时刻，本例三十秒后才重置，取两项提示中较长的等待时间。

![T109 等待五秒还是等额度重置](../assets/dialogue/07-limits/T109.png)

[PNG 原图](../assets/dialogue/07-limits/T109.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T109 文字图源</summary>

```text
当前时间             12:00:00
Retry-After          5 秒
Remaining            0
Reset                12:00:30
```

</details>

<a name="d03-m24"></a>

### M24 · 403 一定表示权限不足吗

**原理**　这是 GitHub 目录读取的错误分支。403 需要额外限流信号，模型服务返回的 429 另走依赖故障分类。

![M24 403 一定表示权限不足吗](../assets/dialogue/07-limits/M24-http-status.png)

[PNG 原图](../assets/dialogue/07-limits/M24-http-status.png) · [Mermaid 源文件](../assets/dialogue/07-limits/M24-http-status.mmd) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<a name="d03-t110"></a>

### T110 · 为何两个调用要共享限流期限

**推演**　两项查询可能共用读取器，若第一项因预算不足放弃等待，第二项发起新请求前仍要核对服务端期限。

![T110 为何两个调用要共享限流期限](../assets/dialogue/07-limits/T110.png)

[PNG 原图](../assets/dialogue/07-limits/T110.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T110 文字图源</summary>

```text
call_001 → list_tree(".")
call_002 → list_tree("compose")
```

</details>

<a name="d03-t111"></a>

### T111 · 只让首项退避会漏掉什么

**反例**　假设服务端要求等待超过一秒，后一项仍立即联网就可能再次受限，当前读取器会先检查共享期限。

![T111 只让首项退避会漏掉什么](../assets/dialogue/07-limits/T111.png)

[PNG 原图](../assets/dialogue/07-limits/T111.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T111 文字图源</summary>

```text
12:00:00  call_001 → GitHub → 429
12:00:01  call_002 → GitHub → 429
```

</details>

<a name="d03-t112"></a>

### T112 · 较短的限流提示能提前解限吗

**推演**　假设两个在途请求先后返回，第二个提示更早到期，读取器仍保留第一个请求给出的较晚期限。

![T112 较短的限流提示能提前解限吗](../assets/dialogue/07-limits/T112.png)

[PNG 原图](../assets/dialogue/07-limits/T112.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T112 文字图源</summary>

```text
请求 A 要求等待至 12:00:30
请求 B 要求等待至 12:00:10
```

</details>

<a name="d03-t113"></a>

### T113 · 三次响应如何更新共享期限

**案例**　图中初始值代表尚无等待要求，第二次响应保留已有期限，第三次响应再把期限延后十五秒。

![T113 三次响应如何更新共享期限](../assets/dialogue/07-limits/T113.png)

[PNG 原图](../assets/dialogue/07-limits/T113.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T113 文字图源</summary>

```text
初始值            00:00:00
收到 A            12:00:30
收到 B            12:00:30
收到 C 12:00:45   12:00:45
```

</details>

<a name="d03-t114"></a>

### T114 · 限流开始十秒后还要等多久

**推演**　读取器保存最早可再请求的时刻，若三十秒等待已过去十秒，新调用只需再等二十秒。

![T114 限流开始十秒后还要等多久](../assets/dialogue/07-limits/T114.png)

[PNG 原图](../assets/dialogue/07-limits/T114.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T114 文字图源</summary>

```text
第一次受到限流   12:00:00
要求等待         30 秒
until            12:00:30
```

</details>

<a name="d03-m25"></a>

### M25 · 共享读取器为什么需要同步

**原理**　两份任务状态各自独立，共用的读取器仍会更新缓存与限流期限。多任务共享要求注入的依赖支持并发。

![M25 共享读取器为什么需要同步](../assets/dialogue/07-limits/M25-reader.png)

[PNG 原图](../assets/dialogue/07-limits/M25-reader.png) · [Mermaid 源文件](../assets/dialogue/07-limits/M25-reader.mmd) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<a name="d03-t115"></a>

### T115 · 限流期间缓存为何仍可读取

**原理**　权限检查通过且所需对象全部命中缓存时无需联网，缺少对象时才在发起请求前检查限流期限。

![T115 限流期间缓存为何仍可读取](../assets/dialogue/07-limits/T115.png)

[PNG 原图](../assets/dialogue/07-limits/T115.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T115 文字图源</summary>

```text
ReadDir
   ↓
权限检查
   ↓
查询缓存
   ├── 命中 → 直接返回
   └── 未命中
          ↓
       getJSON
          ↓
       限流检查
          ├── 限流中 → 返回限流错误
          └── 已恢复 → HTTP GET
```

</details>

<a name="d03-t116"></a>

### T116 · 如何沿错误链取回等待时长

**原理**　工具用 errors.As 找到携带等待时长的结构化错误，底层限流原因仍可用 errors.Is 判断。

![T116 如何沿错误链取回等待时长](../assets/dialogue/07-limits/T116.png)

[PNG 原图](../assets/dialogue/07-limits/T116.png) · [对应记录](../../../../PROGRESS.md#d03-rate-limit-detail) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T116 文字图源</summary>

```text
fmt.Errorf 包装错误
        ↓ Unwrap
RateLimitError
        ↓ Unwrap
errRateLimited
```

</details>

<a name="d03-t117"></a>

### T117 · 从服务端限流到应用决定重试

**原理**　读取器解析响应头，工具保留限流类别和等待时长，原生循环结合剩余时间和次数决定是否重试。

![T117 从服务端限流到应用决定重试](../assets/dialogue/07-limits/T117.png)

[PNG 原图](../assets/dialogue/07-limits/T117.png) · [对应记录](../../../../PROGRESS.md#d03-p15) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T117 文字图源</summary>

```text
GitHub 适配层
    负责理解服务端要求

Tools 层
    负责转换为统一执行结果

Native 层
    负责根据任务资源决定是否执行
```

</details>

<a name="d03-m26"></a>

### M26 · 每轮更新哪些系统指令

**原理**　同一判断同时控制系统指令与工具选择。每次生成前重建 system，正式历史只追加完整的助手调用和工具结果。

![M26 每轮更新哪些系统指令](../assets/dialogue/07-limits/M26-system.png)

[PNG 原图](../assets/dialogue/07-limits/M26-system.png) · [Mermaid 源文件](../assets/dialogue/07-limits/M26-system.mmd) · [对应记录](../../../../PROGRESS.md#d03-prompt) · [本组目录](#d03-07-limits)

<a name="d03-t118"></a>

### T118 · 还剩两次生成时模型能做什么

> **收尾核对**　早期指令摘录仅用于说明预算。v4 在允许工具时另提示定位直接子项先查父目录。 [查看现行流程](../06-proof.md#live)

**实测**　本机实验将生成上限设为两次，首轮提示含本次请求，工具仍有十二次额度并允许调用。

![T118 还剩两次生成时模型能做什么](../assets/dialogue/07-limits/T118.png)

[PNG 原图](../assets/dialogue/07-limits/T118.png) · [对应记录](../../../../PROGRESS.md#d03-prompt-tests) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T118 文字图源</summary>

```text
模型请求剩余 2 次（含本次），工具执行剩余 12 次。
本轮允许调用工具，调用数量不得超过剩余工具执行次数。
```

</details>

<a name="d03-t119"></a>

### T119 · 最后一次生成为何还有十次工具额度

> **收尾核对**　早期指令摘录仅用于说明预算。v4 在允许工具时另提示定位直接子项先查父目录。 [查看现行流程](../06-proof.md#live)

**实测**　本机实验中首轮执行了两项工具，第二轮只剩一次生成，系统指令与协议选项都禁止继续调用。

![T119 最后一次生成为何还有十次工具额度](../assets/dialogue/07-limits/T119.png)

[PNG 原图](../assets/dialogue/07-limits/T119.png) · [对应记录](../../../../PROGRESS.md#d03-prompt-tests) · [本组目录](#d03-07-limits)

<details>
<summary>展开 T119 文字图源</summary>

```text
模型请求剩余 1 次（含本次），工具执行剩余 10 次。
本轮禁止调用工具，请根据已有证据直接输出最终 JSON，
缺少依据时说明缺口。
```

</details>

---

上一组 [06 · 参数修正、超时与重试](06-retry.md) · [返回 D03 图册](../diagrams.md) · 下一组 [08 · 候选答案、引用与配对](08-candidates.md)
