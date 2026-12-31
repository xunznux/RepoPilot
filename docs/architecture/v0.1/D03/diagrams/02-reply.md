# D03 对话图册 · 02 · 循环判断与模型回复

上一组 [01 · 从提问到工具回填](01-start.md) · [返回 D03 图册](../diagrams.md) · 下一组 [03 · 调用编号、并发与会话](03-identity.md)

从 Generate 的返回值判断能否执行工具，或把非空正文交给答案校验。

**对照开发记录中的流程**　[单轮回复判断图](../../../../PROGRESS.md#d03-branch) · [完整循环与退出条件](../../../../PROGRESS.md#d03-loop)

<a name="d03-02-reply"></a>

## 本组 11 张图

| 图号与内容 | 类型 |
| --- | --- |
| [T029 · Eino 如何选择工具节点或终点](#d03-t029) | 原理 |
| [T030 · 调用前有说明时走哪条分支](#d03-t030) | 推演 |
| [T031 · 正常停止后还要核对什么](#d03-t031) | 推演 |
| [T032 · 请求成功却收到截断正文](#d03-t032) | 反例 |
| [T033 · 生成返回后循环往哪里走](#d03-t033) | 推演 |
| [T034 · 第二轮重置消息会丢掉什么](#d03-t034) | 反例 |
| [T035 · 猜中目录位置能否直接交付](#d03-t035) | 反例 |
| [M03 · 一次生成后还要继续吗](#d03-m03) | 推演 |
| [T036 · 图上的结束能证明答案正确吗](#d03-t036) | 原理 |
| [M04 · 模型回复的三个出口](#d03-m04) | 原理 |
| [T037 · 拒绝响应时怎样保留具体原因](#d03-t037) | 原理 |

<a name="d03-t029"></a>

### T029 · Eino 如何选择工具节点或终点

**原理**　模型节点后的分支调用检查器判断有无工具请求，图中省去了检查失败时返回错误的路径。

![T029 Eino 如何选择工具节点或终点](../assets/dialogue/02-reply/T029.png)

[PNG 原图](../assets/dialogue/02-reply/T029.png) · [对应记录](../../../../PROGRESS.md#d03-branch) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T029 文字图源</summary>

```text
             ChatModel
                 │
                 ▼
         toolCallChecker
            /         \
           /           \
      ToolsNode        END
```

</details>

<a name="d03-t030"></a>

### T030 · 调用前有说明时走哪条分支

**推演**　假设助手响应有效且结束原因为 tool_calls，尽管已有正文，应用仍会进入整轮工具预检。

![T030 调用前有说明时走哪条分支](../assets/dialogue/02-reply/T030.png)

[PNG 原图](../assets/dialogue/02-reply/T030.png) · [对应记录](../../../../PROGRESS.md#d03-branch) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T030 文字图源</summary>

```text
Content       = "我先查看仓库根目录。"
ToolCalls     = [list_tree]
FinishReason  = "tool_calls"
err           = nil
```

</details>

<a name="d03-t031"></a>

### T031 · 正常停止后还要核对什么

**推演**　假设助手以 stop 结束且没有调用，正文先进入结构解析，随后还需检查引用编号和路径依据。

![T031 正常停止后还要核对什么](../assets/dialogue/02-reply/T031.png)

[PNG 原图](../assets/dialogue/02-reply/T031.png) · [对应记录](../../../../PROGRESS.md#d03-answer-check) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T031 文字图源</summary>

```text
Content       = 完整的最终回答 JSON
ToolCalls     = []
FinishReason  = "stop"
err           = nil
```

</details>

<a name="d03-t032"></a>

### T032 · 请求成功却收到截断正文

**反例**　反例中的 length 表示生成被长度上限中断，即使请求没有报错，应用也会拒绝这份候选。

![T032 请求成功却收到截断正文](../assets/dialogue/02-reply/T032.png)

[PNG 原图](../assets/dialogue/02-reply/T032.png) · [对应记录](../../../../PROGRESS.md#d03-reply-errors) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T032 文字图源</summary>

```text
Content       = 一段尚未生成完整的回答
ToolCalls     = []
FinishReason  = "length"
err           = nil
```

</details>

<a name="d03-t033"></a>

### T033 · 生成返回后循环往哪里走

**推演**　填入判断分支时先排除生成错误，再区分工具请求和候选答案，完整回填工具结果后才能进入下一轮。

![T033 生成返回后循环往哪里走](../assets/dialogue/02-reply/T033.png)

[PNG 原图](../assets/dialogue/02-reply/T033.png) · [对应记录](../../../../PROGRESS.md#d03-loop) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T033 文字图源</summary>

```text
初始化
   │
   ▼
┌───────────────┐
│   for 循环     │◀─────────┐
│               │          │
│ Model.Generate│          │
│       ↓       │          │
│       ？       │──────────┘
└───────┬───────┘
        │
        ▼
       结束
```

</details>

<a name="d03-t034"></a>

### T034 · 第二轮重置消息会丢掉什么

**反例**　反例把第二次请求恢复成开场两条消息，模型看不到上轮的目录证据，即使命中缓存也无法补回历史。

![T034 第二轮重置消息会丢掉什么](../assets/dialogue/02-reply/T034.png)

[PNG 原图](../assets/dialogue/02-reply/T034.png) · [对应记录](../../../../PROGRESS.md#d03-p03) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T034 文字图源</summary>

```text
第一轮
messages = [system, user]
        ↓
执行 list_tree
        ↓
messages = [system, user, assistant, tool]

第二轮
messages = [system, user]  ← 重新初始化
```

</details>

<a name="d03-t035"></a>

### T035 · 猜中目录位置能否直接交付

**反例**　这句纯文本即使路径正确也不符合候选格式，当前实现可在预算内重写一次，之后仍须核验证据。

![T035 猜中目录位置能否直接交付](../assets/dialogue/02-reply/T035.png)

[PNG 原图](../assets/dialogue/02-reply/T035.png) · [对应记录](../../../../PROGRESS.md#d03-format-role) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T035 文字图源</summary>

```text
Content      = "compose 位于仓库根目录下。"
FinishReason = "stop"
ToolCalls    = []
err          = nil
```

</details>

<a name="d03-m03"></a>

### M03 · 一次生成后还要继续吗

**推演**　每轮先查预算再请求模型。图中使用最初的设计骨架，后来增加了末次生成预留和一次格式修正。

![M03 一次生成后还要继续吗](../assets/dialogue/02-reply/M03-loop.png)

[PNG 原图](../assets/dialogue/02-reply/M03-loop.png) · [Mermaid 源文件](../assets/dialogue/02-reply/M03-loop.mmd) · [对应记录](../../../../PROGRESS.md#d03-loop) · [本组目录](#d03-02-reply)

<a name="d03-t036"></a>

### T036 · 图上的结束能证明答案正确吗

**原理**　Eino 由图分支判断是否继续调用工具，RepoPilot 对正常停止的正文另行核验格式、编号和目录事实。

![T036 图上的结束能证明答案正确吗](../assets/dialogue/02-reply/T036.png)

[PNG 原图](../assets/dialogue/02-reply/T036.png) · [对应记录](../../../../PROGRESS.md#d03-p04) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T036 文字图源</summary>

```text
          Model 节点
              │
       toolCallChecker
          ┌───┴───┐
       有调用    无调用
          │        │
       Tools      END
```

</details>

<a name="d03-m04"></a>

### M04 · 模型回复的三个出口

**原理**　生成错误优先处理。助手消息、结束原因与调用列表必须一致，正常停止时的非空正文仍需核验。

![M04 模型回复的三个出口](../assets/dialogue/02-reply/M04-classify.png)

[PNG 原图](../assets/dialogue/02-reply/M04-classify.png) · [Mermaid 源文件](../assets/dialogue/02-reply/M04-classify.mmd) · [对应记录](../../../../PROGRESS.md#d03-branch) · [本组目录](#d03-02-reply)

<a name="d03-t037"></a>

### T037 · 拒绝响应时怎样保留具体原因

**原理**　分类值决定后续分支，错误链区分超时、取消和无效回复，图中仅列举部分可能的拒绝原因。

![T037 拒绝响应时怎样保留具体原因](../assets/dialogue/02-reply/T037.png)

[PNG 原图](../assets/dialogue/02-reply/T037.png) · [对应记录](../../../../PROGRESS.md#d03-reply-errors) · [本组目录](#d03-02-reply)

<details>
<summary>展开 T037 文字图源</summary>

```text
replyKind
├── replyRejected
│   ├── context.Canceled
│   ├── context.DeadlineExceeded
│   ├── errReplyTruncated
│   ├── errReplyFiltered
│   └── errInvalidReply
├── replyToolCalls
└── replyAnswerCandidate
```

</details>

---

上一组 [01 · 从提问到工具回填](01-start.md) · [返回 D03 图册](../diagrams.md) · 下一组 [03 · 调用编号、并发与会话](03-identity.md)
