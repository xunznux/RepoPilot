# 03 · 只授权了三层之下的目录，根目录能看见什么？

用 `list_tree({"path":"."})` 查询 Eino 仓库。假设这次任务只允许读 `flow/agent/react/`。根目录里有 `README.md`、`compose` 和 `flow`，你会交出哪些名字？

**只有目录 `flow/`。** 要让调用方找到获准的目标，就得让它看见沿途的入口。接下来查 `flow` 时，工具还得把同级的 `retriever/` 隐藏起来。

> D02 · FR01 · 代码快照 `5614c5d` · 在[项目架构图](README.md#architecture)中找到 `ListTree.Execute`，跟着一次请求看读取前和返回前各做了什么检查。

想看同一棵树怎样返回不同内容，可沿[缓存与两次授权](figures.md#cache-flow)对照两份证据。

<a name="scope"></a>

## 同样一个点号，谁决定可见范围？

写 Go 服务时，一个“列出项目成员”的接口可能接受项目 ID。服务端先确认用户能访问这个项目，再决定响应里能出现哪些成员。列目录也有这两次判断。只确认有权列举根目录就把整张表返回，其他目录的名字也会泄露。

在 RepoPilot 里，[参数解码](02-arguments.md)从请求中取出 `path`。仓库名、提交号和路径规则由应用放进本次的 [Scope.Repos](../../../../internal/core/scope.go#L5)。同一个工具可以先后服务两个任务，模型无法靠多传一个字段来改授权。

先看叠加规则时最容易犯的错。[正式清单](../../../../repos.lock#L7)给 Eino 六条读取授权，`compose/` 和 `schema/` 各自生效。同一层的正向授权取并集。任务还要服从清单上限。[NewListTree](../../../../internal/tools/list_tree.go#L31) 在装配时复制上限，[Execute](../../../../internal/tools/list_tree.go#L100) 每次要求恰好一个仓库，再由 [allowsRepo](../../../../internal/tools/list_tree.go#L129) 核对仓库、提交和非空的任务授权。

如果应用把授权从 `flow/agent/react/` 写宽成 `flow/`，即便另有一条合法的 `compose/`，整次也会返回 `FORBIDDEN`。这样能及时暴露装配错误。清单和任务的限制必须同时满足，见 [D02-P10](../../../PROGRESS.md#d02-p10) 和 [ADR-017](../../../DECISIONS.md#adr-017)。

<a name="navigation"></a>

## 怎样从三级路径得到本层候选？

Eino 的内存文件系统也要把深层路径变成一层目录。它遍历**已有文件**，去掉当前目录的前缀。以 `agent/react/react.go` 这段剩余路径为例，第一段是 `agent`，后面还有内容，因此把它记成目录。其他文件再经过这里时，按同一路径去重。见 Eino `2a53e467` 的 [InMemoryBackend.LsInfo](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/filesystem/backend_inmemory.go#L67-L112)。

RepoPilot 把这个办法用在**授权规则**上。它只能算出候选，还要从 Git 树确认实际条目。读图时保持授权不变，把请求路径从 `.` 换到 `flow`，再看 `agent/` 从哪来，在哪一步被用掉。

![同一份三级目录授权逐层产生 flow、agent、react 三个导航入口，兄弟目录和同名普通文件不通过筛选](assets/scope.png)

列出 `flow` 时，[checkListTreePermission](../../../../internal/tools/list_tree_access.go#L27) 去掉规则开头的 `flow/`，余下 `agent/react/`，取首段 `agent/` 存入 `Children`。多个目标共用这个入口时，只留一份。这里的斜杠表示目录类型。请求本身写 `flow`，写成 `flow/` 会多一个空路径段。遇到 `other/../flow` 也直接拒绝，先清理路径会抹掉跳转痕迹。

| 本次请求 | 权限状态 | 接下来的动作 |
| --- | --- | --- |
| `flow/retriever` | 拒绝 | 立即返回，读目录次数为零 |
| `flow/agent` | 部分可见 | 查询这一层，只允许实际存在的目录 `react/` |
| `flow/agent/react` | 完整可见 | 查询这一层，展示符合类型和名称要求的直接子项 |

拒绝和完整可见都可以没有候选，因此必须读 `Mode`。零值表示拒绝，未知状态也不能放行。读回结果后，[allowsChild](../../../../internal/tools/list_tree_access.go#L67) 还要看每个条目自己的 `Mode`。这是 Go 文件类型。即使完整可见，也会排除链接、特殊类型和跨层名称。部分可见时再按类型给目录补上 `/`，在已排序的候选里二分查找。若把目录 `agent` 换成同名普通文件，它就匹配不上 `agent/`。

下一次请求仍从原授权算起。假如只看路径判断，把刚展示的 `agent/` 拼成 `flow/agent/` 传给 `checkListTreePermission`，它会把整个目录判为可见，连 `multiagent/` 也能通过。走完整的 `Execute` 时，正式清单在这条分支只允许 `flow/agent/react/`，[allowsRepo](../../../../internal/tools/list_tree.go#L129-L148) 会先拒绝被放宽的任务授权，根本走不到路径判断。如果清单本来就允许整个 `flow/`，应用仍须保存任务原先的窄授权，否则清单上限拦不住这次放宽。

[连续导航测试](../../../../internal/tools/list_tree_test.go#L113-L145)用读取替身，除上述三级授权外还允许 `README.md` 和 `compose/`。沿原规则从根走到 `flow/agent/react`，共读四次。再请求 `flow/agent/multiagent`，得到 `FORBIDDEN`，调用计数仍是四次。只查错误码会漏掉“先读后拒绝”的错误。见 [ADR-016](../../../DECISIONS.md#adr-016)、[D02-P11](../../../PROGRESS.md#d02-p11)、[D02-P15](../../../PROGRESS.md#d02-p15) 和 [D02-P16](../../../PROGRESS.md#d02-p16)。

<a name="overlap"></a>

## 两条授权互相覆盖，为什么在加载时就报错？

假设同仓 `allow` 同时写了 `flow/` 和 `flow/agent/react/`。按并集，第一条已经放开整个目录，第二条容易让人误以为权限收窄了。若自动选最窄的一条，删掉子项又会扩大权限。[LoadLock](../../../../internal/source/github/lock.go#L78) 遇到重复或父目录覆盖子项就拒绝整份清单，请配置者明确选哪条。文件按全名匹配，目录保留末尾的 `/`，因此 `flow_extra/` 与 `flow/` 可以并存。

`index_include` 单独规定哪些内容入库，可以比 `allow` 窄。省略时继承读取规则，空数组关闭入库。两种写法都得先通过读取授权检查，见 [ADR-014](../../../DECISIONS.md#adr-014) 和 [D02-P12](../../../PROGRESS.md#d02-p12)。

<a name="cost"></a>

## 排序已经发现冲突，为什么还要建树？

有两个问题要分别回答。第一，是否存在重叠？第二，按配置者的书写顺序，最早是哪两条冲突？

先看一个会让相邻比较失效的例子。WeKnora `3d8a8142` 的 GitLab 连接器要避免重复抓取同一份文件。[normalizePath](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/types.go#L76-L88) 去掉目录末尾的斜杠后，排序会把 `docs-old` 夹在 `docs` 和 `docs/sub` 之间。只比较相邻项就漏掉了覆盖关系。于是 [collapsePaths](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/types.go#L90-L115) 用映射记录已保留的路径，逐级查找祖先，跳过被覆盖的子路径。

RepoPilot 保留 `docs/` 的尾斜杠，`docs-old/` 会排在它前面。这个细节改变了可用的算法。

[sortAllow](../../../../internal/source/github/allow.go#L27) 先找到首个格式错误，仅复制此前格式合法的规则排序，以免后来写错的路径掩盖更早的冲突。目录连同尾斜杠构成完整前缀，后代在字典序中紧跟目录、连成一段。检查相邻项就能发现重叠。通过后，[入库检查](../../../../internal/source/github/allow.go#L61)只需二分查找精确匹配项或插入点的前一项。原清单顺序保持不变。

试把 `a/z.go`、`a/b.go`、`a/` 按原下标 0、1、2 写下来。排序后头两项变成 2 和 1。即使带着下标排序，直接报告这一对仍然错过了更早的 0。

所以只有发现冲突时，才按原顺序重放一次。[前缀树](../../../../internal/source/github/allow.go#L87)把路径按段分开，共用的 `a/` 节点记住最早经过的下标 0。第二条在它下面另开分支。第三条在这个已有后代的节点结束，立即[报告 0 和 2](../../../../internal/source/github/lock_test.go#L105)。反过来，若先写父目录，后来的路径走到已有叶子时就能报告冲突。

这项选择要连构建和失败成本一起看。[本机基准](../../../PROGRESS.md#d02-allow-bench)中，1,024 条合法合成授权逐对检查需 5.12 ms，排序检查约 0.134 ms，每次建树约 0.182 ms 且有 1,141 次堆分配。正式两仓只有五六条，排序反而多花约 10–12 ns。若第二条就冲突，逐对检查还能立即停止。常驻服务若要反复查同一份授权，应另测构建和查询次数，不能用这组加载时间估计请求延迟。见 [ADR-015](../../../DECISIONS.md#adr-015)、[D02-P13](../../../PROGRESS.md#d02-p13) 和 [D02-P14](../../../PROGRESS.md#d02-p14)。

如果想估计常驻 Go 服务的开销，要分别算每次重建和每次查询的成本。总耗时可用“重建次数 × 每次构建耗时 + 查询次数 × 每次查询耗时”估算。两个环节的提速倍数不能相乘。[混合查询实验](../../../PROGRESS.md#d02-resident-bench)中前缀树每次少用约 79.3 ns。假设每秒 5 万次查询，每秒节省约 3.97 ms 的单核时间。这是按流量做的估算，还得计入内存和重建代价，无法据此判断线上尾延迟。当前 CLI 没有把这棵树常驻在请求路径上。

<a name="empty"></a>

## 一个名字都没留下，能说目录为空吗？

回到根目录。按正式六条授权做的[真实验收](../../../PROGRESS.md#d02-live)从 25 项中留下 6 项。若按开头的单条授权推演，只会留下 `flow/`。[treeResult](../../../../internal/tools/list_tree.go#L183) 先过滤，再排序去重，最后取前 100 项。否则排在最前的隐藏项也会占掉展示名额。

若过滤后没有可见项，完整响应允许报告 `EMPTY`，含义仅限本次授权。上游已经截断时，余下部分可能还藏着获准的目标，只能报告 `UNAVAILABLE` 并保留 `Truncated=true`。见 [D02-P17](../../../PROGRESS.md#d02-p17)。

## 纸上预测

仍只授权 `flow/agent/react/`。查询 `flow/agent`，模拟数据源只返回一个目录 `multiagent`。先假设响应完整，再把截断标记改为真。两次各调用几次读目录方法，返回什么状态，有没有证据？

<details>
<summary>展开核对</summary>

两次都允许导航，各读一次。唯一候选是 `react/`，两次都没有可见证据。完整时返回 `EMPTY`，截断时返回 `UNAVAILABLE` 并标记不完整。若直接返回 `FORBIDDEN`，就混淆了查询权限与查询后的可见数量。可对照[空集与截断测试](../../../../internal/tools/list_tree_test.go#L227)。

</details>

[本节练习的三点解答](questions.md#q05) · [继续追问设计](details.md)

[上一节 · 参数校验](02-arguments.md) · [章导读](README.md) · [下一节 · 逐层读树](04-trees.md)
