# D03 对话图册 · 手写最小 ReAct 循环

[D03 章导读](README.md) · [关键追问与版本勘误](details.md#versions) · [返回 D03 开发记录](../../../PROGRESS.md#d03) · [设计问答](../../../PROGRESS.md#d03-qa) · [按主题查图](#d03-topics) · [50 张 Mermaid 图](#d03-mermaid)

**查询 Eino 根目录并列出 compose 所在路径。** 工具已经返回，模型从哪里知道查到了什么？从 [M02 第一次查询](diagrams/01-start.md#d03-m02) 看起，再对照 [T018 第二次请求](diagrams/01-start.md#d03-t018) 里的两个 `call_001`。前一个在助手消息里标识请求，后一个在 `tool` 消息里标识结果。

## 从问题找图

| 想核对什么 | 建议对照 |
| --- | --- |
| 一次提问要经过哪些层？ | [M01 循环全貌](diagrams/01-start.md#d03-m01) → [T002 目录工具内部](diagrams/01-start.md#d03-t002) → [M47 运行时架构](diagrams/11-runtime.md#d03-m47) → [M49 装配与查证实测](diagrams/11-runtime.md#d03-m49) |
| 同一会话里第二次提问能否重用调用编号？ | [T062 会话与任务](diagrams/03-identity.md#d03-t062) → [T063 独立任务重用编号](diagrams/03-identity.md#d03-t063) → [T064 重发旧历史的反例](diagrams/03-identity.md#d03-t064) |
| 两次同名查询为什么有两条结果，却可以只用一份证据？ | [M13 两种编号](diagrams/04-evidence.md#d03-m13) → [M14 共用 E1](diagrams/04-evidence.md#d03-m14) → [T087 五条请求消息](diagrams/05-round.md#d03-t087) |
| 第二项失败，第一项还算数吗？ | [M16 四类状态的更新时间](diagrams/05-round.md#d03-m16) → [T082 参数错误](diagrams/05-round.md#d03-t082) / [T083 越权](diagrams/05-round.md#d03-t083) |
| 修改参数和执行重试怎样计次？ | [M18 参数修正](diagrams/06-retry.md#d03-m18) → [M21 超时后重试](diagrams/06-retry.md#d03-m21) → [M22 收到限流](diagrams/07-limits.md#d03-m22) |
| 引用编号有效，为什么仍然不能确认路径？ | [M30 引用校验](diagrams/08-candidates.md#d03-m30) → [M32 目录事实](diagrams/09-facts.md#d03-m32) → [T148 截断边界](diagrams/09-facts.md#d03-t148) |
| 格式出错后，模型还能看到什么？ | [T161 首次生成](diagrams/10-delivery.md#d03-t161) → [T162 结果回填](diagrams/10-delivery.md#d03-t162) → [T163 禁用工具后重写](diagrams/10-delivery.md#d03-t163) → [M38 交付与停止](diagrams/10-delivery.md#d03-m38) |
| 复用一个运行时，两份任务会互相影响吗？ | [M43 常驻服务推演](diagrams/11-runtime.md#d03-m43) → [M46 两份余额](diagrams/11-runtime.md#d03-m46) → [M48 重叠运行实验](diagrams/11-runtime.md#d03-m48) |
| 脚本怎样读取查询结果和运行状态？ | [T182 命令的三种输出](diagrams/11-runtime.md#d03-t182) → [T183 公开字段与 JSON 编码](diagrams/11-runtime.md#d03-t183) → [M50 标准输出与退出码](diagrams/11-runtime.md#d03-m50) |
| 双调用回放怎样发现结果错配？ | [T184 HTTP 模拟边界](diagrams/11-runtime.md#d03-t184) → [T185 交换结果 ID](diagrams/11-runtime.md#d03-t185) → [T186 四条历史与五条消息](diagrams/11-runtime.md#d03-t186) → [T187 逐项核对请求与结果](diagrams/11-runtime.md#d03-t187) |

<a name="d03-topics"></a>

## 按主题查图

共 237 张 PNG。M 编号对应 50 张 Mermaid 图，T 编号对应 187 处文字图、调用树和分步示例。每组按讨论先后排列。相同示意用在不同问题时各自保留图注。

| 主题 | Mermaid | 文字图 | 阅读线索 |
| --- | --- | --- | --- |
| [01 · 从提问到工具回填](diagrams/01-start.md) | M01–M02 | T001–T028 | 从一次根目录查询出发，看第二次请求怎样带上第一轮的调用和返回值。 |
| [02 · 循环判断与模型回复](diagrams/02-reply.md) | M03–M04 | T029–T037 | 从 Generate 的返回值判断能否执行工具，或把非空正文交给答案校验。 |
| [03 · 调用编号、并发与会话](diagrams/03-identity.md) | M05–M08 | T038–T068 | 区分一次提问、一次模型请求和一条 HTTP 连接，定位查重集合的生命周期。 |
| [04 · 消息转换与证据编号](diagrams/04-evidence.md) | M09–M14 | T069–T076 | 跟踪工具的 Go 返回值怎样变成 tool 消息，分清调用编号与证据编号。 |
| [05 · 整轮预检、串行执行与预算](diagrams/05-round.md) | M15–M17 | T077–T089 | 对照第二项参数错误和越权两条路径，逐项核对额度、编号、消息与证据。 |
| [06 · 参数修正、超时与重试](diagrams/06-retry.md) | M18–M21 | T090–T104 | 比较改参数后发起新调用和超时后重试原调用，核对两者各消耗哪份预算。 |
| [07 · 限流、缓存与系统指令](diagrams/07-limits.md) | M22–M26 | T105–T119 | 跟着一次 GitHub 限流检查等待期限和缓存，再看最后一轮的系统指令。 |
| [08 · 候选答案、引用与配对](diagrams/08-candidates.md) | M27–M30 | T120–T130 | 从模型的候选正文追到它实际收到的证据，判断引用是否有效。 |
| [09 · 目录事实与证明边界](diagrams/09-facts.md) | M31–M33 | T131–T149 | 用根目录的一行记录判断能证明哪条路径，区分截断、不可见和不存在。 |
| [10 · 格式修正、停止与交付](diagrams/10-delivery.md) | M34–M40 | T150–T175 | 对照三次请求检查重写前后保留的历史，再看正常和故障时分别能交付什么。 |
| [11 · 入口授权与任务隔离](diagrams/11-runtime.md) | M41–M50 | T176–T187 | 从授权与装配追到命令交付，再看双调用回放怎样核对模型收到的每一条结果。 |

## 如何读这些记录

**原理**解释职责和约束。**案例**给出一组输入与结果。**反例**展示错误做法的后果。**推演**保留当时讨论的方案。**阶段记录**说明当时已做到哪一步。**实测**仅覆盖图注所指的测试或回放，可由图下的「对应记录」回查。

首批图示记录到 [Runtime.Run 离线验证](../../../PROGRESS.md#d03-dialogue-runtime)，M49 补充了 [命令包装配实测](../../../PROGRESS.md#d03-assembly-tests)。T182 保留[命令输出推演](../../../PROGRESS.md#d03-cli-output-exercise)，T183 记录命令包内的 [JSON 字段映射](../../../PROGRESS.md#d03-ask-json)。M50 记录 [`ask` 命令分发、诊断与退出码](../../../PROGRESS.md#d03-ask-cli)。T184–T187 整理[同轮双调用回放的设计示意](../../../PROGRESS.md#d03-replay-boundary)，具体实验范围见[错配实验](../../../PROGRESS.md#d03-replay-boundary-tests)。早期图保留当时的阶段说明。[D03 端到端脱敏回放](../../../PROGRESS.md#d03-ask-replay)已通过。[真实联调](../../../PROGRESS.md#d03-live-results)和[独立讲解](../../../PROGRESS.md#d03-oral)也已完成。下列图号保留开发时的语境，按当前版本调试请以[复核后的图解](details.md)与[章导读](README.md)为准。

**复用图源**　PNG 按原始图示重新排版，保存在 `assets/dialogue/主题目录/`。M 图旁有同名 `.mmd`，M18、M43、M47 另附与 PNG 布局一致的 SVG。T 图下可展开原文，保留当时的缩进和箭头。引用时可复制图号的链接，连同图注和验证依据一起查看。

**补图**　同一开发日沿用已有图号，按类型续编，在主题页补上内容、阶段和依据。后续开发日沿用 `Dxx/diagrams.md` 和 `Dxx/assets/dialogue/`，在开发记录中链接当天的目录。

<a name="d03-mermaid"></a>

## Mermaid 图速查

| 主题 | 单图与图注 |
| --- | --- |
| [01 · 从提问到工具回填](diagrams/01-start.md) | [M01 一次提问怎样进入 ReAct 循环](diagrams/01-start.md#d03-m01) · [M02 工具已经返回，模型看见了吗](diagrams/01-start.md#d03-m02) |
| [02 · 循环判断与模型回复](diagrams/02-reply.md) | [M03 一次生成后还要继续吗](diagrams/02-reply.md#d03-m03) · [M04 模型回复的三个出口](diagrams/02-reply.md#d03-m04) |
| [03 · 调用编号、并发与会话](diagrams/03-identity.md) | [M05 何时能启动第一项工具](diagrams/03-identity.md#d03-m05) · [M06 工具并行后谁维护查重表](diagrams/03-identity.md#d03-m06) · [M07 一次提问可以包含几次 HTTP 请求](diagrams/03-identity.md#d03-m07) · [M08 先检查整批，再登记跨轮编号](diagrams/03-identity.md#d03-m08) |
| [04 · 消息转换与证据编号](diagrams/04-evidence.md) | [M09 命令、运行时和适配器怎样分工](diagrams/04-evidence.md#d03-m09) · [M10 从工具结果到下一次模型请求](diagrams/04-evidence.md#d03-m10) · [M11 模型怎样修正缺失的 path](diagrams/04-evidence.md#d03-m11) · [M12 哪些证据字段会发给模型](diagrams/04-evidence.md#d03-m12) · [M13 call_001 和 E7 分别指向哪里](diagrams/04-evidence.md#d03-m13) · [M14 两次同参查询能否复用 E1](diagrams/04-evidence.md#d03-m14) |
| [05 · 整轮预检、串行执行与预算](diagrams/05-round.md) | [M15 为什么执行前后都可能拒绝访问](diagrams/05-round.md#d03-m15) · [M16 一批结果何时写入正式历史](diagrams/05-round.md#d03-m16) · [M17 末轮生成还能调用工具吗](diagrams/05-round.md#d03-m17) |
| [06 · 参数修正、超时与重试](diagrams/06-retry.md) | [M18 参数修正机会何时消耗](diagrams/06-retry.md#d03-m18) · [M19 单项超时后还能重试吗](diagrams/06-retry.md#d03-m19) · [M20 谁负责重试，谁负责回填](diagrams/06-retry.md#d03-m20) · [M21 三次额度怎样留给两个调用](diagrams/06-retry.md#d03-m21) |
| [07 · 限流、缓存与系统指令](diagrams/07-limits.md) | [M22 收到 GitHub 429 后怎样回填](diagrams/07-limits.md#d03-m22) · [M23 限流信息穿过哪些层](diagrams/07-limits.md#d03-m23) · [M24 403 一定表示权限不足吗](diagrams/07-limits.md#d03-m24) · [M25 共享读取器为什么需要同步](diagrams/07-limits.md#d03-m25) · [M26 每轮更新哪些系统指令](diagrams/07-limits.md#d03-m26) |
| [08 · 候选答案、引用与配对](diagrams/08-candidates.md) | [M27 四个候选答案分别卡在哪一关](diagrams/08-candidates.md#d03-m27) · [M28 怎样识别可解析的候选正文](diagrams/08-candidates.md#d03-m28) · [M29 改用候选对象后谁回填调用 ID](diagrams/08-candidates.md#d03-m29) · [M30 混有未知编号的答案如何处理](diagrams/08-candidates.md#d03-m30) |
| [09 · 目录事实与证明边界](diagrams/09-facts.md) | [M31 目录证据为何可能不完整](diagrams/09-facts.md#d03-m31) · [M32 什么证据足以确认路径存在](diagrams/09-facts.md#d03-m32) · [M33 从候选结论追到一行目录记录](diagrams/09-facts.md#d03-m33) |
| [10 · 格式修正、停止与交付](diagrams/10-delivery.md) | [M34 格式修正时怎样阻止再次读工具](diagrams/10-delivery.md#d03-m34) · [M35 参数修正和格式修正各用在哪里](diagrams/10-delivery.md#d03-m35) · [M36 格式错误能再生成几次](diagrams/10-delivery.md#d03-m36) · [M37 前两次查证成功，第三次生成超时](diagrams/10-delivery.md#d03-m37) · [M38 回答和错误怎样一起返回](diagrams/10-delivery.md#d03-m38) · [M39 run 与 runLoop 如何分工](diagrams/10-delivery.md#d03-m39) · [M40 正式表有三份材料，最终交付几份](diagrams/10-delivery.md#d03-m40) |
| [11 · 入口授权与任务隔离](diagrams/11-runtime.md) | [M41 仓库名和提交号为何必须一起匹配](diagrams/11-runtime.md#d03-m41) · [M42 工具服务两仓，任务能访问几仓](diagrams/11-runtime.md#d03-m42) · [M43 常驻服务能复用哪些对象](diagrams/11-runtime.md#d03-m43) · [M44 在本地拒绝哪些 ask 输入](diagrams/11-runtime.md#d03-m44) · [M45 从 CLI 到任务状态的设计边界](diagrams/11-runtime.md#d03-m45) · [M46 同一个运行时能否隔离两份余额](diagrams/11-runtime.md#d03-m46) · [M47 公共契约与原生运行时如何连接](diagrams/11-runtime.md#d03-m47) · [M48 A 用完工具额度，B 还能查吗](diagrams/11-runtime.md#d03-m48) · [M49 从装配到查证，四次请求分别做了什么](diagrams/11-runtime.md#d03-m49) · [M50 ask 怎样写出答复并决定退出码](diagrams/11-runtime.md#d03-m50) |

[按主题查图](#d03-topics) · [返回开发记录](../../../PROGRESS.md#d03-dialogue-figures)
