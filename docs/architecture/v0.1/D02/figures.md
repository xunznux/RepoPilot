# D02 过程图 · 从目录请求到可见证据

查询 Eino 根目录只要两次 GET，列出 `flow/agent/react` 却可能要五次。换一份更窄的授权再查同一目录，新增请求可以是零，看到的名字还会变少。要解释这三种现象，得沿途分清**定位一棵树、复用一次读取、决定谁能看到哪些子项**。

> [D02 章导读](README.md) · [设计问答](details.md) · [自测题](questions.md) · [本章复盘](review.md)
>
> FR01 · 基线 `17d1f08` → 产品快照 `5614c5d`。D02 的真实验收止于工具结果。下文以 D03 的 `d4fd1d6` 对照后续变化，仓内源码链接指向工作区相应位置。

[九幅原图](#originals) · [逐层读取](#tree-calls) · [提前返回](#tree-branches) · [缓存哪一层](#cache-flow) · [两张表](#cache-tables) · [同键等待](#cache-get) · [双重检查](#cache-lock) · [真实与回放](#replay-design)

<a name="originals"></a>

## 从哪一幅原图开始？

先看自己想核对的那一步。每行可以直接打开原图，或回到原来的讲解位置。后面的七幅图展开开发记录中的局部过程。

| 原图 | 读图问题与正文 | 版本核对 |
| --- | --- | --- |
| [项目架构](assets/architecture.png) | [谁实际调用 Execute？](README.md#architecture) | D02 由验收程序调用。[D03 的 ask](../D03/README.md#architecture) 才把模型与工具连起来。 |
| [根目录时序](assets/tool-sequence.png) | [两次 GET 之前有哪些检查？](README.md#sequence) | 图中的 15 秒由一次 [ReadDir](../../../../internal/source/github/tree.go#L61-L69) 的所有层共用。D03 为[每次工具尝试](../../../../internal/runtime/native/tool_round.go#L138-L155)另设 [10 秒](../../../../internal/runtime/native/tool_round.go#L13)，更早的父期限优先。 |
| [注册与分派](assets/dispatch.png) | [名称、编号和参数分别交给谁？](01-dispatch.md#dispatch) | D02 直接给出名称和参数。D03 [整批预检](../../../../internal/runtime/native/tool_batch.go#L54-L88)先核对预算和 ID，按本轮开放名称查表，ID 仍留给调用方。 |
| [输入分支](assets/arguments.png) | [多传 limit 和传入 ../private 各停在哪里？](02-arguments.md#arguments) | 工具仍区分 BAD_ARGS 与 FORBIDDEN。D03 [允许有限的参数修正](../D03/04-recovery.md#correction)，[越权则终止](../../../../internal/runtime/native/tool_round.go#L159-L162)。 |
| [逐层授权](assets/scope.png) | [看见 flow/ 能否展开全部内容？](03-scope.md#navigation) | 图中任务只授权一个深层目录。[正式清单](../../../../repos.lock)给 Eino 六条规则，不能把这个例子的单条规则当成整份清单。 |
| [五次请求](assets/trees.png) | [第四次请求已经看到 react，为何还要第五次？](04-trees.md#requests) | 前两次有 D02 根目录实测，完整五次用本地模拟。D03 [限流窗口](../D03/04-recovery.md#rate)还可能挡住缓存未命中后的 GET。 |
| [等待与发布](assets/cache.png) | [拿到指针后，什么时候可以读结果？](05-cache.md#waiters) | 两位调用者共用一个读取器。D03 [为一次提问装配读取器](../../../../cmd/repopilot/ask.go#L60-L65)，另起一次 CLI 不继承这份缓存。 |
| [两次同名调用](assets/results.png) | [共用一份目录，为什么仍要两条消息？](06-results.md#pairing) | D02 [并发实验](../../../PROGRESS.md#d02-shared-root)止于两个结果。D03 [串行回放](../D03/02-messages.md#pair)故意先发 call_002，再发 call_001，两条消息同引 E1。 |
| [问答全程推演](assets/roundtrip.png) | [哪一步才把结果送回模型？](README.md#roundtrip) | 当时只作推演。看 [D03 实际时序](../D03/README.md#sequence)时，补看首轮系统消息、[整轮写入](../D03/03-tools.md#publish)和交付前的引用核验。 |

D02 的[限流说明](04-trees.md#validation)沿用当时的 `UNAVAILABLE`。对照 D03，读取器会[在发请求前检查剩余等待时间](../../../../internal/source/github/tree.go#L245-L271)，工具在内部返回 [RATE_LIMITED 和 RetryAfter](../../../../internal/tools/list_tree.go#L158-L175)。若[按预算决定是否重试](../../../../internal/runtime/native/tool_retry.go#L18-L39)后仍受限，最终[回填给模型](../../../../internal/runtime/native/tool_message.go#L55-L63)的才是 `UNAVAILABLE`。

<a name="tree-calls"></a>

## 01 · 为什么只列一层也要查四棵树？

把根目录参数 `.` 换成 `flow/agent/react`。假设缓存为空、路径获准、请求成功。沿实线找调用方，沿虚线找交回的数据。**哪一条返回线第一次带回了目标目录里的文件名？**

![工具把完整路径交给 ReadDir。读取器先查提交，再依次查根、flow、agent、react 四棵树，最后把目标层的 TreeListing 交给工具。](assets/process/tree-calls.png)

[放大原图](assets/process/tree-calls.png) · [SVG](assets/process/tree-calls.svg) · [原始文字图](../../../PROGRESS.md#d02-tree-calls) · [问答 K13](details.md#k13)

[Execute](../../../../internal/tools/list_tree.go#L91-L121) 调用的是装配时绑定的 `reader.ReadDir`。[cachedRoot](../../../../internal/source/github/tree_cache.go#L22-L27) 先查出提交对应的根树号。[ReadDir](../../../../internal/source/github/tree.go#L61-L99) 随后四次调用 [cachedTree](../../../../internal/source/github/tree_cache.go#L34-L39)。第 4 次 GET 得到 `agent` 这一层，里面的 `react` 只提供下一棵树的标识。第 5 次 GET 才能让工具看到 `callback.go`。

[本地模拟测试](../../../../internal/source/github/tree_path_test.go#L23-L94)刻意让目标层只返回 `callback.go`，并标记截断。这个文件可以展示，用户还不能断定里面只有它。下图把查询停在前一层，看同样的截断会有什么后果。

<a name="tree-branches"></a>

## 02 · 已经看到目标名字，还要等什么？

假设读到 `flow` 这一层，返回里已有目录 `agent`，同时标记了截断。分别以 `flow` 和 `flow/agent/react` 为终点，哪一次能看到 `agent/`？

![ReadDir 先检查是否已到目标，再判断祖先是否截断。完整祖先中按名称查找，缺项、普通文件和不可跟随对象走不同出口，只有目录进入下一轮。](assets/process/tree-branches.png)

[放大原图](assets/process/tree-branches.png) · [SVG](assets/process/tree-branches.svg) · [原始文字图](../../../PROGRESS.md#d02-tree-branches) · [问答 K14](details.md#k14)

第一种查询到达目标，剩余路径已经为空。[listing](../../../../internal/source/github/tree.go#L192-L198) 能保留已校验的条目和截断标记，工具按授权展示 `agent/`。第二种还剩 `agent/react`。[读取器](../../../../internal/source/github/tree.go#L73-L99) 无法排除遗漏的同名冲突，交回空列表和截断标记。[工具](../../../../internal/tools/list_tree.go#L198-L209) 报告 `UNAVAILABLE`，不会用祖先目录替代目标证据。

即使祖先完整，[readTree](../../../../internal/source/github/tree.go#L205-L237) 也要检查整层，再按名称查找。若跳过查表的 `ok`，缺失条目的零值模式会被认作普通文件。[异常测试](../../../../internal/source/github/tree_path_test.go#L102-L164)用更短的 `schema/sub` 区分缺项、文件、链接和冲突，并检查后续请求没有发出。

<a name="cache-flow"></a>

## 03 · 哪一份目录能留给下一个任务？

回到完整的 `react` 树。A 可以看整个目录，B 只能看其中的 `callback.go`。顺着图中三个编号找，**哪一步第一次让 A 和 B 看到不同的内容？**

![两个任务分别检查自身权限后，共享适配器中的完整 gitTree。每次新建的 TreeListing 均有六项，工具按各自授权过滤后，A 得到六项，B 只有 callback.go。](assets/process/cache-flow.png)

[放大原图](assets/process/cache-flow.png) · [SVG](assets/process/cache-flow.svg) · [原始文字图](../../../PROGRESS.md#d02-cache-flow) · [问答 K15](details.md#k15)

差异出现在③。[gitTree](../../../../internal/source/github/tree.go#L178-L186) 保留子项 SHA，途中还可以用它定位子树。到达目标后，每次新建一份列表，调用方改写切片也不会污染缓存。最后 [treeResult](../../../../internal/tools/list_tree.go#L183-L215) 用 [allowsChild](../../../../internal/tools/list_tree_access.go#L67-L88) 逐个过滤。若只按仓库、提交和路径缓存 A 的最终结果，B 会看到五个未获授权的名字。

[当时的本地模拟](../../../PROGRESS.md#d02-cache-tests)用锁定版本的 Git 元数据构造完整目录，按 A、B、A 查询，新增 GET 分别为 5、0、0，可见文件数为 6、1、6。临时实验已清理。[仓内保留的测试](../../../../internal/source/github/tree_cache_test.go#L25-L91)用 `schema` 下两个文件检验同一原则。这里的六个文件和 Eino 根目录的六个可见项属于不同目录。

<a name="cache-tables"></a>

## 04 · 为什么省下五次请求要靠两张表？

沿右列的树号找到下一行的键。假设另一个获准的提交也指向根树 `0c804213`，两张表中哪一张需要新增记录？

![roots 以仓库和提交查根树 SHA，trees 以仓库和每一级树 SHA 依次取出根树和三棵子树。证据始终引用提交与目标路径。](assets/process/cache-tables.png)

[放大原图](assets/process/cache-tables.png) · [SVG](assets/process/cache-tables.svg) · [原始文字图](../../../PROGRESS.md#d02-cache-tables) · [问答 K16](details.md#k16)

在同一读取器里，若四棵树仍完整保留，换提交只需再查一次 `roots` 缺少的映射。换仓库就要重新查两张表。[版本测试](../../../../internal/source/github/tree_cache_test.go#L178-L222)使用合成提交验证这个边界。图中四个树号取自[锁定 Eino 的本地对象](../../../PROGRESS.md#d02-github-root)，实际键用完整 SHA。

图中展示的是加载成功后的值。[两张表](../../../../internal/source/github/tree.go#L28-L35)实际保存 [objectEntry 指针](../../../../internal/source/github/tree_cache.go#L41-L55)。每张表最多保留 64 个已完成对象。[收尾时](../../../../internal/source/github/tree_cache.go#L106-L120)还会把正在加载的条目计入表长，超限就移除当前项。即使拿到同一个指针，第二个调用也可能还得等。

<a name="cache-get"></a>

## 05 · 加载者取消后，等待者能立刻接手吗？

这次 A、B 表示两个并发调用。沿 B 的时间线看，A 被取消时，B 手里的指针还指向什么？如果这时 B 也取消，会不会再发一次 GET？

![A 在加载结束时发现自己已取消，移除旧条目后关闭 ready。B 在锁外等待，醒来先检查自己的上下文，仍有效且原加载已放弃才重新查表。](assets/process/cache-get.png)

[放大原图](assets/process/cache-get.png) · [SVG](assets/process/cache-get.svg) · [原始文字图](../../../PROGRESS.md#d02-cache-get) · [问答 K17](details.md#k17)

B 指向这一次加载的条目。[get](../../../../internal/source/github/tree_cache.go#L62-L100) 让 B 在锁外等，否则 A 无法重新加锁收尾。A 取消后，要等加载函数退出，[fill](../../../../internal/source/github/tree_cache.go#L106-L134) 观察到取消、移除条目并关闭 `ready`，B 才能沿图中的恢复路径前进。B 自己已经取消就返回自己的错误，仍有效才重新竞争。

**表里还留不留，与同批调用能否取到结果是两个判断。** 上游普通错误会让条目从表中移除，原先等待的 B 仍会读到同一个错误。[等待测试](../../../../internal/source/github/tree_cache_test.go#L228-L289)区分两方取消和上游失败。[多等待者实验](../../../PROGRESS.md#d02-cache-broadcast)还验证了加载函数发生 panic 时等待者能重新竞争，原 panic 仍向上传播。

<a name="cache-lock"></a>

## 06 · 换用读写锁，第二次检查能省吗？

**以下是未采用的备选方案。** 假设 A 和 B 在读锁下都没找到条目，A 先取得写锁并登记。沿图看 B 拿到写锁时，哪个判断能阻止第二次加载？

![未采用的 RWMutex 双重检查方案在读锁下查表，未命中时先释放读锁，再拿写锁复查。仍未命中才登记，解锁后加载。产品使用 Mutex。](assets/process/cache-lock.png)

[放大原图](assets/process/cache-lock.png) · [SVG](assets/process/cache-lock.svg) · [原始文字图](../../../PROGRESS.md#d02-cache-lock) · [问答 K18](details.md#k18)

B 必须在写锁下再查一次。这时 A 的条目已经存在，B 解锁等待即可。[产品代码](../../../../internal/source/github/tree_cache.go#L68-L84)用同一把互斥锁完成查表和登记，省去了换锁间隙。两种做法都把网络等待放在锁外。

[临时全命中实验](../../../PROGRESS.md#d02-lock-tests)中，3 并发时两版 `ReadDir` 的样本范围重叠，10 并发时备选方案的吞吐量约高 34%。实验没有测混合读写和尾延迟。[ADR-019](../../../DECISIONS.md#adr-019)保留互斥锁。若多个任务持续共用读取器，而且性能分析确认锁等待成了瓶颈，再按实际命中率比较 CPU、吞吐量和 P99。

<a name="replay-design"></a>

## 07 · 已经查到 compose/，为什么还要两份回放样本？

回到根目录。比较左右两路的输入，假设有人删掉了权限过滤，哪一份样本能让测试发现工具多交出了目录名？

![真实测试与离线回放分别装配读取器，前者访问 GitHub，后者依次返回提交和根树样本。两边都核对同一条未截断证据和全部六个可见名字。](assets/process/replay-design.png)

[放大原图](assets/process/replay-design.png) · [SVG](assets/process/replay-design.svg) · [原始文字图](../../../PROGRESS.md#d02-replay-design) · [问答 K19](details.md#k19)

[提交样本](../../../../testdata/github/eino_commit.json)让读取器自己取出根树号，[根树样本](../../../../testdata/github/eino_root_tree.json)保留 25 个位置，对 19 个不可见项替换名称和对象 SHA。若输入只留下六个已过滤的名字，漏掉权限检查也可能通过。[checkEinoRoot](../../../../internal/source/github/tree_acceptance_test.go#L98-L120) 独立列出全部六个期望项，多一个或少一个都会失败。

- [真实测试](../../../../internal/source/github/tree_acceptance_test.go#L18-L25)验证当时能否访问 GitHub 并交出正确证据。两次 GET 均为 200 的依据来自[当时另做的传输层采样](../../../PROGRESS.md#d02-live)。
- [脱敏回放](../../../../internal/source/github/tree_acceptance_test.go#L31-L72)在本地严格核对匿名 GET 的次数、顺序和完整路径。连多传 `recursive=false` 也会失败，见[故障注入记录](../../../PROGRESS.md#d02-replay)。

两项测试都停在工具出口。要确认模型也收到了这份结果，下一处观察点是 [D03 第二次模型请求里的消息](../D03/06-proof.md#replay)。

[回看原图](#originals) · [章导读](README.md) · [设计问答](details.md) · [自测题](questions.md) · [本章复盘](review.md)
