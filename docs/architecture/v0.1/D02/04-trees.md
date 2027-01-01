# 04 · 只列一层目录，为什么可能要发五次 GET？

第一次查 Eino，执行 `list_tree({"path":"."})` 需要访问 GitHub 两次。假设换一个没有缓存的读取器，把路径改成 `flow/agent/react`。同样只要一层目录，能直接把路径拼到第二个请求上吗？

**Git Trees 接口按树的标识取目录。** RepoPilot 先从锁定提交找到根树，再从每层目录中取出下一棵树的标识。三个路径段就要多读三棵树。最终交给调用方的仍然只有 `react` 的直接子项。

> D02 · FR01 · RepoPilot `5614c5d` · 从[项目架构图](README.md#architecture)的 `ListTree.Execute` 进入 `TreeReader.ReadDir`，跟踪每次请求根据什么发出、哪些响应会让它停下。

<a name="objects"></a>

## 为什么后端还需要一个版本号？

在 Go 服务里，业务处理函数通常把查询交给数据访问层。Eino `2a53e467` 的 [newLsTool](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/filesystem/filesystem.go#L563-L582) 也这样分工。它把路径放进请求，调用 [Backend.LsInfo](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/filesystem/backend.go#L239-L249)，再把返回的名称逐行拼成文本。换成开发参考 eino-ext `03db0f5c` 的 [Local.LsInfo](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/adk/backend/local/local.go#L286-L307)，后端清理路径并调用 `os.ReadDir`。同一个路径明天再查，结果会随本地文件系统变化。

查远程仓库也有类似风险。WeKnora `3d8a8142` 的 GitLab [ListResources](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/connector.go#L77-L93) 取项目默认分支，把分支和目录一起交给 [client.tree](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/client.go#L273-L296)，分页取完这一层后只展示目录。另一个用于同步的入口 [walkFiles](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/connector.go#L447-L476) 才会逐个进入子目录。分支若移动，按分支名重查就可能读到新提交。

RepoPilot 也把单层读取交给后端。为了让读者以后还能回到同一版，应用从 [repos.lock](../../../../repos.lock#L5) 取出完整提交号。上述实现都没有直接给出这条 GitHub 查询过程。这里按 [ADR-018](../../../DECISIONS.md#adr-018) 区分两种看上去一样长的 Git 对象标识，也叫 SHA。

| 对象 | 它记录什么 | 本例中如何使用 |
| --- | --- | --- |
| 提交 `2a53e467` | 这次提交的根树、父提交等信息 | 固定版本，最终写进证据 |
| 根树 `0c804213` | 根目录每个直接子项的名称、模式和对象标识 | 读取根目录，定位下一级目录 |

不同提交可以指向同一棵树。比如只修改提交说明，文件树完全可以保持不变。因此即使树的内容正确，单靠树标识也无法还原选中了哪次提交。见 [D02-P18](../../../PROGRESS.md#d02-p18)。

<a name="requests"></a>

## 从提交走到目标目录

根目录验收时，[checkEinoRoot](../../../../internal/source/github/tree_acceptance_test.go#L98) 把 `reader.ReadDir` 传给 `NewListTree`，再从注册表取出工具直接执行。Go 的方法值已经绑定了接收者，工具调用 [t.readDir](../../../../internal/tools/list_tree.go#L113) 就进入这个读取器。这里没有模型参与，`doctor` 也不会执行这段读取。

读图时先停在第二次 GET，看看查根目录能否就此返回。再沿着 `flow` 往下走，找出每次请求使用的 SHA 来自上一份响应中的哪一项。图和正文用前八位便于辨认，实际请求与证据都用完整的 40 位标识。

![空缓存先以提交 2a53e467 定位根树 0c804213，再按 flow、agent、react 逐层取树，祖先截断则停止，证据保留提交号](assets/trees.png)

[ReadDir](../../../../internal/source/github/tree.go#L61) 先用仓库名和提交号查清单。即使有人绕过工具直调读取器，[allowsTreeDir](../../../../internal/source/github/tree.go#L107) 也会在联网前拒绝无关目录。这个读取器只知道清单上限，任务进一步收窄的权限仍由[工具层](03-scope.md#scope)检查。

1. 第一次 GET 由 [cachedRoot](../../../../internal/source/github/tree_cache.go#L22) 未命中时的 [rootTreeSHA](../../../../internal/source/github/tree.go#L128) 发起。它用提交号请求 [Get a commit](https://docs.github.com/en/rest/commits/commits#get-a-commit)，核对响应顶层的 `sha` 与清单相同，再取出并检查 `commit.tree.sha`。两处任一不合格，第二次请求就不会发出。
2. 第二次 GET 由 [cachedTree](../../../../internal/source/github/tree_cache.go#L34) 未命中时的 [readTree](../../../../internal/source/github/tree.go#L205) 发起。请求路径以 `git/trees/0c804213…` 结尾。按 GitHub 的 [Get a tree](https://docs.github.com/en/rest/git/trees#get-a-tree) 约定，`recursive` 参数只要出现就会触发递归，传 `false` 也一样。这里省略整个参数。

如果请求是 `.`，根树就是目标。[真实根目录验收](../../../PROGRESS.md#d02-live)记录了两次匿名 GET，均返回 HTTP 200。根树有 25 项，工具按正式授权交出 6 项。[treeResult](../../../../internal/tools/list_tree.go#L209) 从任务指定的 `repo.SHA` 取出提交号写入 `Evidence.SHA`。两种 SHA 在 Go 里都是字符串，即使传反也能编译。[根目录测试](../../../../internal/source/github/tree_test.go#L55)给它们安排不同的值，分别核对第二次请求的完整路径和最后证据中的版本。

若请求的是 `flow/agent/react`，就要继续在根树里找 `flow`。

| 当前已读的树 | 还没走完的路径 `dir` | 本轮选择 |
| --- | --- | --- |
| 根树 `0c804213` | `flow/agent/react` | 取 `flow` 的树标识 `e5881700` |
| `flow` 树 | `agent/react` | 取 `agent` 的树标识 `ddf624c6` |
| `agent` 树 | `react` | 取 `react` 的树标识 `70a637b1` |
| `react` 树 | 空字符串 | 返回这一层的直接子项 |

每轮 [strings.Cut](../../../../internal/source/github/tree.go#L86) 只消费一段路径。找到对应目录后，把它的 SHA 和剩余路径带到下一轮。这里的空字符串表示最后一段已经走完。外部调用仍须显式传入有效路径。表中后三棵树的标识来自[本地 Git 对象核对](../../../PROGRESS.md#d02-github-root)，五次 GET 的顺序用[模拟 HTTP 服务](../../../../internal/source/github/tree_path_test.go#L23)验证，子目录没有做真实联调。

<a name="validation"></a>

## 第一项刚好叫 agent，能立刻发第四次请求吗？

假设第三次响应的开头是目录 `agent`，末尾又有同名链接。看到第一项就发请求，等发现矛盾时已经访问了未经确认的子树。为此 [readTree](../../../../internal/source/github/tree.go#L215) 要先核对整份响应。

先确认树标识一致、条目数组和截断标记都在。`truncated` 解码为 `*bool`，才能区分明确的 `false` 与缺失或 `null`。再逐项检查单段名称、对象 SHA 和 [Git 类型与模式](../../../../internal/source/github/tree.go#L159)。例如 `tree + 040000` 对应 Go 目录，`blob + 120000` 对应链接。直接强转 Git 模式会让 Go 把链接误判成普通文件。检查通过的条目按名称存进映射，同名同模式同标识可以合并，出现冲突就拒绝整层。

查表还得先看 `child, ok` 的 `ok`。缺项时 Go 返回的模式零值也能通过 `IsRegular()`，先判类型会把“找不到”误报成“这里有个文件”。

| 完整祖先树里的查找结果 | 读取器的判断 | 工具状态 |
| --- | --- | --- |
| 只有 `agent_extra` | 精确名称缺失，`fs.ErrNotExist` | `UNAVAILABLE` |
| `agent` 是普通文件 | 无法进入，`fs.ErrInvalid` | `UNAVAILABLE` |
| `agent` 是链接或子模块 | 禁止跟随，`fs.ErrPermission` | `FORBIDDEN` |

D02 的一次 `ReadDir` 给整条路径共用最多 15 秒，父上下文可以更早结束。D03 从 [ask 调用时](../../../../internal/runtime/native/tool_round.go#L138-L155)，每次执行另有 [10 秒上限](../../../../internal/runtime/native/tool_round.go#L13)。这些期限取先到者。[getJSON](../../../../internal/source/github/tree.go#L245) 只接收 HTTP 200 且不超过 8 MiB 的 JSON。请求统一由固定的 GitHub API 地址构造，忽略响应里的 URL，[禁止跟随重定向](../../../../internal/source/github/tree.go#L50)。一次外部响应能提供下一棵树的编号，不能指定程序去访问其他主机。

**403 在两版代码中的区别**　D02 的 `getJSON` 在剩余额度为零或 `Retry-After` 非空时识别限流，`treeReadFailure` 将它归到 `UNAVAILABLE`。普通 403 返回 `FORBIDDEN`。原实现见 `5614c5d` 的 `internal/source/github/tree.go` 第 259–263 行和 `internal/tools/list_tree.go` 第 158–169 行。真实验收没有触发限流。

在当前代码中，[读取器](../../../../internal/source/github/tree.go#L261-L273)会检查等待提示是否有效。额度未明确耗尽时，损坏的等待提示无法把普通拒绝变成限流。若确认限流，[工具返回](../../../../internal/tools/list_tree.go#L158-L175) `RATE_LIMITED` 和等待时长。运行时按预算决定是否重试，若最终仍需回填这个失败，[转换时](../../../../internal/runtime/native/tool_message.go#L50-L65)才写成 `UNAVAILABLE`。对照[第 12 题](questions.md#q12)和[等待路径图](../D03/04-recovery.md#rate)。

<a name="truncation"></a>

## 同样是截断，为什么有时还能交出文件名？

判断依据是这一层接下来要做什么。[ReadDir 的循环](../../../../internal/source/github/tree.go#L78) 先看是否已到目标。若还要选下一棵树，截断就意味着无法排除后面的同名冲突。即使已经看见 `agent`，也在第三次 GET 处停止，只返回截断标记。工具给出 `UNAVAILABLE`，不会把祖先条目当成目标证据。代价是某些实际可达的目录也会暂时查不到。

若已到目标，[listing](../../../../internal/source/github/tree.go#L192) 只带回名称、Go 文件类型和截断标记。工具可以展示其中已确认且有权看到的项目。[子目录模拟用例](../../../../internal/source/github/tree_path_test.go#L56)的第五次响应只交出 `callback.go`，结果为 `OK` 且 `Truncated=true`。证据路径仍是完整的 `flow/agent/react`，版本仍是最初的提交。能确认这个文件存在，其他文件是否存在还不能下结论。见 [D02-P19](../../../PROGRESS.md#d02-p19)。

## 纸上预测

仍用空缓存查 `flow/agent/react`。第四次 GET 返回的 `agent` 树里已经有合法的 `react` 目录，同时标记了截断。换一个同样没有缓存的读取器，只把原始请求改成 `flow/agent`，两次查询各发几次 GET，会交出什么？

<details>
<summary>展开核对</summary>

两次都在第四次 GET 停止。前者还要依据这层选择子树，返回 `UNAVAILABLE`，没有证据。后者已经到达目标层，可以交出 `react/`，状态为 `OK`。两者都保留 `Truncated=true`。只核对请求次数发现不了把两种情况混在一起的错误。

这四次 GET 是按题中路径推演的。[祖先截断且已见同名目录的测试](../../../../internal/source/github/tree_path_test.go#L127)用的是更短的 `schema/sub`。第三次 GET 读到的 `schema` 树已有 `sub`，但树被截断。[测试断言](../../../../internal/source/github/tree_path_test.go#L160-L163)要求在第三次就停止，不能再读 `sub`。

</details>

[本节练习的三点解答](questions.md#q06) · [继续追问设计](details.md)

[上一节 · 限定读取范围](03-scope.md) · [章导读](README.md) · [下一节 · 目录缓存](05-cache.md)
