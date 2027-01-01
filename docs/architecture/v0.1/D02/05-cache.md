# 05 · 两个任务查同一个目录，哪些东西可以共享？

两个请求都要执行 `list_tree({"path":"."})`，都指向 Eino 的同一提交。A 使用清单的六条授权，能看见根目录下的 6 项，B 的任务只允许读 `README.md`。如果 Go 服务把 A 的返回值存进缓存，B 命中后会多看到几个名字？

**会多出 5 个。** 两个请求可以共用 GitHub 返回的目录树。每次交付结果之前，工具都要按这次任务的读取权限重新筛选。

> D02 · FR01 · RepoPilot `5614c5d` · 在[项目架构图](README.md#architecture)中找到 `TreeReader`。沿着[上一节](04-trees.md)读到的根树，追踪第二个请求到来时，哪些步骤能省，哪些判断必须再做。

<a name="layers"></a>

## 把缓存放在调用链的哪一层？

先看三个项目怎样决定一份数据还能用多久、能给谁用。

- Eino 的 [loadContent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/agentsmd/agentsmd.go#L184-L203) 在同一次运行中先找已读过的项目说明。找不到才调用加载器，把成功读出的非空内容放回本次运行的存储。下一次模型调用就能复用它。
- 开发参考 eino-ext 的 [BingClient.Search](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/bingsearch/internal/bingcore/client.go#L179-L229) 先校验参数，再查缓存，网络请求成功才写入。[生成键时](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/bingsearch/internal/bingcore/types.go#L117-L146)把分页位置也算进去，否则搜同一个词翻到第二页还会读到第一页。
- WeKnora [列举外部工具](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/mcp_catalog.go#L730-L741)时先取工具目录快照，再由 [visibleTools](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/mcp_catalog.go#L337-L359) 查询当前策略，筛出可以展示的工具。即使目录没变，访问资格也可能变化。

把这三个问题带回 Eino 根目录。我们在一个读取器内共享数据，用仓库和版本识别对象，把每次可能改变的可见性留给工具判断。沿返回方向，有三个位置可以选。

| 可缓存的对象 | 保留了什么 | B 再来时会怎样 |
| --- | --- | --- |
| [gitTree](../../../../internal/source/github/tree.go#L178) | 名称、类型和子项 SHA | 能重新筛选，还能凭 `flow` 的树 SHA 继续查下一级 |
| [TreeListing](../../../../internal/source/github/tree.go#L192) | 名称和 Go 文件类型 | 能重新筛选，进入 `flow` 时得另找子树 SHA |
| [ToolResult](../../../../internal/tools/list_tree.go#L183) | A 已获准查看的结果 | 若只按仓库、提交和路径复用，就会把 A 的可见范围交给 B |

RepoPilot 选第一层。每次都要新建列表、过滤和排序，换来了任务间的权限隔离。[离线实验](../../../PROGRESS.md#d02-cache-tests)把同一问题放到 `flow/agent/react` 下。A 可以读整个目录，B 只能读 `callback.go`。按 A、B、A 的顺序查询，三次分别看到 6、1、6 个文件，新增 GET 分别为 5、0、0。

[D02-P20](../../../PROGRESS.md#d02-p20) 提醒我们找出会改变返回值的输入。将来若上游按登录身份返回不同的树，连原始数据也要按身份隔离。

<a name="keys"></a>

## 一个根目录为什么要查两张表？

[ReadDir](../../../../internal/source/github/tree.go#L61) 先核对清单上限，再依次查两张表。以下省略了 SHA 后面的字符，实际使用完整值。

1. [roots](../../../../internal/source/github/tree_cache.go#L22) 用 `cloudwego/eino` 和提交 `2a53e467` 查到根树 SHA `0c804213`。没有这一项就要请求提交。
2. [trees](../../../../internal/source/github/tree_cache.go#L34) 用同一仓库名和 `0c804213` 查到根目录的单层 `gitTree`。没有这一项就要请求树。子目录也按自己的树 SHA 查这张表。

两张表都空时，完整读完根目录需要两次 GET。再次查询时，两张表都命中就无需联网。

如果两个提交指向同一棵根树呢？正式清单的 [LoadLock](../../../../internal/source/github/lock.go#L70-L74) 会拒绝重复的仓库名。[版本测试](../../../../internal/source/github/tree_cache_test.go#L183-L188)手动给读取器装入同仓三个提交，单独检验缓存键。[切到首次查询的 `sameTree` 提交](../../../../internal/source/github/tree_cache_test.go#L210-L219)时，已缓存同仓的根树，累计 GET 从 4 增至 5，只需查新提交。再换仓库，即使两个 SHA 都一样，也得分别读取，累计增至 7。测试检查 `ReadDir` 的条目数、截断标记和请求数，未经过工具层。

<a name="waiters"></a>

## A 还没拿到树，B 来了怎么办？

如果只在读写 map 时分别加锁，A 和 B 仍可能先后查到空值，各发一次 GET。图中先盯住同一个键，找出 **A 发请求之前，表里已经有什么**。再沿取消分支看 B 何时能接手。

![A 在锁内登记条目，B 在锁外等待 ready。A 完成后广播，若 A 中途退出，B 可重新竞争加载权。](assets/cache.png)

[get](../../../../internal/source/github/tree_cache.go#L62) 在一次加锁内完成查找和登记。A 存入一个指向 `objectEntry` 的指针，解锁后才由 [fill](../../../../internal/source/github/tree_cache.go#L106) 请求 GitHub。B 找到同一指针，解锁后等 `ready` 关闭。若 B 持锁等待，A 收尾时就拿不到关通道所需的锁。

结果写在条目里。关闭 `ready` 会唤醒所有等待者，它们能读到关闭前写入的字段。B 先复查自己的上下文，再根据 `abandoned` 决定能不能使用这次结果。

| 发生了什么 | B 怎么办 | 后来的新请求 |
| --- | --- | --- |
| A 得到完整树，容量充足 | 读取共享树，独立生成列表 | 命中，完整空树也可复用 |
| A 收到截断树或限流错误 | 取得相同的截断结果或错误 | 重新加载 |
| A 的上下文在加载中取消 | 等加载退出，旧项移除、通道关闭后重新查表 | 与仍有效的等待者一起竞争 |
| B 自己取消，A 仍在加载 | 只结束 B 的等待，不取消 A | A 完成前到达的同键请求仍等待 A |

**版本说明**　表中的重新加载表示旧条目没有保留。D03 的[限流窗口](../../../../internal/source/github/tree.go#L245-L253)仍可能拦住新的 GET，已经缓存的完整树可以直接复用。见[同键等待与接手](figures.md#cache-get)。

`abandoned` 初值为真。[加载函数返回后](../../../../internal/source/github/tree_cache.go#L121-L133)，A 先检查自己的上下文。若已取消，标记保持为真，清理时先移除旧项再关闭 `ready`。仍在等待的 B 可以重新竞争。若 A 的上下文仍有效，标记才改为假，即使上游报错，同批等待者也共享这次错误。加载函数发生 panic 时，延迟清理仍会唤醒等待者，panic 继续向外传播。[多等待者实验](../../../PROGRESS.md#d02-cache-broadcast)中，A 取消后，8 个等待者合计只补做一次成功加载。

每张表最多保留 64 个已完成对象。收尾时表长还包含正在加载的项，超限就移除当前项。已拿到指针的 B 仍能读到本次结果。这个限制管的是保留数量，内存字节数和在途请求数另计。

<a name="locks"></a>

## 命中这么多，换读写锁划算吗？

WeKnora 刷新一个令牌时，[getAccessToken](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/im/dingtalk/adapter.go#L626-L656) 先用读锁检查有效期，释放读锁、取得写锁后复查，再持锁刷新。这叫双重检查锁定（DCL）。中间换锁时，别人可能已经完成刷新。

套到树表，若 B 拿到写锁后省掉复查，就可能覆盖 A 刚登记的条目。实验版保留了复查，也保留了锁外请求和 `ready`。读锁允许并行查表，但要更新共享读者计数，有写者等待时新读者还要排队。

等锁会一直占着 CPU 吗？Go 的互斥锁在竞争时可能短暂自旋，仍未取得锁的 goroutine 可以挂起。[锁等待实验](../../../PROGRESS.md#d02-lock-tests)人为锁住表，让 1,000 个调用都进入等待。稳定等待的 301 ms 内，整个进程只累计消耗约 0.155 ms CPU。这段测量排除了最初的争抢和最后的唤醒。

再看持续查表时的成本。同一台 M1 Pro、Go 1.27.4，预热后交替测 5 轮取中位数。3 并发下，用总墙钟时间除以 `get` 完成次数，互斥锁为 81.90 ns，DCL 为 81.71 ns。完整读取 `flow/agent/react` 的两组样本范围重叠。提高到 10 并发，DCL 的整次读取吞吐量约高 34%，每次操作的 CPU 时间约少 7%。这里测的是全命中吞吐量，无法推算单次请求延迟。

[每轮最多并发 3 个独立只读请求](../../../feishu/TECHNICAL_PLAN.md#L421)是后续调度计划，D03 仍串行执行。结合这项计划和上面的测量，[ADR-019](../../../DECISIONS.md#adr-019) 保留每张表一把 `Mutex`。若以后多个任务长期争用同一张表，再用实际命中率和尾延迟重评。[D02-P21](../../../PROGRESS.md#d02-p21) 还要求一起检查结果、请求数和竞态。即使 map 完全安全，也可能重复发出 GET。

<a name="predict"></a>

## 纸上推演 · 只把根树响应改成截断

A 和 B 共用空缓存，提交读取成功，B 已在等 A 的根树。若根树响应带 `truncated=true`，两者结束后 C 再查根目录，C 会新增几次 GET？

<details>
<summary>展开核对两张表各留下了什么</summary>

新增一次。提交对应的根树 SHA 已保留，C 只需重新读取树。A、B 收到同一批截断数据，各自过滤。即使 B 一个可见项都没找到，也只能报告 `UNAVAILABLE` 并保留截断标记。把 B 的结果当成空目录，会把上游漏掉的内容误判为不存在。见[恢复测试](../../../../internal/source/github/tree_cache_test.go#L98)和[空结果判断](../../../../internal/tools/list_tree.go#L202)。

</details>

[本节练习的三点解答](questions.md#q07) · [继续追问设计](details.md)

[上一节 · 逐层读树](04-trees.md) · [章导读](README.md) · [下一节 · 执行结果与调用编号](06-results.md)
