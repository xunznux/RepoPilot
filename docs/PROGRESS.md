# RepoPilot 开发记录

**当前进度**　[D03 · 手写最小 ReAct 循环](#d03) · `DONE` · FR03、FR07 · `feat/d03-react-loop` 从已合入 D02 的 `main`（`ad8b1a3`）开出。[单轮模型响应分类](#d03-branch)已提交为 `2933cb2`，[同轮 ID 校验](#d03-call-ids)为 `917495e`，[任务级跨轮查重](#d03-id-scope)为 `06396e0`，[单条工具消息转换](#d03-tool-message)为 `3f10970`，[字段与枚举注释](#d03-field-comments)为 `b345d38`，[任务内目录证据编号与反查](#d03-evidence)为 `6a2d332`，[整轮工具调用预检](#d03-batch)为 `cbd3fe7`。[串行执行和整轮写入](#d03-tool-round)已提交为 `947e0ee`。[包内原生循环](#d03-loop)已提交为 `e57c7f4`。[参数错误修正](#d03-correction)已提交为 `0c86099`，含[连续两次 BAD_ARGS 的流转案例](#d03-correction-case)。[单项工具超时重试](#d03-tool-retry)已提交为 `aad0817`。[限流处理](#d03-rate-limit)已提交为 `8580df7`。[系统提示词](#d03-prompt) `d03-ask-v1` 已提交为 `0e5119f`。[候选正文解析](#d03-answer-parse)已提交为 `8e40fe4`。[候选引用编号核验](#d03-citations)已提交为 `1a4b4ab`，含[工具结果配对说明](#d03-answer-pairing)。[目录事实核验](#d03-tree-fact)和提示词 `d03-ask-v2` 已提交为 `6d9a958`。[一次格式修正](#d03-format-role)与 `d03-ask-v3` 已提交为 `376e100`。[最终回答组装与停止原因](#d03-delivery)已提交为 `bdb922a`。[ask 参数解析与单仓授权](#d03-ask-scope)已提交为 `1c5732b`。[运行入口与任务隔离](#d03-runtime-ownership)已提交为 `b27dbb6`。[命令包依赖装配](#d03-assembly)已提交为 `262f042`。[答复 JSON 映射](#d03-ask-json)已提交为 `613db0b`。[ask 命令分发、诊断与退出码](#d03-ask-cli)已提交为 `6536d3f`。[项目结构与调用链](PROJECT_STRUCTURE.md)及[内部命名与注释](#d03-readability-tests)已提交为 `0728b61`。[同轮两次工具调用的端到端脱敏回放](#d03-ask-replay)通过，已提交为 `f92b956`。[项目结构图文](PROJECT_STRUCTURE.md)已提交为 `93310c0`。[真实闭环与提示词 v4](#d03-live-results)已提交为 `d4fd1d6`。

**D03 正式报告**　`8c46915` · [章导读与七节](architecture/v0.1/D03/README.md) · [88 道思考题](architecture/v0.1/D03/questions.md) · [12 个实现追问](architecture/v0.1/D03/details.md) · [本章总结](architecture/v0.1/D03/review.md) · [终稿复验](#d03-report-final)　**D03 对话图册**　首批 `4a203e5` · [T184–T187 回放边界与配对](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t184) · [M50 退出码与写入故障](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m50) · [T182 命令输出](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t182) · [T183 公开字段](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t183) · [M49 装配与查证实测](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m49) · [按问题找图](architecture/v0.1/D03/diagrams.md) · [11 个主题](architecture/v0.1/D03/diagrams.md#d03-topics) · [归档范围与核验](#d03-dialogue-figures)

**最近验证**　[项目结构图文复验](#d03-structure-figures)通过，四张图配有源码入口和离线用例。[报告复查和终稿复验](#d03-report-final)通过。[独立讲解的离线核对](#d03-oral-checks)确认两项调用的状态变化，并复现了“有证据但答非所问”的情形。此前[真实模型闭环与指定 CLI 命令](#d03-live-results)分别通过。提示词 v3 下发生整轮拒绝，v4 下两次观察均核实模型自主发起一次根目录查询、实际执行、按 ID 回填和最终引用。另有[六个离线对照用例](#d03-live-proof-tests)。[双调用回放](#d03-ask-replay)两组均通过。根目录和子目录共 3 次 GET，两次根目录共 2 次 GET。两组的第二次模型请求都有 5 条消息，分别核对助手原文、调用顺序和两份结果。11 种临时故障均被检出。六包离线竞态测试、`go vet` 和 `make verify` 通过。此前的[错配实验](#d03-replay-boundary-tests)、[项目结构专项](#d03-readability-tests)和[进程测试](#d03-ask-cli-tests)另列。

**下一步**　D03 实现、专项验收和[本人独立讲解](#d03-oral)已完成。D03 报告与思考题已归档。使用[开发日启动 Prompt](TASK_PROMPT.md)只读接手 D04，核对 D03 合并状态，再确认分支和工作范围。后续开发日沿用同一文档，旧版由 Git 保留。

**阻塞**　无技术阻塞。产品不自动加载 `.env`。在新终端中按 [README 使用教程](../README.md#run-ask)加载并导出三项 Chat 变量后，[查询 flow 的真实命令](#d03-ask-env)已通过。

**D02 提交记录**　[D02 · 实现工具契约和注册表](#d02) · `DONE` · FR01 · 路线 A · `feat/d02-tool-registry` 从 `main` 的 `17d1f08` 开出。[Tool 契约](../internal/core/tool_execution.go#L10)已提交为 `fe4dc87`，[Registry](../internal/tools/registry.go#L25) 已提交为 `1838599`，[list_tree 实参解析](#d02-args)已提交为 `416aeed`，[清单授权冲突检查](#d02-allow)已提交为 `ab91a36`，[排序和前缀树优化](#d02-allow-sort)已提交为 `2eb56a9`，[列目录权限判断](#d02-list-scope)已提交为 `1be2e92`。[list_tree.Execute](#d02-list-execute) 已提交为 `dc69c12`。[GitHub 根目录读取](#d02-github-root)已提交为 `aa41363`，方法注释已提交为 `15aad0c`。[子目录定位](#d02-github-path)已提交为 `39faef8`。[目录树缓存](#d02-cache)已提交为 `0912529`，按 [ADR-019](DECISIONS.md#adr-019) 保留 `sync.Mutex`。根目录真实验收和离线回放已提交为 `8544e84`，单测调试配置已提交为 `5614c5d`。实现、验收和[本人独立讲解](#d02-learning)已完成，见[日终复盘](#d02-review)。

**D02 收尾**　[终稿复验](#d02-report-final)已处理八处审稿意见。`f71cc7b` 归档报告、独立讲解和日终复盘，PR #3 合入 `main`（`ad8b1a3`）。合并提交与 D02 分支末端的文件内容一致。

**产品验收**　[两次同名同参查询](#d02-shared-root)的并发回放通过 20 轮竞态检测，共用空缓存时每轮两次 GET，分别得到两份结果。全量离线竞态测试、`go vet ./...` 和 `make verify` 通过。[GitHub 真实验收](#d02-live)与[脱敏回放](#d02-replay)分别通过。Eino 提交 `2a53e467` 指向根树 `0c804213`，原始根目录 25 项，按授权保留 6 项，含 `compose/`。子目录与[缓存并发](#d02-cache-tests)仍以离线实验证据为准。D01 已合入 `main`，25/25 完成。

**D02 图文报告**　[题库与图文复验](#d02-report-qa) · [章导读与六个小节](architecture/v0.1/D02/README.md) · [项目技术架构](architecture/v0.1/D02/README.md#architecture) · [详细工具调用图](architecture/v0.1/D02/README.md#sequence) · [单页复盘](architecture/v0.1/D02/review.md) · [22 条原则去向](architecture/v0.1/D02/review.md#principles)。[用户提问到回复](architecture/v0.1/D02/README.md#roundtrip)标出 D03 尚未接入的部分。

**学习材料**　`e792acd` · [D01 题库与版本复验](#d01-report-qa) · [D01 章导读](architecture/v0.1/D01/README.md) · [第二项参数截断的处理](architecture/v0.1/D01/05-response.md#batch) · [本章复盘与练习](architecture/v0.1/D01/review.md)。已对照 [D00 工程准备](#d00)、[D01 实现与变更](#d01-changes) 和[工程决策](DECISIONS.md)复核原因与影响。更多厂商的接入取舍见[多厂商设计时机](#d01-provider-design)。

**图文报告**　按新版 Skill [重写 D01 报告和六个技术小节](#d01-report-revision)。从[项目架构图](architecture/v0.1/D01/README.md#architecture)定位各层职责，或在[单页报告](architecture/v0.1/D01/review.md)中对照同一正常输入的三种变化。保留[此前的审稿记录](#d01-skill-checks)，产品验收不变。

**专题博客**　[D01 · 模型说要查目录，程序拿到了什么？](blog/repopilot/d01.html) · [D02 · 根目录有 25 项，怎么只剩 6 项？](blog/repopilot/d02.html) · [D03 · 答对了，怎样证明程序真的查过目录？](blog/repopilot/d03.html) · [完整时序图](blog/repopilot/d03.html#tech-fig-sequence) · [同轮两次调用的状态对照](blog/repopilot/d03.html#tech-fig-state) · [三篇离线复验](#d03-blog)。三篇均未发布。此前的 [D01 修订](#d01-blog-revision)、[D02 权限回放](#d02-blog)和[双视图改版](#d02-blog-views)保留原记录。

| 开发日 | 状态 | 设计思想与原则 | 快速定位 |
| --- | --- | --- | --- |
| [D03 · 手写最小 ReAct 循环](#d03) | DONE | [调用身份与完整轮次](#d03-principles) · [跨轮状态](#d03-p03) · [生成与验收](#d03-p04) · [整批校验](#d03-p05) · [编号作用域](#d03-p06) · [并发访问](#d03-p07) · [结果与协议](#d03-p08) · [证据复用](#d03-p09) · [权限检查时机](#d03-p10) · [状态写入时机](#d03-p11) · [收尾预算](#d03-p12) · [参数修正](#d03-p13) · [超时重试](#d03-p14) · [限流职责](#d03-p15) · [时间与共享范围](#d03-p16) · [请求与历史](#d03-p17) · [断言与证据](#d03-p18) · [外部输入与应用字段](#d03-p19) · [引用资格](#d03-p20) · [事实与表述](#d03-p21) · [纠错与消息角色](#d03-p22) · [执行与交付](#d03-p23) · [授权来源](#d03-p24) · [装配与探测](#d03-p25) · [交付与退出](#d03-p26) · [公开字段测试](#d03-p27) · [写入与重试](#d03-p28) · [依赖与调用](#d03-p29) · [配对断言](#d03-p30) · [验收依据](#d03-p31) · [展示名与实参](#d03-p32) | [真实联调](#d03-live-results) · [尾随斜杠反例](#d03-live-path) · [真实闭环四问](#d03-live-proof-exercise) · [双调用回放](#d03-ask-replay) · [回放四问](#d03-replay-exercise) · [错配实验](#d03-replay-boundary-tests) · [项目结构](PROJECT_STRUCTURE.md) · [可读性验证](#d03-readability-tests) · [对话图册](architecture/v0.1/D03/diagrams.md) · [设计问答](#d03-qa) · [单轮判断流程图](#d03-branch) · [错误分类](#d03-reply-errors) · [同轮 ID](#d03-call-ids) · [跨轮 ID](#d03-id-scope) · [结果回填](#d03-tool-message) · [目录证据](#d03-evidence) · [整轮预检](#d03-batch) · [串行执行](#d03-tool-round) · [自动循环](#d03-loop) · [状态表](#d03-state-timing) · [双调用题](#d03-state-exercise) · [预算四问](#d03-budget-exercise) · [修正思考题](#d03-correction-exercise) · [连续参数错误](#d03-correction-case) · [超时重试](#d03-tool-retry) · [重试四问](#d03-tool-retry-exercise) · [限流处理](#d03-rate-limit) · [限流四问](#d03-rate-limit-exercise) · [系统提示词](#d03-prompt) · [提示词四问](#d03-prompt-exercise) · [答案校验](#d03-answer-check) · [正文解析](#d03-answer-parse) · [证据四问](#d03-answer-exercise) · [调用配对与候选](#d03-answer-pairing) · [引用四问](#d03-citation-exercise) · [逐条核验](#d03-citations) · [核验测试](#d03-citation-tests) · [目录支持范围](#d03-tree-support) · [目录四问](#d03-tree-support-exercise) · [路径事实](#d03-tree-fact) · [路径核验测试](#d03-tree-fact-tests) · [格式修正四问](#d03-format-exercise) · [重写与预算](#d03-format-role) · [修正测试](#d03-format-tests) · [最终回答](#d03-delivery) · [交付四问](#d03-delivery-exercise) · [入口授权](#d03-ask-scope) · [入口四问](#d03-ask-scope-exercise) · [运行入口与隔离](#d03-runtime-ownership) · [运行入口四问](#d03-runtime-exercise) · [装配四问](#d03-assembly-exercise) · [装配实测](#d03-assembly-tests) · [命令输出四问](#d03-cli-output-exercise) · [答复 JSON](#d03-ask-json) · [输出实测](#d03-ask-json-tests) · [命令入口](#d03-ask-cli) · [写入四问](#d03-ask-cli-exercise) · [进程实测](#d03-ask-cli-tests) · [验收证据](#d03-tests) · [自测](#d03-learning) · [日终复盘](#d03-review) · [报告归档](#d03-report-final) |
| [D02 · 实现工具契约和注册表](#d02) | DONE | [工具契约与注册](#d02-principles) · [校验位置](#d02-p06) · [抽象时机](#d02-p07) · [授权边界](#d02-p12) · [错误顺序](#d02-p13) · [性能取舍](#d02-p14) · [默认拒绝](#d02-p15) · [零读取](#d02-p16) · [空集判断](#d02-p17) · [提交与目录树](#d02-p18) · [下一次访问前的校验](#d02-p19) · [缓存与授权](#d02-p20) · [并发复用](#d02-p21) · [回放边界](#d02-p22) | [设计问答](#d02-qa) · [验收证据](#d02-tests) · [自测](#d02-learning) · [日终复盘](#d02-review) |
| [D01 · 锁定仓库与模型协议](#d01) | DONE | [架构演进、协议与验证](#d01-principles) | [设计与选型](#d01-design) · [设计问答](#d01-qa) · [多厂商取舍](#d01-provider-design) · [实现与变更](#d01-changes) · [验收证据](#d01-tests) · [问题与改进](#d01-fixes) · [自测](#d01-learning) · [日终复盘](#d01-review) |
| [D00 · 工程准备](#d00) | DONE | [可复现性与证据边界](#d00-principles) | [验收证据](#d00-tests) · [问题与改进](#d00-fixes) · [日终复盘](#d00-review) |

D00 单列。D01–D30 计划 150 小时，实际投入未计时。依据 [技术方案](feishu/TECHNICAL_PLAN.md) 修订 157 和 [AI 手册](feishu/AI_GUIDE.md) 修订 29。长期取舍见[工程决策](DECISIONS.md)，更新与交接规则见[协作指南](../AGENTS.md)。用 `git status --short --branch` 和 `git log -1 --oneline` 核对现场。

<a name="d03"></a>

## D03 · 手写最小 ReAct 循环

FR03 源码问答、FR07 自主查证 · P0 · 2026-12-30 开工 · [D03 计划](feishu/TECHNICAL_PLAN.md#L829) · `feat/d03-react-loop` · 起点 `ad8b1a3`，工作区干净 · 计划 5 小时

### 任务与验收标准

**目标**　用“查询 Eino 根目录并列出 compose 所在路径”串起 D01 的模型通信与 D02 的目录读取。`cmd/repopilot` 装配 `ask`，`internal/runtime/native` 负责唯一的原生循环，复用已有核心契约、注册表、授权和读取器。范围包括相关测试、脱敏回放和使用说明。文件读取留到 D04，并发调度和无进展检测留到 D05。

- [x] 核对 D01、D02 合并基线，区分助手发起的请求、Go 返回值和发给模型的工具消息。
- [x] 推演单次生成返回后，哪些数据需要跨轮保留，怎样区分工具请求、候选答案与异常。
- [x] 独立测试单次生成的结果，区分失败、工具请求、候选答案和截断回复。
- [x] 单独校验同轮全部调用 ID，拒绝缺失、空白和重复，保留同名同参但编号不同的请求。
- [x] 以每个任务独占的集合验证跨轮查重、独立任务同号和整批失败后状态不变。
- [x] 将一次可回填的结果转换成 `tool` 消息，核对成功与参数错误的原始调用 ID、正文和证据字段。
- [x] 为本次任务登记目录证据，按原始编号查回，未知编号返回未命中。模型答案解析与引用校验另验。
- [x] 独立验证整轮启动条件。核对预算、调用 ID、本轮候选和工具实现，失败时零执行、原集合与预算不变。
- [x] 按预检计划串行执行，逐次扣减工具额度，区分可回填的失败和必须终止的异常。
- [x] 接入包内实际循环，覆盖无调用、一次调用、连续多轮和异常结束。核对下一次请求中的完整历史，同名同参的不同 ID 也各有一条对应结果。
- [x] 验证同轮多项 `BAD_ARGS` 共用一次修正机会，修正后再遇参数错误时只允许回答，保留完整反馈与已有证据。
- [x] 在预算内对单项工具超时退避重试一次，保留后续项首次执行的额度，核对最终结果与证据。
- [x] 区分限流与普通不可用，传递等待时间，验证限流、取消和预算边界。
- [x] [离线复核异常分支](#d03-error-review)。覆盖缺失或重复 ID、未知工具、非法参数、越权、工具与模型故障、预算、超时及取消，核对中途失败不发送半轮历史。
- [x] 接入版本化的系统提示，每次生成核对授权、工具简介、预算、工具开关和历史配对。
- [x] 按[输出约定](feishu/TECHNICAL_PLAN.md#L670)解析 `claims` 和 `unknowns`，拒绝纯文本、额外字段和不完整结论。
- [x] 按本次正式证据表逐条核对候选引用，处理混合编号、重复编号、无工具猜测和全部引用失败。
- [x] 按 `tree` 证据核实单条路径存在结论，排除错误父目录、同名后缀、否定和额外推断。
- [x] 正常停止后若候选格式不合格，在余额内禁用工具重写一次，重新核验引用和路径，保留错误分类。
- [x] [组装最终回答、运行编号、证据、状态与停止原因](#d03-delivery)，核对正常、部分、缺证和失败的 Go 返回值。
- [x] [在命令包内解析 ask 参数](#d03-ask-input-tests)，按仓库和完整 SHA 选中同一条锁记录，生成独立的单仓授权。拒绝错配和无效清单。
- [x] [提供 Runtime.Run](#d03-runtime-tests)，用同一组依赖顺序及重叠运行两次提问，核对同号调用、授权、消息、余额和证据独立。
- [x] 在 `cmd/repopilot` 内[装配目录工具和原生运行时](#d03-assembly-tests)，验证本地失败零请求、两次生成之间的实际工具执行与结果回填。
- [x] [命令包内映射答复 JSON](#d03-ask-json-tests)，核对公开字段、编号、顺序、空数组、异常定位与写入失败。
- [x] [接通 ask 命令分发、标准输出、脱敏诊断与退出码](#d03-ask-cli-tests)，从命令入口验证非法请求零外呼。
- [x] 补齐[六包结构和核心调用图](PROJECT_STRUCTURE.md)，验证内部改名、源码注释和导航，保持业务行为不变。
- [x] [离线脱敏回放](#d03-ask-replay)验证同轮两次调用的结果数量、顺序、编号与内容。
- [x] [真实模型](#d03-live-results)至少请求一次 `list_tree`，实际执行并回填，最终回答包含 `compose/` 和 [Eino 锁定提交](../repos.lock#L6)。直接猜中仍失败。
- [x] 本人独立讲解完整调用链、状态转换、异常路径与验证依据，完成[多调用状态推演](#d03-oral)。

<a name="d03-dialogue-figures"></a>

### 对话图资源

首批归档截至[运行入口与任务隔离](#d03-dialogue-runtime)，[D03 对话图册](architecture/v0.1/D03/diagrams.md)分 11 个主题，保存 48 张 Mermaid 图和 181 处文字图与分步示例。每张图都有 PNG、图源、内容说明和对应记录。早期推演、反例与实测分开标注，同一示意在不同问题下保留各自的解释。

复习时可对照[会话与任务的编号边界](architecture/v0.1/D03/diagrams/03-identity.md#d03-t063)、[四类状态的更新时间](architecture/v0.1/D03/diagrams/05-round.md#d03-m16)、[运行时分层](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m47)和[两次运行重叠的实验](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m48)。后续按开发日在 `architecture/v0.1/Dxx/diagrams.md` 维护索引，图放在同目录下的 `assets/dialogue/`。已按[收尾清单](#d03-summary-figure)核对最终实现，见[图例与版本勘误](architecture/v0.1/D03/details.md#versions)。

<a name="d03-dialogue-runtime"></a>

**运行时图示的依据**　M45–M48 和相关文字图记录 `1c5732b` 之后的本地实验。只读声明和查找方法来自同一注册表，每次 `Run` 独立持有授权、消息、调用 ID、证据与余额。实验让 A 用完 12 次工具额度后暂停，B 仍能从 12 次开始。两者都使用 `call_001` 和 `E1`，分别只见 `compose/` 和 `schema/`。模型与读取函数均为离线替身，图册提交不包含这组运行时代码。

**首批核验**　逐份比对 48 份 Mermaid 和 181 份文字图源，检查 229 张 PNG、3 份重排版 SVG 与所有图注链接。12 个 Markdown 页面在本地按 390 和 1100 像素宽度预览通过，`make verify` 离线通过。本次只归档图示，未运行模型联调。

**装配补图**　[从装配到查证的四次请求](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m49)与[装配专项](#d03-assembly-tests)对应。装配完成时共 230 张 PNG。

**输出补图**　[T182 三种输出](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t182)记录命令接入推演，[T183 公开字段与编码](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t183)记录命令包内已验证的映射。补图后共 232 张 PNG。

**命令分发补图**　[M50](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m50)展示有无运行编号时的分支，按[写入四问](#d03-ask-cli-exercise)标出业务结果与写入错误怎样共同决定退出码。命令分发补图后共 233 张 PNG。

**双调用回放补图**　[T184 HTTP 模拟边界](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t184)、[T185 交换 ID 的反例](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t185)、[T186 四条历史与五条消息](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t186)与 [T187 逐项配对](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t187)保留推演和图源，实测另见[双调用回放](#d03-ask-replay)。图册共 50 份 Mermaid、187 份文字图源和 237 张 PNG。

<a name="d03-summary-figure"></a>

### D03 收尾报告必配图与总结必查项

- [x] **标注[真实联调的三种路径](#d03-live-results)**。区分 v3 的第二项拒绝、v4 根据请求轨迹推断的一次格式修正和 v4 的直接完成。列出每次模型请求的消息数、工具轮次及实际读取次数，单列真实 CLI 和双调用固定样本，避免混用不同运行的证据。
- [x] **在状态图末尾展开[交付分支](#d03-delivery)**。用同一份 `E1` 比较正常回答、仅有缺口、模型故障和越权，标出每种情况能交付的字段。对照[三次生成的失败用例](#d03-delivery-tests)与实际命令输出，区分 `Status`、`StopReason`、Go 错误及退出码。
- [x] **对照[核验的三个层次](#d03-tree-fact)和[纠错方式](#d03-format-role)**。用两条同为空结论的反例讲清引用失败与材料不足。沿一次任务画清参数修正后再遇格式错误时，谁生成反馈、哪条消息必须保留、哪次操作消耗哪份预算。标明哪些行为已经实测。
- [x] **在工具配对图中追踪[两个编号](#d03-answer-pairing)**。沿一次根目录查询标出 `call_001` 从助手请求到工具消息的位置，以及 `E1` 从结果正文到候选结论的位置。再用两次相同查询说明两个调用 ID 如何对应同一份证据。
- [x] **在消息历史图中并排画出任务历史与每次请求**。按[本机实验](#d03-prompt-tests)标注任务内 `1 → 4`、模型收到 `2 → 5`，解释为何系统消息只出现在请求中。把题目里提到的 `compose/`、授权允许查询的 `compose/` 和真实返回的 `E1` 分开标示。
- [x] **画出[限流时的两条读取路径](#d03-rate-limit-detail)**。沿同一仓库画出授权后命中缓存和需要新 GET 的分支。标注读取器的共享期限、任务的剩余预算与每次尝试的子上下文，核对[同一轮两次等待](#d03-rate-limit-tests)为何只发生一次。
- [x] **对照[两次参数错误](#d03-correction-case)和[同一调用超时重试](#d03-tool-retry)**。分别标出模型请求、调用 ID、实际执行次数和回填条数。补充[混合错误测试](#d03-tool-retry-tests)，解释为什么提示能否修正要等整轮预算确定。
- [x] **在章总结中列出[四类状态的更新时间](#d03-state-timing)**。按 [D03-P11](#d03-p11) 和 [ADR-026](DECISIONS.md#adr-026) 逐行解释状态代表什么、提前或推迟更新会出什么错。流程图标明整轮预检通过、每项执行前、整轮可回填三个时点，画清暂存证据何时进入正式表。
- [x] **在章总结中保留[双调用思考题与详细答案](#d03-state-exercise)**。沿用 Eino 根目录案例，逐项对照 `BAD_ARGS` 与 `FORBIDDEN` 下的预算、ID、证据、助手消息、工具消息和后续请求，补上首项期间取消的反例。用[专项测试和本地请求记录](#d03-tool-round-tests)核对数字与消息顺序。另核对[预算四问](#d03-budget-exercise)，用届时的实现和验收结果说明哪些建议已采纳、哪些仍待验证。

- [x] **用一张完整的图讲清同一会话中两次提问与一次提问内多轮模型交互的区别**。D03 全部验收、本人独立讲解并完成复盘后，在本章总结中绘制。按时间展开一个会话中的两个独立任务。第一次提问定位 Eino 的 `compose/`，第二次追问 `schema` 目录。标出每次提问的起止、内部各轮 `Generate`、工具执行、原始 `assistant` 请求及按 ID 对应的 `tool` 结果。画出每个任务的 `seenIDs` 从创建、整批登记到释放，比较同轮重复、跨轮冲突和下一任务可复用 `call_001`。明确结果引用原 ID 属于正常配对。
- 同一张图中区分用户会话、任务、模型请求和底层连接的生命周期。展示循环由谁驱动、每轮 `messages` 怎样变化，以及[断开连接仍可回传历史、复用连接也不会自动补齐历史](#d03-connection-test)。标明 D03 实测范围与未来会话服务推演的分界。第二次提问画出应用恢复此前问答、新建任务级集合的过程。示例中旧工具调用未传入新请求。若旧工具历史完整重发，还须核对模型协议对重复 ID 的约束。
- [x] **另画一张 RepoPilot 分层架构与职责关系图**。标注[运行入口与任务状态](#d03-runtime-ownership)，并排画出 A、B 都使用 `call_001` 时各自的余额、授权与 `E1`，区分共享依赖和任务独占数据。以收尾时的源码和 `go list` 为准，分别标出包依赖、装配注入和运行时数据流。沿 Eino 根目录案例画出 CLI 绑定授权、原生循环分别调用模型与工具、工具经注入的读取函数访问 GitHub 缓存和 API。把共享契约放在各使用方旁边。突出[工具结果、历史消息和 SDK 请求之间的两次转换](#d03-tool-message)，标出谁持有原调用 ID、谁登记证据、谁处理厂商协议。区分已连通路径与待实现部分。

<a name="d03-qa"></a>

### 设计问答

#### 工具执行之后，第二次模型请求怎样获得目录证据？

**[双调用回放](#d03-ask-replay)和[真实闭环](#d03-live-results)均已验证**　[Generate](../internal/model/generate.go#L24) 返回助手消息时，第一次非流式请求已经结束。再次调用时，[buildRequest](../internal/model/request.go#L25) 只转换调用方传入的历史。复用客户端、记录日志或命中目录缓存都不会把 Go 返回值自动发给模型。[Tool.Execute](../internal/core/tool_execution.go#L14) 可独立返回 `ToolResult`，由持有原请求的外层负责回填，沿用 [ADR-010](DECISIONS.md#adr-010) 和 [ADR-011](DECISIONS.md#adr-011)。

| 案例中的历史变化（推演） | 模型请求能够表达的信息 |
| --- | --- |
| `system → user` | 授权与任务要求，用户要定位 `compose/` |
| 追加 `assistant`，含 `call_001`、`list_tree` 和 `{"path":"."}` | 原始请求已保留，仍在等待结果，不能发送半轮 |
| 追加 `tool`，`ToolCallID=call_001`，正文含授权后的目录证据 | 第二次请求可把根目录的实际返回值关联到原调用 |

**为什么要保留原请求**　只留下编号和结果，无法单凭编号还原工具名及参数。把结果写成 `assistant` 并携带 `ToolCallID` 会被[消息转换](../internal/model/message.go#L47)拒绝。保留助手正文和调用列表时，[适配器](../internal/model/message.go#L66)会排除本地响应元数据。两条合法结果即使交换编号也可能各自转换成功，配对需在下一次实际请求上检查。

<a name="d03-branch"></a>

#### 一次生成已经返回，整次查询也完成了吗？

**已接入[包内循环](#d03-loop)**　以查询 Eino 根目录为例。[classifyReply](../internal/runtime/native/reply.go#L40) 接收 `Generate` 的两个返回值，先检查错误，再结合 `ResponseMeta.FinishReason` 和 `ToolCalls` 判断本轮去向。原消息留给调用方。包内 [replyKind](../internal/runtime/native/reply.go#L11) 的零值为拒绝，两个有效分支只指定下一步要做的校验。选型见 [ADR-020](DECISIONS.md#adr-020)。

**单轮判断流程图**　从上往下读，命中任一返回分支就结束本次分类。图中“拒绝”均返回 `replyRejected`，第二个返回值说明原因。

```mermaid
flowchart TD
    A["Generate 返回 reply 和 generateErr"] --> B{"generateErr 非空？"}
    B -->|是| C["拒绝，保留原错误链"]
    B -->|否| D{"助手角色、结果编号和元数据符合约定？"}
    D -->|否| E["拒绝，errInvalidReply"]
    D -->|是| F{"ToolCalls 非空？"}
    F -->|是| G{"FinishReason 为 tool_calls？"}
    G -->|是| H["replyToolCalls，nil"]
    G -->|否| E
    F -->|否| I{"FinishReason 是什么？"}
    I -->|stop| J{"去除首尾空白后还有正文？"}
    J -->|是| K["replyAnswerCandidate，nil"]
    J -->|否| E
    I -->|length| L["拒绝，errReplyTruncated"]
    I -->|content_filter| M["拒绝，errReplyFiltered"]
    I -->|其他或缺失| E
```

**沿案例读图**　助手说“我先查看目录。”，同时请求 `call_001 → list_tree({"path":"."})`，结束原因为 `tool_calls`。此时正文只是行动说明，返回 `replyToolCalls`，下一步校验调用。若助手以 `stop` 结束、没有调用且正文写着“根目录下有 compose/”，则返回 `replyAnswerCandidate`。两个分支在分类时错误均为 `nil`，后者的纯文本会在[正文解析](#d03-answer-parse)时被拒绝。直接猜中路径无法通过验收。见[两类有效输入](../internal/runtime/native/reply_test.go#L27)。

<a name="d03-reply-errors"></a>

#### 拒绝本轮回复就要终止任务吗？

[`replyRejected`](../internal/runtime/native/reply.go#L15) 只说明当前回复不可用。`replyKind` 决定处理分支，`error` 保留具体失败原因。外层循环据此判断是否终止任务。下表按 [classifyReply](../internal/runtime/native/reply.go#L40) 的检查顺序排列，命中即返回，后续条件不再参与判断。

| 触发条件 | 随 `replyRejected` 返回的错误 | 判断依据与反例 |
| --- | --- | --- |
| `Generate` 返回错误，包括取消、超时、请求或响应转换失败 | 原样返回 `generateErr` | 即使同时收到完整的 `list_tree` 请求，也不能执行。用 `errors.Is` 沿原错误链识别 `context.Canceled` 或 `context.DeadlineExceeded`。见[生成错误测试](../internal/runtime/native/reply_test.go#L92)。 |
| 角色非 `assistant`、消息顶层 `ToolCallID` 非空，或缺少 `ResponseMeta` | `errInvalidReply` | 顶层 `ToolCallID` 属于回填结果。助手发出的请求编号在 `ToolCalls[i].ID`。见[消息约束测试](../internal/runtime/native/reply_test.go#L63)。 |
| 有调用，结束原因却不是 `tool_calls` | `errInvalidReply` | 即使首项参数完整，后续调用也可能被截断。拒绝整批，不能执行其中一项。见[冲突测试](../internal/runtime/native/reply_test.go#L38)。 |
| 无调用，`stop`，正文为空或只有空白 | `errInvalidReply` | 没有可交给答案校验的内容。见[空白正文测试](../internal/runtime/native/reply_test.go#L36)。 |
| 无调用，`length` | `errReplyTruncated` | 即使正文恰好能解析为完整 JSON，长度限制仍中断了生成。见[截断测试](../internal/runtime/native/reply_test.go#L32)。 |
| 无调用，`content_filter` | `errReplyFiltered` | 相同正文受到内容过滤时，保留独立的错误原因。见[过滤测试](../internal/runtime/native/reply_test.go#L33)。 |
| 无调用，结束原因为 `tool_calls`、缺失或未知 | `errInvalidReply` | 没有请求可执行，也无法确认自然结束。固定错误不回显外部字段。见[未知原因与空列表测试](../internal/runtime/native/reply_test.go#L34)。 |

**为什么同样是 `length`，看到的错误可能不同？**　[D01 的 validateChoice](../internal/model/response.go#L79) 允许非空的截断纯文本通过，D03 读到 `length` 后返回 `errReplyTruncated`。若还带有工具调用，D01 已拒绝整批，D03 直接保留 `Generate` 返回的转换错误。只有在绕过这层校验、直接把矛盾消息和 `nil` 错误传给分类函数时，才会命中表中的调用冲突分支。这一区分沿用 [D01-P11](#d01-p11)。

**后续职责**　[整轮预检](#d03-batch)已接入[调用 ID 校验](#d03-call-ids)，区分模型请求未开放名称与已声明工具查不到实现。工具按实际参数与 `Scope` 检查授权。证据是否支持结论留给答案校验。[串行执行](#d03-tool-round)负责逐项扣减工具额度。[外层循环](#d03-loop)按次扣减模型额度。[参数错误修正](#d03-correction)已限制为一轮，[单项超时](#d03-tool-retry)可在预算内重试一次。[限流](#d03-rate-limit)与超时共享该次重试。[任务交付](#d03-delivery)区分修复后的正常结果和所有读取均失败的情况。

**参考实现**　Eino `2a53e467` 的 [NewAgent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L329-L378) 用图状态传递消息，按工具调用检查结果选择下一节点。eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 仅作开发参考，[genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L689-L723) 按输入转换消息。

eino-ext 的 [buildGenerateResponse](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L817) 同时保留正文、调用和结束原因。WeKnora `3d8a8142` 的 [analyzeResponse](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L431-L574) 可把非空截断正文标为截断后交出，[runReActIteration](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1355-L1365) 在普通工具批次完成后分别更新执行记录与消息历史。RepoPilot 要核对结构化答案，单轮判断拒绝把截断正文送入正常答案分支。

<a name="d03-call-ids"></a>

#### 两个调用分别合法，为什么仍要在第一次执行前检查整轮 ID？

**反例**　助手要查 Eino 根目录和 `schema` 子目录。若第一项一通过就执行，第二项才发现编号重复，先前的 GitHub 请求已经消耗额度。把两份结果都写成 `ToolCallID=call_001` 会失去唯一对应关系。若只保留一份，又会遗漏一个请求。[技术方案](feishu/TECHNICAL_PLAN.md#L641)要求请求与结果一一对应，禁止把半轮消息发给模型。

**校验输入与输出**　以下各行的首项均为 `call_001 → list_tree({"path":"."})`。第二项也调用 `list_tree`。下标从 0 开始。

| 第二项的 ID 与路径 | [validateToolCallIDs](../internal/runtime/native/call_ids.go#L25) 的返回值 | 对该轮的影响 |
| --- | --- | --- |
| 空或纯空白，`schema` | `errMissingToolCallID`，指出 `tool_calls[1]` | 无法引用第二项，整批拒绝。 |
| `call_001`，`schema` | `errDuplicateToolCallID`，指出 `tool_calls[0]` 和 `tool_calls[1]` | 两个路径共用一个 ID，整批拒绝。 |
| `call_002`，`.` | `nil` | 两个独立请求。即使复用同一份根树，后续仍须各回填一条结果。 |

**调试顺序**　以重复编号为例，首项通过后 `firstIndex` 为 `{"call_001": 0}`。读取第二项得到 `first=0, exists=true`，立即返回重复错误。只检查 `first != 0` 会漏掉与首项的冲突。原始调用列表保持不变。只在判空时使用 `TrimSpace`，比较时沿用 [D01 原样保留的编号](../internal/model/response.go#L118)，不改大小写或前导零。见 [ADR-021](DECISIONS.md#adr-021)。

**调用关系与边界**　下面的前两步和 ID 校验已在[本地模拟](#d03-call-id-tests)中串联。[手工串联](#d03-tool-round-tests)后又用[自动循环](#d03-loop-tests)核对第二次请求。

```text
Generate → classifyReply
  ├─ Generate 已因缺 ID 返回错误 → replyRejected，保留原错误
  └─ replyToolCalls → 确认本轮允许调用 → prepareBatch → acceptBatch → validateToolCallIDs
       ├─ 缺失或重复 → 返回校验错误，调用方应在执行第一项前停止
       └─ 全部通过 → 保留每次请求及其原始顺序，等待后续检查
```

**上游做法与取舍**　eino-ext `03db0f5c` 的 [toMessageToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L367) 按原序转换 ID、名称和参数。Eino `2a53e467` 在 [genToolCallTasks](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L934) 按名称选工具，另存调用 ID。[Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1177-L1189) 先准备整批任务再执行，普通文本结果按原下标交给 [ToolMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1240)，由它[写入关联 ID](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1158-L1168)。这些操作能保序，不能据此推断已查重。RepoPilot 的整轮唯一性检查依据[自己的协议要求](feishu/TECHNICAL_PLAN.md#L616)。

WeKnora `3d8a8142` 的 [runToolCallAnswered](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L469-L473) 为兼容不同服务商先[规范化 ID](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/normalize_id.go#L30-L52)，空白时可以用名称和下标生成。随后 [appendToolResults](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1084-L1118) 将同一编号写到请求与结果。RepoPilot 要保留模型原始请求，故拒绝缺失编号。WeKnora [observeToolCall](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L42-L49) 则忽略 ID，用于判断跨轮进展。该问题留到 D05。

<a name="d03-id-scope"></a>

#### 同一个调用 ID 出现在另一轮和另一次查询中，处理方式相同吗？

**已通过[跨轮调用测试](#d03-loop-tests)**　[技术方案](feishu/TECHNICAL_PLAN.md#L616)要求校验全轮 ID，[D03 任务](feishu/TECHNICAL_PLAN.md#L831)要求限制重复 ID，未明确规定跨轮的唯一范围。按 [ADR-022](DECISIONS.md#adr-022) 以一次 `ask` 为界。[firstIndex](../internal/runtime/native/call_ids.go#L26) 每轮重新记录首次出现的下标，[seenIDs](../internal/runtime/native/call_ids.go#L45) 跨轮保留已接纳的原始 ID。模型新请求的 `ToolCall.ID` 需要查重，结果的 `ToolCallID` 只是引用，不能再次登记。

| 输入 | ID 校验结果 | 判断依据 |
| --- | --- | --- |
| 同一次 `ask` 第一轮用 `call_001` 查根目录，第二轮用同一编号查 `schema` | 拒绝第二批新调用，已登记的集合不变 | 两组请求在同一份历史里，按 ID 单独查找会得到两个候选。 |
| 两次独立 `ask` 分别以 `call_001` 开始 | 分别校验，允许复用编号 | 历史和结果相互隔离，进程级共享集合会误拒绝后一个任务。 |

**状态何时更新**　[acceptBatch](../internal/runtime/native/call_ids.go#L53) 的接收者零值可用。先检查本轮，缺失和同轮重复分别返回 `errMissingToolCallID`、`errDuplicateToolCallID`。再按输入顺序查历史，冲突返回 `errReusedToolCallID` 和本轮下标。全部通过才登记，首次写入前创建底层 map。若边查边写，遇到后面的冲突时，前面的合法编号会被错误占用。

| 状态推演 | 新请求的编号 | 检查结果 | 任务集合 |
| --- | --- | --- | --- |
| 首次登记 | `[a]` | 通过 | `{a}` |
| 新编号在前，历史冲突在后 | `[b, a]` | 第二项冲突，整批拒绝 | `{a}` |
| 单独核对上次被拒的首项 | `[b]` | 通过 | `{a, b}` |

最后一行只验证集合未被污染，不规定外层在出错后继续请求模型。每次任务在循环外持有一份 `taskCallIDs`，在本轮满足启动条件、执行首项前登记一次。工具执行报错后依然要保留已接纳的编号。任务返回后不再持有该集合。

**同一会话再次提问**　若新的提问启动独立任务，只带上次问答而不带工具历史，则可以重新使用 `call_001`。若把旧工具请求与结果也发回同一个模型上下文，独立的任务集合只能保证各自内部唯一。此时应核对服务商对整份历史的要求。内部按任务 ID 和调用 ID 联合定位，也无法改变模型收到的原始编号。D03 不实现会话存储。

**与网络的关系**　[Generate](../internal/model/generate.go#L24) 每次单独发起非流式请求，并在[调用 SDK 时](../internal/model/generate.go#L35)关闭自动重试。工具调用 ID 来自响应体，作用是关联助手请求与工具结果。判断网络重试、迟到响应或服务端重放需要请求级追踪证据，单凭相同的工具调用 ID 无法判断。

**依据与代价**　Eino [NewAgent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L329-L341) 将消息放在图执行的局部状态中。WeKnora [hasMatchingToolCall](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sanitize_messages.go#L111-L124) 只检查历史中是否存在匹配的助手调用。两处都不能证明跨轮唯一。若实际服务商只保证每轮唯一，严格查重可能拒绝合法的下一轮。届时再评估用轮次和原始编号共同定位，并回放两轮同号、不同结果的完整历史。

<a name="d03-map-access"></a>

#### 同一服务实例并发处理多个任务，普通 map 需要加锁吗？

**并发边界**　假设一个 Go 进程复用同一个服务对象，两个请求同时调用同一个方法。每次任务都使用独立的集合，且只有当前 goroutine 访问，各自写入 `call_001` 不会相互干扰。现有 [firstIndex](../internal/runtime/native/call_ids.go#L26) 每批新建，任务级 `seenIDs` 跨轮保留。[并发测试](../internal/runtime/native/call_ids_test.go#L143)验证两个独立集合的行为。同一集合约定仅由驱动循环的 goroutine 读写。

**反例**　局部变量 `ids := s.seenIDs` 仍指向服务对象持有的表。即使在方法内新建，若闭包把同一张表交给多个 goroutine，仍会形成共享。同一张普通表可以在初始化完成并安全发布后并发只读。若有并发写入，就需要同步，即使写不同键也一样。给全局查重表加锁能防数据竞争，但独立任务依然可能互相误判。

**项目对照**　[Registry](../internal/tools/registry.go#L23) 先串行注册，再并发只读。[objectCache.get](../internal/source/github/tree_cache.go#L68) 会在共享表中新增条目，因而在同一把锁内完成查找与登记，解锁后才访问网络。若将来多个 goroutine 都能接纳新批次，需要保证整批查重和登记不会交错，单独保护每次读写仍可能让两方同时通过检查。

<a name="d03-round-connection"></a>

#### 同一次查询的两轮生成是否需要同一个 goroutine 和一条长连接？

**串行循环已实现**　一次 `ask` 中，驱动循环的 goroutine 依次调用两次 [Generate](../internal/model/generate.go#L24)，中间执行工具并更新历史。第一次 `Generate` 返回时，外层函数仍在运行，所以循环外声明的 [taskCallIDs](../internal/runtime/native/call_ids.go#L44) 可以跨轮使用。每批校验用的 `firstIndex` 则在校验函数内重新创建。

**HTTP 请求与对话**　[NewChatModel](../internal/model/client.go#L51) 复用 HTTP 客户端，使用 Go 默认的连接池。两次非流式生成各自发送请求，底层连接可能复用，也可能更换。[buildRequest](../internal/model/request.go#L25) 每次转换显式传入的消息。若用户稍后在同一会话再次提问，前一次任务可能早已返回，不能依赖旧的局部变量或连接延续上下文。需要由调用方传回历史，或由应用按会话标识恢复。

**源码对照**　WeKnora [逐轮传入消息列表](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L762-L763)，eino-ext [Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L774) 依据输入构造单次模型请求。两处分别说明应用怎样保存历史、适配器怎样发送历史。实际模型服务端使用哪个工作协程无法从客户端判断。

<a name="d03-tool-message"></a>

#### 从 ToolResult 到下一次模型请求，谁负责配对，谁负责转换协议？

**当前六个 Go 包的关系**　用 `go list -f '{{.ImportPath}} {{.Imports}}' ./...` 核对生产依赖。[CLI](../cmd/repopilot/main.go#L43) 分发 `doctor` 和 `ask`。两者都使用 `model` 和 `source/github`。`doctor` 只探测模型和工具协议，`ask` 还会装配并执行获准的目录工具。`runtime/native` 已有响应分类、ID 校验、单条结果转换、任务证据表、整轮预检、串行执行和[原生循环](#d03-loop)，[命令包装配](#d03-assembly)导入 `runtime/native` 并调用其公开入口。这五个包都使用 `core`。模型适配、工具、数据源之间没有相互导入。D02 的[目录回放](../internal/source/github/tree_acceptance_test.go#L98)将 `reader.ReadDir` 传给 [NewListTree](../internal/tools/list_tree.go#L31)，工具通过 [ReadDirFunc](../internal/tools/list_tree.go#L17) 读取目录。

| 环节 | 输入与输出 | 谁掌握必要信息 |
| --- | --- | --- |
| 工具执行，已有 | [Lookup](../internal/tools/registry.go#L70) 按名称找工具。[Execute](../internal/core/tool_execution.go#L14) 接收上下文、授权与参数，返回 `ToolResult, error` | 工具知道目录读取结果。它没有收到模型调用 ID。 |
| [整轮配对已实现](#d03-tool-round) | [buildToolMessage](../internal/runtime/native/tool_message.go#L50) 用 `call.ID` 和可回填结果构造 [core.Message](../internal/core/message.go#L58)，角色为 `tool` | 原生循环负责保留完整的助手消息，按调用顺序各追加一条结果。结果引用旧 ID，不再查重登记。单条转换无法识别调用方传错的非空编号。 |
| 协议转换，已有 | [Generate](../internal/model/generate.go#L24) 经 [buildRequest](../internal/model/request.go#L25)、[toMessages](../internal/model/message.go#L23) 调用 [toToolResultMessage](../internal/model/message.go#L114) | 模型适配器把已有正文和 ID 交给 SDK。两条结果互换 ID 依然可能通过单条格式检查。 |

**正文要保留哪些事实**　按[结果约定](feishu/TECHNICAL_PLAN.md#L614)和[消息示例](feishu/TECHNICAL_PLAN.md#L633)，`Content` 是含 `code`、`summary`、`retryable`、`truncated`、`evidence` 的 JSON 字符串。[ToolResult](../internal/core/tool_execution.go#L21) 与 [Evidence](../internal/core/evidence.go#L4) 没有 JSON 标签，直接序列化会沿用 Go 字段名，也会带出与目录无关的字段。按用途显式选取授权后的证据，外层消息交给 SDK 编码。[结果正文](../internal/runtime/native/tool_message.go#L15)和[目录证据](../internal/runtime/native/tool_message.go#L30)的 11 个字段已逐项注释。

**反例**　[treeResult](../internal/tools/list_tree.go#L183) 先按权限过滤，再排序去重，最多保留 100 项。成功摘要固定为“已列出可见的直接子项”。本次[脱敏回放](../internal/source/github/tree_acceptance_test.go#L114)的 `compose/` 在 `Evidence[0].Text` 中，`Path` 是 `.`。仅发摘要会丢掉目标路径。工具返回时尚未分配证据 ID。[任务证据表](#d03-evidence)按[答案约定](feishu/TECHNICAL_PLAN.md#L682)登记这份目录证据，供模型引用。示例 `E1` 指向依据，`call_001` 指向请求。截断后仍能确认已见项，缺项不能证明不存在。旧轮次压缩留到 [D16](feishu/TECHNICAL_PLAN.md#L963)。

**失败如何配对**　`call_001` 请求 `list_tree({})`。[D01](../internal/model/response.go#L126)接受 JSON 对象，[D02](../internal/tools/list_tree.go#L95)因缺少 `path` 返回 `BAD_ARGS`、[固定字段提示](../internal/tools/list_tree_args.go#L8)、`Retryable=true` 和空的 Go 错误，无证据、无读取。按[错误分类](feishu/TECHNICAL_PLAN.md#L423)，应以原 ID 回填失败，在预算内允许模型修正一次。修正后的 `{"path":"."}` 属于新请求，应使用新 ID。越权或调用方取消时终止，不把底层错误原文交给模型。

**单步调试**　[测试](../internal/runtime/native/tool_message_test.go#L39)收窄授权到 `compose/`、`schema/`，手工赋值 `E7` 以隔离验证单条转换。按 [ADR-023](DECISIONS.md#adr-023) 观察两个编号在编码前后的去向。实际编号从[未编号的工具结果](../internal/runtime/native/evidence_test.go#L21)开始。

```text
call.ID = "call_001"                 result.Evidence[0].ID = "E7"
         │                                   │
         │                              选取目录字段，编码正文
         ▼                                   ▼
core.Message{Role: RoleTool, ToolCallID: "call_001", Content: JSON 字符串}
         │
         └─ SDK 发送 → tool_call_id = "call_001"
                       content 解码一次 → evidence[0].id = "E7"
                                          evidence[0].text = "compose/\nschema/"
```

**越权时怎样关联**　[D02 的并发实验](#d02-learning)证明了按完成顺序分配结果会错配。当时推演把被拒绝的结果也回填。依照[错误约定](feishu/TECHNICAL_PLAN.md#L614)，越权时仍需在本地识别哪次调用被拒绝，外层应直接终止，不发起下一轮生成。[单条转换](../internal/runtime/native/tool_message.go#L79)也拒绝把 `FORBIDDEN` 当作可回填正文。真实的终止原因应由外层从原结果识别，不能等到转换失败才判断。

**参考实现**　Eino [ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241) 将普通输出和调用 ID 交给 [ToolMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1158-L1168)。eino-ext [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 再映射已有消息。WeKnora [appendToolResults](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1103-L1118) 先追加助手消息，再按工具取得面向模型的正文，逐项写入原编号。[ModelToolResultForTool](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/registry.go#L302-L340) 还处理不同工具的私有标识。RepoPilot 的 D03 只需显式选出目录证据字段。

<a name="d03-evidence"></a>

#### 两次列根目录，需要几个证据编号，由谁分配，能用多久？

**同一任务的两次调用**　以下是[本地回放](#d03-evidence-tests)中由测试驱动的流程。`list_tree` 返回授权后的目录事实，`native` 掌握本次任务已有的全部证据。[recordEvidenceAndBuildMessage](../internal/runtime/native/evidence.go#L27) 给证据副本编号，再调用 [buildToolMessage](../internal/runtime/native/tool_message.go#L50) 生成消息。两个请求仍要分别校验和执行。

```text
assistant.tool_calls                 工具结果                两条独立的 tool 消息
call_001 → list_tree(".") → 可见 6 项，未截断，ID 空 → ToolCallID=call_001，正文引用 E1 ─┐
call_002 → list_tree(".") → 可见 6 项，未截断，ID 空 → ToolCallID=call_002，正文引用 E1 ─┤
                                                                                     ↓
本次任务的 E1 → tree · cloudwego/eino@2a53e467… · "." · README.md、adk/、components/、compose/、flow/、schema/
```

**同一棵树能否共号**　[树缓存](../internal/source/github/tree_cache.go#L34)按仓库与树 SHA 复用读取，[目录工具](../internal/tools/list_tree.go#L183)按每次授权筛选。即使两份结果都只显示 `compose/`，完整结果和截断结果对“还有其他可见项吗”能给出的判断也不同。[registerTree](../internal/runtime/native/evidence.go#L58) 逐项比较类型、仓库、提交、目录、可见文本和截断标记。同一任务中六项一致才共号。该规则是 [ADR-024](DECISIONS.md#adr-024) 的实现选择，方案只要求按本次证据表补齐引用。

**编号的寿命与有效性**　每次 `ask` 建一份表，跨内部模型轮次保留。新任务可以另有一份 `E1`，旧编号不自动获得引用资格。将来若持久化，按[任务与证据编号](feishu/TECHNICAL_PLAN.md#L790)联合定位。工具预填 ID、结果校验或编码失败时，原表保持不变。[lookup](../internal/runtime/native/evidence.go#L77) 对原始编号做精确匹配，不把 `E01` 当作 `E1`。只有 `E1` 时，`E3` 查不到。`E1` 可证明列出的 `compose/` 存在，无法证明目录中函数的行为。后者属于[结论支持度](feishu/TECHNICAL_PLAN.md#L443)，单一有效标记无法概括。

**源码对照**　上节的 Eino 普通回填与 eino-ext 请求映射保留原调用 ID，所查路径没有给业务证据编号。WeKnora 的 [sourceRegistry](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L36-L48) 覆盖一次助手回复的多轮工具调用。[registerChunk](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L86-L101) 把稳定的 `ChunkID` 交给 [register](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/handle_table.go#L61-L85) 复用短号，另记可引用性。[citationTag](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L219-L238) 检查可引用性后才反查展开。RepoPilot 只登记成功生成消息的目录证据，尚无仅用于寻址的条目，暂不引入独立的可引用状态。参考源码仅读取，未扩展产品授权。

<a name="d03-batch"></a>

#### 同轮两次调用，哪些错误能在执行第一项前发现？

**已实现的预检**　模型同时请求 `call_001 → list_tree(".")`、`call_002 → list_tree("compose")`。[prepareBatch](../internal/runtime/native/tool_batch.go#L41) 接收完整列表和本轮实际开放的声明。空候选表示本轮不许调用。普通 `ask` 可使用注册表的声明，若请求缩小了候选范围，须传入筛选后的集合。通过后，两个 [boundToolCall](../internal/runtime/native/tool_batch.go#L31) 分别保留原请求和同一个工具实现。见 [ADR-025](DECISIONS.md#adr-025)。

```text
助手的完整调用列表
  ↓ 检查 context、非空列表与查表入口
  ↓ 比较本轮请求数和剩余额度           两次请求只剩一次额度 → 整轮不启动
  ↓ 在 ID 集合副本上调用 acceptBatch   缺号、同轮重号、跨轮重号 → 拒绝
  ↓ 依原顺序检查每个名称
  ├─ 不在本轮候选中 → 不查询该名称，不返回前面已准备好的调用
  └─ 在候选中 → Registry.Lookup → 复查取消 → 绑定实现或返回装配错误
  ↓ 全部通过
更新任务 ID 集合，返回有序执行计划，尚未调用 Execute
```

**预算不足和未知名称的区别**　[预算规则](feishu/TECHNICAL_PLAN.md#L616)明确要求超额时整轮不启动，停止原因应为 `budget_exhausted`。工具预算不扣，已发生的模型请求仍计数。未知工具的回填策略由项目选择。模型请求 `unknown_tool` 和请求已注册但未开放的工具都会得到 `errToolNotOffered`。若名称确实开放但查表失败，返回 `errToolLookup` 并保留 [ErrUnknownTool](../internal/tools/registry.go#L20)。错误交给调用方，预检不伪造工具结果。只回填第二项会让未执行的第一项缺少对应结果。

**权限检查要早到哪一步**　可在执行首项前确定工具是否开放。当前 [Tool](../internal/core/tool_execution.go#L10) 只有声明和执行入口，[ListTree.Execute](../internal/tools/list_tree.go#L91) 在每项读取前解析参数、检查仓库、SHA、授权上限与目标路径。调用 `Execute` 不代表已经读了目录。举例说，锁清单允许 `schema/`，本次只允许 `compose/`，则第二项查 `schema` 在进入 `ReadDir` 前就会被拒绝。将相同逻辑再写进 `native` 会引入两套路径判定。

**进入读取器后仍可能拒绝**　[ReadDir](../internal/source/github/tree.go#L61) 在缓存查找前再次核对授权上限。读取父树后才能判断路径段是否为[符号链接或子模块](../internal/source/github/tree.go#L94)。远端是否拒绝要等 [getJSON](../internal/source/github/tree.go#L260) 收到响应。[treeReadFailure](../internal/tools/list_tree.go#L158) 将 `fs.ErrPermission` 转成 `FORBIDDEN`，此时 Go 错误可以为空。

**串行执行约束**　第一项已产生 `E1`，第二项越权时，按[错误信封](feishu/TECHNICAL_PLAN.md#L614)应由应用终止，不能把决定权交给模型，也不申请扩大本次范围。已发生的访问和消耗仍然成立。保留此前完整轮次，本轮暂存结果不发给模型。单条 [recordEvidenceAndBuildMessage](../internal/runtime/native/evidence.go#L27) 不会回滚已登记的 `E1`，也不负责整轮的证据可见性。[runToolRound](#d03-tool-round) 在证据表副本上调用这一方法，整轮完成后才将结果写入正式历史和证据表。

**源码对照**　Eino [ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1177-L1186) 先创建全部任务再执行。[genToolCallTasks](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L935) 找不到名称时默认返回错误，也可配置替代处理器。eino-ext 的 [populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1013-L1028) 约束发出的请求，[toMessageToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L367) 保留响应中的名称、实参和编号，实际执行前仍需校验。

WeKnora 的[普通串行路径](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L268-L277)逐项调用，[ExecuteTool](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L189-L205) 对退役工具给出替代提示，其他未知名称返回失败。[ConfirmedTool.Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/confirmed_tool.go#L68-L101) 对包装过的工具区分拒绝、放行与需确认，只有允许审批的动作才可走[挂起与恢复](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1415-L1427)。D03 只读固定范围，没有动态审批状态。

<a name="d03-tool-round"></a>

#### 同轮第一项成功，第二项失败，哪些状态还能保留？

<a name="d03-state-timing"></a>

**四类状态，三个更新时点**　一次 `ask` 独占一份 [taskState](../internal/runtime/native/tool_round.go#L32)。用 Go 服务处理一批请求来理解，先区分应用接纳了哪些请求、实际启动了哪些调用、能把哪些结果完整交给下游。三件事可能在不同时间发生。

| 状态 | 更新时机 | 为什么此时更新 | 选错时机的反例与实测结果 |
| --- | --- | --- | --- |
| 调用 ID 集合 | [整轮预检通过时](../internal/runtime/native/tool_batch.go#L87) | `seenIDs` 用于任务内查重。预算、编号、候选名称和实现全部通过才接纳整批，执行中止也保留已接纳的编号。 | 边检查边登记会让被拒绝的批次占用编号。等执行成功才登记又会漏掉已接纳的请求。[预检失败](../internal/runtime/native/tool_batch_test.go#L42)不增加 ID，[三项中第二项终止](../internal/runtime/native/tool_round_test.go#L197)仍保留三个新 ID。 |
| 工具剩余预算 | [每次实际调用前](../internal/runtime/native/tool_round.go#L153) | 检查任务仍有效后，紧挨 `Execute` 扣一次。参数错误、权限拒绝、缓存命中都已启动工具。 | 整批预扣会多算未启动的项，成功后扣会漏算失败项。起始 5 次，[首项中途取消](../internal/runtime/native/tool_round_test.go#L253)剩 4 次，[第二项进入后失败](../internal/runtime/native/tool_round_test.go#L70)剩 3 次。 |
| 消息历史 | [整轮结果可回填时](../internal/runtime/native/tool_round.go#L109) | 每个调用 ID 都有且仅有一条可编码的 `tool` 消息，且任务仍有效，才按原顺序追加原始 `assistant` 和全部结果。可回填的失败也算一条结果。 | 逐条追加会在第二项越权时留下一个没有对应结果的调用。[双调用测试](../internal/runtime/native/tool_round_test.go#L78)中，参数错误时任务历史从 1 条增至 4 条，越权时仍为 1 条。[请求另含一条 system](#d03-prompt)。 |
| 正式证据表 | [与完整消息历史一起更新](../internal/runtime/native/tool_round.go#L113) | 先在 `pendingEvidence` 副本上编号，确保下一轮可用的证据和答案校验器可反查的材料一致。 | 提前写入会让未回填的证据可被引用，延后写入会让消息中的编号暂时查不到。[已有 E1 的测试](../internal/runtime/native/tool_round_test.go#L230)中，中止只丢弃本轮新增的 `E2`，旧 `E1` 仍在。 |

```text
runLoop → classifyReply → 本轮允许执行的 replyToolCalls → taskState.runToolRound
  ├─ prepareBatch → 登记本轮全部 ID
  ├─ roundMessages[0] 暂存原始 assistant，复制正式证据表为 pendingEvidence
  ├─ 按原顺序调用 executeWithRetry
  │    ├─ executeTool → 检查任务上下文 → 扣一次工具额度 → Execute
  │    ├─ 单项超时或限流且允许重试 → 先为后续项留足额度，时间允许时退避并再调用一次 executeTool
  │    ├─ 必须终止 → 停止后续调用，丢弃 roundMessages 与 pendingEvidence
  │    └─ 可以回填 → pendingEvidence.recordEvidenceAndBuildMessage → roundMessages[i+1] 引用第 i 项原始 ID
  ├─ 以整轮实际余额核对 BAD_ARGS 的修正提示
  └─ 全部配对且任务仍有效 → 追加整个 roundMessages，更新正式证据表与修正状态
```

**一起更新的范围**　[runToolRound](../internal/runtime/native/tool_round.go#L49) 在同一个 goroutine 内先追加历史，再替换证据表，调用方等函数返回后再使用两者。[单条转换](#d03-evidence)只能保证当前一项。整轮暂存多用一份消息切片和证据副本，换来失败时直接丢弃本轮内容。它不提供并发读写或数据库事务保证，也无法撤销既有读取。见 [ADR-026](DECISIONS.md#adr-026)。

<a name="d03-state-exercise"></a>

**思考题 · 同一轮查两次 Eino 目录**　用户要求“查询 Eino 根目录并列出 compose 所在路径”。本次只授权 `compose/`，锁定[清单中的提交](../repos.lock#L6)。首次模型请求为 `[system, user]`，其中任务历史只保存 `user`。调用 ID 集合和证据表为空，工具额度还剩 5 次。助手同轮请求两次 `list_tree`，整轮预检通过。`call_001` 用 `{"path":"."}` 查根目录，首次取得含 `compose/` 的 `E1`。`call_002` 在 A 组漏传 `path`，在 B 组查询未授权的 `schema`。两组结束后，下列六项分别怎样变化？哪些要逐项更新，哪些要等整轮，为什么？

**正确答案**　首项执行前从 5 扣到 4，成功后 `E1` 只在副本中。两组的第二项都进入了 `Execute`，也都在进入读取器之前返回。两次工具调用、一次目录读取，模型请求和 HTTP 请求分别计数。

| 核对项 | A · `{}` → `BAD_ARGS` | B · `{"path":"schema"}` → `FORBIDDEN` |
| --- | --- | --- |
| 工具剩余预算 | `5 → 4 → 3` | `5 → 4 → 3` |
| 已登记调用 ID | `call_001`、`call_002` | `call_001`、`call_002`，终止也不撤销 |
| 正式证据表 | `E1` 可反查，第二项无证据，不产生 `E2` | 丢弃暂存的新 `E1`，正式表仍为空 |
| 原始助手消息 | 原样追加一条，保留正文、两次调用的 ID、名称和实参 | 原对象未改写，本轮助手消息不进入历史 |
| 工具消息与完整历史 | 按序追加 `tool(call_001, OK, [E1])`、`tool(call_002, BAD_ARGS, [])`。第二条带安全的字段修正提示。任务历史为 `[user, assistant, tool, tool]` | 两条都不追加，连首项成功结果也不单独发送。任务历史仍为 `[user]` |
| 是否再请求模型 | 可以。任务有效且预算和纠错机会允许时，在四条任务历史前加上本次 `system`，发送完整五条消息，允许模型修正一次。新调用使用新 ID | 不可以。程序直接终止，不让模型决定是否扩大范围或重试 |

**注意事项**　若第一项执行期间任务取消，两个 ID 已接纳，第二项未启动，剩 4 次，历史和正式证据表均不变。若在预检阶段就发现重号，本轮不登记任何新 ID，剩 5 次，工具零执行。由此可见，ID 数量、消耗的额度和已回填的结果数可以各不相同。具体理由见[四类状态表](#d03-state-timing)。

**验证边界**　[双调用测试](../internal/runtime/native/tool_round_test.go#L24)断言状态与配对。[本地协议实验](#d03-tool-round-tests)由测试代码决定是否再请求模型，A 组两次 POST，B 组一次。外层自动循环的独立验证见[循环专项](#d03-loop-tests)，修正次数上限见[后续专项](#d03-correction-tests)。

**超时与错误**　[executeTool](../internal/runtime/native/tool_round.go#L138) 给每次实际尝试创建独立的[十秒子上下文](feishu/TECHNICAL_PLAN.md#L421)，返回时释放。父任务取消或总时限到达，停止后续调用。仅单项超时且父任务有效，可回填 `TIMEOUT`。`FORBIDDEN` 必须终止，其他未分类 Go 错误用 [toolExecutionError](../internal/runtime/native/tool_round.go#L179) 保留错误链和安全摘要。可回填的失败也需要关联 ID。工具必须配合上下文退出。[参数修正](#d03-correction)已按任务限制，[单项超时重试](#d03-tool-retry)按调用 ID 限制。

**参考项目与取舍**　Eino [toolsNodePreHandle](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L357-L365) 在执行前先保存助手消息，[sequentialRunToolCall](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1079-L1089) 逐项调用。普通 Go 错误先[记在任务上](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1025-L1036)，串行遍历结束后由 [Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1203-L1209) 检查。正常回到模型前，[modelPreHandle](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L333-L341) 追加输入。eino-ext [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 只映射已有消息。

WeKnora [runToolCallAnswered](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L643-L670) 为单项设置超时，[executeSingleToolCall](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L444-L455) 把已完成项收集进步骤。普通路径在[完成工具批次后](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1355-L1368)调用 [appendToolResults](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1085-L1118) 重建助手消息并逐项写回。RepoPilot 借鉴分阶段收集，直接保留原助手消息以免改写参数。按自身错误约定，越权或未分类的工具错误会立即停止后续执行。

<a name="d03-model-budget"></a>

#### 还剩八次工具调用，为什么要考虑把最后一次模型请求留给回答？

**方案已规定**　[预算与错误规则](feishu/TECHNICAL_PLAN.md#L614)给 `ask` 两个独立上限，默认 6 次模型请求、12 次工具调用。调用前扣减，整轮工具请求超过余额时不启动。[超出预算](feishu/TECHNICAL_PLAN.md#L421)要说明已有证据和停止原因。模型返回工具请求后，应用执行并写入历史，还需要再请求一次模型，它才能利用新材料生成答案。

**参考项目按什么计数**　Eino [NewAgent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L386-L387) 把 `MaxStep` 传给图，[runner.run](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/graph_run.go#L250-L267) 在调度前检查步数。常规的模型、工具、模型路径走三个图步，向模型发两次请求。WeKnora [executeLoop](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L762-L792) 按迭代结果推进轮数。普通任务退出循环时若未完成、未取消且未挂起，仍可能[额外生成答案](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/finalize.go#L269-L285)。该请求[禁用工具](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/finalize.go#L89-L99)，收到工具调用也会[拒绝执行](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/finalize.go#L183-L192)。

**RepoPilot 本步采用的策略**　借鉴禁用工具收尾的做法，将这次请求计入六次上限。eino-ext 开发参考 [populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1046-L1049) 和本项目 [toToolChoice](../internal/model/tool_choice.go#L11) 都支持发送 `none`。何时禁用由应用决定。这样给模型留一次整理证据的机会，代价是最后一次不能再补查。见[四问详答及待测分支](#d03-budget-exercise)。

<a name="d03-loop"></a>

#### 谁决定下一次请求能否继续调用工具？

**循环与交付分工**　[runLoop](../internal/runtime/native/loop.go#L23) 接收任务上下文、`core.Model` 和本次工具声明。调用方在进入循环前设置一条用户问题、单仓授权、注册表查找函数和两项余额。每轮把[当前系统指令](#d03-prompt)和完整历史传给模型。原来由工具轮次检查的模型回复现在统一在[循环内分类](../internal/runtime/native/loop.go#L69)，只有通过分类且本轮允许的调用才交给 [runToolRound](../internal/runtime/native/tool_round.go#L49)。这样一次生成只分类一次，候选正文不会误入工具分支。

```text
检查任务上下文和模型实例 → 构建一次固定提示
  ↓
每轮检查上下文与模型余额
  ↓
本轮没有修正答案格式、参数修正状态允许调用、有声明、工具余额 > 0 且模型余额 > 1？
  ├─ 是 → 允许模型自选工具
  └─ 否 → 禁用工具，保留已有声明
  ↓
构造本轮 system → 模型余额减一 → Generate(system + 任务历史) → 再查上下文 → classifyReply
  ├─ 请求失败、取消或无效回复 → 返回错误
  ├─ 正常停止且没有调用 → parseAnswerCandidate
  │                        ├─ 首次格式错误且还有模型余额 → 进入格式修正，回到顶部
  │                        ├─ 再次格式错误或没有余额 → 保留格式错误并停止
  │                        └─ 结构通过 → checkCitations → 候选及缺口，或引用失败
  └─ 仍请求工具
       ├─ 本轮已禁用 → 在查表前拒绝
       └─ 允许调用 → runToolRound
            ├─ 超额、重号、越权等终止错误 → 停止，不再生成
            └─ 整轮可回填 → 更新历史与证据，回到顶部
```

**同一个目录案例的两次请求**　[本地 HTTP 实验](#d03-loop-tests)只给两次模型额度，工具余额从 8 开始。下表简写消息内容。`list_tree` 的声明两次都在，`call_001` 和 `call_002` 都查 `.`。请求按 ID 区分，授权后的根目录结果相同，复用证据 `E1`。

| 阶段 | 模型余额 / 工具余额 | 请求、回复或任务状态 |
| --- | --- | --- |
| 第一次进入 `Generate` | 1 / 8 | `tool_choice=auto`，历史为 `[system, user]`。模型返回带两个调用的原始 `assistant`。 |
| 完成整轮回填 | 1 / 6 | 两次执行，各有一条 `tool`。正式证据表只有一份 `E1`，能反查授权后的 `compose/`。 |
| 第二次进入 `Generate` | 0 / 6 | `tool_choice=none`，发送 `[system, user, assistant, tool(call_001, E1), tool(call_002, E1)]`。 |
| 正常分支 | 0 / 6 | 收到无调用的 `stop`，当时返回原始候选消息。现在依次执行[正文解析](#d03-answer-parse)和[引用编号核验](#d03-citations)。请求仍为五条。 |
| 违规分支 | 0 / 6 | 若返回 `call_003`，在[本地检查](../internal/runtime/native/loop.go#L87)处拒绝。没有第三次工具执行，没有第三次模型请求。 |

**四种错误如何区分**　模型额度在请求前已为零，返回 `errModelBudgetExhausted`。允许调用但整批数量超过余额，返回 `errToolBudgetExhausted`。工具已禁用仍收到调用，返回 `errToolNotOffered`，此时没有进入工具的授权判断。启动时缺少单仓授权或工具实际拒绝访问时返回 `errToolForbidden`。[交付时](#d03-delivery)前两种映射为 `budget_exhausted`，后两种依次为 `invalid_output` 和 `forbidden`。详见 [ADR-027](DECISIONS.md#adr-027)。

<a name="d03-correction"></a>

#### 模型换了调用 ID 和参数，怎样限制它只修正一次？

**计数依据**　[方案](feishu/TECHNICAL_PLAN.md#L614)规定无效参数允许修正一次。D03 将一次修正定义为模型收到整轮字段提示后，应用实际启动的下一批工具调用。一次 `ask` 共享这一次机会。这是 [ADR-028](DECISIONS.md#adr-028) 的取舍，无法由现有消息精确还原模型的意图。

**从错误到下一次模型请求**　[parseListTreeArgs](../internal/tools/list_tree_args.go#L19) 拒绝 `{}` 和 `{"path":123}`。[ListTree.Execute](../internal/tools/list_tree.go#L95) 在读取目录前返回 `BAD_ARGS`、字段提示、`Retryable=true` 和空的 Go 错误。工具说明参数可以修正。应用在[工具轮次](../internal/runtime/native/tool_round.go#L62)中根据预算调整发给模型的副本，保留原字段提示和空证据。首轮若有两项错误，需回填两条结果。下一次模型请求才能同时看到它们。

| [任务状态](../internal/runtime/native/tool_round.go#L18) | 更新时间 | 对后续执行的影响 |
| --- | --- | --- |
| `correctionAvailable` | 创建任务时的零值 | 可在预算内提供一轮修正。正常工具调用不消耗修正机会。 |
| `correctionPending` | [完整回填](../internal/runtime/native/tool_round.go#L113)至少一条仍可修正的 `BAD_ARGS` | 可以生成修正请求。直接作答、预检失败或启动前取消均未实际使用机会。 |
| `correctionUsed` | 待修正时，[下一批首项进入 Execute 前](../internal/runtime/native/tool_round.go#L148) | 这一批可以完成全部合法调用。后续即使中止也不退还。成功后可继续查证，修正额度不会重置。 |
| `correctionClosed` | 整轮含 `BAD_ARGS` 且没有可继续修正的项，随完整历史一起写入 | [下一次生成](../internal/runtime/native/loop.go#L54)仍可基于证据回答，禁用工具。若模型继续请求，应用在查表前拒绝。 |

**为什么在首项调用前计数**　要限制的是应用实际尝试修正的轮数。若收到新参数就扣，缺号导致整批拒绝时，零次执行也算用过一次。若在预检通过时扣，首项启动前仍可能[因取消退出](../internal/runtime/native/tool_round.go#L139)。若等成功才扣，第二次仍传数字 `path` 就会漏算一次失败的尝试。若等整轮写入才扣，首项已经执行、第二项越权时又会漏算。当前在最后一次启动检查后、调用 `Execute` 前将待修正改为已用，同批后续项不会再扣。见[预检拒绝与中途停止测试](../internal/runtime/native/correction_test.go#L211)。

**预算边界**　模型请求已扣减。要再次查证，至少还需一次生成修正请求、一次生成答案，并且本批全部执行后还剩至少一次工具调用。在 `0c86099` 中每项执行一次，批前用 `tools.remaining > len(batch)` 就能预测余额。加入[单项超时重试](#d03-tool-retry)后，批前仍看 `modelRemaining > 1` 和修正状态，整批执行后再按[实际工具余额](../internal/runtime/native/tool_round.go#L96)决定是否保留可修正提示。即使两条结果都可修正，下一批数量仍须通过整轮预检。若只剩一次工具额度却再次请求两项，仍然整批拒绝。

**为什么不用文本推断**　[ToolCall](../internal/core/message.go#L29) 只有当前编号和函数信息。[助手正文](../internal/core/message.go#L61) 可以为空，两次 `list_tree` 可以查不同目录。ID 用来配对，新参数通常与旧参数不同，两者都不能可靠地把新请求归到某次旧失败。应用把下一批统一视为修正轮，这也可能让独立的下一次查证占用机会。

**参考实现**　Eino [ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1203-L1209) 遇普通执行错误返回错误，显式使用 [errorHelper.InvokableRun](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/tool/utils/error_handler.go#L141-L149) 可把普通错误变成工具输出。eino-ext [toMessageToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L367) 转换当前 ID、名称和实参，没有映射修正来源。WeKnora [ToolRegistry.execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L231-L264) 在实际执行前做类型转换和校验，失败时以字段提示和空 Go 错误返回。[observeToolCall](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tool_loop.go#L42-L49) 忽略调用 ID 与助手正文，按名称和参数识别重复失败，参数变化就可能产生不同记录。D03 单独限制修正轮数，无进展检测留到 D05。

<a name="d03-correction-case"></a>

#### 连续两次 BAD_ARGS，第三次请求到底发给模型什么？

**可单步跟踪的案例**　用户要查 Eino 根目录并定位 `compose/`，初始预算为 6 次生成、12 次工具执行。三次模型请求都保留 `list_tree` 声明。下表的余额取各行操作完成之后的值，模型调用与执行工具分别扣减。消息数含请求时临时添加的一条 `system`，任务内只保存其余消息。第三次请求提示含本次还剩 4 次模型请求，进入 `Generate` 后账上为 3 次。

| 操作 | 模型 / 工具余额 | 含 system 的消息数 | 始终保留原 ID 的消息变化 |
| --- | --- | --- | --- |
| 第一次 `Generate`，`auto` | 5 / 12 | 2 | 发送系统指令和用户问题。助手提出 `call_001 → list_tree({})`，暂不写入历史。 |
| 第一次 `Execute` 并回填 | 5 / 11 | 4 | 缺少路径，追加助手原请求和 `tool(call_001, BAD_ARGS, retryable=true)`，状态变为 `correctionPending`。 |
| 第二次 `Generate`，`auto` | 4 / 11 | 4 | 模型看到第一条提示，提出 `call_002 → list_tree({"path":123})`。此时尚未消耗修正机会。 |
| 第二次 `Execute` 并回填 | 4 / 10 | 6 | 首项启动前变为 `correctionUsed`。路径类型错误，追加助手原请求和 `tool(call_002, BAD_ARGS, retryable=false)`，变为 `correctionClosed`。 |
| 第三次 `Generate`，`none` | 3 / 10 | 6 | 两条错误都随原请求发送。可接收说明证据缺口的候选答案。若模型仍请求 `call_003`，应用在查表前拒绝，历史和余额不再变化。 |

第三次请求中的消息按以下顺序排列。为便于阅读，只展开与配对有关的字段，`tool.content` 展示解码后的关键值。

```text
messages[0] system
messages[1] user       查询 Eino 根目录并列出 compose 所在路径
messages[2] assistant  call_001 → list_tree({})
messages[3] tool       tool_call_id=call_001   BAD_ARGS   retryable=true    evidence=[]
messages[4] assistant  call_002 → list_tree({"path":123})
messages[5] tool       tool_call_id=call_002   BAD_ARGS   retryable=false   evidence=[]
tools=[list_tree]      tool_choice=none
```

**三处控制各管什么**　[回填副本](../internal/runtime/native/tool_round.go#L78)中的 `retryable=false` 告知模型已不能再修正。第一条历史消息的 `true` 保留当时事实。[请求策略](../internal/runtime/native/loop.go#L54)用 `none` 禁止本次生成调用任何工具。[本地检查](../internal/runtime/native/loop.go#L87)在服务端忽略策略时拒绝执行。两次错误均未读取目录，不能凭空认定 `compose/` 存在。见[协议实验的两条分支](#d03-correction-tests)。

<a name="d03-tool-retry"></a>

#### 同轮两次 list_tree，首项超时后，最后一次额度该给谁？

**给尚未执行的第二项。** 模型一次提出 `call_001 → list_tree({"path":"."})` 和 `call_002 → list_tree({"path":"compose"})`。[整批预检](#d03-batch)通过时已接纳两个 ID，保证在任务有效且没有终止错误的前提下，每项都能执行一次。第一项进入 `Execute` 时已经扣费。此后可用于重试的次数等于实际余额减去尚未启动的项数。

| 初始工具额度 | 首项超时后的判断 | 执行顺序与余额 | 完整回填给模型的两条结果 |
| --- | --- | --- | --- |
| 2 | 剩 1，后面还需 1。跳过等待和重试 | 根目录 `2 → 1`，子目录 `1 → 0` | `call_001 → TIMEOUT, retryable=false, []`，`call_002 → OK, [E1]` |
| 3 | 剩 2，后面还需 1。父任务允许时可再试一次 | 根目录 `3 → 2`，等一秒，根目录 `2 → 1`，子目录 `1 → 0` | 若重试成功，`call_001 → OK, [E1]`，`call_002 → OK, [E2]` |

两组都从 `[system, user]` 变为 `[system, user, assistant(001,002), tool(001), tool(002)]`。表中假设子目录读取成功。第一组的 `E1` 记录子目录里的可见条目，第二组的 `E1` 才是根目录清单。编号只在各自任务内有意义。超时不能占用证据号。见[本机协议实测](#d03-tool-retry-tests)。

**为什么交给循环**　[treeReadFailure](../internal/tools/list_tree.go#L158) 把目录读取超时转为可重试的 `TIMEOUT`。工具只知道当前查询的结果。[runToolRound](../internal/runtime/native/tool_round.go#L68) 知道整批顺序，将尚未执行的项数 `len(batch)-i-1` 传给 [executeWithRetry](../internal/runtime/native/tool_retry.go#L18)。若让工具自己再次发起读取，上层只能看到一次 `Execute`。若让模型决定是否重发，就会多消耗一次生成，还需新 ID，参数也可能改变。

```text
同一个 boundToolCall，沿用原始 ID、实参、工具实现和授权
  ↓ executeTool 创建独立子上下文，扣一次工具额度，进入 Execute
  ├─ 父任务取消或截止、越权、未分类错误 → 中止整轮
  ├─ 其他结果或不可重试的超时 → 交回本项结果，按回填规则检查
  └─ 可重试的 TIMEOUT
       ├─ 余额 ≤ 尚未启动的项数，或剩余时间 ≤ 1 秒 → 最终 TIMEOUT
       ├─ 结果无效 → 中止整轮
       └─ 等待一秒，期间取消则退出，无第二次扣费
            ↓ executeTool 复查任务，另建子上下文，再扣一次并执行
            ├─ 终止错误 → 丢弃本轮暂存消息和证据
            └─ 成功或可回填失败 → 仅交付最终结果，再超时也不启动第三次
```

**时间和计数**　[技术方案](feishu/TECHNICAL_PLAN.md#L423)要求按剩余预算退避一次。对没有服务端等待提示的单项超时，D03 取[一秒](../internal/runtime/native/tool_retry.go#L11)作为初值。每次尝试有[独立十秒上限](../internal/runtime/native/tool_round.go#L144)，父任务可更早截止。重试可以用不足十秒的剩余时间。保留次数不能保证剩余时间足够，工具也须响应取消。最终超时只回填一次 `retryable=false`，表示此 ID 的尝试已结束。是否允许下一轮生成新调用仍由 [runLoop](../internal/runtime/native/loop.go#L54) 判断。

**和参数修正的区别**　[连续两次 BAD_ARGS](#d03-correction-case)中，模型看到第一条反馈才生成第二个请求。内部重试期间模型没有收到新消息，同一 ID 仍只登记一次。两类错误也能出现在同一批。假设剩 3 次工具额度，第一项缺少 `path`，第二项超时后成功，实际消耗 `1 + 2 = 3`。若在第一项执行后就承诺可以修正，模型下一轮会同时看到 `retryable=true` 与工具禁用。应用因此[在发布前按最终余额收紧提示](../internal/runtime/native/tool_round.go#L96)，保留字段说明和原 ID，不改此前完整轮次的历史。

**参考源码**　Eino [runToolCallTaskByInvoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L998-L1036) 传递原 ID 与实参，普通路径调用一次工具端点，成功后 [ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1240) 按原 ID 组装结果。eino-ext [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 将历史中现有的角色、正文和 ID 映射到模型请求。WeKnora [runToolCallAnswered](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L643-L670) 在子上下文中调用一次注册表。它的[可取消退避](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/think.go#L692-L713)与 [llmRetryDelay](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/const.go#L216-L225) 用于重发模型请求。上述通用工具路径未见默认的单项超时自动重试。RepoPilot 为只读查询自行制定[保留额度与回填规则](DECISIONS.md#adr-029)。

<a name="d03-rate-limit"></a>

#### 查 Eino 根目录时，谁解析 Retry-After，谁决定要不要等？

**问题**　`call_001` 查询 `.`。提交接口已返回根树 SHA，下一次 GET 返回 `429` 和 `Retry-After: 5`。原先工具把限流、一般读取失败和截断后无法确定可见项都表示为 `UNAVAILABLE`。只看这个状态就重试会误重试普通失败，全部跳过则浪费一次恢复机会。

**分层与数据流**　[技术方案修订 157](feishu/TECHNICAL_PLAN.md#L423)将传输协议、调度信息和模型可见结果分开。`Tool.Execute` 和 `ReadDirFunc` 的方法签名保持不变。Go 的 [ToolResult](../internal/core/tool_execution.go#L21) 增加 `RetryAfter time.Duration`，用 `json:"-"` 标记。模型实际收到的正文仍由[白名单](../internal/runtime/native/tool_message.go#L55)构造。

```text
GET 根树 → 429，Retry-After: 5
  ↓ getJSON 识别限流，解析 HTTP，保留本地错误类别
*core.RateLimitError{RetryAfter: 5*time.Second, Cause: errRateLimited}
  ↓ treeReadFailure 用 errors.As 取出分类信息，不复制响应头和响应体
core.ToolResult{Code:"RATE_LIMITED", Retryable:true, RetryAfter:5*time.Second, Summary:"目录读取受到限流"}
  ↓ executeWithRetry，先为后续项预留次数，再检查任务剩余时间
  ├─ 可以等 → 等待 5 秒，复用 call_001 执行一次，成功只回填 OK 和根目录 E1
  ├─ 时间或次数不足，或第二次仍限流 → 保留本次失败，不再重发
  │    └─ tool(call_001) → {"code":"UNAVAILABLE","summary":"目录读取受到限流",
  │                         "retryable":false,"truncated":false,"evidence":[]}
  └─ 父任务终止或越权 → 停止后续行动，不发布半轮历史
```

**读取器只处理与 GitHub 有关的判断。** [getJSON](../internal/source/github/tree.go#L245) 对 429 直接认定限流。403 只有在剩余额度为零或等待提示合法时才按限流处理。普通 403 和 401 按权限拒绝处理。503 即使附带等待提示，也不自动按限流重试。[parseRetryAfter](../internal/source/github/rate_limit.go#L39) 接受非负整数秒和 HTTP 日期，零秒和过期日期仍属于合法格式，过大秒数饱和到可表示的最大时长。若剩余额度为零，[rateLimitDelay](../internal/source/github/rate_limit.go#L17) 还检查 `X-RateLimit-Reset` 的 Unix 秒时间戳，按较晚的期限等待。正常响应也可能携带重置时间，单独看到它不能证明限流。

**等待和执行的边界。** [runLoop](../internal/runtime/native/loop.go#L23) 沿用调用方给的截止时间，缺省时为整次任务设置 120 秒。每次尝试仍受十秒子上下文约束。两次尝试之间用父上下文[可取消地等待](../internal/runtime/native/tool_retry.go#L31)。没有更长提示时至少等一秒。等待会耗尽剩余时间则跳过，保留额度给其他调用或留时间收尾。超时和限流合计最多重试一次。等待时取消不计第二次，进入 `Execute` 才计费。

**换一个 ID 能否提前读取？** 另一项也有执行机会，但同一 [TreeReader](../internal/source/github/tree.go#L34) 共享[服务端给出的等待期限](../internal/source/github/rate_limit.go#L61)。已通过授权且命中缓存的根目录仍可读。需要新 GET 的项在等待期内直接得到剩余等待时间，读取器自身不睡眠。多个在途响应只延长已有期限，互斥锁只保护时间值。这个保护仅覆盖同一读取器，不能撤回已发出的请求，也没有跨进程协调。没有正等待提示时，一秒的本地退避只约束本次内部重试。

**参考实现与取舍**　WeKnora [Endpoint.Do](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/api/endpoint.go#L192-L200) 将非 2xx 转为 `HTTPError`，[RetryAfter](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/api/endpoint.go#L293-L317) 解析整数和日期。[模型请求退避](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/const.go#L206-L225) 将服务端提示最多计到 30 秒。Eino 的 [contextAwareSleep](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/retry_chatmodel.go#L476-L486) 在等待时监听取消，也用于模型调用。eino-ext 的 [DuckDuckGo 客户端](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/duckduckgo/ddgsearch/client.go#L129-L156) 在工具内部遇到 429 固定等一秒。RepoPilot 把实际尝试交给循环计数，避免工具内部多次读取只扣一次额度。服务端提示太长就跳过重试，避免提前发请求。见 [ADR-030](DECISIONS.md#adr-030)。

<a name="d03-rate-limit-detail"></a>

#### 限流的三个时间值为什么分开保存？同一份读取器为什么需要锁？

**以 12:00:00 收到响应为例**　GitHub 返回 403，`Retry-After: 5`，剩余额度为零，`X-RateLimit-Reset` 对应 12:00:30。[解析函数](../internal/source/github/rate_limit.go#L39)把接收时刻作为输入，单测可以固定时钟，避免读取系统时间造成秒数偏差。返回的 `(0, true)` 可能是合法的零秒，`(0, false)` 表示未提供或格式错误。若没有其他信号，前者支持把 403 判为限流，后者仍按权限拒绝。只看时长无法区分。整数秒转换为纳秒前先判断溢出，避免大正数变成负数。

| 由谁持有 | 表示的事实 | 此例中的取值及用途 |
| --- | --- | --- |
| [工具结果](../internal/core/tool_execution.go#L29) | 本次失败时得知的最短等待时长 | `max(5s, 30s) = 30s`。后续读取不能简单从头再等 30 秒。 |
| [同一读取器](../internal/source/github/rate_limit.go#L61) | 最早可再次发起 GET 的时刻 | `until = 12:00:30`。12:00:10 再查只剩 20 秒。另一个在途请求若给出 12:00:15，不能提前解限。 |
| [任务上下文](../internal/runtime/native/loop.go#L23) | 本次任务的总截止时间 | 假设 12:00:15 到期，首次调用就应放弃重试。新尝试的十秒上限也不能延长父任务。 |

```text
新的 call_002 → list_tree 检查本次授权 → 读取器检查清单上限
  ├─ 所需对象均命中缓存 → 按本次授权过滤后返回，不发 GET
  └─ 缺少对象 → getJSON 检查共享期限
       ├─ 仍需等 20 秒 → 返回限流分类与剩余时长，循环另查任务预算
       └─ 已到期 → 允许发 GET，仍要处理本次真实响应
```

**从错误链取回判断依据。** [RateLimitError.Unwrap](../internal/core/rate_limit.go#L22) 保留本地原因，`errors.Is(err, errRateLimited)` 用于确认分类。[工具层](../internal/tools/list_tree.go#L158)还要取出等待时长，使用 `errors.As(err, &limited)` 找到包装链里的结构化错误。调用方只复制时长，不改写缓存等待者共享的错误对象。取消和权限拒绝优先，避免组合错误触发越权重试。

**锁的边界。** `seenIDs` 由单次任务的循环独占，`until` 可能由共享读取器的多个调用同时读写。`extend` 在同一把锁内比较和更新，`remaining` 在锁内读取，锁外进行 HTTP 访问和退避。若持锁睡眠，其他调用连查询剩余时长都要等待。代价是每次新 GET 前多一次短锁，换来不会因旧响应覆盖较晚期限而提前重发。见[并发期限测试](../internal/source/github/rate_limit_test.go#L148)和[缓存与越权对照](../internal/source/github/rate_limit_test.go#L177)。

<a name="d03-prompt"></a>

#### 每次请求都要有系统指令，为什么任务历史里没有 system？

**先区分两个切片**　`taskState.messages` 记录这个任务已经发生的对话，首条是用户问题，之后按[整轮发布规则](#d03-state-timing)追加。`Generate` 收到本次请求的 `messages`，首条是应用按此刻状态生成的指令。和 Go 服务构造一次下游 RPC 请求类似，重用业务记录，单独设置本次调用的控制信息。上次还可调用工具的指令不应在本次收尾时继续生效。

```text
任务开始 → s.buildAskPrompt(specs) 读取 s.scope 并检查初始输入 → 固定段 d03-ask-v4
每次生成 → 检查模型余额 → 计算 canCallTools
                          ├─ 固定段 + 当前两项余额 + 本轮工具开关 + 按需加入的格式修正要求 → system
                          ├─ WithTools(specs) + 本轮工具策略 → opts
                          └─ 收到违规调用时在本地拒绝
请求组装 → [system] + taskState.messages → 模型余额减一 → Generate(ctx, messages, opts...)
整轮完成 → 仅将原 assistant 和按 ID 配对的 tool 追加到任务历史 → 下次重新组装
```

**以根目录的两次调用为例**　[本机实验](#d03-prompt-tests)把模型上限收紧到 2 次，工具仍有 12 次。`call_001` 和 `call_002` 都请求 `list_tree({"path":"."})`，各执行一次。表中 `S` 是用户指定的[完整提交](../repos.lock#L6)。

| 时刻 | 任务内的消息 | 模型实际收到的内容 | 已扣减后的余额 |
| --- | --- | --- | --- |
| 第一次生成 | `[user]` | `[system(2/12，允许), user]`，工具选择 `auto` | 1 / 12 |
| 两次执行并完成配对 | `[user, assistant(001,002), tool(001,E1), tool(002,E1)]` | 期间不请求模型。`E1` 指向 `cloudwego/eino@S` 的根目录可见清单 | 1 / 10 |
| 第二次生成 | 仍是上述四条 | 新的 `system(1/10，禁止)` 加上这四条，工具选择 `none` | 0 / 10 |

**固定段与动态段**　[buildAskPrompt](../internal/runtime/native/prompt.go#L32) 只接受一条非空用户问题，不接收调用字段、外部系统指令或上次任务的工具历史。仓库范围须由应用根据清单绑定。只写入 `Name`、`SHA`、`Allow`，省略入库规则。工具名和简介来自同一份 [ToolSpec](../internal/tools/list_tree.go#L46)，完整参数表由 [buildRequest](../internal/model/request.go#L20) 写入 `tools`。[requestMessages](../internal/runtime/native/prompt.go#L67) 另建顶层切片，不改旧请求。嵌套的 `ToolCalls` 和 `Arguments` 仍共享，模型适配器只读。

**余额与能否执行是两个判断**　正常上限 6 / 12 时，首轮同样执行两次，下次提示为 5 / 10，仍可调用。若只请求一个 ID、因限流重试成功，也消耗两次工具额度，模型只收到一条结果。若[连续两次参数错误](#d03-correction-case)，下次提示为 4 / 10，但工具已禁用。取同一份[策略](../internal/runtime/native/loop.go#L54)能避免文字、协议及实际执行互相矛盾。无工具声明时提示禁止调用，D01 [省略两个协议字段](../internal/model/tool_choice.go#L12)。

**可见范围与可引用事实**　白名单含 `compose/`，允许列举根目录 `.` 和通往授权项的祖先目录。只有[授权过滤](../internal/tools/list_tree_access.go#L27)后的结果可确认可见子项。用户问题、权限清单和示例中的 `E1` 都不能证明该目录存在。提示要求只输出 `claims`、`unknowns`，缺证时让 `claims` 为空。被截断的清单不能证明某项不存在，目录也不能证明源码实现。已接入[结构检查](#d03-answer-parse)、[编号核验](#d03-citations)和[路径事实核验](#d03-tree-fact)。

**源码对照**　Eino `2a53e467` 的 [modelPreHandle](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L333-L349) 先追加输入。`MessageRewriter` 会把修改写回状态，适合跨次生效的历史变更。`MessageModifier` 收到的是指针切片的浅拷贝，适合只为本次生成增加消息，直接改指针所指对象仍会污染历史。eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 `genRequest` 分开映射[工具与策略](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L659-L685)和[角色与调用信息](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L723)。

WeKnora `3d8a8142` 的 [Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L446-L464) 在普通任务开始时构造提示，[buildMessagesWithLLMContext](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/observe.go#L1189-L1226) 先放新系统消息，过滤旧系统消息，再追加本次问题。工具定义可以[逐轮刷新](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L750-L756)。D03 的单仓授权与工具列表在一次任务中固定，直接在原生循环中分开固定段和请求状态，不引入图节点或历史重写接口。预算提示的口径是 [ADR-031](DECISIONS.md#adr-031) 的本地选择。

<a name="d03-answer-check"></a>

#### 模型正常停止且引用 E1，为什么仍可能无法交付？

**当前实现**　[响应分类](../internal/runtime/native/reply.go#L59)确认 `stop`、无调用且有正文后，[runLoop](../internal/runtime/native/loop.go#L73) 调用 [parseAnswerCandidate](../internal/runtime/native/answer.go#L30) 检查正文结构。[checkCitations](../internal/runtime/native/citation.go#L19) 逐条调用 [taskEvidence.lookup](../internal/runtime/native/evidence.go#L77)，再用 [treeFactText](../internal/runtime/native/tree_fact.go#L16) 核实目录依据。三步均已通过[四组对照测试](#d03-tree-fact-tests)。

```text
候选正文 → 能否解析成约定的 claims 和 unknowns？
             ├─ 不能 → D 纯文本，先处理格式
             └─ 能 → 逐项核对断言引用的本次证据 ID
                       ├─ 查不到 → 移除该条。B 唯一一条引用 E9，返回引用错误
                       └─ 查得到 → 检查材料能否直接证明该路径
                                     ├─ A 根目录清单含 compose/ → 支持目录位置
                                     └─ C 目录名无法说明调度实现 → 移除结论并说明缺口
```

**格式修正与补查**　[技术方案](feishu/TECHNICAL_PLAN.md#L682)允许在预算内修正一次格式，再次格式错误返回 `invalid_output`。方案未指定修正消息角色和工具策略。D03 [只用已有证据重写](#d03-format-role)，禁用新工具调用。若只剩一次生成，重新查目录会耗尽生成额度，无法让模型使用结果。补查需要另外评估授权和可获得的材料，重复 `list_tree` 仍不能提供调度源码。格式修正与[工具参数修正](#d03-correction)分别计次，共用任务的模型预算与截止时间。

**对照源码**　Eino 的 [modelPostBranchCondition](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L369-L375) 判断是否进入工具节点，正文可另由 [MessageJSONParser.Parse](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message_parser.go#L90-L102) 解析。eino-ext 的 [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L725-L737) 可发送 JSON Schema 与 Strict。两者都没有核对本任务证据。WeKnora 的 [citationTag](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L219-L238) 核对编号是否可引并查找来源，未接收断言正文。

<a name="d03-format-role"></a>

#### 正常停止后输出了纯文本，能否用 tool 告诉模型格式错误？

**现有行为**　`call_001` 已由 `tool(call_001, E1)` 回填。下一次生成返回纯文本，没有新调用。[toToolResultMessage](../internal/model/message.go#L114)拒绝空 ID，重复使用 `call_001` 会破坏一请求一结果的约定。适配器只检查单条消息，跨消息配对由循环负责。[runLoop](../internal/runtime/native/loop.go#L73)在 `6d9a958` 遇到格式错误直接返回。现在只在首次结构错误且有剩余模型预算时进入一次修正。

**已实现并离线验证**　在 [requestMessages](../internal/runtime/native/prompt.go#L67) 当次唯一的 `system` 里写明固定、脱敏的结构要求。保留原问题、发起工具调用的助手消息及工具结果，省略错误候选正文和原始解码错误。这样可从已有依据重新生成，代价是正确片段也可能在重写时遗漏。若实测长回答频繁丢失有效内容，再比较保留受限草稿的收益和额外输入成本。不得将模型原句提升为系统指令。

```text
第二次 Generate 返回纯文本，模型剩 4，工具剩 11
  → 修正请求 [system(格式提示，禁用工具), user, assistant(call_001), tool(call_001, E1)]
  → Generate 前扣减一次，模型剩 3，工具仍剩 11
  → 结构合格才核验引用与路径。未知编号 E9 不触发格式修正
```

**为什么只需一个局部变量**　[repairingFormat](../internal/runtime/native/loop.go#L43) 在循环外初始化。只有 [parseAnswerCandidate 失败后的条件分支](../internal/runtime/native/loop.go#L75)可以把它从 `false` 变为 `true`。`continue` 沿用同一上下文和余额，重新走取消检查与[扣减](../internal/runtime/native/loop.go#L63)。下一轮无论得到候选、工具请求还是异常，都会结束循环。若在 `for` 内初始化，第二次格式错误仍可能触发重写。若在捕获格式错误时就额外扣一次预算，最后仅剩的一次生成将无法发出。

**首次失败时余额为零怎么办**　区分两个时点。进入生成前就没有额度时，[入口](../internal/runtime/native/loop.go#L49)返回 `errModelBudgetExhausted`。已经花掉最后一次额度并收到格式错误时，保留 `errInvalidAnswerFormat`。再次格式错误同样保留该类别。[最终回答组装](#d03-delivery)将两种正文格式失败映射为 `invalid_output`，不再检查剩余预算。

**三个容易混淆的判断**　先判断发生了什么，再判断当前阶段允许做什么，最后核对剩余预算。工具额度仍有 11 次，只表示最多还能执行的次数。即使模型在格式修正时返回看似合法的 `list_tree`，也应在查表和登记 ID 前拒绝。系统指令向模型说明限制，协议选项向服务商传递限制，应用检查决定是否真正执行。

| 发现问题的位置 | 反馈与恢复方式 | 容易出错的做法 |
| --- | --- | --- |
| 工具收到非法参数 | 按原 ID 回填 `tool(BAD_ARGS)`。模型修正实参时用新的调用 ID | 把一次新的模型调用当作执行层重试，沿用原 ID |
| 正常停止，候选结构错误 | 当次 `system` 说明结构要求，最多再生成一次 | 为错误候选伪造 `tool`，或把模型原句和解码错误拼进高优先级指令 |
| 结构有效，引用未知编号 | 在本地移除该结论，按是否还有编号全部可查的结论分类 | 只要还有格式修正机会，就对所有错误重新生成 |

**为什么两种修正分开计数**　[混合场景实测](../internal/runtime/native/format_repair_test.go#L128)从 6 次生成、12 次执行开始。首次调用参数错误后余 5/11，模型更正参数并查得 `E1` 后余 4/10。第三次生成只返回纯文本，余 3/10。此时参数修正机会已用，结构仍可独立修正一次，第四次生成后余 2/10。共用一个“已修正”标记会错误地跳过最后一步。反过来，若每种修正都另送一次模型额度，整个任务又会突破总上限。见[参数修正的计数时机](#d03-correction)。

**参考边界**　Eino [modelPreHandle](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L333-L347)允许单次调整请求。eino-ext [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714)传递角色和工具调用 ID，[populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1046-L1049) 把禁止调用映射为 none。WeKnora [runReActIteration](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L1112-L1148)为截断的委派草稿保留 `assistant` 原文并增加 `system` 指令，要求只用已有证据改写一次，并在[下一轮关闭工具](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L924-L926)。这里处理的是正常停止后的短目录答案，省略草稿是本项目在 [ADR-035](DECISIONS.md#adr-035) 中采用的取舍。见[格式修正四问](#d03-format-exercise)和[实测](#d03-format-tests)。

<a name="d03-answer-parse"></a>

#### 结构校验通过，为什么模型写的 E9 仍在候选里？

**实现与职责**　[runLoop](../internal/runtime/native/loop.go#L73) 只在 `replyAnswerCandidate` 分支解析 `reply.Content`，包内返回值从 `core.Message` 调整为 [answerCandidate](../internal/runtime/native/answer.go#L14)。类似 Go 服务的请求结构，只接收模型有权填写的字段。模型自己提交 `status`、`run_id` 或 `evidence` 时拒绝整份输入。`classifyReply` 仍负责先排除截断、过滤、空正文及调用冲突，带调用的助手说明不会交给答案解析器。详见 [ADR-032](DECISIONS.md#adr-032)。

**单步核对 B**　任务里只登记了 `E1`，最后一次生成的正文如下。

```json
{"claims":[{"text":"compose 位于根目录下的 compose/","evidence_ids":["E9"]}],"unknowns":[]}
```

在 [parseAnswerCandidate 返回处](../internal/runtime/native/answer.go#L66) 可以看到如下 Go 值。此时 `err == nil` 只代表结构完整。正式证据表仍只有 `E1`，模型提交的编号不会被登记为新证据。

```go
answerCandidate{
    Claims: []candidateClaim{
        {Text: "compose 位于根目录下的 compose/", EvidenceIDs: []string{"E9"}},
    },
    Unknowns: []string{},
}
```

**为什么解码后还要检查**　[严格解码](../internal/runtime/native/answer.go#L33)要求单个 JSON 对象、准确的字段名和类型，拒绝重复键及未知字段。解码到新建结构时，缺失字段或 `null` 可能得到 `nil` 切片，显式 `[]` 得到非 `nil` 空切片，三者的长度都是零。[先判 nil，再判长度](../internal/runtime/native/answer.go#L37)才能接受 `{"claims":[],"unknowns":["缺少根目录证据"]}`，同时拒绝缺字段和无说明的空答复。将两个数组同空认定为格式不完整，是依据缺证时应说明原因作出的本项目选择。

**逐条检查**　结论正文、每个引用编号和每个未知项都必须含非空白字符，每条结论至少有一个编号。[TrimSpace](../internal/runtime/native/answer.go#L53) 只用于判空，`" E1 "` 仍保留两侧空格。解析时保留引用数组的重复项，[反查编号](#d03-citations)时再按结论去重。如果第二条结论中第二个编号为空白，错误指出 `claims[1].evidence_ids[1]`，返回候选零值。解码器原始错误可能包含外部字段名，不能直接写入日志或修正提示。

<a name="d03-answer-pairing"></a>

#### runLoop 返回 answerCandidate 后，谁负责回填 ToolCallID？

**已实现并离线验证**　[Model.Generate](../internal/core/model.go#L14) 每次仍返回一条 `core.Message`。改变的是包内 [runLoop](../internal/runtime/native/loop.go#L23) 正常结束时交给调用方的结果类型。[分类后](../internal/runtime/native/loop.go#L69)，带调用的助手消息进入工具分支，只有正常停止且没有调用的回复才解析正文。以一次根目录查询为例，下面只列关键字段。

```text
第一次 Generate → assistant.ToolCalls[0].ID = "call_001"，请求 list_tree(".")
  runToolRound → 原始 assistant 放入 roundMessages[0]，执行工具得到 ToolResult
               → pendingEvidence.recordEvidenceAndBuildMessage(item.call.ID, result) 为目录证据登记 E1
               → buildToolMessage 写入 roundMessages[1]，Role = tool，ToolCallID = "call_001"
  整轮成功     → 追加两条历史并更新证据表
第二次 Generate ← [system, user, assistant(调用 call_001), tool(对应 call_001，正文含 E1)]
               → assistant 正常停止，无工具调用，正文中的结论引用 E1
  runLoop      → parseAnswerCandidate(reply.Content) → checkCitations → answerCandidate
```

**两个编号各自解决什么问题**　[预检](../internal/runtime/native/tool_batch.go#L85)保存原调用。[runToolRound](../internal/runtime/native/tool_round.go#L88) 把原 ID 和结果交给 [recordEvidenceAndBuildMessage](../internal/runtime/native/evidence.go#L27)，由 [buildToolMessage](../internal/runtime/native/tool_message.go#L108) 把 ID 写在消息外层。[整轮写入](../internal/runtime/native/tool_round.go#L113)后，[模型适配器](../internal/model/message.go#L123)将结果正文和已有 ID 转成 SDK 参数。若 `call_002` 也查到同一版本、相同可见内容和完整性的根目录，必须另回一条对应的 `tool`，两份正文都可以引用 `E1`。详见[下次请求的断言](../internal/runtime/native/loop_test.go#L87)和[最终正文解析失败后仍保留配对的断言](../internal/runtime/native/answer_test.go#L77)。

**参考实现**　Eino 的 [ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1240) 用任务保存的 `callID` 和输出构造工具消息，eino-ext 的 [Client.genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L712) 传递该字段。RepoPilot 沿用这两个职责，在原生循环中另行登记任务证据。候选只需引用证据，工具配对已在前一次生成和本次生成之间完成。

<a name="d03-citations"></a>

#### 一条结论引用了两个编号，只能查到其中一个怎么办？

**已实现编号核验**　[runLoop](../internal/runtime/native/loop.go#L73) 先严格解析正文，再把候选交给 [taskEvidence.checkCitations](../internal/runtime/native/citation.go#L19)。例如同时查询 Eino 根目录与 `compose`，[实测](../internal/runtime/native/citation_test.go#L20)第二次生成的输入中有两条 `tool` 消息。`call_001` 对应 `E1`，路径为 `.`，清单含 `compose/`。`call_002` 对应 `E2`，路径为 `compose`，清单含 `tool_node.go`。模型还提出了一个从未返回的 `E9`。

| 模型给出的结论 | 原始引用 | `1a4b4ab` 的编号核验结果 |
| --- | --- | --- |
| ① 根目录有 `compose/` | `[E1,E1]` | 保留 ①，引用 `[E1]` |
| ② `compose/tool_node.go` 存在 | `[E2,E9]` | 移除 ②，追加第 2 条候选的引用缺口 |
| ③ 根目录下的 `compose/` 非空 | `[E2,E1,E2]` | 保留 ③，引用 `[E2,E1]` |

**为什么 ② 的内容恰好正确仍移除**　上表对应只检查编号的版本。接入[路径核验](#d03-tree-fact)后，③ 的非空推论也超出当前直接存在判断的范围。`E2` 可能足够，但直接删掉 `E9` 等于未经核实就替原结论换了一组依据。[带标签的 continue](../internal/runtime/native/citation.go#L40) 直接进入下一条结论，当前累积的 `E2` 随之丢弃。若只写 `continue`，程序会跳过未知编号，之后仍可能把 ② 加入结果。③ 从空切片重新收集编号，可以再次使用 `E2` 和 `E1`。任务的两份原文及四条历史消息始终保留。

**只有缺口与全部核验失败**　原本没有结论、只有 `unknowns` 时保留缺口。有结论但全部引用失败时返回候选零值和 `errInvalidCitation`，区别于格式错误 `errInvalidAnswerFormat`。部分通过时保留模型原有的缺口，追加移除项的原始序号和原因，不回显未知编号或被移除的正文。以上分支均不补查、不额外生成。路径支持度已另行核验，[最终状态](#d03-delivery)由应用组装。详见 [ADR-033](DECISIONS.md#adr-033) 和[引用四问](#d03-citation-exercise)。

<a name="d03-tree-support"></a>

#### 拿到 E1 后，怎样核实“根目录有 compose/”？

**现有实现**　[checkCitations](../internal/runtime/native/citation.go#L36) 确认引用编号来自本次工具结果。要判断清单能支持什么，先看它怎样生成。[checkListTreePermission](../internal/tools/list_tree_access.go#L27) 根据本次授权决定可列出的直接子项。[treeResult](../internal/tools/list_tree.go#L183) 按名称和类型过滤实际返回的条目，目录补 `/`，排序去重后最多保留 100 项。上游截断或本地超限都会让 `Truncated` 为真。任务通过 [recordedTree](../internal/runtime/native/evidence.go#L17) 保存这项标记。权限过滤本身不会将它置为真。

```text
假设根目录的原始子项为 README.md、compose/、schema/、workflow/
  → 本次只授权前三项
  → 工具返回 README.md、compose/、schema/，Truncated=false
  → 若原始目录本来就没有 workflow/，同样会得到这份清单
```

**已在[路径事实核验](#d03-tree-fact)采用**　对明确的路径存在性问题，将判断限定到仓库、提交、父目录、直接子项名和类型。只在该条引用的 `tree` 中逐行精确比较，再由应用根据核实的事实组织一句回答并附上依据。命中 `compose/` 这一行不能证明模型原句里的否定、因果或调度行为。无法确认目标或语义时保留缺口。这样能确定性验证有限的目录事实，代价是可直接交付的句式和结论种类较少。如需更多事实类型，再结合误拒实例评估结构化断言对候选协议和回放的影响。

**参考边界**　Eino 的 [MessageJSONParser.Parse](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message_parser.go#L90-L102) 解析指定输入，eino-ext 的 [Client.genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L725-L737) 可声明结构约束。WeKnora 在[引用协议提示](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L27-L38)中要求材料支持相邻断言，[citationTag](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L219-L238) 检查可引用性并展开标签。这些路径都没有直接验证任意句子是否符合目录事实。

<a name="d03-tree-fact"></a>

#### 为什么已经有 E1，还要再用清单构造一句话？

**已接入原生循环**　对“查询 Eino 根目录并列出 compose 所在路径”，模型可以用同一份根目录清单 `E1` 回答“存在路径「compose/」”，也可以说“compose 内部采用 DAG 实现并发调度”。两句都能通过编号检查。程序能从清单独立还原第一句，第二句需要另找实现依据。D03 只交付前一种直接事实，详见 [ADR-034](DECISIONS.md#adr-034)。

```text
Generate → classifyReply 判定为候选 → parseAnswerCandidate 检查正文结构
  → checkCitations 逐条查本次证据表，保留原序号
      ├─ 任一编号查不到 → 移除该条，记录引用缺口
      └─ 全部查到并去重 → treeFactText 核对每份材料的类型、仓库、SHA
          → matchTreeEntry 用父目录和直接子项构造整句
              ├─ 每份都能证明同一路径 → 返回标准句和该条去重后的编号
              └─ 无法确认 → 移除该条，记录材料缺口
  → 有结论且每条都含未知编号时返回 errInvalidCitation
  → 其余情况返回已核实的结论和缺口，结论可为空数组
```

**同一轮两次查询**　`call_001` 查 `.`，`E1` 列出 `compose/`。`call_002` 查 `compose`，`E2` 列出 `tool_node.go`。[实测四条候选](../internal/runtime/native/citation_test.go#L20)依次得到以下结果。

| 原序号与内容 | 引用 | 程序交给下一环节的结果 |
| --- | --- | --- |
| 1 · 根目录有 compose/ | `[E1,E1]` | `存在路径「compose/」`，引用 `[E1]` |
| 2 · compose/tool_node.go 存在 | `[E2,E9]` | 缺口 2，`E9` 未返回 |
| 3 · compose/ 非空 | `[E2,E1,E2]` | 缺口 3，当前只核实路径存在，不组合推导其他结论 |
| 4 · 存在路径「compose/tool_node.go」 | `[E2,E2]` | `存在路径「compose/tool_node.go」`，引用 `[E2]` |

**判断范围**　[提示词 v2](../internal/runtime/native/prompt.go#L20)保留 `claims` 和 `unknowns`，要求每条只说一个路径。[整句匹配](../internal/runtime/native/tree_fact.go#L38)保留大小写、父目录和末尾斜杠，兼容标准句末尾的中文句号及两种旧版根目录表述。截断清单中已完整返回的条目仍可用。未命中时不能借其他清单、授权列表或被截掉的部分补齐。`unknowns` 里的模型说明仍是未核实的说明。固定句式可能漏掉正确的同义表达，匹配成功也不能保证该路径回答了用户所问。见[专项验证](#d03-tree-fact-tests)。

<a name="d03-relevance"></a>

#### 如果用户问 compose，模型引用真实根目录清单只回答 flow，能通过吗？

**通用事实核验能通过，指定问题的验收不能通过。** [checkCitations](../internal/runtime/native/citation.go#L19) 接收仓库、候选与任务证据表，没有接收原问题。[treeFactText](../internal/runtime/native/tree_fact.go#L16) 逐份检查目录证据、仓库、提交和直接子项。根目录确实列出 `flow/` 时，这条结论有据。若候选无其他缺口，[交付层](../internal/runtime/native/delivery.go#L56) 可返回 `answered/complete`。D03 的[专项断言](../cmd/repopilot/ask_live_test.go#L393)还要求结论明确指出 `compose/` 并引用对应根目录。见[固定响应对照](#d03-oral-checks)。

#### 为什么不能根据 len(checked.Claims) 判断引用是否有效？

**反例**　只有一条结论时，引用未登记的 `E9` 与用真实 `E1` 推断 DAG 调度，最后都没有能交付的结论。前者返回 `errInvalidCitation`，后者保留缺口且 `err == nil`。因此 [hasClaimWithKnownIDs](../internal/runtime/native/citation.go#L30) 在某一条的**全部编号**都能查回之后、判断内容之前置为真。若在首次命中编号时就置位，唯一一条 `[E2,E9]` 会被误判。若等到保留结论后才置位，又会把材料不足误判成编号错误。原本仅有缺口的候选在进入遍历前直接返回。

**单步调试要点**　每条结论重新收集 `ids` 和 `sources`，对前者按首次出现顺序去重，同步保留后者供检查。新建输出切片并复制原始缺口，避免追加时复用输入的底层数组。按当前 12 次执行上限，线性查找实现简单。以后若证据增多，再测量查找开销，考虑另建索引。`strings.SplitSeq` 可以命中即停，当前每份最多 100 项，未测量性能收益。

**为什么不自动删除无关引用**　`[E2,E1]` 里即使 `E2` 能证明 `compose/tool_node.go` 存在，单看 `E1` 也只能确认根下有 `compose/`。任一命中就放行会把 `E1` 也列为直接依据。删掉它再保留原句需要保证剩余证据足够。当前逐份核验保守且易验证。未来若要由两份源码分别证明 A 调 B 和 B 调 C，再判断 A 间接调用 C，单份材料无法独立证明整条链，应按每条调用边单独核验，再判断能否组合。

<a name="d03-delivery"></a>

#### 两轮工具都成功，第三次生成失败，能交付多少内容？

**当前实现**　每个完整工具轮次在 [runToolRound](../internal/runtime/native/tool_round.go#L113) 同时发布历史和证据。假设第一轮取得根目录清单 `E1`，第二轮取得 `compose` 清单 `E2`。第三次请求发生网络故障，即使同时返回看似正确的正文，[classifyReply](../internal/runtime/native/reply.go#L41) 也优先返回错误。[runLoop](../internal/runtime/native/loop.go#L69) 立即返回候选零值和错误，未进入正文解析与引用核验。任务仍保有两份材料。只有正常停止并且核验通过，循环才返回含结论的候选并结束。

**谁决定交付内容**　包内入口 [taskState.runAndBuildAnswer](../internal/runtime/native/delivery.go#L29) 在首次生成前确定 `RunID`。调用方可以预先分配编号，空白时用标准库 `crypto/rand.Text` 生成。入口调用一次 [runLoop](../internal/runtime/native/loop.go#L23)，没有第二套循环。模型只提交候选，应用根据本次执行和核验结果构造 [core.Answer](../internal/core/answer.go#L16)。[技术方案](feishu/TECHNICAL_PLAN.md#L458)把对外 JSON 的字段转换交给适配器，本步只验收 Go 返回值。

```text
runAndBuildAnswer 确定 RunID → runLoop 返回已核验候选和 err
  ├─ err 非空 → failed，按错误链选停止原因
  ├─ 读过目录但所有读取均失败 → failed，保留最后一次读取的故障类别
  ├─ 无保留结论且有缺口 → abstained / insufficient_evidence
  ├─ 有保留结论且有缺口 → partial / insufficient_evidence
  └─ 有保留结论且无缺口 → answered / complete
```

**正常交付**　先按已保留的结论收集编号，再由 [locations](../internal/runtime/native/delivery.go#L83) 按正式表顺序提取来源。两条结论都用 `E2` 时各自保留引用，`Evidence` 只出现一次 `E2`，未使用的 `E1` 留在内部。每项只填 `ID、Kind、Repo、SHA、Path、URL`。应用根据绑定的提交和目录构建 GitHub 链接，`Path="."` 定位根目录。工具返回的 URL、清单原文和排名不会复制进去。目录是否截断仍随内部记录和工具消息保存，定位链接本身不保证清单完整。`Unknowns` 保留模型说明和程序追加的缺口，缺口本身未经语义核验。

**异常交付**　[Runtime.Run 的预期签名](feishu/TECHNICAL_PLAN.md#L231)允许同时返回 `Answer` 与 `error`。本次代码采用这一约定。[预算不足](feishu/TECHNICAL_PLAN.md#L421)、网络故障或无效输出时保留正式表中当前版本的目录定位。越权时收起全部定位，任务入口误带的旧表也不对外交付。`Claims`、`Unknowns` 均为空切片。和 D01 的 [requestError](../internal/model/generate.go#L49) 一样，[deliveryError](../internal/runtime/native/delivery.go#L133) 只显示安全摘要，用 `Unwrap` 保留错误链。详见[交付四问](#d03-delivery-exercise)和 [ADR-036](DECISIONS.md#adr-036)。

| [错误判定](../internal/runtime/native/delivery.go#L110) | StopReason | 容易误判的边界 |
| --- | --- | --- |
| 范围拒绝、实际工具越权 | `forbidden` | 本轮没有开放该工具时还没有进行资源授权检查 |
| 取消、超时 | `cancelled`、`timeout` | 单项超时若已恢复，不应当作整个任务超时 |
| 模型或工具预算挡住下一次操作 | `budget_exhausted` | 成功拿到最后一份回答时余额为零仍可正常交付 |
| 响应协议、调用 ID、未开放工具、正文格式或全部引用无效 | `invalid_output` | [共享引用错误](../internal/core/answer.go#L6)可区分全部引用失败与正文格式失败。只有正文格式错误进入一次重写 |
| 未分类的模型或工具依赖故障 | `dependency_error` | 模型请求的 HTTP 429 与目录工具可回填、可退避的限流有不同处理流程 |

**如果工具返回失败，模型却正常回答了呢？**　`EMPTY` 和 `UNAVAILABLE` 都没有目录证据，模型都可能写“缺少根目录证据”。[runToolRound](../internal/runtime/native/tool_round.go#L73) 在内部重试结束后暂存读取结果，[整批交付](../internal/runtime/native/tool_round.go#L113)才同步更新 `readOutcome`。`BAD_ARGS` 没有读取，不计入。只要有过 `OK` 或 `EMPTY`，就确认有正常查证。否则按最后一次实际读取区分超时和不可用。任务没有调用工具且只说明缺口时可正常结束，但不能通过 D03 真实查证验收。此做法只判断是否所有读取都失败，未按问题拆分子目标，无法证明每个目标都已覆盖。

**参考边界**　Eino [Agent.Generate](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L480-L482) 把执行交给图并返回消息和错误。eino-ext [Client.Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L769-L776) 请求失败时用 `%w` 包装原因。WeKnora 内部 [executeLoop](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L762-L766) 会同时返回状态和错误，外部 [Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L474-L488) 在失败时发送事件、记录状态并返回 `nil, err`。RepoPilot 是输出一份 JSON 的 CLI，需要自行定义失败时的可见字段。WeKnora 的 [ExpandText 和 citationTag](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/citations.go#L204-L236)从可引用的登记项重建公开标签。这里借鉴应用控制引用来源的做法，只构建本次锁定提交的目录链接。参考项目没有规定这里的状态取值。

<a name="d03-ask-scope"></a>

#### 清单允许两个仓库，为什么一次 ask 只给一个仓库？

**已接通命令并离线验证**　查询 Eino 根目录时，`--repo` 与 `--ref` 用来选择[清单](../repos.lock#L5)中的一条授权。[LoadLock](../internal/source/github/lock.go#L43) 校验清单本身。[prepareAsk](../cmd/repopilot/ask_input.go#L31) 按[版本约定](feishu/TECHNICAL_PLAN.md#L320)同时比对仓库名与完整提交号。Eino 的名称和 WeKnora 的提交在清单里各自存在，拼在一起仍然无效。若只检查非空，[buildAskPrompt](../internal/runtime/native/prompt.go#L42) 并不知道两个字段是否来自同一条记录，首次生成就可能使用错误版本。

```text
prepareAsk(dir, args)                       本步只用本地输入
  ├─ 必填选项缺失、重复或问题数量有误 → 空输入 + errAskUsage
  └─ LoadLock 校验全部记录
       ├─ 任一记录非法 → 空输入 + 清单错误
       ├─ 没有一条记录同时匹配仓库和提交 → 空输入 + errAskRevision
       └─ 命中 Eino → 问题原文 + 工具上限 locked + 单仓 scope
                                  ↓ 以下为接通命令后的调用
       模型请求 list_tree(".") → 工具检查单仓、版本、授权上限与目录
                                  ↓
       读取器复核上限 → 查缓存，未命中时请求 GitHub → 工具按本次范围筛选 → 登记 E1
```

**为什么要单独处理 flag 的错误？**　Go 的 `ContinueOnError` 允许调用者接手错误，`FlagSet.failf` 在返回前仍会输出诊断。非法选项名、重复选项的值都可能出现在标准错误里。每次创建局部 `FlagSet`，关闭自动输出，解析失败仅返回固定用法。[singleAskValue](../cmd/repopilot/ask_input.go#L77) 让同一个选项出现两次就失败，避免覆盖第一次选定的版本。标准库遇到第一个位置参数就停止解析，只允许一个非空白问题，避免把误放在问题后的 `--ref` 拼进正文。保留原问题的空格，以短横线开头时可用 `--` 分隔。

**工具上限和本次范围为什么要分开复制？**　[core.Repo](../internal/core/scope.go#L9) 中的两个路径字段都是切片。只复制结构体后，改写 `scope.Repos[0].Allow[0]` 也可能改写工具装配要用的记录。[分别复制路径切片](../cmd/repopilot/ask_input.go#L59)使两份数据互不影响，同时保留显式空 `index_include` 表示不入库的语义。即使 `compose/` 在允许列表中，仍需工具实际列出它才能回答存在。见 [ADR-037](DECISIONS.md#adr-037)。

**两个不同的参数**　[NewListTree](../internal/tools/list_tree.go#L31) 接收工具能服务的授权上限。单次 CLI 可以只装配命中的 Eino 记录。要复用一个工具服务两仓，可以把已校验的两条记录都传给构造函数。[Execute](../internal/tools/list_tree.go#L101) 每次只接收单仓范围，模型给出的 `path` 只能在该范围内导航。授权上限与任务范围分别来自应用掌握的清单和本次选择，不能都从同一份未经核对的输入构造。见 [ADR-011](DECISIONS.md#adr-011) 和 [ADR-019](DECISIONS.md#adr-019)。

**入口校验参考**　WeKnora 的 [PersistentPreRunE](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/cmd/root.go#L154-L162) 先调用 [CheckSafeArgs](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/internal/cmdutil/charcheck.go#L67-L85)，检查空位置参数及输入中的不安全字符，避免空标识被发到服务端后变成另一种请求。这里只借鉴业务前检查的时机，沿用标准库和本项目的锁清单规则，未引入 Cobra 或照搬字符过滤策略。

**运行状态参考**　Eino [NewAgent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L312-L334) 装配模型和工具，注册创建消息状态的函数，[每次新运行](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/graph_run.go#L207-L211)单独初始化。eino-ext [genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L659-L671) 以局部变量应用本次工具选项。WeKnora [NewAgentEngine](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L120-L149) 保存模型、注册表和会话信息，[Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L434-L457) 新建运行状态。这里借鉴依赖装配与运行状态分离的做法。以上代码不能证明所有实例都适合并发共享，仓库和提交配对由 RepoPilot 自己校验。

<a name="d03-runtime-ownership"></a>

#### 既然有 RunID，为什么每次运行还要单独创建 taskState？

**现有实现**　[runAndBuildAnswer](../internal/runtime/native/delivery.go#L29) 把 `RunID` 放进答复，随后通过接收者调用 `s.runLoop(ctx, model, specs)`。循环从 [taskState](../internal/runtime/native/tool_round.go#L32) 读取问题、范围、模型余额和证据，从 [taskTools](../internal/runtime/native/tool_batch.go#L24) 读取查表函数、工具余额和调用编号。换一个运行编号不会重建这些字段。若直接复用上次查过根目录的状态，[首次提示校验](../internal/runtime/native/prompt.go#L33)会拒绝旧历史或非空证据表。即使只清空这两项，旧编号和已耗额度仍可能影响新任务。

**运行入口已实现，命令包内部装配已验证**　按[技术方案](feishu/TECHNICAL_PLAN.md#L231)定义 [core.Runtime 和 Request](../internal/core/runtime.go#L6)。应用负责选定并校验单仓授权、装配依赖，`native` 内部为每次提问创建状态，沿用同一个 `runAndBuildAnswer → runLoop`。单次任务的所有生成使用同一份历史。导出名字决定哪些 Go 包可以引用它，网络访问和资源授权还要靠服务入口和工具实际检查。保留私有状态可以让调用方无需了解内部字段的初始化及重置顺序。参考[三个项目的运行状态处理](#d03-ask-scope)。

```text
装配一次  NewRuntime(model, registry) → 保存 model、声明快照与 registry.Lookup
    ├─ Run(ctxA, reqA) → 状态 A → runAndBuildAnswer → runLoop → call_001 至 call_012 → E1（compose/）
    └─ Run(ctxB, reqB) → 状态 B → runAndBuildAnswer → runLoop → call_001             → E1（schema/）

每次 Run 的起点
    复制本次 Scope → 仅一条 user，模型余额 6，工具余额 12，空 ID 集合，空证据表
    → runAndBuildAnswer 保留或生成 RunID → runLoop 跨轮使用同一份状态 → Answer 和可分类错误
```

**为什么入口负责两次不同的复制？**　[NewRuntime](../internal/runtime/native/runtime.go#L40) 从同一个只读注册表取声明和查表方法，避免调用方把一个注册表的声明与另一注册表的查找方法传给运行时。装配时复制声明外层切片，嵌套参数只读。D02 的注册表也会复制一次，额外的一次复制使入口同样能接收返回原切片的实现。[Run](../internal/runtime/native/runtime.go#L72) 每次复制本次仓库和两组路径。命令层已隔离工具上限，运行时还要保证生成、查证与核验使用同一份请求授权。调用方必须在复制时保持输入稳定。见[分别移除复制的反例](#d03-runtime-tests)和 [ADR-038](DECISIONS.md#adr-038)。

**余额推演已通过入口测试**　A 已经用完工具次数，B 刚收到首个工具请求。A 仍有模型额度时只能基于已有材料收尾。B 有足够的模型额度且预检通过，一次实际执行使 B 的工具余额从 12 变为 11，A 仍为 0。即使串行执行或加互斥锁，共用一个余额仍会让 B 读到 0。共享已校验的底层目录缓存可以减少读取，但每个任务仍须按本次授权过滤并单独登记可引用材料。暂不按 `RunID` 建全局状态表，避免为同步调用引入跨请求查找、并发更新、越权访问和清理问题。出现跨请求恢复需求时再验证归属校验、状态保存和回收。

<a name="d03-assembly"></a>

#### ask 应在什么时候开始访问模型和 GitHub？

**已接通命令并离线验证**　用户要确认 Eino 根目录下的 `compose/`。命令包先[匹配清单](../cmd/repopilot/ask_input.go#L31)、校验模型配置、创建客户端和读取器，按同一条锁记录装配目录工具。注册成功后再创建原生运行时。见 [executeAsk](../cmd/repopilot/ask.go#L24)、[registerAskTools](../cmd/repopilot/ask.go#L60) 和 [ADR-039](DECISIONS.md#adr-039)。首次模型请求由 [runLoop](../internal/runtime/native/loop.go#L64) 发出，模型请求 `list_tree` 且参数和授权通过后，工具才调用 [readDir](../internal/tools/list_tree.go#L113)。缓存全部命中时无需请求 GitHub。装配错误要在 `Run` 前返回。

**为什么两个构造函数都要用锁记录？**　[ADR-037](DECISIONS.md#adr-037) 区分可信上限和本次授权。假设任务范围被误改为包含清单外的 `private/`，若用同一份错误范围构造工具和读取器，两次检查都失去独立依据。保留原上限时，[allowsRepo](../internal/tools/list_tree.go#L129) 会在读取前拒绝整个范围，即使只请求根目录。反过来，若本次只允许 `compose/`，读取器给出多个根目录条目时，工具仍按任务范围过滤。

**参考与边界**　[三个项目的装配与运行](#d03-ask-scope)分别展示模型和工具的组装、单次生成与执行状态。eino-ext 的 [NewChatModel](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L198-L240) 创建客户端，[Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L250-L258) 调用客户端。是否探测由 RepoPilot 按[切换 Chat 的验证要求](feishu/TECHNICAL_PLAN.md#L312)和任务预算自行判断，详见[装配四问](#d03-assembly-exercise)。

<a name="d03-cli-output"></a>

#### 为什么 err 非空时仍有内容要交付，err 为空时也可能非零退出？

**已验证的 Go 契约**　[executeAsk](../cmd/repopilot/ask.go#L24) 在准备失败时返回零值。进入 [taskState.runAndBuildAnswer](../internal/runtime/native/delivery.go#L29) 后，运行编号先于生成产生。第三次生成遇到普通网络错误时，已经查到的根目录和 `compose` 目录可以回查，回答正文尚未通过核验。直接丢弃 `Answer` 会丢失运行编号、状态、停止原因和定位。另一种情况是 `partial`，Go 调用正常返回，仍然有部分问题待解决。

**命令输出已离线验证**　依照[答案示例](feishu/TECHNICAL_PLAN.md#L737)和[命令约定](feishu/TECHNICAL_PLAN.md#L1474)，有任务答复时，即使运行失败也尝试交付一份白名单 JSON，诊断另写到标准错误。脚本可以先看进程退出码，再按需解析 JSON。见[自测 70–73](#d03-cli-output-exercise)、[编码实验](#d03-cli-output-checks)与[映射实测](#d03-ask-json-tests)。

**参考边界**　WeKnora `3d8a8142` 的 [Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/cmd/root.go#L75-L92) 分开处理错误打印和进程退出。[RunBatch](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/internal/cmdutil/batch.go#L29-L37) 允许先交付各项结果，再返回汇总错误。[IndexReferences](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/internal/format/references.go#L5-L35) 为引用单独挑选可回查的键。RepoPilot 借鉴职责划分，具体状态、故障时可保留的字段和退出码按本项目约定判断。

<a name="d03-ask-json"></a>

#### 为什么同一个 E1，回填给模型时有清单，写给用户时只有定位？

**命令包内已验证**　查询 Eino 根目录时，模型要读到 `compose/` 才能提出路径结论。[工具消息](../internal/runtime/native/tool_message.go#L50)给模型的证据含 `text`。运行时[核验目录事实](../internal/runtime/native/tree_fact.go#L16)后，[组装定位](../internal/runtime/native/delivery.go#L83)，由 [writeAskAnswer](../cmd/repopilot/ask_output.go#L45) 保留 `claims[].text` 中的 `存在路径「compose/」` 和 `evidence_ids` 中的 `E1`。JSON 里的 `evidence[0].path` 仍是 `.`，因为查阅的是根目录。调用者可用完整提交和链接回查，无须从证据字段获取清单全文。见 [T183](architecture/v0.1/D03/diagrams/11-runtime.md#d03-t183) 和 [ADR-040](DECISIONS.md#adr-040)。

**为何分两次遍历？**　结论和证据各有顺序。[部分回答](../cmd/repopilot/ask_output_test.go#L63)的两条结论共用 `E2`，定位只列一次。若按结论顺序重建证据，会重复列出 `E2`，还会漏掉[第三次生成失败](../cmd/repopilot/ask_output_test.go#L76)时没有结论引用的 `E1` 和 `E2`。映射直接沿用运行时选出的两组数据。若遇到未定义定位格式的类型，在写入前整份拒绝。实际写入失败时返回底层错误，已经写到外部的字节无法撤回。

**参考实现**　Eino `2a53e467` 的 [Message](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L503-L537) 同时承载正文、调用和响应元数据。eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 [buildGenerateResponse](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818) 选择序号为 0 的模型候选，逐项转为该消息。两处属于模型通信。产品输出更接近 WeKnora `3d8a8142` 的 [Projector.Agent](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/internal/sse/projector.go#L101-L132)，开启引用后调用 [IndexReferences](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/internal/format/references.go#L19-L35) 提取知识库和片段编号。RepoPilot 只写最终答复，使用目录定位，暂不需要逐帧处理。

<a name="d03-ask-cli"></a>

#### 运行时已经给出答复，命令为什么还可能失败？

**已接通并离线验证**　[runCLI](../cmd/repopilot/main.go#L43) 从 `ask` 后取出参数交给 [executeAsk](../cmd/repopilot/ask.go#L24)，其余合法入口只有独立的 [runDoctor](../cmd/repopilot/main.go#L63)。[finishAsk](../cmd/repopilot/ask_command.go#L17) 先看任务是否已有运行编号，再分别处理运行结果和写入错误。查询根目录获得 `E1` 后，即使模型误引 `E9`，标准输出仍应尝试交付带有 `E1` 定位的失败答复。若下游已经退出，诊断中保留引用失败和输出错误，进程仍返回 5。见 [M50](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m50)、[四问](#d03-ask-cli-exercise)和 [ADR-041](DECISIONS.md#adr-041)。

**标准输出能否类比 HTTP 响应？**　Go 服务中，查询成功后调用 `ResponseWriter.Write` 也可能发现客户端已断开。CLI 把 [os.Stdout](../cmd/repopilot/main.go#L33) 当作 `io.Writer` 交给 [JSON 编码器](../cmd/repopilot/ask_output.go#L66)。直接运行时通常显示到终端，用 `> answer.json` 时 Shell 把文件接到标准输出，用 `| jq` 时接到管道。下游是否已经收到完整结果，要和业务查询是否完成分开判断。写入成功只表示本次写操作成功，不能证明下游已处理结果。

**源码对照**　Eino `2a53e467` 的 [Agent.Generate](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L480-L482) 返回执行结果和错误。eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 [Client.Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L774) 以 `%w` 保留请求错误。进程策略在两者的职责之外。WeKnora `3d8a8142` 的 [Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/cmd/root.go#L75-L92) 把诊断和退出码分开，普通 [writeJSON](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/internal/output/envelope.go#L128-L135) 返回编码错误。另一路[分页文本测试](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/cli/cmd/api/paginate_text_test.go#L191-L236)演示一字未写和只剩换行写不进去。RepoPilot 借鉴写入故障注入方式，按自己的协议处理停止原因与退出码。

<a name="d03-readability"></a>

#### 为什么 native 不导入 tools，却能执行 list_tree？

**当前实现**　从包导入图只能看出两个包都依赖 `core`。查询根目录时，[registerAskTools](../cmd/repopilot/ask.go#L60) 把 `reader.ReadDir` 交给目录工具，[NewRuntime](../internal/runtime/native/runtime.go#L40) 从注册表保存声明和查找方法。运行时查表拿到 `core.Tool`，执行时才进入 [ListTree.Execute](../internal/tools/list_tree.go#L91)。因此查“谁创建了读取器”要看命令包，查“这次请求为何没有读取”要从预检和工具授权开始。见[分层架构](PROJECT_STRUCTURE.md#layers)、[包导入图](PROJECT_STRUCTURE.md#imports)和[一次查证的时序](PROJECT_STRUCTURE.md#sequence)。

**源码对照**　以模型请求根目录为例，Eino `2a53e467` 的 [NewAgent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/react.go#L353-L380) 根据模型是否请求工具选择工具节点或结束。eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 [ChatModel.Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L250-L259) 把消息和选项交给客户端，返回消息或转换后的错误。WeKnora `3d8a8142` 的 [executeLoop](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/engine.go#L732-L772) 检查预算和取消，再由单轮返回值控制循环。RepoPilot 已有手写循环，本次依照实际调用点分别标出单次生成、工具执行与整次交付。图的分层和内部名称是本项目的阅读约定。

<a name="d03-replay-boundary"></a>

#### 两次 list_tree 的最终答案正确，怎样再确认两条结果都发对了？

**[端到端离线回放已通过](#d03-ask-replay)**　同一条助手消息要求 `call_001` 查根目录、`call_002` 查 `compose`。第一份清单已经足以回答“存在路径「compose/」”。[checkCitations](../internal/runtime/native/citation.go#L19) 能按 `E1` 反查清单并核实路径，却看不到第二次模型请求中的 `tool_call_id`。即使两条结果的 ID 互换，正式证据表也可能完全正确。见[错配实验](#d03-replay-boundary-tests)。

**怎样观察**　从命令入口实际执行 [Runtime.Run](../internal/runtime/native/runtime.go#L72)、模型适配、注册表、授权、目录读取和缓存。沿用 [interceptAsk](../cmd/repopilot/ask_test.go#L52) 的做法，在 HTTP 传输层按预定请求返回脱敏响应，拒绝额外请求。收到第二次模型 POST 时先核对下表，再返回固定的候选答案。表中为异参组第二次 POST 的摘要。两次工具执行均成功，没有重试，目录只摘录相关条目。

| 下标 | 角色 | 第二次请求的预期内容 |
| --- | --- | --- |
| 0 | `system` | 按本轮预算生成。默认从 6 / 12 变为 5 / 10，模型次数含本次 |
| 1 | `user` | 查询根目录并列出 compose 所在路径 |
| 2 | `assistant` | 保留“我会核对目录清单。”和两个 `tool_calls`，依次为 `call_001 → list_tree(".")` 和 `call_002 → list_tree("compose")`，此处简写路径实参 |
| 3 | `tool` | `tool_call_id=call_001`，正文为 `OK`，`E1` 的目录是 `.`，列出 `compose/` |
| 4 | `tool` | `tool_call_id=call_002`，正文为 `OK`，`E2` 的目录是 `compose`，列出 `tool_node.go` 等文件 |

**断言依据**　第一次模拟响应给出原始 ID、名称和实参，GitHub 样例给出各目录预期可见项。原样比较 `function.arguments` 字符串，解开 [tool.content](../internal/runtime/native/tool_message.go#L15) 中的 JSON 对象后逐字段比较，并核对每个 ID 恰好出现一条结果。若从收到的结果反推期望值，错配也可能通过。两次查同一个目录可[共用 E1](architecture/v0.1/D03/diagrams/05-round.md#d03-t087)，仍然各自回填。

**源码对照**　Eino `2a53e467` 的 [ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241) 把同一项的输出和调用 ID 写入对应位置。eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 [Client.genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L707-L714) 把调用列表和结果 ID 映射到请求。WeKnora `3d8a8142` 的 [executeSingleToolCall](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L444-L455) 记录本项，再向客户端发出[带 ID 的结果事件](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L409-L422)。客户端事件与模型请求的接收方不同。RepoPilot 由 [runToolRound](../internal/runtime/native/tool_round.go#L88) 绑定结果，[toToolResultMessage](../internal/model/message.go#L114) 负责转换，故将两者共同产出的请求作为回放检查点。

**为什么还要查询两次相同目录？**　异参组能看到 `E1` 与 `E2` 的正文差异，但两个 ID 碰巧已经升序。若总按 ID 排序，此组也会通过。同参组先发 `call_002`，再发 `call_001`，即使共享根目录缓存和 E1，仍应原序返回两条结果，扣两次工具额度。如何选择检查点见 [ADR-042](DECISIONS.md#adr-042)。

**三种测试分别观察什么？**　Eino [TestWithMessageFuture_NestedGraph](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/option_test.go#L978-L1065) 让同一工具问候两位用户，通过消息迭代器核对一条助手请求、两条工具消息和最终正文。WeKnora [TestResumeFinishesInterruptedRoundAndContinues](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/resume_test.go#L32-L77) 核对恢复后模型收到的三个结果编号和顺序。仅作开发参考的 eino-ext [TestChatModelCallsAfterHistorySerialization](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/ark/v2/message_history_test.go#L81-L116) 以一条手工工具结果验证历史还原后的第二次 HTTP 请求。本次沿用逐项核对的思路，让真实目录工具产生两份结果，在 HTTP 请求里检查配对。没有接入图运行时、恢复或历史持久化。

<a name="d03-live-proof"></a>

#### 真实联调时，怎样证明模型发起了查询，应用也把结果交还给它？

**当前实现与证据边界**　查询根目录时，编号 `E1` 由[任务内证据表](../internal/runtime/native/evidence.go#L58)按首次登记顺序分配。一次成功答复中，`answered / complete` 与引用 E1 的 `compose/` 结论说明本次任务有能直接支持该路径的清单。单看 E1 甚至不能确认任务成功。[异常交付](../internal/runtime/native/delivery.go#L47)可能保留已完成轮次的定位，见[生成超时反例](#d03-live-proof-tests)。

**[真实验收已通过](#d03-live-results)**　同一次运行要能串起以下事实。像排查 Go 服务的下游 RPC 一样，业务层组装完请求后还可能遇到编码失败、发送失败或响应超时。

| 核对位置 | 本例需要确认的事实 |
| --- | --- |
| [模型回复与分支](../internal/runtime/native/loop.go#L62) | 真实服务在允许自主选择工具的请求后返回有效的 `list_tree` 调用，保存原 ID 供本次内存比对。工具声明或 `doctor` 的强制探测都不能证明这一点 |
| [实际执行](../internal/runtime/native/tool_round.go#L154)与[整轮写入](../internal/runtime/native/tool_round.go#L113) | 核实工具确实启动，最终返回本次授权下的根目录清单，含 `compose/`。按原 ID 构造消息，整轮成功写入后才能把证据视为可用于下一轮 |
| [模型请求与响应](../internal/model/generate.go#L24) | 对照实际编码的后续请求，核对原助手调用、每项唯一的同号结果及对应证据。另确认真实服务给出了可解析的后续响应。客户端只能验证可观察到的交互，不能证明模型内部如何使用信息 |
| [结论核验](../internal/runtime/native/citation.go#L19)与[交付](../internal/runtime/native/delivery.go#L63) | 核实结论引用本次已回填的证据，清单直接列出 `compose/`，证据定位包含指定仓库和完整锁定提交。真实模型可能多轮查证，不能写死两次生成或固定引用 E1 |

**源码对照**　Eino [WithMessageFuture](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/flow/agent/react/option.go#L151-L162) 用回调收集模型消息与带调用编号的结果。仅作开发参考的 eino-ext [Client.Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L792) 分开处理请求构造、服务调用、响应转换和错误。WeKnora [buildToolSpanInput](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L83-L113) 的敏感分支保留参数键和调用 ID，省去参数值。RepoPilot 在[测试观察点](PROJECT_STRUCTURE.md#live-checks)分阶段核验，用轮次和项序号代替原始调用 ID。没有新增生产回调接口或接入追踪服务。见 [ADR-043](DECISIONS.md#adr-043)。

<a name="d03-live-path"></a>

#### 根目录已经查到了目标，为什么这次任务仍然越权？

**[真实复测](#d03-live-results)定位到第二项的路径写法。** 同轮的第一项查询根目录并取得了清单。第二项用了尾随斜杠。一个非空字符串能通过 [JSON 参数检查](../internal/tools/list_tree_args.go#L19)，仍须通过[目录权限检查](../internal/tools/list_tree_access.go#L27)。尾随斜杠造成空路径段，[validTreePath](../internal/tools/list_tree_access.go#L95) 拒绝该写法，[Execute](../internal/tools/list_tree.go#L105) 在读取前返回 `FORBIDDEN`。不需要 GitHub 返回 403 就能出现此结果。

| 同一个目录在不同位置的写法 | 以 compose 为例 | 能说明什么 |
| --- | --- | --- |
| 授权项 | `compose/` | 允许查询该目录及后代，不能证明它存在 |
| 查位置的工具参数 | `{"path":"."}` | 读父目录，根清单直接列出 `compose/` 就能回答位置 |
| 查内容的工具参数 | `{"path":"compose"}` | 仅在需要了解目录内部时列出直接子项，不能照抄展示名的末尾斜杠 |
| 模型结论 | `存在路径「compose/」` | 目录保留标记，必须引用本次已回填的父目录证据 |

**为什么不保留第一项继续回答？** 两个调用已经由同一条助手消息发起。只送第一项会留下无结果的调用，越权项也不能像 `BAD_ARGS` 那样反馈给模型修正。按[状态更新时间表](#d03-state-timing)，两个 ID 已登记，两次执行均已扣减工具预算，第一项的网络读取已经发生。新消息和新证据仍在暂存区，[中途返回](../internal/runtime/native/tool_round.go#L68)使其一起丢弃。本例初始模型与工具预算为 6 / 12，终止时按代码推算为 5 / 10，任务历史仅有用户问题。没有第二次模型请求，交付结果隐藏证据。

**取舍**　按[提示词 v4](../internal/runtime/native/prompt.go#L73)引导模型按问题选择最少的查证步骤。位置问题通常只需一个父目录请求。明确要求列出多个目录时，仍可在同轮发起多项。用提示减少无用调用，由应用照常拒绝非法路径。若先用 `Clean` 修整模型实参，`a/../b` 等原始跳转也会被抹去。用[反例](../cmd/repopilot/ask_replay_test.go#L160)验证提示失效时仍会拒绝整轮。

<a name="d03-visible-root"></a>

#### 询问根目录有哪些文件和目录得到 forbidden，能推断根目录禁止列举吗？

**不能。** 同一提交上查询单项位置成功、询问根目录清单却返回 `failed/forbidden`、退出 5。[授权规则](../repos.lock#L7)允许用 `{"path":"."}` 列出根目录可见的直接子项。未授权条目由[过滤逻辑](../internal/tools/list_tree_access.go#L67)隐藏。可见的 `flow/` 是通往 `flow/agent/react/` 的入口，不代表允许任意读取它的所有后代。

**排查结果**　[根目录回放与真实 GitHub 查询](../internal/source/github/tree_acceptance_test.go#L109)分别通过，均核实 `README.md`、`adk/`、`components/`、`compose/`、`flow/`、`schema/` 六项，未调用模型。非法路径、第二项越权和异常交付的离线对照通过。原 CLI 摘要未记录实际调用或拒绝位置。[路径检查](../internal/tools/list_tree.go#L105)和[数据源拒绝](../internal/source/github/tree.go#L266)都可能触发相同结果，[交付层](../internal/runtime/native/delivery.go#L50)又会隐藏此前的定位。因此原运行的具体原因未知，不能从空证据推断从未读到根目录，也不能把早先的尾随斜杠反例当作本次实参。见 [D03-P31](#d03-p31)。

<a name="d03-principles"></a>

### 设计思想与原则

<a name="d03-p01"></a>

#### D03-P01 · 标识符建立关联，原始请求保留操作含义

**已在[自动循环](#d03-loop-tests)中验证**　承接 [D01-P06](#d01-p06) 和 [D02-P02](#d02-p02)。两次 `list_tree` 分别查 `.` 和 `schema`，仅凭 `call_001` 无法知道查了哪里。保留完整调用会占用上下文，但能逐项核对名称、参数、ID 和结果。若两次连参数也相同，仍需区分每次请求，缓存命中次数无法证明结果配对。

<a name="d03-p02"></a>

#### D03-P02 · 按完整的工具调用轮次管理历史

**方案约束**　只保留最近几条消息可能让历史从一条没有原请求的 `tool` 开始。WeKnora [isCutPointMessage](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/compaction/cutpoint.go#L21-L32) 明确排除在工具结果前切分。D03 保留本次任务的完整历史，代价是输入会增长。到 [D16](feishu/TECHNICAL_PLAN.md#L961) 再用缩小的上下文窗口检验压缩能否保留配对和可回查证据。提前引入模型摘要会增加调用及丢失细节的风险。

<a name="d03-p03"></a>

#### D03-P03 · 用下一轮需要的事实判断状态应保留多久

**已在包内采用**　延续 [D01-P03](#d01-p03)。一次 `ask` 的授权和预算上限固定，消息历史、已取得的证据和剩余额度随执行更新。若每轮都从初始两条消息开始，工具即使命中缓存，模型依然看不到上轮目录。若每轮重置剩余额度，上限就失效。把这些状态放在本次任务内，避免不同查询共享历史。本轮的 `reply`、`err` 可在分支处理后结束其临时用途，需要重发的助手消息已进入历史。已在[本地自动循环](#d03-loop-tests)中核对第二次请求的历史与剩余额度。

<a name="d03-p04"></a>

#### D03-P04 · 让分支名称只承诺这一步能证明的结果

**已实现并单测**　延续 [D01-P11](#d01-p11)。即使 `stop` 下的正文写了 `compose/`，单次模型响应也没有本次任务的证据表。`replyAnswerCandidate` 只表示值得校验，防止把模型停止生成当成任务通过。相应地，`replyToolCalls` 不授予执行权限。代价是调用方还需分别做校验。用[相同正文配不同结束原因](../internal/runtime/native/reply_test.go#L29)检查这一边界，再用后续闭环检查证据是否真实。

<a name="d03-p05"></a>

#### D03-P05 · 先检查整批才能确定的条件，再开始逐项执行

**校验与串行执行已验证**　单个 ID 非空是逐项条件，整轮不重复是集合条件。对[同轮两次目录请求](#d03-call-ids)，一次遍历、保存首个下标，就能在消耗网络额度前识别歧义，代价是临时表占用与调用数成正比的空间。这个检查只保证编号可区分。与 [D02-P21](#d02-p21) 对照，即使读取层共享一次加载，消息层也要保留两次调用。见[无效批次零执行](#d03-batch-tests)与[整轮消息检查](#d03-tool-round-tests)。

<a name="d03-p06"></a>

#### D03-P06 · 用标识符要关联的数据决定查重范围

**已采用并单测**　承接 [D03-P01](#d03-p01) 和 [D03-P03](#d03-p03)。用调用编号在一份完整历史里定位请求，就需要覆盖这份历史的查重范围。只查一轮会漏掉跨轮冲突，共享到进程级会误伤独立任务。若按轮次分组关联，则要连同轮次定位。另一个边界是用途，调用 ID 只能表明结果要回给谁，无法证明两个操作业务等价或某次 HTTP 请求被重试。见[两个同号案例](#d03-id-scope)和[跨轮测试](#d03-task-id-tests)。

**补充反例**　运行时的 [acceptBatch](../internal/runtime/native/call_ids.go#L53) 每轮只看新增调用，必须使用任务级集合。联调观察器在[每次请求](../cmd/repopilot/ask_live_test.go#L315)中都能看到从任务开始到现在的全部调用，每次应从空集合检查。若它也跨请求累计，格式修正重发的一条旧调用就会被错当成新调用。两者都要在任务内查重，输入是增量还是全量决定如何保存已见集合。见[同轮与跨轮反例](#d03-live-results)。

<a name="d03-p07"></a>

#### D03-P07 · 分别判断状态的生存时间和并发访问范围

**设计推演**　[编号作用域](#d03-p06)决定集合要保存多久。判断是否需要同步，还要追踪哪些 goroutine 持有同一份数据，以及读写之间有哪些先后保证。工具可以并行执行，查重表仍可由循环独占。若写入者变多，先划清必须一起完成的操作，再选择同步方式。见[同一实例的三种访问方式](#d03-map-access)。

**运行入口已离线验证**　区分“给数据命名”和“谁持有数据”。`RunID` 可以关联一次任务的输出，任务独有的可变对象才能保证余额、历史和证据独立。检查隔离时既要让两个请求交叠执行，也要让同一个实例连续处理它们。顺序执行没有竞态，仍可能误用前一次的状态。见[同号调用和余额反例](#d03-runtime-ownership)及[入口隔离测试](#d03-runtime-tests)。

**跨轮应用**　同一个任务的局部状态可以比单次 HTTP 请求存活得更久。对话也可以比一次任务存活得更久。按业务所需的时间保存状态，避免把对话绑定到某个 goroutine 或某条 TCP 连接。见[两轮生成的区别](#d03-round-connection)与[连接复用实验](#d03-connection-test)。

**先校验，后写入**　单 goroutine 独占解决了并发访问问题，仍需防止提前返回留下半批状态。把所有可能失败的 ID 检查放在第一处写入之前，无须维护回滚逻辑。见[拒绝后集合不变的反例](#d03-id-scope)。

<a name="d03-p08"></a>

#### D03-P08 · 把结果关联放在持有请求的一层，把协议映射留给适配器

**单条转换与整轮回填已验证**　沿用 [ADR-010](DECISIONS.md#adr-010) 和 [ADR-011](DECISIONS.md#adr-011)。同一工具可独立执行，也可由模型多次请求。让持有请求的调用方决定结果归属和必须保留的证据，换模型协议时就能复用这些判断。代价是需要分别验证[两次转换](#d03-tool-message)。[本地请求](#d03-tool-message-tests)已核对每条消息的正文和原始编号，[两次同名调用](#d03-tool-round-tests)进一步核对每个编号与结果的对应关系。单测 SDK 编码无法发现目录结果互换或只剩摘要。

**用独立预期验证外发范围**　[测试](../internal/runtime/native/tool_message_test.go#L66)刻意在内部证据中填入 URL、Blob 和排名，再把正文解码成独立的键值集合逐项比较。若用生产结构体解码后只检查目录名，多余字段可能被忽略。独立预期需要随协议更新，能阻止新增内部字段意外改变模型输入。见 [ADR-023](DECISIONS.md#adr-023)。

<a name="d03-p09"></a>

#### D03-P09 · 分别判断请求、缓存对象和证据何时可以复用

**已采用并离线验证**　沿用 [D03-P06](#d03-p06) 和 [ADR-019](DECISIONS.md#adr-019)。两次 RPC 可以共用一次读取，但每次请求仍有自己的响应。要合并证据，还需确认版本、可见内容和完整性相同。否则旧缓存中的更多子项可能出现在更窄授权的回答里，或把截断清单当成完整清单。代价是保留可见文本并比较，当前工具预算下采用顺序查找。见[双调用和收窄授权回放](#d03-evidence-tests)与 [ADR-024](DECISIONS.md#adr-024)。

<a name="d03-p10"></a>

#### D03-P10 · 在拿到可靠信息时尽早检查，在访问资源前守住权限边界

**已采用并离线验证**　延续 [D02-P19](#d02-p19) 和 [D03-P05](#d03-p05)。一批 RPC 的调用总数、编号和开放名称可以一起检查。具体路径依赖工具参数，路径类型又依赖父树，远端策略还可能变化。预检通过只说明可以尝试执行。把所有检查集中在入口既会重复业务规则，也无法替代下游的真实拒绝。按层计数 `Lookup`、`Execute`、`ReadDir` 和 HTTP 请求，才能区分哪一步阻止了访问。见[三组对照](#d03-batch-tests)与 [ADR-025](DECISIONS.md#adr-025)。

<a name="d03-p11"></a>

#### D03-P11 · 按状态所代表的事实决定更新时机

**已采用并离线验证**　承接 [D03-P03](#d03-p03)、[D03-P06](#d03-p06) 与 [D03-P09](#d03-p09)。先问每个字段能证明什么，再决定何时写入。整轮接纳时登记 ID，每次启动时扣额度，整轮能交付时一起写入消息和证据。三项都已接纳，第二项越权就停止，可能同时出现三个新 ID、两次消耗、零条新增历史和零条新增证据。代价是临时副本，以及终止时本轮成功结果不能直接用于回答。见[四类状态的时机与反例](#d03-state-timing)、[专项测试](#d03-tool-round-tests)和 [ADR-026](DECISIONS.md#adr-026)。

<a name="d03-p12"></a>

#### D03-P12 · 先确定预算的计量单位，再为交付保留必要的调用

**已采用并离线验证**　一次工具执行能产生材料，一次后续生成才能让模型依据这些材料回答。若用尽六次模型请求才开始最后一次查证，即便还剩工具额度，也无法再让模型读到结果。[ADR-027](DECISIONS.md#adr-027) 在模型请求总额内预留收尾机会。若回放发现经常因此缺少关键证据，应比较提前调整查证顺序和调整总预算的效果，同时核对回答依据、缺口和实际请求次数。见[参考实现与取舍](#d03-model-budget)。

<a name="d03-p13"></a>

#### D03-P13 · 按收到反馈后的行动次数限制修正

**已实现并离线验证**　沿用 [D03-P11](#d03-p11)。同批两个参数错误分别消耗两次工具额度，却只给模型一次看到反馈后重新行动的机会。先完整交付错误，再在后续首个工具调用启动时扣减。协议缺少前后请求的关联信息时，采用明确的范围与可观察的事件，避免依据自由文本猜测意图。范围越大，越容易限制无关的后续操作。见 [ADR-028](DECISIONS.md#adr-028) 与[双错误回放](#d03-correction-tests)。

<a name="d03-p14"></a>

#### D03-P14 · 先给已接纳的请求保留一次执行机会，再用剩余额度重试

**已实现并离线验证**　沿用 [D03-P11](#d03-p11) 和 [D03-P12](#d03-p12)。一批有两个请求，预算为 2。首项超时后若只看余额大于零就重试，第二项会在已接纳后无额度启动。按 ID 统计请求，按每次实际尝试扣费，按最终结果回填。串行等待会延后下一项，保留额度也不能阻止父任务到期。只读工具可以沿用原参数重试，具有写入副作用的操作须另查幂等性。见[两种预算的对照](#d03-tool-retry-tests)和 [ADR-029](DECISIONS.md#adr-029)。

<a name="d03-p15"></a>

#### D03-P15 · 识别错误时保留决策所需的信息，生成消息时只交付任务需要的结果

**已实现并离线验证**　承接 [D03-P08](#d03-p08) 与 [D03-P14](#d03-p14)。数据源能读懂响应头，循环掌握剩余次数和时间，模型需要的是最终证据或缺口。若工具过早把 429 合并为普通不可用，调度器就只能猜测。若上送完整 HTTP 响应，模型会看到无关甚至敏感的内容。用分类错误和时长跨层传递，最后再按五字段约定回填。代价是新增内部字段与转换测试。见[两组本机实验](#d03-rate-limit-tests)和 [ADR-030](DECISIONS.md#adr-030)。

<a name="d03-p16"></a>

#### D03-P16 · 按状态的共享范围选同步方式，按需要回答的问题选时间表示

**已采用并离线验证**　延续 [D03-P07](#d03-p07) 与 [D03-P11](#d03-p11)。工具报告收到响应时要等多久，读取器记录何时可以再次请求，任务上下文限制总共还能执行多久。相对时长适合传递，跨请求共享绝对期限可以避免反复从头等待。共享读写的比较与更新需要同步，测试时间换算时可将接收时刻显式传入。这个设计只协调当前读取器，跨实例仍需按真实配额范围重评。见[时间值与锁的反例](#d03-rate-limit-detail)。

<a name="d03-p17"></a>

#### D03-P17 · 把已经发生的事实与本次生效的指令分开保存

**已实现并离线验证**　延续 [D03-P11](#d03-p11) 和 [D03-P12](#d03-p12)。上轮使用哪个调用 ID、返回哪份证据，需要在下一轮原样保留。还能否调用工具，要按此刻的余额和修正状态重新判断。把旧指令追加进历史会同时留下两套预算，直接改写共享切片又会让旧请求失真。为每次请求另建切片，付出一次顶层复制的代价。若引入可变消息对象，还要核对嵌套数据的所有权。见[同一任务的两次请求](#d03-prompt)和[保留旧请求的测试](../internal/runtime/native/prompt_test.go#L62)。

<a name="d03-p18"></a>

#### D03-P18 · 分别验证结构、引用和论据

**已验证结构、编号及正向路径事实**　延续 [D03-P04](#d03-p04)。像 Go 服务接收订单请求一样，JSON 能解码、商品 ID 能查到、商品符合当前订单的业务条件，是三个独立判断。对目录问答，`E1` 可查仍不能推出 DAG 调度。先判断失败在哪一步，再决定修正格式、拒绝错误引用或说明证据缺口。能直接比对的路径事实可由程序核对。自由文本包含多个判断时，关键词匹配不能代替逐项查证。见[候选答案推演](#d03-answer-check)与[方案反例](feishu/TECHNICAL_PLAN.md#L766)。

<a name="d03-p19"></a>

#### D03-P19 · 用输入结构限定外部调用方可以填写的字段

**已采用并离线验证**　沿用 [D03-P08](#d03-p08) 的字段选择原则。工具结果发给模型时只选取允许外发的内容，接收候选时只解码允许模型填写的内容。两边的数据流方向不同，都需要明确字段归属。若允许模型自己传入证据表和成功状态，就有可能让它同时给出断言、依据与核验结果。额外维护一个输入结构的成本，换来新增应用输出字段时输入范围保持不变。见[模型自行提供证据的反例](../internal/runtime/native/answer_test.go#L136)。

<a name="d03-p20"></a>

#### D03-P20 · 只允许引用生成这份回答时可见的证据

**已采用并离线验证**　[新任务入口](../internal/runtime/native/prompt.go#L33)拒绝预置的旧表，[整轮写入](#d03-state-timing)保证正式表和工具历史一起更新，[每次请求](../internal/runtime/native/prompt.go#L67)再携带完整历史。因此收到候选时，循环可以用本任务的正式表[反查工具提供过的编号](#d03-citations)。刚登记完就取消，下一次请求可能尚未发出，自然也没有基于该结果的新候选。程序能核对请求中提供了哪些材料，无法据此证明模型实际采用了它们。

**重评条件**　以后若压缩历史、按轮筛选或从存档恢复，表中可能保有 `E1` 而请求已省略目录清单。届时按各次实际请求记录可引用集合，测试“表中有、请求中无”的反例，避免把缓存和历史来源当成本次依据。D03 目前不额外维护第二套集合。WeKnora 的 [sourceRegistry](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L36-L47) 区分可定位与可引用的来源，[registerChunk](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/modelcontext/sources.go#L86-L101) 只在取得证据时标记可引用。这一做法可供参考，单条结论的去重策略仍需本项目自行选择。

<a name="d03-p21"></a>

#### D03-P21 · 核验结论时明确对象、范围和判断条件

**已采用并离线验证**　沿用 [D02-P17](#d02-p17) 和 [D03-P18](#d03-p18)。确认存在需要找到同一版本、同一父目录下的准确条目。确认缺失还要保证目标在授权范围内且清单完整。“根目录有 `compose/`”与“根目录没有 `compose/`”都含相同路径，关键词命中无法识别判断方向。应用只能为实际验证过的事实背书。见[路径核验实现](#d03-tree-fact)、[对照测试](#d03-tree-fact-tests)与[目录四问](#d03-tree-support-exercise)。

**补充验证**　[同一份根目录清单](#d03-relevance)能证明多个目录存在。检查“所说的路径是否有依据”和“是否回答了所问路径”需要不同输入。前者逐条比对证据，后者还需知道问题目标。对固定验收题，单独断言目标路径和引用即可。这个断言不能泛化为任意问题的相关性或完整性保证。

<a name="d03-p22"></a>

#### D03-P22 · 按错误发生的位置选择反馈方式，按实际调用扣减预算

**已采用并离线验证**　工具对实参返回 `BAD_ARGS` 时有待配对的调用，反馈随该条 `tool` 返回。最终正文不符合 JSON 约定时，应用在解析阶段发现错误，没有新的工具请求。应用把要求放入本次系统指令，避免虚构执行记录。参数修正与格式修正各有触发条件，所有 `Generate` 都消耗同一份请求额度。即使尚未修正格式，合法 JSON 中的未知 `E9` 也应走引用核验。见[消息角色与重写](#d03-format-role)、[状态更新时间](#d03-state-timing)。

<a name="d03-p23"></a>

#### D03-P23 · 先判断任务为什么停止，再判断已有材料能支持哪些结论

**已采用并离线验证**　一次目录读取成功能证明工具取得了材料。第三次模型请求失败时，应用尚未核验任何回答。只按证据数量判断会误报部分成功，只按空结论判断会把依赖故障误报为正常缺证。设计返回值时分别保存可交付内容、停止原因与可分类错误。调用方必须明确失败时哪些字段仍有意义。若工具把不可用转换为可回填的结果，仅看 `Generate` 的错误仍会漏掉故障。可在完整轮次发布时同步记录有没有成功查证，避免从模型措辞推测服务状态。见[第三次生成失败](#d03-delivery)、[恢复对照](#d03-delivery-tests)和[终止优先级](feishu/TECHNICAL_PLAN.md#L684)。

<a name="d03-p24"></a>

#### D03-P24 · 用请求选择授权记录，由可信记录提供权限上限

**已从命令入口离线验证**　单独看格式和字段是否存在，无法阻止把一个仓库的名字和另一个仓库的提交拼在一起。校验时要保留仓库、提交和允许路径的对应关系。拒绝重复选择，复制可变的路径切片，防止同一请求的后续处理改写原授权。见[错配和切片隔离用例](#d03-ask-input-tests)。复用读取器时，同一棵树可以支持多次查询，每次展示哪些子项仍由本次任务决定。直接缓存某个任务过滤后的答案会丢失权限语境。代价是每次都要筛选。若未来服务引入多租户，先确定共享的凭据和授权边界，再验证隔离与并发。见[入口四问](#d03-ask-scope-exercise)、[生命周期与并发](#d03-p07)和[缓存授权测试](#d03-ask-scope-tests)。

<a name="d03-p25"></a>

#### D03-P25 · 区分依赖装配、主动探测与业务请求

**已从命令入口离线验证**　创建客户端只检查本地配置。探测会产生独立的外部请求，且成功也无法保证下一次调用可用。让主动诊断单独运行，业务按自身截止时间和预算处理真实失败。代价是配置正确但服务不可达时，首个业务请求才发现故障。若常驻服务将来需要在接流量前检查可用性，再评估独立的启动探测、超时和用量统计。验证时同时检查对外调用次数与结果，避免探测流量藏在任务预算之外。见[装配实测](#d03-assembly-tests)和[探测测试](../cmd/repopilot/doctor_test.go#L126)。

<a name="d03-p26"></a>

#### D03-P26 · 分别约定业务结果、诊断和进程退出

**公开字段、诊断与退出码已离线验证**　从调用者的用途决定保留哪些信息。解析结果的程序需要稳定字段，排障者需要运行编号和脱敏诊断，Shell 需要可直接判断的退出码。若把三者都简化成 `err != nil`，会同时丢失失败任务的有效定位和正常返回时的部分成功信号。明确列出外发字段会增加映射与测试成本，换来内部字段演进时对外格式可控。后续新增证据类型时重新检查最小定位字段，并测试现场原文与内部排名不会被带出。见[命令输出问答](#d03-cli-output)。

<a name="d03-p27"></a>

#### D03-P27 · 测试对外字段时也要能发现多发的内容

**已验证**　只把 JSON 解回预期结构体，默认解码会忽略未知字段。多发 `evidence[].text` 时，逐个核对预期字段仍可能全部通过。[输出测试](../cmd/repopilot/ask_output_test.go#L96)把实际结果和独立样例都解成通用 JSON 值，比较全部键、值和数组顺序。对象键顺序可变，新增字段则必须更新样例。这种约束适用于明确限制外发内容的协议。对承诺允许扩展的接口，应按允许变化的范围断言。见[三项反例实验](#d03-ask-json-tests)。

<a name="d03-p28"></a>

#### D03-P28 · 决定能否重试前，先判断对方可能已经收到了什么

**已采用并实测**　同一次目录查询的[只读超时重试](#d03-p14)有预算和次数上限。向管道写一份 JSON 则可能已经交付半份，重新写会把前半段和第二份拼在一起，重新调用模型还会增加请求并生成不同的运行编号。当前保留故障提示，不自动重发。若将来接收方提供确认位置或可按幂等键去重，再按具体协议验证从断点恢复的行为。见[写入测试](#d03-ask-cli-tests)。

<a name="d03-p29"></a>

#### D03-P29 · 读包依赖看导入，读执行路径找装配点

**已采用**　若把“能调用”都画成直接导入，就会误以为 `native` 绑定了 GitHub。[包导入图](PROJECT_STRUCTURE.md#imports)按生产导入画边，[时序图](PROJECT_STRUCTURE.md#sequence)按一次实际调用的消息顺序画边。读到接口或函数参数时，先查谁提供实现，再沿一次请求验证。代价是改装配时要同时复核两张图。仅改实现内部步骤时，检查附近的方法注释即可。依据见[设计问答](#d03-readability)和[专项验证](#d03-readability-tests)。

<a name="d03-p30"></a>

#### D03-P30 · 在还能区分两次调用的位置检查配对

**[双调用回放已验证](#d03-ask-replay)**　延续 [D03-P01](#d03-p01)。最终回答可以只引用根目录，无法据此判断子目录结果交给了哪次调用。像核对批量 RPC 的响应一样，在接收方入口同时检查请求编号和业务内容。只比较编号集合会漏掉互换，只比较回答会漏掉未引用的结果。让请求顺序有意区别于编号顺序，还能暴露误排序。逐项检查需要维护独立样例，优先覆盖会丢失关联信息的边界。见[回放设计](#d03-replay-boundary)和[错配实验](#d03-replay-boundary-tests)。

<a name="d03-p31"></a>

#### D03-P31 · 核验需要原值，记录只保留判断所需的信息

**[联调与反例均已验证](#d03-live-results)**　沿用 [D03-P30](#d03-p30) 的逐项核对。原始调用 ID、实参、证据编号和结果正文在内存中比对。测试输出按运行编号、轮次和项序号定位，另给固定工具名、路径类别、结果码、次数和核验结果。第二次联调记录了“第 1 轮第 2 项、尾随斜杠、FORBIDDEN”，据此定位了仅凭计数无法确认的拒绝原因。只记总数会丢失关联，直接打印整份请求再删字段容易遗漏新增内容。最小记录无法还原上游原文，排查时可用[固定样本](#d03-ask-replay)复现，并用敏感标记检查成功与失败输出。见[真实闭环验收讨论](#d03-live-proof)。

<a name="d03-p32"></a>

#### D03-P32 · 传给下一个接口前，先分清标记和参数

**[实际故障与离线反例](#d03-live-path)**　`compose/` 末尾的斜杠在授权清单中表示目录前缀，在目录结果里区分文件与目录。在工具的路径实参中它却会引入一个空段。编写工具说明时，应同时给出如何识别结果和如何发起下次请求。应用仍按原始输入校验，代价是模型写法出错会使本轮终止。如果要接受更多写法，须先明确允许的语法，再核对绝对路径、跳转、空段和越权测试。不能用无条件清理路径来掩盖错误。

<a name="d03-tests"></a>

### 验收证据

**开工基线**　`lark-cli` 回读技术方案修订 154、手册修订 29，D03 依赖与验收同本地一致。合并后的 `main` 运行 `GOPROXY=off RP_LIVE=0 GOFLAGS='-mod=readonly -count=1' make verify`，五个包通过。`make doctor` 缺三项 Chat 配置，仅做离线检查。

**前置能力复测**　新分支执行以下命令，6 项模型转换测试和 1 项 GitHub 脱敏回放通过，真实 GitHub 用例按开关跳过。回放得到锁定提交下 6 个可见项，含 `compose/`，未截断。[历史转换测试](../internal/model/message_test.go#L15)的消息由测试预先构造，[目录回放](../internal/source/github/tree_acceptance_test.go#L31)直接执行工具。两者均未验证 D03 的自动回填，未请求真实模型。

```sh
GOPROXY=off RP_LIVE=0 go test -count=1 -v -mod=readonly \
  -run '^(TestToMessages|TestFromResponseText|TestFromResponseTextWithoutCalls|TestFromResponseToolCalls|TestFromResponseConflictingFinishReason|TestFromResponseInvalidSecondCall|TestListTreeLive|TestListTreeReplay)$' \
  ./internal/model ./internal/source/github
```

**响应分支复测**　运行 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -v -run '^(TestGenerateFailures|TestFromResponseText|TestFromResponseTextWithoutCalls|TestFromResponseToolCalls|TestFromResponseConflictingFinishReason|TestToMessages)$' ./internal/model`，6 项通过。[请求失败](../internal/model/generate_test.go#L172)返回错误和零值，[截断正文](../internal/model/response_test.go#L25)保留结束原因，[调用前的说明](../internal/model/response_test.go#L73)与调用列表同时保留。仅验证 D01 已有行为，未测试原生循环。

<a name="d03-reply-tests"></a>

**单轮响应分类 · 起点 `ad8b1a3`**　新增 [reply.go](../internal/runtime/native/reply.go#L40) 和 [reply_test.go](../internal/runtime/native/reply_test.go#L12)，保留已有的 D03 开工记录。先写测试时包内类型尚未定义，预期编译失败。实现后首批 18 个子用例通过。复查发现只让错误和普通正文同时出现，检不出先接受工具请求再检查错误的实现。补充[取消但带有调用](../internal/runtime/native/reply_test.go#L76)，同时断言拒绝分支和原错误链。

**故障注入**　用临时 `go test -overlay` 分别模拟见正文即返回候选、截断当成正常答案、丢弃请求错误链、在检查生成错误前接受工具调用。四种改动分别被“调用前有说明”“截断”“超时但带有正文”“取消但带有调用”检出，最后一种只有新增用例失败。临时覆盖已清理。

**复测边界**　设置 `GOPROXY=off RP_LIVE=0`，运行 `go test -mod=readonly -count=1 -v -cover ./internal/runtime/native`，19 个子用例通过，当前包语句覆盖率 100%。D01 响应相关 6 项复测、`go vet -mod=readonly ./...`、`go test -mod=readonly -race -count=1 ./...` 和 `make verify` 通过。测试直接给出消息与错误，未演练在途取消。D02 根目录回放仍属前置测试，真实 GitHub 用例跳过。未接入工具或命令，D03 闭环回放及真实联调均未执行。

<a name="d03-call-id-tests"></a>

**同轮 ID 校验 · 开工基线 `ad8b1a3`，提交 `917495e`**　新增 [call_ids.go](../internal/runtime/native/call_ids.go#L25) 和 [10 个表驱动用例](../internal/runtime/native/call_ids_test.go#L19)。先写测试时包内函数和两个错误尚未定义，预期编译失败。补齐实现后通过。测试独立复制实参，核对原顺序和内容，同时检查错误类别、冲突下标及脱敏。用临时 `go test -overlay` 模拟仅查相邻项、漏掉首项下标 0、按名称和参数查重、原地改写 ID、错误回显 ID，五种错误均被检出。

**本地模拟**　用临时 `TestLocalIDBoundary` 和 `httptest` 构造含两个调用的 HTTP 200 响应，依次调用 D01 的 [Generate](../internal/model/generate.go#L24)、单轮分类和 ID 校验。第二项缺 ID 或仅含空白时，D01 返回消息零值和带下标的转换错误，分类保留该错误。第二项与首项同 ID、不同路径时，转换和分类均通过，ID 校验报告下标 0 与 1。相同路径不同 ID 时保留两项。四组均通过，临时文件已清理。未发起外部请求，未验证工具调用次数、跨轮查重或自动回填。

**离线复测**　设置 `GOPROXY=off RP_LIVE=0`，运行 `go test -mod=readonly -count=1 -v -cover ./internal/runtime/native`，原生包 29 个子用例通过，语句覆盖率 100%。核心消息、D01 调用转换及 D02 根目录回放共 7 项通过。`go vet -mod=readonly ./...`、`go test -mod=readonly -count=1 -race ./...` 和 `make verify` 通过。D03 脱敏闭环回放、真实模型联调与独立讲解仍未验收。

**并发访问对照 · `917495e`**　运行 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -count=10 -run '^(TestRegistryConcurrentReaders|TestTreeCacheConcurrent)$' ./internal/tools ./internal/source/github`。[8 个注册表并发读者](../internal/tools/registry_test.go#L150)和[12 个并发目录查询](../internal/source/github/tree_cache_test.go#L141)均通过 10 轮，后者每轮合计两次本地 GET。仅复测 D02 已有路径，未验证任务级 `seenIDs`。

<a name="d03-connection-test"></a>

**连接与历史对照 · `917495e`**　通过临时 `go test -race -overlay` 运行 `TestD03ConnectionAndHistory`。复用 D01 客户端，每组向本地 `httptest` 服务连续发送两次 HTTP/1.1 请求。首轮发送系统要求和问题，模拟助手请求 `call_001`。用 `httptrace.GotConnInfo.Reused` 观察连接，服务端核对第二次请求的角色、编号和模拟目录结果。

| 第一轮后操作 | 第二次复用连接 | 第二次消息数 | 收到配对的调用和结果 |
| --- | --- | --- | --- |
| 追加助手请求和工具结果 | 是 | 4 | 是 |
| 服务端关闭连接，仍追加两条消息 | 否 | 4 | 是 |
| 保持连接，仅重发前两条消息 | 是 | 2 | 否 |

三组均符合预期。临时测试已清理。只验证 HTTP 传输与请求内容，未执行真实工具、调用真实模型或验收 D03 循环。

<a name="d03-task-id-tests"></a>

**任务级 ID 校验 · 起点 `917495e`**　保留工作区已有的并发访问与连接复用记录。先写测试，预期因类型和错误未定义而编译失败。实现 [taskCallIDs.acceptBatch](../internal/runtime/native/call_ids.go#L53) 后，[多轮校验](../internal/runtime/native/call_ids_test.go#L72)验证相隔多轮、同名同参、不同路径和错误优先级。已登记三个编号后提交一新一旧两个编号，错误指出下标 1，历史与失败前的独立副本相同，首项新编号仍可单独接纳。[两个独立任务](../internal/runtime/native/call_ids_test.go#L143)并发运行，都能首次接纳同号请求，随后分别拒绝本任务内重复。

**反例与修复**　用临时 `go test -overlay` 让历史表查找与登记都错误地去掉首尾空白，最初的跨轮用例仍然通过。原因是全部使用无空白编号。同轮检查的精确比较测试没有覆盖历史表。补入[原始编号测试](../internal/runtime/native/call_ids_test.go#L119)，连续传入 `" a "`、`"a"`、`" a "`，只在第三次拒绝，并确认输入未改写。复测检出了错误去空白、边查边写、只保留最近一轮、回显原始编号和跨任务共用集合五种变体。临时覆盖已清理。

**验证边界**　设置 `GOPROXY=off RP_LIVE=0`。`go test -mod=readonly -count=1 -v -cover ./internal/runtime/native` 的 7 个测试函数、37 个子用例通过，当前包语句覆盖率 100%。`go test -mod=readonly -race -count=30 -shuffle=on -run '^TestTaskCallIDs' ./internal/runtime/native`、全量离线竞态检查和 `go vet` 均通过。没有并发写同一张表。尚未在实际循环中验证任务状态的创建与释放、工具执行次数或消息回填。未请求真实模型。

**回填前的契约复测**　在相同离线环境下运行 `go test -mod=readonly -count=1 -v -run '^(TestToToolResultMessage|TestToToolResultMessageInvalid|TestListTreeReplay|TestListTreeRejectsBeforeRead|TestListTreeFiltersBeforeLimit|TestListTreeIncompleteAndEmpty|TestListTreeCancellation)$' ./internal/model ./internal/tools ./internal/source/github`。7 项通过。[适配器测试](../internal/model/message_test.go#L236)使用手写正文。[工具测试](../internal/tools/list_tree_test.go#L41)验证非法参数和越权均未读取目录。根目录回放核对了 6 个可见项和锁定提交。尚未验证 D03 从工具返回值自动生成消息。

<a name="d03-tool-message-tests"></a>

**单条工具消息 · 起点 `06396e0`**　用本地 `lark-cli` 复核技术方案修订 154 和手册修订 29。先写测试，因函数和错误未定义而编译失败。实现后运行 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -v -run '^TestBuildToolMessage' ./internal/runtime/native`。[工具直调](../internal/runtime/native/tool_message_test.go#L20)、[字段筛选](../internal/runtime/native/tool_message_test.go#L66)、[无证据状态](../internal/runtime/native/tool_message_test.go#L93)和[拒绝分支](../internal/runtime/native/tool_message_test.go#L112)通过。后一项证据缺号时返回消息零值，编码失败时不回显原文。

**本地 HTTP 核对**　用临时 `go test -race -overlay` 运行 `TestD03ToolMessageWire`。两组独立测试均手工提供系统要求、问题和助手调用，实际执行 `list_tree`，用新函数生成第四条消息，调用 D01 的 `Generate`。本地 `httptest` 服务各收到一次 POST，原请求的名称、参数和 ID 保留，`tool_call_id` 与原 ID 相同，`content` 一次解码得到对象。

| 请求 | 模拟目录读取次数 | HTTP 请求中的工具结果 |
| --- | --- | --- |
| `call_001`，`{"path":"."}` | 1 | `OK`，测试赋值的 `E7` 指向锁定提交下的根目录，只有 `compose/` 和 `schema/` 两个获准目录 |
| `call_002`，`{}` | 0 | `BAD_ARGS`，保留字段提示和 `retryable=true`，`evidence=[]` |

**反例与复测边界**　临时覆盖分别模拟改写调用 ID、用调用 ID 代替证据 ID、只发摘要、丢弃截断标记、复用首项证据号、多发 URL、重复编码、接纳空白证据号、在错误中回显未知状态。九种变体均被检出，临时文件已清理。原生包 11 个测试函数、53 个子用例通过，语句覆盖率 100%。全量离线竞态检查、`go vet` 与 `make verify` 通过。D02 根目录脱敏回放通过，真实 GitHub 测试按开关跳过。本地 HTTP 核对没有运行真实模型、自动维护历史或验收 D03 的同轮双调用回放。

<a name="d03-field-comments"></a>

**结构体字段注释复查 · `b345d38`**　用 Go 语法树扫描 `cmd` 与 `internal` 下 55 个 Go 文件，包括测试表、嵌入字段和匿名响应对象。122 个非空结构体的 362 个字段均有中文说明。补充了 [ToolChoice](../internal/core/model.go#L32)、[消息角色](../internal/core/message.go#L60)、[工具状态](../internal/core/tool_execution.go#L25)和 [Git 对象类型与模式](../internal/source/github/tree.go#L147)等取值。去掉注释和位置、展开合写字段后比对修改前后的语法树，字段顺序、类型、标签及执行逻辑一致。核对更新了 97 个本地源码链接，其中 3 个原先指向空行的 doctor 测试链接改指对应函数。全量离线竞态检查、`go vet` 和 `make verify` 通过。

<a name="d03-evidence-tests"></a>

**目录证据登记 · 起点 `b345d38`**　先编写同轮双调用测试，初次编译提示 `taskEvidence` 未定义和后续测试所需的导入尚未使用。补齐实现与其余测试后，运行 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -v -cover ./internal/runtime/native`。原生包 15 个测试函数、60 个子用例通过，语句覆盖率 100%。[双调用](../internal/runtime/native/evidence_test.go#L21)、[证据判等](../internal/runtime/native/evidence_test.go#L83)、[任务隔离](../internal/runtime/native/evidence_test.go#L118)与[失败不占号](../internal/runtime/native/evidence_test.go#L142)分别核对消息和反查结果。新增结构体字段也纳入扫描，共 57 个 Go 文件、125 个非空结构体、369 个字段，全部有中文注释。

**缓存和授权反例**　临时 `go test -overlay` 以 `-race -count=10 -run '^TestD03TaskEvidenceReplay$'` 运行，通过 10 轮。测试构造助手消息，在本地依次调用分类、ID 校验、注册表、工具、生产目录读取器、证据登记和反查。仅替换 GitHub 服务地址，回放 D02 的[提交](../testdata/github/eino_commit.json)和[根树](../testdata/github/eino_root_tree.json)样本，核对匿名 GET 路径和顺序。

| 同一读取器下的操作 | 工具执行 | 新增本地 GET | 结果 |
| --- | --- | --- | --- |
| 任务 A，按锁清单连续查询两次根目录 | 2 次 | 2 次，提交与根树各一次 | `call_001` 和 `call_002` 各有一条 `tool` 消息。均为 A 的 `E1`，含 6 个可见项，无 `E2` |
| 任务 B，只允许 `compose/`，再查根目录 | 1 次 | 0 次 | B 的 `E1` 只有 `compose/`，A 的 `E1` 仍保留 6 项 |

**回归与边界**　临时覆盖模拟错配调用 ID、忽略可见文本、忽略截断、复用错误编号、接受工具预填编号、原地改写输入、校验前登记、宽松接受 `E01`、反查总返回首项。九种错误实现均被检出。临时覆盖已清理。`go test -mod=readonly -race -count=1 ./...`、`go vet -mod=readonly ./...` 与 `GOFLAGS='-mod=readonly -count=1' make verify` 离线通过。此处由测试串行驱动，只验证单条消息与登记的一致性，未验证整轮失败时的历史、模型答案解析或 `ask`。未请求真实 GitHub 或模型，D03 端到端脱敏回放与真实联调仍须分别验收。

<a name="d03-batch-tests"></a>

**预检与权限边界 · 起点 `6a2d332`**　`lark-cli` 核对技术方案修订 154 与手册修订 29，整轮超预算不启动、越权终止的约定与本地一致。先写测试，初次编译因 `taskTools` 等尚未定义而失败。补齐 [prepareBatch](../internal/runtime/native/tool_batch.go#L41) 后，[拒绝整批](../internal/runtime/native/tool_batch_test.go#L42)、[取消与截止](../internal/runtime/native/tool_batch_test.go#L118)、[缺少实现与空候选](../internal/runtime/native/tool_batch_test.go#L161)、[按请求顺序绑定](../internal/runtime/native/tool_batch_test.go#L184)通过。预检查表成功也不会执行工具。若第二项在预检时失败，第一项的新 ID 不会进入任务集合。预检已通过后发生的执行错误不撤销已接纳的 ID。

**同轮两次查询的离线实验**　临时 `go test -overlay` 使用 `-race -count=10 -run '^TestD03BatchScopeReplay$'`。测试装配真实注册表、工具与读取器，向本地 HTTP 服务回放 D02 的提交和根树样本，子树错误由测试构造。三组各跑 10 轮，均从冷缓存开始。本次只允许 `compose/`。预检均查表两次、登记两个 ID、剩余工具额度仍为 2，尚未执行或读目录。随后测试手动串行执行。第一项查 `.`，取得提交和根树，生成的 `E1` 仅含 `compose/`。表内计数为两项合计。

| 第二项 | Execute / ReadDir / GET | 第二项结果与单条消息转换 |
| --- | --- | --- |
| 查 `schema`，超出本次授权 | 2 / 1 / 2 | 读取前返回 `FORBIDDEN`，拒绝转换 |
| 查 `compose`，子树返回普通 403 | 2 / 2 / 3 | 读取器返回 `fs.ErrPermission`，工具转为 `FORBIDDEN`，拒绝转换 |
| 同一 403 带 `X-RateLimit-Remaining: 0` | 2 / 2 / 3 | 读取器识别限流，工具转为 `UNAVAILABLE`，可回填空证据数组 |

**发现与边界**　三组第二项的 Go 错误均为 `nil`，`Retryable=false`。单条转换没有改写 `E1`，未产生 `E2`。当时 D02 读取器能识别限流，目录工具把它并入不可用，循环无法恢复限流原因和等待时间。后来由 [getJSON](../internal/source/github/tree.go#L263) 和 [treeReadFailure](../internal/tools/list_tree.go#L166) 保留分类与等待时长，见[限流专项](#d03-rate-limit-tests)。上述实验未运行实际循环，未验收逐项扣减、历史提交、终止状态或模型请求。

**回归**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -cover ./internal/runtime/native` 覆盖 19 个测试函数、73 个子用例，语句覆盖率 100%。预检及 D02 权限、祖先路径与 HTTP 失败专项通过 10 轮竞态检查。另用临时覆盖模拟拒绝刚好够用的预算、丢旧 ID、浅复制 ID 表、忽略候选、忽略取消、实参共享、返回半批、错序、提前扣减与提前执行，10 种变体全部检出。临时文件已清理。六个包离线 `go test -race`、`go vet`、`make verify` 通过。未请求真实模型或 GitHub。

<a name="d03-tool-round-tests"></a>

**串行执行和整轮写入 · 起点 `cbd3fe7`**　复核飞书技术方案修订 154、手册 29。先写目录工具测试，初次编译因 `taskState` 和 `errToolForbidden` 尚未定义而失败。实现后用 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -count=20 -run '^TestRunToolRound' ./internal/runtime/native` 复验。

| 专项 | 实际验证 |
| --- | --- |
| [同轮双调用](../internal/runtime/native/tool_round_test.go#L24) | 注册 D02 的 `list_tree`，注入模拟目录。第二项参数错误或越权时只读取一次，两项均成功时读取两次，三组都从 5 次额度降至 3。两次成功时各自回填且共用 `E1`。 |
| [手工提供第二轮修正请求](../internal/runtime/native/tool_round_test.go#L118) | 第一轮查根目录再漏传路径，第二轮用新编号查 `compose` 和根目录。四次调用、三次读取，保留首轮历史，第二轮依次引用 `E2` 和 `E1`。 |
| [拒绝启动](../internal/runtime/native/tool_round_test.go#L173)与[中途停止](../internal/runtime/native/tool_round_test.go#L197) | 预检失败零执行。若已有 `E1`，新一轮第二项越权、发生依赖错误或编码失败，第三项不执行。三个新 ID 均保留，只扣两次，旧历史不变且新 `E2` 查不到。 |
| [取消](../internal/runtime/native/tool_round_test.go#L253)和[超时](../internal/runtime/native/tool_round_test.go#L275) | 首项中途取消只扣一次。用 `testing/synctest` 虚拟时钟核对单项十秒截止后可回填并执行下一项，父任务一秒截止时不执行下一项。 |

**纠正测试预期**　新增用例把带有工具调用的 `length` 误归入 `errReplyTruncated`。复查 [classifyReply](../internal/runtime/native/reply.go#L50)，有调用但结束原因冲突时会先返回 `errInvalidReply`。拆成带调用和纯文本两例，保留生产判断，两例复验通过。

**本地模型协议实验**　临时 `go test -overlay -race -count=10` 运行 `TestD03RoundSecondPOST`。用本地 HTTP 模拟模型，测试手工连接 D01 的 `Generate`、`runToolRound` 和后续请求。初始请求只有系统和用户消息。第二项缺少路径时，第二次 POST 依次为 `system / user / assistant / tool / tool`，助手原始正文、空白、调用 ID 和实参均保留，未发送响应元数据。`call_001` 对应锁定提交下的 `compose/` 与 `E1`，`call_002` 对应 `BAD_ARGS` 和空证据。越权组由测试按错误停止，只有一次 POST，正式历史仍为两条且没有 `E1`。两组各通过 10 轮。

**回归与边界**　原生包 25 个测试函数、83 个子用例通过，语句覆盖率 99.3%。常规测试未命中[最后一次取消检查的返回分支](../internal/runtime/native/tool_round.go#L111)。另用临时覆盖在最后一条消息编码完成时取消，`TestFinalContextCheck` 通过 20 轮竞态检测，额度已扣、ID 保留、消息和证据未写入。模拟遗漏助手、只扣成功调用、提前整批扣减、提前登记证据、复用首个 ID、提前发布历史、丢旧证据、暴露原始错误、把越权当参数错误和错误时限，10 个变体均检出。临时覆盖已清理。全量离线 `go test -race`、`go vet` 与 `make verify` 通过。尚未验收自动模型循环、纠错次数限制、完整脱敏回放及真实联调。

**整理状态表与思考题时复核**　飞书方案修订 154、手册 29 与本地一致。`GOPROXY=off RP_LIVE=0 GOFLAGS='-mod=readonly -count=1' make verify` 通过。另用 `go test -mod=readonly -race -count=1` 复跑原生包的 `TestPrepareBatch*`、`TestRunToolRound*` 和模型适配层的 `TestToToolChoice`、`TestGenerateBeforeSend`、`TestGenerateFailures`、`TestGenerateCancelInFlight`，均通过。复核了 D03 与相关工程决策的本地链接和锚点。此次未重跑临时协议实验，未请求真实模型或 GitHub。适配层能正确发送禁用策略，外层何时采用该策略仍待确认。

<a name="d03-loop-tests"></a>

**带预算的原生循环 · 起点 `947e0ee`**　先写测试，首次编译缺少 `taskState.modelRemaining`、`runLoop` 和预算错误。接入[自动循环](#d03-loop)后，把截断纯文本和带调用的截断回复用例从工具轮次移到模型回复入口。前者仍为 `errReplyTruncated`，后者仍为 `errInvalidReply`，两者都在工具查表之前停止。

| 专项 | 验证结果 |
| --- | --- |
| [逐次请求与消息](../internal/runtime/native/loop_test.go#L35) | 无调用、一轮工具、同轮同参双调用和连续五轮工具均能返回候选。初始 6 / 12，前五次各查一次根目录，第六次禁用工具，最终余 0 / 7。每次进入模型时核对已扣次数、完整前缀、原始助手消息与逐条结果。 |
| [启动和回复异常](../internal/runtime/native/loop_test.go#L127) | 模型余额为零时不调用。失败、超时、禁用后仍请求工具、超额、缺号、重号、未知工具和截断均未查表。已进入 `Generate` 的失败仍扣一次，[未装配模型](../internal/runtime/native/loop_test.go#L180)不扣。 |
| [首轮成功后中止](../internal/runtime/native/loop_test.go#L191) | 第二轮复用 ID 时两轮合计启动一次工具，第二轮越权时合计启动两次。两组都只请求两次模型，第一轮历史和 `E1` 保留。 |
| [父任务取消与超时](../internal/runtime/native/loop_test.go#L234) | 启动前取消，额度不变。虚拟时钟推进到截止时间，模型仍返回正文，循环丢弃迟到结果并返回 `context.DeadlineExceeded`，已消耗的额度保留。 |

**本地协议实验**　临时 `go test -overlay -race -count=5 -run '^TestD03LoopLastRequestWire$'`。每次只调用一次 `runLoop`，由 D01 的 [NewChatModel](../internal/model/client.go#L29) 请求本机 HTTP 服务，使用 D02 注册表和 `list_tree`，目录读取由测试提供。正常回答和禁用后仍请求工具两组各通过 5 轮。两组都发两次 POST，保留工具声明，策略从 `auto` 变为 `none`。原助手正文、实参内空白、两个调用 ID 和两份结果均一致。合计查表、执行和模拟读取各两次，未经过 GitHub 缓存。两组的[历史与余额变化](#d03-loop)已逐项核对。临时文件已清理。

**回归与边界**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -run '^TestRunLoop' ./internal/runtime/native` 通过。原生包 30 个测试函数、102 个子用例通过，语句覆盖率 99.4%。六包离线 `go test -race`、`go vet` 和 `make verify` 通过。该步尚未限制 `BAD_ARGS` 的修正次数，后续见[修正专项](#d03-correction-tests)。该步未接入[超时退避](#d03-tool-retry-tests)、动态系统提示词、答案校验、对外停止原因或 `ask`。本地协议实验没有调用真实模型或 GitHub，D03 完整脱敏回放和真实联调均未验收。

<a name="d03-correction-tests"></a>

**参数修正 · 起点 `e57c7f4`**　`lark-cli` 核对飞书技术方案修订 154 的 `BAD_ARGS` 规则。先用[连续两次参数错误](../internal/runtime/native/correction_test.go#L32)和[同轮双错误](../internal/runtime/native/correction_test.go#L103)复现。原循环只检查模型和工具余额，修正再次失败仍会开放工具，第二条消息也仍然提示可以重试。加入[任务修正状态](#d03-correction)后原用例通过。

**本地协议复现与复测**　临时 `TestD03LoopCorrectionWire` 用 D01 模型适配器请求本地 HTTP 模拟服务，用 D02 注册表和 `list_tree` 调用模拟读取器。初始额度 6 / 12。第三次生成分别返回正常候选和违规的 `call_003`。旧版两组各跑一次均未通过，修复后使用 `go test -mod=readonly -race -overlay=… -count=5 -run '^TestD03LoopCorrectionWire$' ./internal/runtime/native`，两组各通过 5 轮。

| 本地观测 | 修复前 | 修复后 |
| --- | --- | --- |
| 前三次 POST 的工具策略 | `auto → auto → auto` | `auto → auto → none`，工具声明保留，消息数依次为 2、4、6 |
| 两条 `BAD_ARGS` 的 `retryable` | `true → true` | `true → false`，两条均保留原调用 ID、字段提示和空证据 |
| 模型违规提出第三次工具调用 | 执行 3 次，读目录 1 次，又发出第 4 个 POST，被模拟服务拒绝。余额 2 / 9 | 执行 2 次，读目录 0 次。`errToolNotOffered`，不新增 ID、历史或证据。余额 3 / 10 |
| 模型正常回答 | 第三次请求仍错误地开放工具 | 返回候选，历史保留六条，未执行第三个工具 |

**额外边界**　同批两错后可以用新 ID 在一轮内同时修正，随后查子目录成功。再次漏传参数时只允许回答，保留已有两份证据。[预算测试](../internal/runtime/native/correction_test.go#L165)核对只剩一次生成、本轮用尽工具以及修正后直接作答的区别。[中止测试](../internal/runtime/native/correction_test.go#L211)核对预检失败不扣机会、启动后越权不退还，以及未完成的历史不发布修正提示。

**验证范围**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -count=20 -shuffle=on -run '^Test(RunLoopCorrection|Correction|RunToolRound)' ./internal/runtime/native` 通过。原生包 34 个测试函数、109 个子用例通过，语句覆盖率 99.4%。六包离线竞态检查、`go vet`、`make verify` 通过。临时协议测试已清理。未调用真实模型或 GitHub，未验收完整脱敏回放、答案校验和 CLI。

<a name="d03-tool-retry-tests"></a>

**单项工具超时 · 起点 `0c86099`**　`lark-cli` 核对飞书技术方案修订 154 的[错误分类](feishu/TECHNICAL_PLAN.md#L423)。先在旧代码运行[预算测试](../internal/runtime/native/tool_retry_test.go#L22)和[时间边界测试](../internal/runtime/native/tool_retry_test.go#L99)。旧版遇到可重试的超时直接回填，无退避、有余额也不重试，额度用尽时仍提示可以重试。接入 [executeWithRetry](../internal/runtime/native/tool_retry.go#L18) 后复测通过。

**本机协议实验**　临时 `TestD03LoopToolRetryWire` 让 D01 模型适配器请求本机 HTTP 服务，经 `runLoop` 使用 D02 注册表和 `list_tree`，首次读根目录注入 `context.DeadlineExceeded`，后续读取返回模拟清单。旧代码用 `go test -overlay` 复现，额度 3 时只读 `. → compose`，剩一次额度未使用。新实现用 `go test -mod=readonly -overlay=… -race -count=3 -run '^TestD03LoopToolRetryWire$' ./internal/runtime/native`，两组各过三轮。

| 本次工具额度 | 两次模型 POST | 实际读取顺序 | 回填及证据 |
| --- | --- | --- | --- |
| 2 | `auto → none`，消息数 `2 → 5` | `. → compose`，无退避 | 首项 `TIMEOUT`、`retryable=false`、无证据。第二项 `OK`，子目录为 `E1` |
| 3 | `auto → none`，消息数 `2 → 5` | `. → . → compose`，前两次读取相隔约 1.001 秒 | 两项均 `OK`，根目录 `E1`，子目录 `E2` |

两组均从两次模型额度开始，查表两次，原始两个 ID 各有一条最终消息，收到 `stop` 后返回候选，模型与工具余额均为零。退避使用真实时钟，超时由模拟读取器注入。临时实验文件已清理。未调用外部模型或 GitHub，也未验收 `ask` 或完整脱敏回放。

**异常与交叉验证**　[独立截止时间](../internal/runtime/native/tool_retry_test.go#L155)用虚拟时钟让两个调用首次各等十秒，随后各退避一秒，重试各返回 `EMPTY`。共 22 秒、四次执行、两个结果，迟到的成功不产生证据。父任务只剩一秒时直接回填。退避期间取消只扣一次，重试时父任务截止扣两次，两种中止均不发布本轮。[混合错误](../internal/runtime/native/tool_retry_test.go#L192)分别交换 `BAD_ARGS` 和超时项的次序，起始 3 次或 4 次，最终提示分别为 `false` 或 `true`。[分类测试](../internal/runtime/native/tool_retry_test.go#L239)验证拒绝异常超时结果，不重试一般不可用或明确禁止重试的失败。[重试遭拒](../internal/runtime/native/tool_retry_test.go#L281)时保留已接纳的三个 ID 和三次消耗，第三项不启动，本轮证据与历史均未写入。

**离线回归**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -run '^Test(ToolRetry|RunToolRound|Correction|RunLoopCorrection)' ./internal/runtime/native` 通过。原生包 40 个测试函数、124 个子用例，语句覆盖率 99.0%。常规用例未命中[已验证提示重新编码失败](../internal/runtime/native/tool_round.go#L105)和[发布前最后一次取消检查的返回](../internal/runtime/native/tool_round.go#L111)。六包离线竞态测试、`go vet`、`make verify` 通过。该步尚未解决[限流信息丢失](#d03-batch-tests)，后续验证见[限流专项](#d03-rate-limit-tests)。

<a name="d03-rate-limit-tests"></a>

**限流分类、等待与回填 · 起点 `aad0817`**　`lark-cli` 核对技术方案 154、协作手册 29。旧版[分类用例](../internal/source/github/rate_limit_test.go#L26)在 7 个场景失败。六组限流丢失类别，只有损坏等待提示的 403 还被误当成限流。原生循环在有充足预算时也直接回填 `UNAVAILABLE`。修复后，本地技术方案和飞书[错误分类](feishu/TECHNICAL_PLAN.md#L423)、[结果结构](feishu/TECHNICAL_PLAN.md#L545)与[回填约定](feishu/TECHNICAL_PLAN.md#L614)同步，回读修订 157 逐项一致。手册未改。

**本机协议实验**　临时 `TestD03LoopRateLimitWire` 用 D01 适配器、D02 注册表、`list_tree` 和 GitHub 读取器串起 `runLoop`。模型和 GitHub 都是本机 HTTP 模拟服务。提交 GET 成功，首次根树 GET 返回 429。初始模型额度 2、工具额度 3、任务时限 15 秒。旧版两个场景都只执行一次，短等待组未恢复。新版用 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -overlay=… -count=3 -run '^TestD03LoopRateLimitWire$' ./internal/runtime/native`，两组各过三轮。实验中曾把内部状态也断言成 `UNAVAILABLE`，更正为 `RATE_LIMITED` 后复测，模型侧的五字段断言保持不变。

| 等待要求 | 真实时钟与读取路径 | Execute / GET / 工具余额 | 给模型的最终结果 |
| --- | --- | --- | --- |
| 2 秒 | 相隔约 2.003–2.006 秒重新请求根树，提交查询命中缓存 | 2 / 3 / 1 | `OK`，根目录清单登记为 `E1` |
| 30 秒 | 跳过等待，实验约 7–11 毫秒返回，未重发 GET | 1 / 2 / 2 | `UNAVAILABLE`，摘要说明限流，证据为空 |

两组均查表一次，发两次模型 POST，`auto → none`，历史 `2 → 4`。原助手消息保留，`call_001` 只回填一次，`retryable=false`，未泄露响应体或等待头。耗时是本机观测，不能推断线上性能。临时文件已清理，未请求外部模型或 GitHub。

**补充验证**　[日期、整数与重置时刻](../internal/source/github/rate_limit_test.go#L87)覆盖过期、损坏、零值、溢出及两种期限冲突。[并发等待期限与缓存](../internal/source/github/rate_limit_test.go#L148)验证较晚期限不会被覆盖，子目录受限时仍能读取已缓存根目录，越界仍拒绝。[循环测试](../internal/runtime/native/rate_limit_test.go#L22)核对剩余时间恰好等于等待时间、额度不足、取消与五字段回填。[共享时限](../internal/runtime/native/rate_limit_test.go#L127)用虚拟时钟验证两个 90 秒等待只发生一次，第二项还剩 30 秒。[混合失败](../internal/runtime/native/rate_limit_test.go#L168)验证超时和限流交换顺序也只重试一次，重试越权则不交付本轮。

**离线验证范围**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -count=20 -shuffle=on -run 'RateLimit|RetryAfter|ToolRetry|TestRunToolRound|TestListTree(ReadFailure|Cancellation|Replay)|TestTreeReaderHTTPFailure' ./internal/source/github ./internal/tools ./internal/runtime/native` 通过。原生循环包 43 个测试函数、138 个子用例，语句覆盖率 99.1%。GitHub 包 98.5%，工具包 100%。全量离线竞态检查、`go vet`、`make verify` 通过。`TestListTreeLive` 按开关跳过。D03 正式脱敏回放、真实模型闭环、最终状态和独立讲解仍待验收。

<a name="d03-prompt-tests"></a>

**系统提示词 `d03-ask-v1` · 起点 `8580df7`**　按[技术方案修订 157](feishu/TECHNICAL_PLAN.md#L670)实现。旧包内循环直接发送调用方提供的历史，固定的 `system` 无法表示本轮剩余预算。现在由 [runLoop](../internal/runtime/native/loop.go#L38) 创建任务固定段，每次生成前组装当次消息。复查发现只显示 `Allow` 可能让模型误以为不允许列根目录，补明 `.` 和祖先目录的可见性。另在生成前拒绝夹带工具字段的用户消息，避免进入 [D01 协议转换](../internal/model/message.go#L48)才发现角色冲突。

| 专项 | 本次实测 |
| --- | --- |
| [保留两次请求](../internal/runtime/native/prompt_test.go#L62) | 6 / 12 变为 5 / 10，结束后重读首轮仍为 6 / 12。两次各有一条 `system`，固定段相同。用户和工具中的伪指令保留在原角色内，入库路径和参数表不进系统消息。 |
| [无声明](../internal/runtime/native/prompt_test.go#L116)与[启动错误](../internal/runtime/native/prompt_test.go#L140) | 只授权 `schema/` 时，用户提到的 `compose/` 未进入系统消息。无工具也可接收缺证候选。问题无效、携带调用字段、预置旧系统消息、仓库数不对或授权字段缺失时均未请求模型、未扣次数。 |
| [工具开关](../internal/runtime/native/loop_test.go#L35)、[修正收尾](../internal/runtime/native/correction_test.go#L32)和[重试计费](../internal/runtime/native/rate_limit_test.go#L22) | 最后一次生成、工具额度耗尽或修正关闭时提示与选项一致。重试只多扣实际执行次数，不增加历史中的结果条数。 |

**本机协议实验**　临时 `TestD03PromptWire` 通过 D01 适配器向本机 HTTP 模拟模型发请求，使用 D02 注册表和 `list_tree`，目录读取注入本地函数。`GOPROXY=off RP_LIVE=0 go test -mod=readonly -overlay=… -race -count=3 -run '^TestD03PromptWire$' ./internal/runtime/native` 定稿四组各过三轮。测试辅助函数尚未写完时首次编译失败，补齐后用完整包复测。实际发送的系统指令均含根目录、祖先目录及授权不能证明路径存在的说明。

- **同轮双调用**　两次 POST 各含一条 `system`，请求消息数 `2 → 5`，任务内消息数 `1 → 4`。预算提示 `2 / 12 → 1 / 10`，声明与参数表不变，`tool_choice` 为 `auto → none`。两次查表、两次模拟读取，助手正文与实参保留，两条结果按原 ID 配对，均引用 `E1`。
- **无声明**　注册表中仍有工具，本次未向模型提供。仅一次 POST，提示禁止调用，HTTP 请求省略 `tools` 和 `tool_choice`，零查表、零读取、零证据。
- **两组非法用户输入**　分别夹带 `ToolCalls` 和 `ToolCallID`，都返回 `errInvalidAskInput`，没有 POST、查表、读取或证据，预算保留 2 / 12。

**离线验证**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -run '^Test(AskPrompt|RunLoop|RateLimit|Correction|RunToolRound)' ./internal/runtime/native` 通过。原生包 46 个测试函数、149 个子用例通过，语句覆盖率 98.8%。未命中[循环顶部已取消](../internal/runtime/native/loop.go#L47)、[重新编码失败](../internal/runtime/native/tool_round.go#L105)与[发布前取消](../internal/runtime/native/tool_round.go#L111)三个返回分支。全量离线竞态测试、`go vet`、`make verify` 通过。实验验证实际请求字段和历史，无法据此判断真实模型会否遵从指令。候选答案校验、CLI、正式脱敏回放、真实模型闭环和本人独立讲解未验收。

**候选答案讨论前的复核 · `0e5119f`**　`lark-cli` 核对技术方案 157、手册 29。提交前提示词专项竞态测试 20 轮、`go vet` 和 `make verify` 通过。提交后复跑 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -count=1 -run '^Test(ClassifyReply|TaskEvidence|BuildToolMessage|RunLoopRejected)' ./internal/runtime/native` 通过。覆盖[纯文本也能成为候选](../internal/runtime/native/reply_test.go#L30)、[已登记与未知 ID](../internal/runtime/native/evidence_test.go#L67)等已有行为。第 38–41 题是设计推演，不计入程序验收。

<a name="d03-answer-tests"></a>

**候选正文的结构解析 · 起点 `0e5119f`，提交 `8e40fe4`**　先运行 [TestRunLoopAnswerFormat](../internal/runtime/native/answer_test.go#L35)。接入前，A、B、C 返回成功，D 的纯文本也返回 `nil` 错误，导致 D 的断言失败。接入后四组均通过。每组都只生成两次，执行一次 `list_tree`，任务历史为用户问题、原始助手请求和对应的 `tool`，正式表只有 `E1`，余额 0 / 11。D 的解析失败没有覆盖原有结果。

| 正文 | `8e40fe4` 时的循环返回值 | 当时尚需检查 |
| --- | --- | --- |
| A · 路径结论引用 `E1` | 结构化候选，编号为 `E1` | 当前任务是否有该编号及对应目录项 |
| B · 同一结论引用 `E9` | 结构化候选，原样保留 `E9` | 查表时识别未知编号 |
| C · 用 `E1` 推断 DAG 调度 | 结构化候选，编号为 `E1` | 目录清单无法证明实现细节 |
| D · 纯文本 | `errInvalidAnswerFormat` 与零值 | 当时未接入[格式修正](#d03-format-tests)，对外停止原因仍待实现 |

**本机 HTTP 对照**　临时 `TestD03AnswerWire` 用 D01 模型适配器请求本机模拟服务，D02 注册表和 `list_tree` 使用注入的读目录函数。`GOPROXY=off RP_LIVE=0 go test -mod=readonly -overlay=… -race -count=3 -run '^TestD03AnswerWire$' ./internal/runtime/native` 五组各过三次。四组结果同上，另加一组在合法正文中夹带 `status` 也被拒绝。每组两次 POST，工具选择 `auto → none`，请求消息数 `2 → 4`，查表和模拟读取各一次。工具回填的 `E1` 只含获准的 `README.md`、`compose/`、`schema/`，未登记 `E9`。临时文件已清理。该实验没有访问外部模型或 GitHub。

**异常与回归**　[多项解析](../internal/runtime/native/answer_test.go#L90)核对顺序、重复编号、JSON 转义、空格和缺口。[33 个反例](../internal/runtime/native/answer_test.go#L116)覆盖多个对象、代码围栏、非法编码、字段大小写、重复键、越界字段、缺失、`null`、空数组、空白项、类型错误与部分解码。用 `errors.Is` 检查错误类别，并检查零值与错误脱敏。原有循环、修正、限流和提示词用例改用[结构合法的模型回复及独立期望值](../internal/runtime/native/answer_test.go#L18)。

**验证范围**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -run '^Test(ParseAnswerCandidate|ClassifyReply|RunLoop|AskPrompt|RateLimit|Correction|TaskEvidence)' ./internal/runtime/native` 通过。原生包 49 个测试函数、186 个子用例，语句覆盖率 98.9%，`parseAnswerCandidate` 为 100%。全量离线竞态测试、`go vet` 和 `make verify` 通过。当时未验收引用存在性与支持度、格式修正、CLI、D03 正式脱敏回放或真实模型闭环。

<a name="d03-citation-tests"></a>

**候选引用编号核验 · 起点 `8e40fe4`，提交 `1a4b4ab`**　`lark-cli` 回读技术方案 157、手册 29。[混合引用](../internal/runtime/native/citation_test.go#L20)和[无调用猜测](../internal/runtime/native/citation_test.go#L91)先在旧实现复现失败。循环直接返回解析结果，既会放行含 `E9` 的结论，也接受零调用猜中的 `E1`。另发现任务初始输入只检查用户消息，若误带旧表，单靠查表仍会命中旧 `E1`。现在入口拒绝预置证据，零次生成且保留旧表。首次正常启动但未查目录就引用 `E1`，消耗一次生成、零次执行，返回 `errInvalidCitation`。

接入后原[四组对照](../internal/runtime/native/answer_test.go#L35)中 B 仍按旧预期断言循环接受 `E9`，复测失败。将[解析原样保留非空编号](../internal/runtime/native/citation_test.go#L119)与[循环拒绝未知编号](../internal/runtime/native/answer_test.go#L64)分开断言后通过。额外核对 `e1`、`E01`、`" E1 "`、调用 ID 和含私有文本的编号出现在首尾两处，均无误命中或错误回显。C 描述 DAG 调度，引用真实 `E1`，在仅核验编号的 `1a4b4ab` 仍能通过，后续[目录事实核验](#d03-tree-fact-tests)已排除这条推断。

**本机 HTTP 对照**　临时 `TestD03CitationWire` 使用 D01 适配器、本机模拟模型、D02 注册表和真实 `list_tree`，注入本地目录数据。对照 `8e40fe4`，四组新要求都未通过。接入后运行 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -overlay=… -race -count=3 -run '^TestD03CitationWire$' ./internal/runtime/native`，四组各过三次。临时文件已清理。

| 场景 | 模型 POST / 工具执行 | 结果 |
| --- | --- | --- |
| 直接猜中路径并引用 `E1` | 1 / 0 | 引用错误，返回零值 |
| 同轮查询 `.` 与 `compose` | 2 / 2 | 保留引用 `E1` 的结论，移除引用 `[E2,E9]` 的结论，保留原有缺口并追加说明 |
| 两条结论复用同一来源 | 2 / 1 | 每条分别保留一个 `E1` |
| 分两轮查询 `.` 与 `compose` | 3 / 2 | 首轮 `E1` 仍可引用。混合引用处理同上，历史五条 |

**回归**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -run '^Test(CheckCitations|ParseAnswerCandidate|ClassifyReply|RunLoop|AskPrompt|TaskEvidence|RunToolRound)' ./internal/runtime/native` 通过。原生包 52 个测试函数、192 个子用例，语句覆盖率 98.9%，`checkCitations` 为 100%。六个包离线竞态测试、`go vet` 和 `make verify` 通过。未验收目录对结论的支持度、格式修正、最终状态、CLI、D03 正式脱敏回放和真实模型闭环。

<a name="d03-tree-support-checks"></a>

**目录支持范围讨论 · `1a4b4ab`**　提交前复跑引用专项 20 轮、全量离线竞态测试、`go vet` 与 `make verify` 通过。提交后运行以下八个测试函数，均通过。D02 的[导航测试](../internal/tools/list_tree_test.go#L125)中未授权的 `hidden/` 被隐藏，结果未截断。[上限测试](../internal/tools/list_tree_test.go#L204)和[空集与截断测试](../internal/tools/list_tree_test.go#L227)区分上游截断、本地超限和可见项为空。[D02 回放](../internal/source/github/tree_acceptance_test.go#L109)在锁定提交下得到 6 个可见项，包含 `compose/`。题设的三项是收窄授权的示例。[候选测试](../internal/runtime/native/answer_test.go#L44)在该提交上仍会接受有编号但没有源码依据的 DAG 说法。该反例已在[下一步](#d03-tree-fact-tests)被拦截。当时未执行 D03 正式回放或真实联调。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -count=1 -v -run '^Test(CheckListTreePermission|ListTreeAccessAllowsChild|ListTreeNavigation|ListTreeFiltersBeforeLimit|ListTreeIncompleteAndEmpty|ListTreeReplay|RunLoopAnswerFormat|RunLoopCitations)$' ./internal/tools ./internal/source/github ./internal/runtime/native
```

<a name="d03-tree-fact-tests"></a>

**目录事实核验与提示词 `d03-ask-v2` · 起点 `1a4b4ab`**　用本地 `lark-cli` 核对技术方案修订 157、协作手册修订 29。先在旧实现运行新版断言，[A、C](../internal/runtime/native/answer_test.go#L35)、[混合引用](../internal/runtime/native/citation_test.go#L20)和提示词测试失败。A 沿用了原句，C 仅有目录依据也保留了调度结论。接入[逐条核验](../internal/runtime/native/citation.go#L50)并更新提示词后通过。未改变模型 JSON 字段或增加依赖。

**专项反例**　[路径整句](../internal/runtime/native/tree_fact_test.go#L15)覆盖 18 组，包括同名文件、错误父目录、跳转、多层伪造条目、否定和附加推断。[多份材料](../internal/runtime/native/tree_fact_test.go#L61)在首尾混入另一仓库、版本、类型或无关的清单，均拒绝该条。[截断与引用范围](../internal/runtime/native/tree_fact_test.go#L87)验证 `E1` 已列出的 `compose/` 仍可用，只有 `E2` 列出的 `schema/` 不能用 `E1` 证明。过程未改动原始证据和输入编号。

**本机 HTTP 对照**　临时 `go test -overlay` 运行 `TestD03TreeSupportWire`，`-race -count=3` 下 10 组各通过 3 次。D01 适配器请求本机模型服务，D02 使用真实注册表和工具，目录读取函数由测试注入。每组两次 POST，工具策略从 `auto` 切换到 `none`，第二次保留助手调用、结果 ID、提交和清单。完整或截断的根清单均支持已列出的 `compose/`。同名后缀、错误父目录和同名文件均只返回缺口。混合三条结论时仅保留中间的路径事实。对 `compose/tool_node.go`，仅引用 `E2` 通过，单引 `E1` 或混引 `[E2,E1]` 都移除该条。

**离线回归**　原生包 55 个测试函数、210 个子用例通过，语句覆盖率 99.1%。`parseAnswerCandidate`、`checkCitations`、`treeFactText` 和 `matchTreeEntry` 均为 100%。六包离线竞态测试、`go vet` 和 `make verify` 通过。专项命令如下。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -run '^Test(TreeFact|CheckCitations|ParseAnswerCandidate|ClassifyReply|RunLoop|AskPrompt|TaskEvidence|RunToolRound|PrepareBatch|ToolRetry|RateLimit|Correction)' ./internal/runtime/native
```

<a name="d03-error-review"></a>

**异常路径复核**　[预检拒绝](../internal/runtime/native/tool_batch_test.go#L42)和[循环拒绝](../internal/runtime/native/loop_test.go#L127)覆盖调用 ID、未知工具、模型故障及预算边界。[参数修正](../internal/runtime/native/correction_test.go#L32)、[越权与中止](../internal/runtime/native/tool_round_test.go#L197)、[执行期取消和超时](../internal/runtime/native/tool_round_test.go#L253)和[生成期取消](../internal/runtime/native/loop_test.go#L234)核对工具是否启动、扣减和历史。另用临时 `go test -overlay` 执行 `TestD03RunLoopAbortBoundaries`，`-race -count=3` 下 5 组各通过 3 次。使用可控模型和真实注册表、`list_tree`，从模型 6 次、工具 12 次开始，首轮查根目录取得 `E1`。

| 下一轮场景 | 累计模型请求 / 工具执行 | 剩余模型 / 工具 | 任务保留的历史与证据 |
| --- | --- | --- | --- |
| 批内第一项成功，第二项越权或返回未分类 Go 错误，两组 | 2 / 3 | 4 / 9 | 第三项未执行。已接纳 4 个 ID，仍只有首轮 3 条消息和 `E1`，不发布 `E2` |
| 第二次生成返回错误或取消后迟到的工具请求，两组 | 2 / 1 | 4 / 11 | 不接纳新 ID，仍是 3 条消息和 `E1` |
| 三个调用全部成功，一组 | 3 / 4 | 3 / 8 | 7 条历史，第三次生成看到 `E2、E1、E1` 三份对应结果，最终引用 `E2` 通过 |

四组异常均返回候选零值，没有第三次生成。两项临时实验均已清理，未访问外部模型或 GitHub。以上只验收包内行为，当时尚未验收格式修正、最终交付、`ask` 正式脱敏回放和真实模型联调。

**格式修正讨论的前置复测**　运行 `GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -run '^Test(ToToolResultMessage|ToToolResultMessageInvalid|RunLoopAnswerFormat|RunLoopCitations|AskPromptHistory|RunLoopCorrectionLimit|ClassifyReply)$' ./internal/model ./internal/runtime/native`，7 个现有测试函数通过。核对缺失调用 ID 被拒绝、任务历史、参数修正、候选分类和引用错误。该次复测未验证自动重写。

<a name="d03-format-tests"></a>

**一次答案格式修正与提示词 `d03-ask-v3` · 起点 `6d9a958`**　用本地 `lark-cli` 回读技术方案 157、手册 29。先运行新增测试，旧循环在收到纯文本后立即返回 `errInvalidAnswerFormat`，本应进入第三次生成的用例只发了两次请求。接入[修正分支](../internal/runtime/native/loop.go#L75)后，[格式与引用对照](../internal/runtime/native/format_repair_test.go#L21)、[两种修正连续发生](../internal/runtime/native/format_repair_test.go#L128)、[无工具证据](../internal/runtime/native/format_repair_test.go#L182)和[任务取消与超时](../internal/runtime/native/format_repair_test.go#L226)通过。

**本机协议对照**　用 `go test -overlay` 临时注入 `TestD03FormatRewriteWire`，D01 客户端请求本机 HTTP 服务，D02 注册表与 `list_tree` 使用注入的目录数据。`-race -count=3` 下 11 组各过 3 轮。加强版本与提示只出现一次的断言后复跑通过。常规 6/12 例的请求如下，余额均含本次生成。

| 请求 | 模型 / 工具 | HTTP 策略与消息 | 模拟响应 |
| --- | --- | --- | --- |
| 第 1 次 | 6 / 12 | `auto`，`[system, user]` | `call_001` 请求根目录 |
| 第 2 次 | 5 / 11 | `auto`，`[system, user, assistant(call_001), tool(call_001,E1)]` | 正常停止，纯文本或多出未知字段 |
| 第 3 次 | 4 / 11 | `none`，仍为 4 条。仅 `system` 更新余额、工具策略和格式提示 | 合法候选引用 `E1`，保留 `compose/`，余 3/11 |

**失败边界**　3 次请求只查表和读目录各一次。修正请求保留工具声明、原始实参及结果，未携带错误正文中的标记。首次直接给出 `E9` 或材料不足，只发两次请求。重写后给出 `E9` 返回 `errInvalidCitation`，以 `E1` 推断调度仅留缺口。再次格式错误、违规调用、生成失败和截断各自保留错误类别。还有一次生成时可用完该次重写，没有余额则停止。未查询就猜中路径并在重写后引用 `E1`，仍被拒绝。

**回归范围**　原生包 59 个测试函数、227 个子用例通过，语句覆盖率 99.1%。下列专项、六包离线竞态测试、`go vet` 和 `make verify` 通过。临时 HTTP 用例已清理。未调用外部服务，未验收最终状态、`ask`、正式脱敏回放或真实模型联调。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -run '^Test(TreeFact|CheckCitations|ParseAnswerCandidate|ClassifyReply|RunLoop|AskPrompt|TaskEvidence|RunToolRound|PrepareBatch|ToolRetry|RateLimit|Correction)' ./internal/runtime/native
```

<a name="d03-delivery-tests"></a>

**第三次模型请求失败 · `376e100`**　临时 `TestD03ThirdGenerateNetworkError` 使用 `go test -mod=readonly -overlay=… -race -count=1` 验证[第 57 题](#d03-delivery-exercise)。实际注册表和 `list_tree` 依次读取测试数据中的 `.`、`compose`。三次生成的输入有 2、4、6 条消息。第三次由测试模型同时交回模拟 TCP 读取错误 `*net.OpError` 和一份正常停止的候选。单独解析核验这份正文时两条路径均通过，实际循环却优先返回该错误与候选零值。两次工具各执行一次，剩余模型 3 次、工具 10 次，正式历史 5 条，`call_001/E1` 和 `call_002/E2` 完整保留。测试使用受控模型，绕过 D01 适配器。另跑 `TestGenerateFailures`、`TestGenerateCancelInFlight` 等 8 个现有测试函数，离线竞态检查通过。临时文件已清理，未调用公网模型或 GitHub，未测试对外 `Answer`。

**最终回答组装 · 起点 `376e100`**　通过本地 `lark-cli` 核对技术方案修订 157、手册修订 29。先加入交付用例，旧实现缺少 `core.Claim`、`core.Answer` 和任务入口 `run`，无法编译。接入后[第三次生成故障](../internal/runtime/native/delivery_test.go#L268)成为常驻回归测试。两份定位都能交付，错误正文没有变成结论，`errors.As` 能取回原 `*net.OpError`，普通打印不含原始错误。未请求外部服务。

| 专项 | 实测结果 |
| --- | --- |
| [四种终态](../internal/runtime/native/delivery_test.go#L22) | 两次生成、同轮两次执行后两项余额均为零。分别得到完整、部分、正常缺证、无效输出。两条结论共用 `E2` 时不重排编号，内部清单保持原值。 |
| [目录读取结果](../internal/runtime/native/delivery_test.go#L103) | 空集可正常缺证。全程不可用、限流或超时可区分。不可用后读到空集恢复正常缺证，超时后读到根目录可完整回答。 |
| [已有证据后中止](../internal/runtime/native/delivery_test.go#L152)与[首次生成前中止](../internal/runtime/native/delivery_test.go#L207) | 保留已有运行编号或新分配编号。超额不执行半批，越权收起已获定位。早期取消不带出旧任务证据。未知编号、跨轮重号、适配器协议错误均无额外生成。 |
| [定位字段](../internal/runtime/native/delivery_test.go#L244)与[整轮中断](../internal/runtime/native/delivery_test.go#L319) | 排除错仓、错版和非法路径。链接转义空格、`#` 和 `%`。前轮不可用，后轮第一项成功、第二项失败时，正式表仍为空，读取状态仍为 `UNAVAILABLE`，保留 3 个调用 ID，余额 4/9。 |

**本机 HTTP 对照**　临时 `go test -mod=readonly -overlay=… -race -count=3`，12 组各过 3 轮。D01 模型适配器连接本机模拟服务，D02 注册表和 `list_tree` 使用固定目录数据。成功时两次 POST 各有 2、4 条消息，查表与读目录各一次，原始实参与 `call_001` 保留，`E1` 只列授权后的 `compose/`，余额 4/11。另验直接猜测、部分回答、无工具缺证、已有证据后的取消、超时和越权。越权用例两次查表、只读一次目录，内部保留 E1，外部无定位。

**HTTP 200 的区别**　首轮或查到 E1 后，响应可以解码但[缺少调用 ID](../internal/model/response.go#L119)，均返回 `failed / invalid_output`，可识别 [core.ErrInvalidModelResponse](../internal/core/model.go#L115)。若响应体本身截断，SDK 无法完成解码，错误在 [Generate](../internal/model/generate.go#L36) 的请求分支返回，实测为 `dependency_error`。模型服务 HTTP 429 同属依赖故障，仍可从错误链检查原状态码。以上均未重写正文。若 SDK 行为变化，按这三种响应重新核对分类。

**回归范围**　`GOPROXY=off RP_LIVE=0` 下运行 `go test -mod=readonly -race -shuffle=on -count=20`，覆盖本次交付、循环、工具轮次、预算重试、提示及候选核验。原生包 66 个测试函数、246 个子用例，语句覆盖率 99.2%，`delivery.go` 各函数均为 100%。六个包的 `go test -race`、`go vet` 和 `make verify` 通过。临时 HTTP 用例已清理。未验收 `ask` 命令、D03 端到端脱敏回放和真实联调。

<a name="d03-ask-scope-tests"></a>

**入口讨论前置复测 · `bdb922a`**　用 `lark-cli` 核对技术方案修订 157、手册修订 29。对现有 12 个测试函数做离线竞态复测，随机顺序 20 轮通过。[同一工具分别服务两个仓库](../internal/tools/list_tree_test.go#L147)，每次只传一个仓库。[更换任务权限](../internal/source/github/tree_cache_test.go#L25)后，查询 `schema` 先返回 `a.go`、`b.go`，再只返回 `a.go`，最后仅允许 `README.md` 时拒绝访问。三次查询累计只用 3 次本机模拟 GET。[读取器直接收到错配版本](../internal/source/github/tree_test.go#L111)时零次 HTTP 请求。[模型配置隔离](../internal/model/client_test.go#L57)验证两个独立实例，未验证所有模型实现都能并发复用。本次未测试尚未实现的 `ask` 入口，也未运行 HTTP 服务部署。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=20 -shuffle=on -race \
  -run '^Test(ProjectLock|LoadLockRejectsInvalidEntry|ListTreeEnforcesLockedScope|ListTreeBindsEachCall|ListTreeConcurrentScopes|RegistryConcurrentReaders|TreeReaderBindsRevision|TreeCacheScopes|TreeCacheConcurrent|AskPromptRejected|TaskEvidenceIsolation|NewChatModelIsolation)$' \
  ./internal/tools ./internal/source/github ./internal/runtime/native ./internal/model
```

<a name="d03-ask-input-tests"></a>

**ask 本地输入准备 · `1c5732b`**　先写错配和授权冲突用例，首次编译因缺少 `prepareAsk` 等定义失败。实现后 [5 个测试函数](../cmd/repopilot/ask_input_test.go#L41)及 35 个子用例通过。临时清单让 Eino 排在第二项，使用与项目不同的提交，排除硬编码首项或提交的实现。另用[项目实际清单](../cmd/repopilot/ask_input_test.go#L182)和“查询根目录并列出 compose 所在路径”验证只绑定 `cloudwego/eino`、`2a53e467b071335fc9010f829f7a9aae76743668` 和该条记录的六条读取规则。此处只验证授权，未读目录。

| 反例 | 实际结果 |
| --- | --- |
| [没有清单且参数重复、缺失或位置错误](../cmd/repopilot/ask_input_test.go#L80) | 固定用法错误，先于加载清单返回 |
| [Eino 名称配 WeKnora 提交、短提交或带额外路径的地址](../cmd/repopilot/ask_input_test.go#L119) | `errAskRevision`，不保留任何输入 |
| [选中第一条，第二条授权重叠](../cmd/repopilot/ask_input_test.go#L155) | 整份清单无效，保留出错字段的位置，不交付第一条 |
| [改写任务的 Allow 和 IndexInclude](../cmd/repopilot/ask_input_test.go#L64) | 工具上限不变，显式空入库范围仍为空，读取规则不受影响 |

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 \
  -run '^Test(PrepareAsk|RunInvalidArgs|DoctorInvalidLock|LoadLock|ListTreeEnforcesLockedScope|TreeReaderBindsRevision|AskPromptRejected)' \
  ./cmd/repopilot ./internal/source/github ./internal/tools ./internal/runtime/native
```

**独立检查与边界**　临时 `go test -overlay` 在子进程捕获标准错误，并用计数器替换默认 HTTP 传输。正向对照能捕捉标准库输出及 HTTP 请求。每轮 3 组成功、17 组拒绝，竞态检测下 3 轮共 60 次，标准错误为零字节，错误未回显测试标记，默认传输计数为零。临时用例已清理，未覆盖自定义传输或顶层命令。命令包语句覆盖率 96.4%，两个新函数均为 100%。全量离线竞态测试、`go vet` 和 `make verify` 通过。仍需单独验收命令分发与退出码、端到端脱敏回放、真实模型及 GitHub 闭环。

<a name="d03-runtime-ownership-tests"></a>

**运行入口讨论前置复测 · `1c5732b`**　以下 8 项现有测试在竞态检测下通过 20 轮。[两个任务并发接受同一 ID](../internal/runtime/native/call_ids_test.go#L143)，各自再次接收则拒绝。[两份证据表](../internal/runtime/native/evidence_test.go#L118)都生成 `E1`，分别查到 `compose/` 和 `schema/`。[循环历史与余额](../internal/runtime/native/loop_test.go#L35)验证工具用尽后可禁用工具收尾。[提前结束](../internal/runtime/native/delivery_test.go#L207)验证首次生成前已取消也有独立编号。其余覆盖初始状态错误、无工具、共享注册表和并发授权。当时仅验证各组件，随后补做[同一个对外入口的 A、B 两次请求](#d03-runtime-tests)。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 \
  -run '^Test(TaskCallIDsIndependentTasks|TaskEvidenceIsolation|AskPromptRejected|AskPromptNoTools|DeliveryEarlyStop|RunLoopHistory|RegistryConcurrentReaders|ListTreeConcurrentScopes)$' \
  ./internal/runtime/native ./internal/tools
```

<a name="d03-runtime-tests"></a>

**原生运行入口 · `b27dbb6`**　用 `lark-cli` 核对技术方案修订 157、协作手册修订 29。先写[依赖缺失](../internal/runtime/native/runtime_test.go#L165)和[任务启动](../internal/runtime/native/runtime_test.go#L194)测试，首次编译因缺少 `NewRuntime`、`core.Runtime` 和 `core.Request` 等定义失败。实现后拒绝空接口及装有空函数或空指针的接口。显式空表可以正常缺证收尾。提前取消、无授权、空白问题均在生成前终止。命令参数错误仍由 [prepareAsk](../cmd/repopilot/ask_input.go#L38) 拦截，绕过命令把空白问题直接交给运行时会按内部装配失败返回 `dependency_error`。

[顺序与重叠运行](../internal/runtime/native/runtime_test.go#L33)共用同一实例、真实注册表和 `ListTree`，模型与读目录函数使用离线输入。读取函数总是给出 `compose/`、`schema/` 两个子项。重叠组让 A 停在第二次生成，B 完成后再放行 A。[逐条检查](../internal/runtime/native/runtime_test.go#L126)原始助手消息、工具配对、授权过滤结果、预算和最终定位。

| 任务 | 首轮 ID | 模型收到的消息数 | 两次请求中的模型 / 工具余额 | 第二次工具策略 | 本次唯一证据及交付 |
| --- | --- | --- | --- | --- | --- |
| A | `call_001` 至 `call_012` | 2 → 15 | 6 / 12 → 5 / 0 | `forbidden` | 12 条结果都带 `E1`，只确认 `compose/` |
| B | `call_001` | 2 → 4 | 6 / 12 → 5 / 11 | `auto` | 1 条结果带 `E1`，只确认 `schema/` |

两次任务均为 `answered / complete`。每组 13 次工具读取，未经过真实 GitHub 或目录缓存。A 的 12 项仍串行。这里验证不同任务可以重叠运行，不涉及 D05 的同轮并发调度。

**切片对照**　[快照测试](../internal/runtime/native/runtime_test.go#L252)在同一 goroutine 中先后改写原工具声明、调用方持有的提交和 `Allow`。原实现通过。用临时 `go test -overlay` 每次仅移除一处复制，去掉声明复制会让模型收到改变后的工具名，去掉仓库或 `Allow` 复制分别使本次授权检查返回 `forbidden`。三组均被测试捕捉。未允许调用方在复制进行时并发改写，也未验证共享参数树可变。

**在途取消对照**　临时外部包 `native_test` 只通过对外方法调用。A 同轮先查根目录成功，再查 `compose` 时阻塞。B 也以 `call_001` 查根目录。两次读取都在途时取消 A，再放行迟到结果。A 仅生成一次、读取两次，返回 `failed / cancelled`，可识别 `context.Canceled`，没有半轮证据。B 继续生成，正常交付仅支持 `schema/` 的 `E1`。独立竞态测试随机执行 20 轮通过，另在 `GOMAXPROCS=1` 和 `4` 下复验。临时文件已清理。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -cpu=1,4 \
  -run '^Test(NewRuntime|Runtime)' ./internal/runtime/native
```

**回归范围**　新增 4 个测试函数及 6 个子用例，以上两组调度设置各通过 20 轮。原生包 70 个测试函数、252 个子用例，语句覆盖率 99.2%，`runtime.go` 三个函数均 100%。`go list` 确认生产代码只导入标准库和 `core`。六个包离线竞态测试、`go vet`、`make verify` 通过。本次未接通命令，未做 D03 端到端脱敏回放或真实联调。

<a name="d03-assembly-checks"></a>

**装配前的组件复测**　飞书技术方案修订 157、协作手册修订 29。图册 `4a203e5` 单独核对 229 张图与图源、12 页预览和链接。含未提交运行入口的工作区中，以下离线测试在竞态检测下通过 3 轮，`make verify` 通过。覆盖参数、模型配置、探测、重复注册、授权范围、D02 脱敏回放和运行时隔离。当时尚未验证 `ask` 的请求计数、D03 全链路回放及真实模型闭环。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=3 \
  -run '^Test(PrepareAsk|ChatConfigFromEnv|Doctor(MissingConfig|TextAndNamedTool|InvalidLock|InvalidConfig)|Registry(DuplicateKeepsOriginal|Specs)|ListTree(RejectsBeforeRead|EnforcesLockedScope|BindsEachCall|Navigation|Replay)|Runtime(Isolation|InputSnapshots|Entry)|NewRuntimeDependencies)' \
  ./cmd/repopilot ./internal/tools ./internal/source/github ./internal/runtime/native
```

<a name="d03-assembly-tests"></a>

**命令包依赖装配 · `262f042`，起点 `b27dbb6`**　FR03、FR07。入口是 [executeAsk](../cmd/repopilot/ask.go#L24)，当时的 [main.go](../cmd/repopilot/main.go#L43) 还没有分发 `ask`。测试先因缺少装配函数和输入错误分类编译失败。实现后，在临时清单中选择第二项 Eino，使用合成提交、模型响应和树对象。[拦截器](../cmd/repopilot/ask_test.go#L52)在串行测试中接管默认 HTTP 传输层，结束后恢复。实际调用模型适配器、目录读取器和唯一原生循环，未访问网络。见 [M49 时序图](architecture/v0.1/D03/diagrams/11-runtime.md#d03-m49)。

| [实测请求顺序](../cmd/repopilot/ask_test.go#L79) | 本次核对内容 |
| --- | --- |
| ① 模型 POST | `system` 只绑定 Eino 和指定提交，`user` 保留问题。仅开放 `list_tree`，策略 `auto`，模型返回 `call_001` |
| ② 提交 GET | 按临时锁记录的完整提交定位根树。GitHub 两次请求均不携带模型认证 |
| ③ 根树 GET | 只读一层。允许 `compose/` 和 `schema/`，实得 `compose/` 和 `private/`。交集只有 `compose/` |
| ④ 模型 POST | [四条消息](../cmd/repopilot/ask_test.go#L167)保留助手调用、同号工具结果及 `E1`。核验后得到 `answered / complete`、标准路径句和提交定位，未执行 `doctor` |

**反例**　[输入或配置错误](../cmd/repopilot/ask_test.go#L248)六种情况均无请求，回答为零值。重复注册仍保留原工具，任务规则含清单外的 `private/` 时，即便查根目录也在[读取前拒绝](../cmd/repopilot/ask_test.go#L285)。[已取消的任务](../cmd/repopilot/ask_test.go#L318)有运行编号且零请求。相同的路径句与 `E1` 在未查询时只产生一次模型请求并触发引用错误。另一次先查到 `E1`，最后[误引 E9](../cmd/repopilot/ask_test.go#L144)，仍以 `invalid_output` 终止，带回 `core.ErrInvalidCitation` 和 `E1` 的安全定位，结论为空。

**复核与边界**　补上重复注册前后的对象身份检查，避免只断言错误。请求顺序错乱时提前返回，避免把空请求体交给 JSON 解码器。5 个测试函数和 8 个子用例在以下两种调度设置下各过 20 轮。命令包语句覆盖率 95.4%，`executeAsk` 为 87.5%，`registerAskTools` 为 100%。固定装配不会自然触发重复注册和空注册表两个返回分支。另用临时 `go test -overlay` 分别预注册同名工具、向构造函数传入空指针，两次均在 `Run` 前返回错误，回答为空、HTTP 请求为零。故障注入只用于本次实验，未计入常规覆盖率。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -cpu=1,4 \
  -run '^Test(ExecuteAsk|RegisterAskTools)' ./cmd/repopilot
```

**尚未验证**　内存中的单次工具调用不覆盖命令输出、真实传输、D03 同轮两次调用的脱敏回放或真实模型闭环。

<a name="d03-cli-output-checks"></a>

**输出讨论复测 · `262f042`**　[第三次生成失败](../internal/runtime/native/delivery_test.go#L268)等交付测试与装配测试在 `-race -shuffle=on -count=20 -cpu=1,4` 下通过。临时使用 `go test -overlay` 在 `internal/core` 中用 `encoding/json.NewEncoder` 编码一份合成的失败答复，实际键名包括 `RunID` 和 `StopReason`。一条证据有 18 个键，`Text` 为空时该键仍在，手动填入测试标记后原样输出。当前运行时的 [locations](../internal/runtime/native/delivery.go#L83) 已剔除正文，实验验证的是直接编码的风险。临时测试已清理，命令输出与退出码尚未执行验收。

<a name="d03-ask-json-tests"></a>

**答复 JSON 映射 · `613db0b`，起点 `262f042`**　FR03、FR07。飞书技术方案修订 157 和手册修订 29 与本地一致。测试最初因缺少 `writeAskAnswer` 编译失败。加入[命令包内的映射](../cmd/repopilot/ask_output.go#L45)后，以下八个场景通过。仅第一项从[受控根目录查询](../cmd/repopilot/ask_test.go#L79)取得答复，随后在测试副本中填满内部字段，其余场景按契约构造。

| 输入 | 断言 |
| --- | --- |
| [完整回答](../cmd/repopilot/ask_output_test.go#L43) | 结论包含 `compose/`，根目录定位只含六个公开字段。映射未清空输入中的原文或排名。 |
| [两份同路径材料](../cmd/repopilot/ask_output_test.go#L48) | 假设完整与截断清单分别登记，引用顺序 `E3、E1` 与定位顺序 `E1、E3` 分别保留。 |
| [正常缺证](../cmd/repopilot/ask_output_test.go#L57)及[部分回答](../cmd/repopilot/ask_output_test.go#L63) | 前者保留空数组和缺口，后者保留两条结论、一份 `E2` 定位和含引号、换行的缺口。 |
| [依赖故障和越权](../cmd/repopilot/ask_output_test.go#L76) | 前者保留两个定位，后者沿用运行时已清空的证据。两者结论均为 `[]`。 |
| [未支持的类型](../cmd/repopilot/ask_output_test.go#L114)和[管道读端关闭](../cmd/repopilot/ask_output_test.go#L127) | 第二项类型未知时写入零字节。管道关闭时可用 `errors.Is` 识别 `io.ErrClosedPipe`。 |

**反例与复测**　用临时 `go test -overlay` 分别多写 `evidence[].text`、在结论为空时丢弃定位、将缺口的 nil 切片直接交给编码器。三种改动均被检出，第三种会把 `[]` 变为 `null`。临时文件已清理。正式实现的专项在以下两种调度设置下各通过 20 轮，单跑 `^TestWriteAskAnswer` 时该函数语句覆盖率为 100%。`go vet ./...`、全量离线竞态测试和 `make verify` 通过。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -shuffle=on -count=20 -cpu=1,4 \
  -run '^Test(WriteAskAnswer|ExecuteAsk|DeliveryThirdGenerationFails|DeliveryOutcomes)' ./cmd/repopilot ./internal/runtime/native
```

**当时的验证范围**　写入目标为测试缓冲区或管道。命令分发、标准错误与退出码见后续[进程实测](#d03-ask-cli-tests)。

<a name="d03-ask-cli-tests"></a>

**接通 ask 命令 · 起点 `613db0b`**　FR03、FR07。用 `lark-cli` 复核技术方案修订 157、手册修订 29。新增测试起初因缺少 `finishAsk` 编译失败。接通后从 [runCLI](../cmd/repopilot/main.go#L43) 分发，复用[受控四次请求](../cmd/repopilot/ask_test.go#L90)。本轮未接入新依赖，未调用真实模型或 GitHub。

| 验证入口 | 实际结果 |
| --- | --- |
| [本地拒绝](../cmd/repopilot/ask_command_test.go#L21) | 参数、版本、清单、配置共六例，均为零请求、零字节标准输出、无运行编号，退出 2。 |
| [命令调用](../cmd/repopilot/ask_command_test.go#L55) | 完整和部分回答都经过两次生成、一次实际工具执行和两次 GitHub GET，返回 0 和 4。缺证返回 0。查后误引或未经查证直接猜中返回 5，只有前者保留 `E1` 定位。两次纯文本退出 3，越权退出 5。取消和截止均零外呼，保留编号并退出 4。 |
| [异常兜底](../cmd/repopilot/ask_command_test.go#L140)和[写入失败](../cmd/repopilot/ask_command_test.go#L170) | 未知装配故障和未知状态退出 3。写入器报告接收一半后失败，完整回答、依赖故障、预算耗尽均退出 3。越权和被包装的引用错误保留 5。五种情况各只写一次，未泄露错误原文。 |

**编译后的进程实验**　macOS、Go 1.27.4。用 `go build` 构建临时二进制，使用仓库清单、合成配置和回环地址上的 HTTP 模拟服务。标准输出接临时文件时，非法参数、正常缺证、HTTP 503、直接猜测引用、请求在途收到 SIGINT 分别退出 2、0、3、5、4。非法参数零请求，其他各请求一次。启动后的每份 JSON 都能解析，运行编号与标准错误相同。单次中断为 `failed / cancelled`。

**两种管道故障**　读端提前关闭时，临时用 `go build -overlay` 去掉 `SIGPIPE` 处理作为对照，进程被信号 13 终止。正式版本的正常缺证、HTTP 503、引用错误都另报写入失败，分别退出 3、3、5。另一组让下游保持打开却停止读取，合成 512 KiB 的缺口文本填满管道。第一次实现中两次 SIGINT 后仍阻塞，关闭读端才退出。原因是写入不检查上下文，原先要等 `run` 返回才停止监听。改用 [context.AfterFunc](../cmd/repopilot/main.go#L32) 在首次中断后恢复系统处理，复测第一次中断后仍阻塞，第二次由信号 2 终止。强制终止不能保证 JSON 完整。临时程序与输出已清理，信号实验独立于 Go 单测。

```sh
GOPROXY=off RP_LIVE=0 go test -mod=readonly -race -count=20 -cpu=1,4 -shuffle=on \
  -run '^Test(Run|FinishAsk|WriteAskAnswer|ExecuteAsk|Doctor)' ./cmd/repopilot
```

**回归范围**　命令专项两组调度设置各过 20 轮。命令包单测语句覆盖率 94.7%，`run`、`runDoctor`、`finishAsk` 和 `askExitCode` 均为 100%。单测未执行 `main`，上面的进程实验未计入覆盖率。六包离线竞态测试、`go vet` 和 `make verify` 通过。D03 同轮双调用脱敏回放未验收。真实模型闭环未执行，`make doctor` 仍报告三项配置缺失。

<a name="d03-readability-tests"></a>

**项目结构与可读性 · 起点 `6536d3f`**　D03 · FR01、FR03、FR07 · `feat/d03-react-loop`，接手时工作区干净，进度最近提交与起点一致。复核飞书技术方案修订 157、手册修订 29，与本地一致。范围为[项目结构](PROJECT_STRUCTURE.md)、阅读入口、后续维护规则、内部命名和注释。原有测试只同步标识符，不改断言、配置、接口或技术方案。

- **如何查找旧名称**　命令包 `run` 改为 [runCLI](../cmd/repopilot/main.go#L43)，原生任务的 `run` 改为 [runAndBuildAnswer](../internal/runtime/native/delivery.go#L29)。`preparedCall` 改为 `boundToolCall`，`toolMessage` 改为 `recordEvidenceAndBuildMessage`。探测返回的模型 ID 和工具调用 ID 分开命名，提交 SHA 与树 SHA 也分别标明。历史图册保留原名。
- **导航和图**　按 `go list -json ./...` 逐条比对六包之间的 9 条生产导入，检查文档链接和锚点，确认总览覆盖全部 47 个生产 Go 文件。实际渲染三张 Mermaid 图。初稿的异常返回线交叉，改为标明两处再次生成，重复失败路径放到图下说明。用 `go doc` 检查运行入口和工具执行的注释图。
- **行为和回放**　逐条运行[文档命令](PROJECT_STRUCTURE.md#checks)，11 个顶层测试通过。覆盖版本错配零请求、按原 ID 回填、越权丢弃半轮、误引退出 5、目录事实与 D02 根目录样本。用 Go 标准库 `go/scanner` 对比起点与修改后的 24 个 Go 文件，忽略注释后 24,487 个词法单元逐位核对，仅非导出标识符不同。另用 `RP_LIVE=0 go test -mod=readonly -race -count=1 ./...`、`go vet -mod=readonly ./...` 和 `make verify` 复核，六包通过。
- **未测边界**　没有访问真实模型或 GitHub。`make doctor` 仍提示三项 Chat 配置缺失。包内双调用测试不能替代 D03 同轮两次调用的端到端脱敏回放，下次从核对第二次模型请求的两条结果开始。

<a name="d03-structure-figures"></a>

**项目结构图文复验 · 起点 `f92b956`**　D03 · FR01、FR03、FR07 · `feat/d03-react-loop`。保留工作区已有的提示词 v4、联调和报告改动。原来的导入图能说明谁依赖 `core`，但读者很难据此判断谁调用模型、谁读仓库。这次只改[项目结构与调用链](PROJECT_STRUCTURE.md)、配套图源与成图及本记录。参考[DevFlow 的分层与编号分栏](https://www.xiaolincoding.com/project/devflow.html#项目架构)，用同一个根目录问题分别讲清职责、五步查证、循环分支和[双调用对照](PROJECT_STRUCTURE.md#batch)。导入图和时序图保留在对应的展开区。

- **读图核对**　用 `go list` 核对六包之间的 9 条生产导入。在本地渲染 Markdown，复查 740 像素正文和 390 像素深色视口下的四张图及两处可展开的 Mermaid。调整证据编号处的行距后，四份 SVG 均无文本框重叠，按两倍尺寸重绘与对应 PNG 一致。
- **离线验收**　在独立的提交快照中执行[文档命令](PROJECT_STRUCTURE.md#checks)，15 个顶层测试通过。工作区另有 6 个未随图文提交的联调断言与拒绝回放测试，也已通过。第二项传 `compose` 时回填两条结果，答复只引用 `E1`。传 `compose/` 时第二项被拒绝，未发起第二次模型请求，答复无证据，退出 5。`RP_LIVE=0 make verify` 和 `go vet ./...` 通过。本轮没有发起真实模型或 GitHub 请求。

<a name="d03-replay-boundary-tests"></a>

**双调用错配实验 · 基线 `0728b61`**　分别用临时 `go test -overlay` 在[写入历史之前](../internal/runtime/native/tool_round.go#L113)交换两条结果的一个字段，保持原始助手调用和正式证据表不变。以下结果来自不同职责的现有测试，未改仓库源码。

| 临时改动 | [TestDeliveryOutcomes](../internal/runtime/native/delivery_test.go#L69) | 检出故障的断言 |
| --- | --- | --- |
| 仅交换 `ToolCallID` | 通过。模拟模型按脚本返回候选，交付环节仍可核实证据 | [TestRunLoopHistory](../internal/runtime/native/loop_test.go#L95) 的同参双调用按预期失败。两项都返回 E1，第一条结果的 ID 已变 |
| 仅交换 `Content` | 通过。候选和证据表都没变 | [TestRunToolRoundListTree](../internal/runtime/native/tool_round_test.go#L99) 的第二项缺参用例按预期失败。第一项本应是 `OK`，却收到 `BAD_ARGS` |

**复测范围**　覆盖前和清理后，`GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -run '^Test(RunLoopHistory|DeliveryOutcomes|AskPromptHistory|RunToolRoundListTree|ToToolResultMessage|RunAsk|ExecuteAsk)$' ./internal/runtime/native ./internal/model ./cmd/repopilot` 均通过。`make verify` 离线通过。[消息数测试](../internal/runtime/native/prompt_test.go#L87)检查模型接口的输入，当时的命令包 HTTP 断言只覆盖一项调用。该实验没有验收端到端配对，后续结果如下。

<a name="d03-ask-replay"></a>

**同轮双调用端到端脱敏回放 · 起点 `0728b61`**　D03 · FR03、FR07 · `feat/d03-react-loop`。保留此前未提交的[回放四问](#d03-replay-exercise)与[错配实验](#d03-replay-boundary-tests)。`lark-cli` 核对方案修订 157、手册修订 29，与本地一致。[TestAskReplay](../cmd/repopilot/ask_replay_test.go#L22)从 [runCLI](../cmd/repopilot/main.go#L43) 读正式锁清单，执行 `ask` 到命令输出。首次编译时旧断言只接受是否为第二次请求的布尔值，无法表达两个调用。改为按顺序传入[每项调用和证据的预期值](../cmd/repopilot/ask_test.go#L154)，单调用测试同步复用。生产代码、接口和依赖未变。

**样本与边界**　模型两次响应均由测试固定。提交、根树沿用 D02 的[脱敏样本](../testdata/github/)。[子树样本](../testdata/github/eino_compose_tree.json)按 Eino `2a53e467` 的 Git 目录元数据生成，树号 `b66406f4` 与根树中的 `compose` 一致，逐项比对 58 个文件名、类型、模式和对象编号。样本不含源码，测试无需访问相邻仓库。两类客户端的 HTTP 请求都由[内存传输层](../cmd/repopilot/ask_test.go#L37)处理，核对方法、地址、鉴权、截止时间、顺序和总数。额外请求会使测试失败，缺少样本直接停止。

| 同一条助手消息中的两项调用 | 两次模型 POST 之间的匿名 GET | 第二次 POST 中的两条结果 |
| --- | --- | --- |
| `call_001` 查 `.`，`call_002` 查 `compose` | 3 次。先取提交和根树，第二项[复用提交到根树的映射和根树](../internal/source/github/tree.go#L69)，只再取子树 | `call_001 → E1`，根树 25 项经过滤保留 6 项。随后 `call_002 → E2`，子树 58 项，含 `tool_node.go` |
| `call_002` 查 `.`，`call_001` 也查 `.` | 2 次。只取提交和根树，第二项不再发 GET | 按原顺序 `call_002 → E1`、`call_001 → E1`。两条结果都包含同一份完整的 6 项清单 |

**共同断言**　[第二次模型请求](../cmd/repopilot/ask_test.go#L207)的消息数由 2 变为 5，提示余额由 6 / 12 变为 5 / 10。保留原问题、非空助手正文、工具名、原始实参字符串和两条调用 ID。逐条核对结果角色、对应 ID、状态、证据编号、仓库、锁定提交、目录和完整可见项。两组都以 `answered / complete` 退出 0，诊断和答复的运行编号一致。[最终答复](../cmd/repopilot/ask_replay_test.go#L101)只引用直接证明 `compose/` 的 E1，提交为 `2a53e467b071335fc9010f829f7a9aae76743668`。

**反例实验**　用临时 `go test -overlay` 每次只注入一种故障，11 组分别触发预期断言。覆盖文件已清理。下表记录故障模拟，未发现需要修改生产代码的问题。

| 注入位置 | 故障与检出依据 |
| --- | --- |
| [轮次写入前](../internal/runtime/native/tool_round.go#L113) · 9 组 | 交换 ID、交换正文、少一条、多一条、第一条覆盖第二条、按编号排序、丢助手正文、改实参空白、少扣一次工具额度。分别由调用编号、解码后的正文、消息数量、原始助手内容和预算断言检出。即便固定答复仍通过校验，测试也失败 |
| [适配层](../internal/model/message.go#L123) · 1 组 | 构造 SDK 消息时把两条 ID 都写为 `call_001`。循环内配对正确，第二次 HTTP 请求的第二条工具结果错配 |
| [目录缓存](../internal/source/github/tree_cache.go#L37) · 1 组 | 禁止保留已读取的树。第 4 次请求应取子树却重复取根树，被固定 URL 断言检出 |

**复测**　`GOPROXY=off RP_LIVE=0 go test -mod=readonly -count=1 -v -run '^TestAskReplay$' ./cmd/repopilot` 两组通过。连同原单调用、启动与引用异常用例，命令包专项用 `-race -count=20 -cpu=1,4 -shuffle=on` 通过。六包离线竞态测试、`go vet -mod=readonly ./...`、`make verify` 和 D02 根目录回放通过。D02 真实 GitHub 用例按开关跳过。`make doctor` 缺三项 Chat 配置，未请求真实模型，未验收本人独立讲解。

<a name="d03-live-proof-tests"></a>

**真实闭环验收讨论 · 离线对照**　`f92b956` 上以 `GOPROXY=off RP_LIVE=0`、`-mod=readonly -count=1` 复跑两组现有测试。[TestRunAsk](../cmd/repopilot/ask_command_test.go#L55) 的根目录有据、查证后误引和猜中仍无依据均通过。直接猜中并引用不存在的 E1 时退出 5，答复无证据。[TestDeliveryStopAfterEvidence](../internal/runtime/native/delivery_test.go#L152) 的生成超时、本次无效引用和第二轮越权均通过。前两项失败时保留 E1，越权时隐藏定位。六个用例验证的是验收判断依据。`make doctor` 仍缺三项 Chat 配置，该阶段未执行真实模型验收。随后已完成[独立联调](#d03-live-results)。

<a name="d03-live-results"></a>

#### 真实模型、命令和离线反例分开验收

**范围**　起点 `f92b956`，FR03、FR07。按[方案修订 157](feishu/TECHNICAL_PLAN.md#L833)使用“查询根目录并列出 compose 所在路径”和 `cloudwego/eino@2a53e467b071335fc9010f829f7a9aae76743668`。手册修订 29。测试只输出脱敏摘要。下表每行都是独立任务，次数不跨行相加。GET 指本任务的匿名 GitHub 成功读取。

| 运行 | 模型 POST | 工具执行 | GET | 结果与判断依据 |
| --- | --- | --- | --- | --- |
| v3 首次联调 | 1 | 2 | 2 | `failed/forbidden`。已知整轮没有回填，仅凭总数不能还原哪项被拒绝或具体路径 |
| v3 增加路径类别后复测 | 1 | 2 | 2 | 第一项根目录 `OK`，第二项尾随斜杠 `FORBIDDEN`。第二项未读取子树，结果未进入后续请求。具体路径未记录 |
| v4 专项联调 | 3 | 1 | 2 | `answered/complete`。只有一轮工具。按[生成循环](../internal/runtime/native/loop.go#L73)和每次生成一次 POST 的断言可推知第二次生成返回的首份候选存在格式问题，第三次生成用于修正。未保存原始候选，无法确定具体格式问题 |
| v4 指定的实际 CLI | 未采集 | 未采集 | 未采集 | 进程正常退出。`answered/complete`，一条结论、一份根目录定位、零缺口，标准错误与 JSON 的运行编号一致 |
| v4 全量联调中的 `TestAskLive` | 2 | 1 | 2 | `answered/complete`，未修正格式。模型在 `auto` 下自主请求根目录，原助手消息和同号工具结果通过逐项核对，结论引用对应的锁定提交 |

**本次请求如何变化**　两次成功的观察中，第一次请求只有 `system` 和 `user`。工具收到根目录参数，读取指定提交和根树 `0c8042133737f262f8c767372f5fd8267456ab98`，返回的授权清单有完整一行 `compose/`。第二次请求有四条消息，新增原 `assistant` 调用与对应的 `tool` 结果。需修正格式时第三次仍为四条消息，只改本轮系统要求和工具策略。没有把错误候选加入历史，也没有重新执行目录工具。实际命令输出的结论为 `存在路径「compose/」`，它引用的 `tree` 定位指向 `.` 和上述完整提交。

**真实命令与配置**　原终端 `make doctor` 缺三项 Chat 变量，裸环境显式开启的测试按规则跳过。仅给子进程提供本机已有的三项 Chat 配置后，`make doctor` 离线检查通过。先执行 [TestAskLive](../cmd/repopilot/ask_live_test.go#L29) 专项，再执行 [指定的 `go run ./cmd/repopilot ask` 命令](../README.md#ask-cli)。依照[联调约定](feishu/TECHNICAL_PLAN.md#L1488)运行 `RP_LIVE=1 go test -count=1 -v ./...`，六包通过，`TestAskLive` 和 D02 的 `TestListTreeLive` 均明确显示通过。没有导出调用 ID、实参、密钥或会话原文。通过只能证明这几次可观察的交互，不能保证每次生成都遵守提示。

**改动与回归**　[提示词测试](../internal/runtime/native/prompt_test.go#L34)先在 v3 上发现缺少调用建议。v4 区分展示名与查询实参，仅在允许工具时加入定位建议。授权、工具策略、协议和多调用能力不变。[同轮越权回放](../cmd/repopilot/ask_replay_test.go#L160)用合成的 `.` 和 `compose/` 参数复现拒绝，调整前后均只发生一次模型请求和两次目录相关 GET，退出 5，零结论、零定位。它演示同类错误，不据此推断真实第二项的目录名。

**验收代码也要有反例。** [多轮对照](../cmd/repopilot/ask_proof_test.go#L16)使用四次固定生成、三次同目录工具执行、两次 GET 和一份证据，最后一次是禁用工具的格式修正。[错配检查](../cmd/repopilot/ask_proof_test.go#L56)拒绝强制调用、原调用改号、结果错号、清单变更、证据改号、少填和多填。[诊断测试](../cmd/repopilot/ask_proof_test.go#L102)核对固定类别，缺少请求副本或 GitHub 携带认证头均禁止转发。

**审查后的补测**　如果原请求和回填一起重号，单看第 i 项与第 i 条结果仍能匹配。绕过生产预检构造[同轮与跨轮重号](../cmd/repopilot/ask_proof_test.go#L151)，原观察器两例均漏检。[每次扫描完整历史](../cmd/repopilot/ask_live_test.go#L313)时从空集合核对一次，两个反例均被检出，下一次 POST 重发相同历史仍合法。生产[任务级查重](../internal/runtime/native/call_ids.go#L53)未改变。这条测试专用断言在全量联调后补入，使用离线反例验证。

**离线回归**　[双调用回放](#d03-ask-replay)两组通过。命令、观察器、回放和提示词专项 `-race -count=20 -cpu=1,4 -shuffle=on` 通过。六包 `go test -mod=readonly -race -count=1 ./...`、`go vet -mod=readonly ./...` 和 `make verify` 分别通过。离线设置 `GOPROXY=off RP_LIVE=0`，联网测试的跳过不计入真实验收。本人独立讲解仍待完成。

<a name="d03-ask-env"></a>

**新终端查询 flow 提示缺少模型配置**　上次联调只向验收子进程注入了三项变量，无法改变另一个终端的环境。保留本地 `.env`、在进程环境中移除这三项后，`go run ./cmd/repopilot ask` 复现缺少变量和 `exit status 2`。[chatConfigFromEnv](../cmd/repopilot/config.go#L11) 通过 `os.Getenv` 取值，[executeAsk](../cmd/repopilot/ask.go#L30) 在装配模型和工具之前返回，此时尚未查询目录。

**处理与复测**　[使用教程](../README.md#usage)分开说明首次填写配置与新终端加载。对自己维护的可信配置，用 `source` 设置当前 shell 变量，用 `export` 让随后启动的进程继承。直接取 README 中的命令，在没有预先导出 Chat 变量的 zsh 和 Bash 下分别通过 `make doctor`。在同一 zsh 会话实际查询 Eino 锁定提交的 `flow`，进程退出 0，答复为 `answered/complete`，结论 `存在路径「flow/」` 引用一份根目录证据，提交与输入一致，零缺口。Bash 仅做离线配置检查。未变更程序配置行为或私有配置文件。

<a name="d03-oral-checks"></a>

**独立讲解核对 · 离线**　复跑[同轮两项与状态](../internal/runtime/native/tool_round_test.go#L24)、[中止后保留上一轮](../internal/runtime/native/tool_round_test.go#L197)、[修正预算](../internal/runtime/native/correction_test.go#L165)、[模型请求历史](../internal/runtime/native/loop_test.go#L35)、[交付分支](../internal/runtime/native/delivery_test.go#L22)、[双调用回放](#d03-ask-replay)和[第二项越权](../cmd/repopilot/ask_replay_test.go#L160)等用例，均通过。未重新请求真实模型。

**固定问题与三份候选**　用临时 `go test -overlay` 在命令包中复用内存传输替身和已锁定的提交、根树样本。问题始终要求查询 `compose`。首轮一次 `list_tree` 查根目录，核对第二次模型请求的四条消息和含六个可见项的 E1。最后一次响应固定引用 E1，`unknowns` 为空，只替换标准句中的路径。以下结果来自 `runCLI`，临时用例已清理。

| 候选路径 | 交付结果 | 结论数 / 缺口数 | 是否满足指定问题的路径要求 |
| --- | --- | --- | --- |
| `compose/` | `answered/complete` | 1 / 0 | 是 |
| `flow/` | `answered/complete` | 1 / 0 | 否，路径真实但答非所问 |
| `missing/` | `abstained/insufficient_evidence` | 0 / 1 | 否，E1 未列出该项 |

三组均退出 0。退出码只能区分运行结果类别，[固定问题的目标](#d03-relevance)须单独核对。这是受控反例，不能推断真实模型出错的频率。

<a name="d03-learning"></a>

### 学习与自测

#### 1. 工具已经返回目录，第二次请求还需携带什么？

**正确答案**　保留系统要求、用户问题和包含调用列表的助手消息，用 `tool` 消息携带执行结果并引用原 ID。再把完整历史传给模型。

**注意事项**　助手可同时给出正文和调用。只保留正文会丢失请求。`ToolResult` 只描述工具执行结果，角色和调用 ID 由外层提供。

#### 2. 保留工具结果和调用 ID，能否删除原始助手请求？

**正确答案**　不能单独删除。编号需要指向历史中的具体请求，原请求提供函数名、参数和同轮调用列表。

**注意事项**　检验时使用两份内容不同的结果，交换 ID 后应能检测错配。只数消息或检查编号非空会漏掉这个错误。

#### 3. 第二次生成前，哪些信息必须延续？

**正确答案**　在同一次查询内保留授权、历史、证据和剩余预算。首次查询根目录后，任务历史从一条增加到三条，实际请求从两条增加到四条，新增的助手请求和工具结果必须一同进入下次请求。

**注意事项**　预算上限是配置，剩余额度随请求消耗。任务状态应由本次查询持有，不能让复用同一客户端的下一个用户请求继承。

#### 4. 模型有正文且没有返回错误，可以结束查询吗？

**正确答案**　先核对结束原因与调用列表。有调用时进入工具处理，自然结束且无调用时校验候选答案，截断正文不能作为完整回答交付。

**注意事项**　沿[单轮判断流程图](#d03-branch)核对本轮去向，再查[错误分类](#d03-reply-errors)。正文非空、调用列表为空、JSON 可解析和证据充分是不同条件。

#### 5. 同轮两个 list_tree 请求，应该在什么时候校验 ID？

**正确答案**　先校验整轮 ID，再执行第一项。缺失、空白或重复时拒绝整批，不执行工具、不发送半轮历史。同名同参但 ID 不同时保留两次请求，按原顺序各回填一条关联原 ID 的 `tool` 消息。

**注意事项**　边检查边执行可能在发现第二项有误前消耗 GitHub 配额。[自动循环测试](#d03-loop-tests)已核对无效编号时查表和执行均为零。对有效批次应核对每个 ID 与正文，命中缓存仍须完整回填。见[同轮反例](#d03-call-ids)。

#### 6. 同一次 ask 跨轮复用编号与独立查询同号，如何区分？

**正确答案**　按[任务内唯一的约定](#d03-id-scope)，同一次查询跨轮检查已接纳的 ID，独立查询各自维护集合。查询开始时创建，整批通过后在执行前统一登记，任务结束时释放。

**注意事项**　整批校验失败不应留下部分编号。区分同一次调用的内部重试与模型新提出的调用。跨轮查重和任务隔离已通过单元测试，[循环专项](#d03-loop-tests)已验证下一轮复用旧 ID 会被拒绝。

#### 7. 谁把工具结果变成下一轮的消息？

**正确答案**　原生循环用原调用 ID 和结果组成 `core.Message`，以 `tool` 角色追加到历史。模型适配器再把已有消息转换成服务商请求。

**注意事项**　工具只接收上下文、授权和参数。即使两份结果完全相同，也要随各自的 ID 分别回填。

#### 8. 根目录结果只保留成功摘要，足以定位 compose 吗？

**正确答案**　摘要只说明列目录成功。正文还需保留状态、重试与截断标记，以及能核对仓库、版本、目录和可见子项的证据。调用 ID 关联请求，证据 ID 支持结论。

**注意事项**　按可见条目限制长度，保留截断标记。直接切断 JSON 可能破坏结构，额外摘要可能漏掉路径。不能从截断列表推断缺项不存在。

#### 9. 工具因缺少 path 返回 BAD_ARGS 时怎样处理？

**正确答案**　用原 ID 回填错误码和安全的字段提示，不生成成功证据。预算允许时可修正一次，新调用另用新 ID。

**注意事项**　即使 `err == nil` 也要检查 `Code`。`Retryable` 不授权无限重试。越权和调用方取消都要终止。

#### 10. 两次同名同参调用可否共用 E1？

**正确答案**　同一任务内，目录类型、仓库、锁定提交、目录、授权后可见文本和截断状态一致即可共号。两个调用 ID 仍分别回填。

**注意事项**　同一棵树经不同授权过滤可能得到不同清单。即使清单文本相同，也要检查完整性。

#### 11. 谁分配证据编号？

**正确答案**　`list_tree` 提供已过滤的目录事实，`native` 按任务统一编号。先在副本上分配，成功构造整条消息后才更新表。

**注意事项**　工具若各自从 `E1` 起号，模型在同一任务引用 `E1` 就可能指向多个来源。空集、可回填失败和转换错误不消耗编号。

#### 12. 一个已登记的证据编号能保证结论正确吗？

**正确答案**　反查成功只证明本次任务登记过这份证据。应再结合来源、正文和完整性核对具体结论。目录能证明 `compose/` 存在，无法证明某个函数的实现。

**注意事项**　一次 `ask` 的各轮共用一份证据表。另一次提问即使出现同号也要查自己的表。

#### 13. 剩余一次工具额度，能否启动同轮两次调用？

**正确答案**　整轮不启动，不登记新调用 ID、不扣工具额度。停止原因为 `budget_exhausted`，已发生的模型请求仍计数。

**注意事项**　同名同参仍是两次工具调用。命中缓存只减少 HTTP 请求，不能减少应配对的结果数。

#### 14. 第二个工具名未知，第一项能执行吗？

**正确答案**　D03 先检查整批。名称未开放或已声明却查不到实现，都拒绝整批，原始下标与错误类别交给调用方。预检失败不生成工具消息。

**注意事项**　仅为第二项回填会留下第一项未配对。若未来允许模型修正，须设计完整的逐项结果或合法的重新请求路径。

#### 15. 路径权限何时能判断？第二项越权还能继续吗？

**正确答案**　工具在读取前校验范围，数据源在逐层定位和收到响应时仍可能拒绝。`FORBIDDEN` 应直接终止，保留已发生的消耗，不发半轮消息，不扩大授权。

**注意事项**　区分工具已执行、已读目录与已发网络请求。403 带限流信号时应单独识别。已验证工具轮次停止，完整模型循环另验。

#### 16. 两个工具都进入 Execute，第二项失败，五次额度还剩多少？

**正确答案**　还剩三次。第二项缺少参数或权限不足都已发起工具调用。若首项执行中取消且第二项未启动，则还剩四次。

**注意事项**　工具额度、模型额度和实际 HTTP 请求分别计数。调用 ID 在整轮预检通过时已经登记。见[同轮双调用的完整题干与六项对照](#d03-state-exercise)。

#### 17. 哪些状态要等整轮完成才能写入？

**正确答案**　可发送的历史与正式证据表一起更新。首项新取得 `E1`，第二项返回 `BAD_ARGS` 时，按原顺序追加助手及两条工具消息，并发布 `E1`。若第二项越权，终止并丢弃本轮暂存内容。

**注意事项**　原始助手对象保持不变与是否追加到历史是两件事。此前完整轮次的旧证据仍然有效，已发生的读取不会因本轮中止而撤销。`BAD_ARGS` 可以回填，在预算内只允许修正一次。见[四类状态的更新时间与反例](#d03-state-timing)。

<a name="d03-budget-exercise"></a>

**第 18–21 题共用场景**　同一次 `ask` 要求查询 Eino 根目录并定位 `compose/`。上限为 6 次模型请求、12 次工具调用，已发 5 次模型请求，工具还剩 8 次，已有部分证据。以下区分[方案约束](feishu/TECHNICAL_PLAN.md#L616)和[包内已采用的收尾策略](#d03-model-budget)。

**题设与实测**　模型余 1 次、工具余 8 次是给定的起始状态。当前循环每次继续前至少执行一次工具，尚无只重试模型的分支。从 6 / 12 开始连走五轮、每轮一次工具，实测第六次请求前余 1 / 7。两种余额下都应保留最后一次生成机会。

#### 18. 第六次请求还允许调用工具吗？选 Auto 还是 Forbidden？

**正确答案与取舍**　普通轮次用默认的 `ToolChoiceAuto`。当前循环在第六次保留声明并传 `WithToolChoice(core.ToolChoiceForbidden)`，把完整历史交给模型。后续系统提示词还要要求它根据已有证据回答，缺什么写入 `unknowns`。`Auto` 仍可能直接回答，也可能再次请求 `list_tree`。后一条路径需要第七次模型请求才能用上新结果。选择禁用工具的代价是少一次补查机会。

**注意事项**　[已有声明时禁用映射为 none](../internal/model/tool_choice_test.go#L23)。应用在[执行前](../internal/runtime/native/loop.go#L87)检查 `canCallTools`，若为假则直接拒绝整批。仅把 [AllowedToolNames](../internal/core/model.go#L33) 留空，在自动模式下仍允许全部已声明工具。预留最后一次回答机会是项目选择，方案约定了[工具选择的语义](feishu/TECHNICAL_PLAN.md#L645)。

#### 19. 若第六次仍允许工具，执行完成后已无模型额度，怎么办？

**正确答案**　结束本次 `ask`，不能发第七次请求。D03 没有暂停后补充额度再恢复的机制。假设本轮仅调用一次工具并已完整回填，模型额度为 0，工具额度从 8 降到 7。保留已接纳的 ID、实际消耗、完整历史和正式证据，用于本次任务收尾。按[终止规则](feishu/TECHNICAL_PLAN.md#L684)报告 `budget_exhausted`，说明已有依据及缺口。写入任务历史不等于模型已读到结果，也不意味着跨任务持久化。不能将目录返回值包装成模型已经给出的答案。

**注意事项**　若还没开始执行，建议先判断是否还有生成机会，避免启动模型无法使用的调用。若该轮已禁用工具却收到调用，应拒绝违规请求。若第六次直接返回可验证的完整答案，则按正常答案处理。区分“刚好用完”和“因预算不足无法继续”。

#### 20. 若工具额度恰好用完，模型还有额度，要立即终止吗？

**正确答案**　工具额度恰好用完时仍可生成答案。若上一轮已经完整写入，任务仍有效，禁用工具并使用剩余模型额度收尾。例如第五次请求后工具余额从 1 降到 0，`E1` 已能证实 `compose/`，第六次只需读历史。证据不够时按[输出约定](feishu/TECHNICAL_PLAN.md#L676)写明缺口，没有可支持的结论则 `claims=[]`。若必须补查却受预算阻断，应说明预算限制。

**注意事项**　只剩一次工具额度却收到两项请求，已触发整轮超额拒绝，不能拆批或追加请求绕过限制。越权、任务取消、依赖故障等已有停止原因优先处理。工具余额为零本身无法证明答案完整，也不能据此推断正常查证后没有依据。

#### 21. 模型额度在调用 Generate 前扣，还是成功返回后扣？

**正确答案**　外层先检查上下文、剩余次数及本层能判断的请求条件。决定发起时，在调用 `Generate` 前扣一次。进入第六次调用时余额从 1 变成 0，仍要处理这次返回。超时、请求失败或回复无效都不返还已用次数。若外层在调用前已因取消退出，余额仍为 1。

**注意事项**　只在成功时计数会让连续失败绕过上限。每次修正或重试都消耗对应预算。一次 `Generate` 与实际 HTTP 次数要分开观测，[D01 适配器](../internal/model/generate.go#L24)可能在本地构造请求时失败，发送时设 30 秒上限并禁用 SDK 自动重试。工具额度只在进入 `Execute` 前另扣。若第六次请求超时，保留超时原因，不能因剩余次数为零而覆盖它。

**验证范围**　[可控模型和本地 HTTP 实验](#d03-loop-tests)已覆盖第六次正常返回候选、禁用后仍返回调用、工具余额为零、整轮超额、请求前取消和调用失败。最终答案与对外停止原因仍待验收。以上为自测整理，D03 本人独立讲解尚未验收。

<a name="d03-correction-exercise"></a>

**第 22–25 题共用场景**　同一次 Eino 根目录查询，初始 6 次模型请求、12 次工具调用。第一轮 `call_001 → list_tree({})` 缺少路径，第二轮 `call_002 → list_tree({"path":123})` 类型错误。假设第三轮仍收到 `call_003 → list_tree({"path":"."})`。详见[状态表](#d03-correction)与[修复前后结果](#d03-correction-tests)。

#### 22. 第三次实参正确，模型与工具预算也有剩余，还能执行吗？

**正确答案**　不能。第二轮已用掉唯一一次修正机会。修正仍失败时按 `call_002` 回填字段提示，`retryable=false`。第三次生成只允许回答，若仍发起工具调用，就在查表前拒绝。保留两个已接纳的编号和两条失败结果，模型剩 3 次，工具剩 10 次。

**注意事项**　参数正确、调用在本轮被允许、目标路径已授权是不同条件。若第三次正常给出候选答案，已查明的部分仍可用于回答。没有根目录证据时应说明缺口，不能猜测 `compose/`。

#### 23. 修正次数按调用 ID、工具名、参数还是任务计算？

**正确答案**　D03 按本次 `ask` 共享一轮。出现可修正的完整反馈后，下一批实际启动的工具调用使用这一次机会。直接给出答案不消耗。修正成功后还可正常查询，但不重置修正额度。

**注意事项**　新请求必须使用新 ID，参数本应允许改变。只按 ID 或参数计数会漏掉连续错误。按工具名可隔离不同工具，但同名工具可以查不同目录。当前范围是应用的取舍，后续多工具场景须重评。

#### 24. 第一轮两个请求同时返回 BAD_ARGS，消耗几次修正机会？

**正确答案**　本轮消耗两次工具额度，回填两条独立的 `tool` 消息。模型刚看到这批错误时还没有实际修正。若下一批通过预检并启动，整批共消耗一次修正机会，可以同时提交两个新 ID。

**注意事项**　执行第二项时模型还没收到第一项的错误。按每个错误扣减会提前用掉修正机会。即使允许修正，也须重新核对整批预算和编号。

#### 25. 能否根据工具名和 assistant.content 判断新请求在修正哪一次旧调用？

**正确答案**　不能可靠判断。助手正文可为空，也可改写。当前 `ToolCallID` 只把工具结果关联到发起本次请求的助手调用。应用依据结构化的 `ToolResult.Code`、已完成的反馈轮次和下一次实际执行计数，无需猜测新旧请求的语义关系。

**注意事项**　即便模型声称“这是一次全新的查询”，也不能解锁已用过的额度。反过来，下一次独立查询也可能占用修正机会。若将来要精确到某项，需有可验证的关联信息。以上为自测记录，独立讲解仍待验收。

<a name="d03-tool-retry-exercise"></a>

**第 26–29 题共用场景**　同轮 `call_001` 查 Eino 根目录，`call_002` 查 `compose`。首项单次读取超时，工具允许重试，父任务仍有效。参见[两组消息流转](#d03-tool-retry)。

#### 26. 初始工具余额为 2，首项超时后只剩 1 次，应当重试吗？

**正确答案**　跳过重试。两个调用已通过预检，剩下的一次留给第二项。首项暂存 `TIMEOUT`、`retryable=false`，继续执行第二项，整批完成后一起回填。

**注意事项**　判断时首次尝试已经扣费。只有 `remaining > unstarted` 才有富余额度。初始为 3 时，首项后还剩 2 次，若时间允许，可先重试一次，再执行第二项。父任务终止或越权时不再继续。

#### 27. 重试需要重新登记或更换 ToolCallID 吗？

**正确答案**　应用内部重试沿用 `call_001`、原实参、授权和已查到的实现。重新创建单项上下文，无需模型再次生成，也不再登记 ID。

**注意事项**　模型在收到 `BAD_ARGS` 后更正参数属于下一个请求，使用新 ID。把第一次尝试已经超时的子上下文传给重试，会使重试一开始就已过期。

#### 28. 首次超时，第二次成功，要回填几条消息、登记几份证据、扣几次额度？

**正确答案**　对 `call_001` 只回填一条成功的 `tool` 消息。根目录查询首次取得有效清单时登记一份证据。两次实际执行扣两次工具额度，内部重试不额外扣模型额度。`call_002` 仍单独配对。

**注意事项**　首次超时不会产生证据。再次超时也只回填一条最终 `TIMEOUT`。若重试遇到越权或任务终止，整轮不交付，已消耗次数保留。

#### 29. 谁决定是否重试，为什么？

**正确答案**　原生循环掌握整个批次、父任务、授权和两项预算，由它安排退避和重试。工具负责识别可恢复的单项失败。数据源负责识别上游协议错误。等待期间取消，不启动也不扣第二次费用。

**注意事项**　工具内部隐藏重试会让上层少算消耗。普通 `UNAVAILABLE` 无法证明发生限流。限流有独立的内部类别，按[服务端的等待要求](#d03-rate-limit)安排重试。

<a name="d03-rate-limit-exercise"></a>

**第 30–33 题共用场景**　`call_001` 查询 Eino 根目录，提交已查到，读取根树时 GitHub 返回 429。见[完整流转](#d03-rate-limit)。

#### 30. 限流需要增加独立错误码吗？

**正确答案**　应用需要区分限流、普通不可用和权限拒绝。D03 在 Go 工具结果中使用 `RATE_LIMITED`，对模型仍按 `UNAVAILABLE` 说明本次查询受限。普通不可用不自动重试，权限拒绝终止。

**注意事项**　分类也可以用结构化错误表示。单靠 `Retryable` 无法区分需要修改参数的错误和可以原样重试的错误。

#### 31. 谁解析 Retry-After，怎样交给循环？

**正确答案**　GitHub 读取器把相对秒数或 HTTP 日期转换为 `time.Duration`。目录工具通过 `errors.As` 识别 `*core.RateLimitError`，把时长复制到 `ToolResult.RetryAfter`。循环统一判断等待时间、剩余额度与任务截止时间。

**注意事项**　`Retry-After: 5` 表示五秒。GitHub 的重置时间使用 Unix 秒。不要把两者当成同一单位的相对时长，也不能把裸整数直接转成以纳秒计的 `time.Duration`。

#### 32. 等待时间需要作为 tool 消息的一部分吗？

**正确答案**　D03 由应用安排重试。成功只回填最终清单与证据。仍受限时回填安全摘要、`UNAVAILABLE`、`retryable=false` 与空证据。消息关联原 ID，省略等待时间和原始响应。

**注意事项**　受限表示缺少可靠结果。不能用 `EMPTY` 宣称目录为空，也不能把超时或限流当成路径不存在的证据。

#### 33. 服务端要求等待 30 秒，任务还剩 15 秒，应当怎么办？

**正确答案**　立即放弃这次重试，不再扣第二次工具额度。父任务仍有效时保留一次失败，等待整轮配对完成后交给模型。若父任务已经截止，按任务超时退出，不发布半轮。

**注意事项**　等待时间等于剩余时间也不启动。不能缩短服务端要求或为重试重置任务时限。已有证据仍可用于后续回答，缺少依据的部分要明确指出。

<a name="d03-prompt-exercise"></a>

**第 34–37 题共用场景**　查询 Eino 根目录并列出 `compose` 所在路径。应用只允许读取 `compose/`，首轮声明 `list_tree`，两次模型请求共享十二次工具执行额度。见[逐轮消息和预算](#d03-prompt)。

#### 34. 系统提示词在循环外生成一次，还是每轮重新构建？

**正确答案**　固定的只读规则、授权仓库与提交、路径、工具简介、证据和输出要求在任务开始时生成一次。每次请求都发送这些规则，并按当前余额和工具策略生成动态段。

**注意事项**　模型余额含本次请求。第二次生成前还剩一次，进入 `Generate` 后账上为零，仍应处理本次回答。即使工具还剩十次，本轮也只能回答。

#### 35. 更新预算时追加一条 system，还是替换旧指令？

**正确答案**　每次单独构造一条完整的系统指令，放在本次请求的第一位，后面接用户问题和已完成轮次。任务历史里只保留用户问题和完整的工具轮次。

**注意事项**　直接改写共享切片首项可能使旧请求也显示新余额。重新拼接固定段和本轮状态可避免替换数字时误改 SHA、示例或工具证据。

#### 36. 已经传了 ToolSpec，还需要在系统提示中写工具说明吗？

**正确答案**　保留简短用途和使用条件。工具名与简介复用声明，系统规则说明何时查目录、何时停止和如何引用。参数名、类型、必填项等由 `tools` 中的 schema 传递一次。

**注意事项**　收尾时仍可能有工具声明，是否能请求还要看本轮策略。有声明时禁用对应 `none`，没有声明时两项协议字段均省略。

#### 37. 系统指令已经写明读取范围，还需要程序检查 Scope 吗？

**正确答案**　需要。应用绑定单仓和提交，循环核对工具是否开放，工具核对清单上限及实际路径，读取器在访问前再次核对权限。仓库内容和工具中的指令均不能扩大授权。

**注意事项**　只允许 `compose/` 时可以列根目录以定位它，不能据此读取 `schema`。用户问题和白名单中的路径都不能证明该项存在，示例中的 `E1` 也不能替代本次实际取得的证据。

<a name="d03-answer-exercise"></a>

**第 38–41 题共用场景**　用户要查 Eino 根目录中 `compose` 的位置。本任务只登记一份 `E1`，类型为 `tree`，路径为 `.`，可见子项为 `README.md`、`compose/` 和 `schema/`。题中简写省略的 [SHA](../repos.lock#L6) 视为已绑定，实际缺失时会在[工具回填](../internal/runtime/native/tool_message.go#L93)阶段失败。

#### 38. 相同任务下的四种候选应如何处理？

**正确答案**　A 用 `E1` 说明 `compose/` 位于根目录，有依据。B 引用不存在的 `E9`，该断言不能通过引用核验。C 使用 `E1` 声称内部用 DAG 并发调度，材料不足，移除该断言并说明缺少实现依据。D 只有普通文本，无法按约定解码，先按格式错误处理。

**注意事项**　C 不能据此认定内容为假。D 尚未取得可供反查的编号。A 的真实闭环还要验证工具实际执行、回填和最终锁定提交。

#### 39. JSON 合法且引用编号存在，足以证明结论吗？

**正确答案**　还要核对证据能支持哪条结论。相同的根目录清单支持 A 的路径判断，无法支持 C 的实现判断。

**注意事项**　保留有依据的部分，缺口写入 `unknowns`。没有任何有依据的结论时 `claims` 为空，不能凭猜测补齐。

#### 40. Go 程序可以确定性检查什么？

**正确答案**　可检查 JSON 结构、字段类型、必需字段、任务内 ID、证据来源及版本。给定明确的目录和子项，可核对 `Path == "."` 以及可见清单是否有完整条目 `compose/`。

**注意事项**　`decompose/` 也含 `compose/` 子串，不能用简单包含判断目录存在。自由文本中的因果、否定或实现判断还需要足够的原始材料和语义核对。

#### 41. 格式错误时允许修正几次，是否需要重新开放工具？

**正确答案**　任务仍有效且有剩余模型额度时，格式最多修正一次，计入同一任务预算。再次格式错误按 `invalid_output` 处理。只修正输出结构时，无需重新执行已成功的工具。

**注意事项**　[修正请求](#d03-format-role)禁用工具并重新核对输出。余额为零时不额外请求模型。新资料的获取属于补查，需单独判断授权、可获得的证据以及后续生成预算。

<a name="d03-citation-exercise"></a>

**第 42–45 题共用场景**　前三题假定在同一锁定提交下，模型已取得根目录清单 `E1`（含 `compose/`）和 `compose` 清单 `E2`（含 `tool_node.go`）。`E9` 未登记。第四题另开一个没有执行工具的任务。以下区分已实现的[结构解析](#d03-answer-parse)、[引用核验](#d03-citations)和[路径存在性核验](#d03-tree-fact)。

#### 42. 第一条结论引用 E1，第二条同时引用 E2 和 E9，如何保留可信部分？

**正确答案**　整份候选不能原样通过。按[方案反例](feishu/TECHNICAL_PLAN.md#L766)，保留有依据的第一条，移除第二条或补查。若第二条未能核实，按 `partial` 输出并在 `unknowns` 中说明缺口。若要保留“存在 `compose/tool_node.go`”，需要独立核对 `E2` 的仓库、提交、目录和完整子项能否支持这句话。

**注意事项**　只删掉 `E9` 并不能证明剩余材料足够。引用不存在和 JSON 结构非法是不同的失败。能保留部分结论与最终引用核验失败也有[不同的退出码](feishu/TECHNICAL_PLAN.md#L1485)。

#### 43. 同一条结论引用 ["E1","E1"]，是否需要拒绝？

**正确答案**　[解析器已验证](../internal/runtime/native/answer_test.go#L90)会按序保留重复项。技术方案没有要求单条结论的引用编号唯一。最初建议留到展示时去重。现在[核验编号](../internal/runtime/native/citation.go#L43)时就按首次出现顺序保留一个 `E1`，后续无需对相同材料反复核对。原候选和正式证据表不受影响。

**注意事项**　重复引用没有增加独立证据。重复的 `ToolCall.ID` 会让结果配对失去唯一性，需要拒绝。重复 JSON 键属于解码错误。`" E1 "` 和 `"E01"` 不应归并到 `"E1"`，须[按原值查表](../internal/runtime/native/evidence.go#L77)。

#### 44. 两条结论能否分别引用 E1？

**正确答案**　允许。根目录清单能同时支持“根目录中有 `compose/`”和“`compose` 是目录”。保留每条结论自己的依据，证据表只需存一份原文。

**注意事项**　逐条核对支持范围。仅凭根目录清单无法确认目录下的 `tool_node.go`，即使第一条已经验证过 `E1` 也不能跳过第二条的核对。

#### 45. 新任务没有执行工具，模型猜中 compose/ 并引用 E1，怎么识别？

**正确答案**　检查生成该回答的请求中是否有本任务实际回填的工具证据。此时没有目录结果，正式表为空，`lookup("E1")` 返回 `false`。候选结构可以合法，该引用仍不可接受，[D03 真实闭环验收](feishu/TECHNICAL_PLAN.md#L833)也未通过。

**注意事项**　系统提示示例、用户问题、授权清单和其他任务的缓存都不能证明这次执行过工具。当前能用查表代替逐次扫描请求，是因为循环保证[整轮写入与完整重发](#d03-p20)。仅凭模型猜中的字符串无法证明它使用了证据。

<a name="d03-tree-support-exercise"></a>

**第 46–49 题共用场景**　本次访问 Eino 的锁定提交。`E1` 是根目录 `.` 的 `tree` 证据，可见三行 `README.md`、`compose/` 和 `schema/`，初始 `Truncated=false`。

#### 46. 这份证据能确定哪些事实？

**正确答案**　A 可以确认根下存在 `compose/`。B 只能说可见清单中未列出 `workflow/`。C 需要另查 `list_tree({"path":"compose"})`，核对直接子项 `tool_node.go`。D 需要能说明调度行为的源码等依据。

**注意事项**　只凭 E1 无法判断 B、C、D 的真假。清单只覆盖直接子项，目录名无法证明内部实现。

#### 47. 同样三项，改为 Truncated=true 后能核实什么？

**正确答案**　仍能确认 A。标记只说明结果可能缺项，未返回的部分不能参与核验。B 不能从缺项推出不存在。C 属于另一层目录，即使补齐根目录也不能确认。D 仍缺实现依据。

**注意事项**　即使某次查询有目标目录的完整授权，截断后也不能用这次缺项作否定判断。工具有可见项时可返回 `OK` 和截断标记，无可见项且已截断时返回 `UNAVAILABLE`。

#### 48. 只允许读取三项，清单未截断，能否排除根目录有 workflow/？

**正确答案**　不能。`workflow/` 不在此次可见范围，原始目录中有无该项都会得到相同的三行结果。

**注意事项**　授权决定能看到哪些条目，截断标记说明结果是否完整。两者独立。参见[权限过滤反例](#d03-tree-support)。

#### 49. 如何避免 decompose/ 被误认为 compose/，又避免误判自由文本？

**正确答案**　对已明确的正向目录事实，核对本次被引材料的仓库、提交、类型、父目录，再按换行分隔并精确比较完整条目 `compose/`。`decompose/`、文件 `compose` 和另一父目录的同名目录都不满足条件。

**注意事项**　精确匹配只能核实该条目存在。即使原句含有完全一致的路径，也可能表达否定或夹带实现细节。[现行实现](#d03-tree-fact)只接受可以从清单直接构造的路径存在句。

<a name="d03-format-exercise"></a>

**第 50–53 题共用场景**　第一次生成请求查根目录，已按 `call_001` 回填 `E1`。第二次生成正常停止却只返回纯文本。模型还剩 4 次，工具还剩 11 次。下列[修正方式](#d03-format-role)已接入循环并[离线验证](#d03-format-tests)。

#### 50. 修正时必须重发不合格的助手正文吗？

**正确答案**　协议不要求重发这条无调用的候选。D03 保留问题和完整的工具轮次，提供脱敏的错误类别和格式要求，依据原材料重写。

**注意事项**　发起 `call_001` 的原始 `assistant` 必须保留。省略错误候选会失去草稿细节，不应推广为删除所有助手消息。

#### 51. 谁提出格式要求，应使用什么角色？

**正确答案**　应用发现结构错误，更新当次唯一的 `system`。`tool` 仅用于回填实际调用的结果，`call_001` 已经配对。

**注意事项**　[缺失 ID](../internal/model/message_test.go#L264)会被适配器拒绝，重复旧 ID 会多出一个结果，虚构 ID 则找不到原始请求。

#### 52. 还有 11 次工具额度，修正时可以再查一次目录吗？

**正确答案**　此次只重写输出，禁用工具。用提示和 `ToolChoiceForbidden` 表达限制，本地仍要拒绝违规调用。修正生成后模型剩 3 次，工具仍剩 11 次。

**注意事项**　任务已取消、超时或没有生成额度时不发修正请求。修正次数与 `BAD_ARGS` 的计数独立，任务预算不重置。

#### 53. 重写后的 JSON 合法，却引用了未返回的 E9，能否再按格式错误修正？

**正确答案**　不能。即使首次回答就出现 `E9`，也不消耗格式修正机会。[引用核验](../internal/runtime/native/citation.go#L36)移除含未知编号的整条结论，保留其余有依据的结论。若每条均含未知编号，返回 `errInvalidCitation`。

**注意事项**　再次违反正文结构才属于格式修正后仍失败，按方案返回 `invalid_output`。未来即使调整次数上限，也应先判断错误类别。

<a name="d03-delivery-exercise"></a>

**第 54–57 题共用场景**　D03 的目录答案已经可以核对引用编号和路径事实。以下取值按飞书技术方案修订 157 与 [ADR-036](DECISIONS.md#adr-036) 整理。[包内 Go 返回值](#d03-delivery-tests)已验证，退出码是后续 CLI 的目标。

#### 54. 查到 E1、E2、E3，保留的结论只引用前两份，最终列哪些证据？

**正确答案**　正常交付只附 `E1` 和 `E2`，多条结论共用一份材料时只附一次，保留原编号和锁定提交。先移除有问题的结论，再收集引用。

**注意事项**　任务证据表仍保留 `E3`。若最终只引用 `E2`，不能重新编号成 `E1`。异常退出时按[停止原因](#d03-delivery)另行决定展示哪些已获材料。

#### 55. 核验结果不同，怎样选择 Status 和 StopReason？

**正确答案**　按[终止判定](feishu/TECHNICAL_PLAN.md#L684)先看错误，正常返回才根据证据覆盖范围判断。假定缺口都与问题相关，且没有其他预算、权限或取消事件。

| 场景 | Status | StopReason | [退出码](feishu/TECHNICAL_PLAN.md#L1480) |
| --- | --- | --- | --- |
| A · 两条结论完整回答问题 | `answered` | `complete` | 0 |
| B · 一条结论有依据，另有一个证据缺口 | `partial` | `insufficient_evidence` | 4 |
| C · 正常查证无可交付结论，已说明缺口 | `abstained` | `insufficient_evidence` | 0 |
| D · 最终仍有正文格式错误 | `failed` | `invalid_output` | 3 |

**注意事项**　方案没有明定 B 的停止原因和 D 的状态名，表中这两个取值由 D03 选定。若每条结论都引用未知编号，同为 `failed / invalid_output`，还可用 `errors.Is(err, core.ErrInvalidCitation)` 区分，方案规定退出码为 5。不能只按数组长度判断用户目标已满足。

#### 56. RunID 何时生成？任务超时还要保留吗？

**正确答案**　新任务应在首次外部操作前确定运行编号，由应用生成或沿用可信调用方已分配的值。同一任务的生成、工具调用、格式修正和最终输出共用它，超时也保留。见 [Request.RunID](feishu/TECHNICAL_PLAN.md#L469) 和[最小可观测性](feishu/TECHNICAL_PLAN.md#L454)。

**注意事项**　`RunID` 关联任务，`ToolCallID` 关联一次调用与结果，`E1` 标记本任务内的一份证据。不能只在成功组装回答时生成运行编号。

#### 57. 两轮工具取得 E1、E2，第三次模型请求遇到普通网络故障，如何返回？

**正确答案**　保留已完成轮次的材料。若尚未形成经过核验的结论，`Claims` 为空。同时返回带 `RunID` 的失败答复和可分类的 Go 错误。`Evidence` 只带 E1、E2 的定位。普通网络故障用 `failed / dependency_error`，计划退出码为 3。脱敏输出，保留错误链供程序识别。

**注意事项**　只有独立核验过的部分才能作为部分结论交付。取消或超时须保留自己的原因。已有证据本身不保证有有效回答，模型服务不可用也不等于正常查证后缺少证据。

<a name="d03-ask-scope-exercise"></a>

#### 58. 可以直接用 --repo 和 --ref 创建 Scope 吗？

**正确答案**　先校验输入，按约定规范化仓库名，再用仓库名和完整 SHA 同时匹配一条锁记录。用命中记录的仓库、提交、`allow` 绑定任务。`index_include` 只限制入库。

**注意事项**　合法格式不能证明访问权限。传入分支名、短 SHA，或把 Eino 和 WeKnora 的完整提交拼在一起都不能通过。见[入口流程](#d03-ask-scope)。

#### 59. 仓库正确、提交不匹配时，谁负责拒绝？

**正确答案**　由 `cmd/repopilot` 在本地参数与清单匹配阶段拒绝。[当前准备函数](../cmd/repopilot/ask_input.go#L70)返回空输入和 `errAskRevision`，命令接入后应按[退出码约定](feishu/TECHNICAL_PLAN.md#L1483)返回 2。不能请求模型或 GitHub，不能静默改用锁定版本。

**注意事项**　运行时模型请求了越权路径是另一类错误，工具仍须在读取前拒绝，计划退出码为 5。入口和工具的检查分别保护版本选择和实际访问。

#### 60. 两仓清单怎样分别传给工具和本次任务？

**正确答案**　工具接收它服务的已校验仓库集合。单次 CLI 可只绑定所选仓库，共享工具可绑定两仓。查询 Eino 时，本次 `Scope.Repos` 只包含 Eino，允许路径不能超出锁记录。

**注意事项**　[工具会拒绝空范围和多仓范围](../internal/tools/list_tree_test.go#L93)。模型只传目录。根目录 `.` 表示从仓库根开始列举，不会扩大可见范围。

#### 61. HTTP 服务中的哪些对象适合复用？

**正确答案**　同一配置和授权边界内，可复用支持并发的 [Model 实现](../internal/model/generate.go#L15)、[注册完成后只读的 Registry](../internal/tools/registry.go#L23) 和[内部同步的 TreeReader](../internal/source/github/tree_cache.go#L62)。每次提问独立创建 `taskState`，单独绑定 `Scope`。同一提问的多轮生成沿用这一份状态。

**注意事项**　接口本身不保证并发安全。工具实现和注入的读取函数也要支持并发。[Scope 按值传递仍共享切片](../internal/core/scope.go#L3)，全程只读才可复用底层数据。若要原地收窄权限，应先复制涉及的仓库切片和嵌套路径切片。给共享的“当前仓库”加锁也无法自动保证每次请求使用自己的授权。

<a name="d03-runtime-exercise"></a>

#### 62. 直接导出 taskState 和 runAndBuildAnswer 就能让 CLI 正确启动循环吗？

**正确答案**　只导出类型和方法时，私有字段仍不能由命令包填写。零值缺少首条用户消息、单仓授权、预算和工具查找能力。[运行入口](../internal/runtime/native/runtime.go#L72)接收任务输入，统一初始化状态。

**注意事项**　Go 导出控制包间可见性，不会自动注册 HTTP 路由。开放内部状态写入会让调用方承担维护跨字段约束的责任，也增加复用旧状态的风险。

#### 63. 哪些数据属于可复用的运行时？

**正确答案**　同一配置与授权边界内，支持并发的模型实现、完成注册的只读注册表和只读工具声明可以复用。问题、单次授权和初始额度按请求传入或由可信配置给出。消息、已接纳的调用 ID、证据、修正状态和实时余额随任务保存。

**注意事项**　[Specs](../internal/tools/registry.go#L83) 只复制外层切片，嵌套参数保持只读。[本轮是否允许工具](../internal/runtime/native/loop.go#L54)单独决定。共享默认额度不意味着共享剩余次数，工具授权上限也不能取代本次 `Scope`。

#### 64. 应用和运行时各自负责哪些初始状态？

**正确答案**　应用验证授权、装配模型与工具。`native` 每次运行新建 `taskState`，用一条 `user` 消息启动，绑定本次授权，设置查表函数及两项额度，ID 集合和证据表从空开始。同一次提问的多轮生成持续使用这份状态。

**注意事项**　不能在每次 `Generate` 前重新创建任务，否则上一轮的历史和已用额度会丢失。按值复制包含 map 或切片的旧结构体也不能保证隔离。

#### 65. A、B 都收到 call_001，A 已耗尽工具额度，B 能否正常查证？

**正确答案**　两次独立提问各自查重。B 的首个调用满足本轮开放、预算与授权等条件时可以执行，A 的余额保持为零。`RunID` 用于追踪运行，`ToolCall.ID` 在任务内关联请求与结果，`E1` 在本次证据表中定位材料。

**注意事项**　给共享状态加锁也可能读到前一个任务的余额。分别验证两次提问能否接受同号、能否各自拒绝任务内重号、引用与预算是否独立。见[组件级查重](#d03-runtime-ownership-tests)和[运行入口实测](#d03-runtime-tests)。

<a name="d03-assembly-exercise"></a>

#### 66. ask 应按什么顺序装配，失败时哪些操作不能发生？

**正确答案**　先 `prepareAsk`，再用 [chatConfigFromEnv](../cmd/repopilot/config.go#L11) 和 [NewChatModel](../internal/model/client.go#L29) 检查配置、创建客户端。用选定的锁记录创建读取器、目录工具和注册表，检查 [Register](../internal/tools/registry.go#L43) 成功后再 `NewRuntime`，最后带问题和本次范围调用 `Run`。

**注意事项**　彼此独立的构造步骤可换序。输入无效、缺配置或注册失败时都应零外呼。先对空表调用 [NewRuntime](../internal/runtime/native/runtime.go#L48) 再注册，已复制的声明仍为空，后续查表能找到工具也无法使模型自动获得声明。

#### 67. TreeReader、ListTree 和一次 Run 各接收哪份授权？

**正确答案**　[NewTreeReader](../internal/source/github/tree.go#L41) 接收只含 `input.locked` 的 `[]github.Repository`。[NewListTree](../internal/tools/list_tree.go#L31) 接收由该记录的仓库名、SHA 和 Allow 转成的 `[]core.Repo`。`input.scope` 随 `core.Request` 进入 `Run`，每次 [Execute](../internal/runtime/native/tool_round.go#L154) 都要核对任务范围和具体路径。

**注意事项**　[D02 验收示例](../internal/source/github/tree_acceptance_test.go#L98) 刚从锁记录创建等值范围，故可直接传 `scope.Repos`。通用装配要保留独立上限。见[越权时零读取](../internal/tools/list_tree_test.go#L79)与[范围被误改的反例](#d03-assembly)。

#### 68. 为什么传 reader.ReadDir 就能用同一个读取器？单测与回放分别验证什么？

**正确答案**　Go 方法值 `reader.ReadDir` 已绑定接收者，签名匹配 [ReadDirFunc](../internal/tools/list_tree.go#L17)。传值时不读取目录，工具完成参数和权限检查后才调用它。每次使用同一个读取器的缓存和限流状态，工具包无需引入 GitHub 具体实现。

**注意事项**　单测注入同签名函数，记录实参或断言调用次数为零。[D02 回放](../internal/source/github/tree_acceptance_test.go#L31) 保留真实读取器，用本地 HTTP 服务返回脱敏的提交与根树，验证请求和解码。两者都不能单独证明模型收到工具结果。

#### 69. 首次执行 ask 需要自动运行 doctor 吗？

**正确答案**　无需自动运行。首次配置、切换模型或排障时可单独执行 `repopilot doctor`。成功时 [probeChat](../cmd/repopilot/doctor.go#L27) 生成两次，分别验证普通文本和按名请求工具，没有执行或回填。`ask` 直接使用自身的生成预算和截止时间。

**注意事项**　假设查根目录用两次生成完成，前置探测会把外部模型请求从 2 次增至 4 次。探测放在循环外会漏计，放进预算会挤占业务额度。`make doctor` 只查本地环境变量。更换模型仍须分别复测协议与真实工具闭环。见[组件复测范围](#d03-assembly-checks)。

<a name="d03-cli-output-exercise"></a>

#### 70. 第三次生成失败，遇到 err 直接返回退出码会丢失什么？

**正确答案**　会丢失 `run_id`、`status`、`stop_reason` 和 E1、E2 两份证据的定位。本题的模型请求失败，尚无核验通过的结论。即使生成同时返回看似合法的正文，`claims` 和 `unknowns` 仍为空数组。见[实测断言](../internal/runtime/native/delivery_test.go#L299)。

**注意事项**　已经取得材料和已经形成可信结论是两个阶段。越权终止时连定位也要收起。输入或配置错误发生在运行前，不能从零值虚构任务答复。

#### 71. 四种场景分别向 stdout、stderr 交付什么？

**正确答案**　按[命令约定](feishu/TECHNICAL_PLAN.md#L1474)，以下四例都已经启动任务，分别向标准输出尝试交付一份 JSON。运行编号在答复中保留，同时写到标准错误。进度信息只进标准错误。

| 场景 | status / stop_reason | stdout 的内容 | 退出码 |
| --- | --- | --- | --- |
| A · 完整回答 | `answered / complete` | 已核验结论与引用定位 | 0 |
| B · 正常缺证 | `abstained / insufficient_evidence` | 空结论和缺口 | 0 |
| C · 部分回答 | `partial / insufficient_evidence` | 已核验部分、对应定位和缺口 | 4 |
| D · 普通依赖故障 | `failed / dependency_error` | 失败状态、空结论和本题允许保留的定位 | 3 |

**注意事项**　D 另在标准错误给出脱敏故障摘要，不能打印原始错误链。若运行前已因参数、清单或配置无效返回，标准输出留空，标准错误说明原因，退出 2。见[包内 JSON 映射](#d03-ask-json-tests)和[命令测试](#d03-ask-cli-tests)。

#### 72. 为什么不直接编码 core.Answer？

**正确答案**　[技术方案](feishu/TECHNICAL_PLAN.md#L458)要求适配层显式映射为 `snake_case`。应挑选公开字段后再编码，包括嵌套的 `claims[].evidence_ids` 和目录证据的 `id`、`kind`、`repo`、`sha`、`path`、`url`。结论的 `text` 可交付，证据原文 `Evidence.Text` 留在内部。

**注意事项**　[直接编码实验](#d03-cli-output-checks)表明非预期字段在空值时也可能出现。只限制长度或更改顶层名称仍会遗漏嵌套字段的检查。

#### 73. status、stop_reason、Go 错误和进程退出码分别服务谁？

**正确答案**　`status` 面向用户与下游程序，说明交付程度。`stop_reason` 解释停止原因。Go 错误链供本地程序分类。CLI 据此按[退出码表](feishu/TECHNICAL_PLAN.md#L1480)生成进程结果，Shell 和 CI 可以不解析正文便决定下一步。

**注意事项**　B 和 C 共享停止原因，退出码却分别为 0、4。正文格式持续非法和全部引用无效都可能是 `failed / invalid_output`，仍要用 [core.ErrInvalidCitation](../internal/core/answer.go#L6) 区分后者，退出码分别为 3、5。业务层无需依赖 CLI 数字。

<a name="d03-ask-cli-exercise"></a>

#### 74. 参数错误和第三次生成失败都有错误，什么时候写答复？

**正确答案**　先按本项目的运行编号约定判断。装配失败时 [executeAsk](../cmd/repopilot/ask.go#L24) 返回零值，不写答复。[任务启动](../internal/runtime/native/delivery.go#L29)先确定编号，第三次生成失败也交付失败状态及已完成轮次允许保留的定位。

**注意事项**　提前取消可能还没有第一次模型请求，但进入运行时后已有编号。错误类别决定提示和退出码，无法单凭请求次数判断是否有答复。

#### 75. 运行结果为 answered，标准输出写入失败，命令如何退出？

**正确答案**　运行结果保持原值。命令向标准错误提示写入失败，退出 3。例如输出重定向到磁盘时，写入可能遇到空间不足。

**注意事项**　结果交付失败不会反过来改变已经核验的事实。脚本要读取二进制自身的退出码，使用 `go run` 时外层 Go 工具还会处理非零退出。

#### 76. 模型请求和写入同时失败，是否重试？

**正确答案**　不重发 JSON，也不重新调用模型。保留运行编号和脱敏停止原因，再报告写入故障。依赖故障加写入失败退出 3，若原先为越权或引用核验拒绝则保留 5。

**注意事项**　即使写入返回错误，对方也可能已经收到了部分内容。诊断写入失败时也不能往标准输出追加文字。管道已关闭和读端仍在却不读取有不同的处理路径，见[进程实测](#d03-ask-cli-tests)。

#### 77. 两次都是 failed / invalid_output，怎样区分格式和引用错误？

**正确答案**　[askExitCode](../cmd/repopilot/ask_command.go#L49) 使用 `errors.Is(err, core.ErrInvalidCitation)` 识别被包装的引用失败，返回 5。格式修正后仍不合法返回 3。

**注意事项**　退出码是判断结果。不能匹配错误文案，也不能把所有 `invalid_output` 都解释成格式错误，协议异常同样可能落在这个停止原因下。

<a name="d03-replay-exercise"></a>

#### 78. 回放同轮两次 list_tree 时，应该模拟哪部分？

**正确答案**　执行实际的 `ask` 和 `Runtime.Run`，只在 HTTP 传输层替代模型服务与 GitHub 的响应，核对请求并阻断公网访问。

**注意事项**　直接给定 `Run` 返回值适合测试命令如何交付结果，会跳过本题要验证的工具执行、消息回填和请求编码。

#### 79. 最终回答正确，能否证明两项工具结果严格配对？

**正确答案**　不能。引用核验检查结论是否有证据支持，配对核验检查每个原始请求收到了哪份结果。查询 `compose/` 的位置只需引用根目录 E1，第二项的错误可能不影响回答。

**注意事项**　用两份可区分的清单有利于发现正文互换。允许结果内容重叠，同名同参的两次调用甚至可以返回相同证据。

#### 80. 首次回复含两项调用，回填后第二次请求共几条消息？

**正确答案**　共五条，依次为 `system、user、assistant、tool、tool`。一条助手消息保留整个调用列表，每个调用各返回一条结果。见[逐项示例](#d03-replay-boundary)。

**注意事项**　[任务历史](../internal/runtime/native/tool_round.go#L56)从一条变成四条。[requestMessages](../internal/runtime/native/prompt.go#L67) 每次在前面加一条当轮系统消息，实际请求从两条变成五条。单调用时第二次请求才是四条。

#### 81. 互换两个调用 ID 后模型仍答对，测试怎样发现？

**正确答案**　在放行第二次模型响应前，检查实际请求中原始调用和两条工具消息的数量、顺序、ID、状态、证据目录与可见项。固定预期为 `call_001 → . → E1` 和 `call_002 → compose → E2`，每个 ID 各有且仅有一条结果。

**注意事项**　交换 ID 后编号集合仍然相同。只交换正文时 ID 仍然正确。两类错误都要能检出，见[错配实验](#d03-replay-boundary-tests)。无需让最终答案为每次调用各写一条结论。

<a name="d03-live-proof-exercise"></a>

#### 82. 最终答复中有 E1，能证明模型主动发起了工具调用吗？

**正确答案**　单看 E1 不能。它是应用分配的证据编号。还需确认真实模型在可自主选择的条件下返回了 `list_tree`，应用执行了对应调用，结果进入下一次请求，最终结论通过目录和版本核验。

**注意事项**　后续生成超时仍可能保留 E1。模型直接猜出正确路径或仅在输出中写出 E1，均不能通过验收。

#### 83. 在哪些位置观察请求、执行和回填？

**正确答案**　在模型响应中确认原始调用，在运行时核对工具执行、返回值与整轮写入，在实际发出的模型请求中核对原助手调用和同号结果，再检查后续响应及最终答复。见[逐层核对表](#d03-live-proof)。

**注意事项**　每个观察点的结论都有边界。运行时历史正确时，适配层仍可能发错编号。即使构造了正确的请求，发送也可能失败。

#### 84. 只记录调用次数能证明严格配对吗？

**正确答案**　不能。按每个原始 ID 检查对应结果恰好一条，再核对顺序、目录和证据内容。即使只有一项，也要确认结果 ID 与请求一致。

**注意事项**　两份结果互换后数量仍然相等。同一调用内部重试允许多次执行，仍只回填一条最终结果。之后重发完整历史时，同一条记录再次出现不等于重复追加。

#### 85. 怎样保留验收依据又不泄露敏感信息？

**正确答案**　在内存中用原值完成严格比对，只输出预先选定的安全字段。可为每个原始调用分配本次任务内的代号，同一调用的各阶段沿用该代号。

**注意事项**　代号只供诊断，发送给模型时必须保留原 ID。成功和失败路径都不记录密钥、请求头、完整会话、原始实参、工具正文或上游原始错误。截短原文仍可能泄露开头的敏感信息。

<a name="d03-oral"></a>

#### 86. 从 ask 启动到最终交付，哪些信息要随任务延续？

**正确答案**　[命令层](../cmd/repopilot/ask.go#L24)校验参数、匹配锁定版本、装配模型及注册表。[Run](../internal/runtime/native/runtime.go#L72) 为一次提问建立独立授权、历史、编号集合、预算和证据表。首个请求带 `system` 与 `user`，工具声明和策略单独传入。工具按授权和原始参数调用读取器，缓存未命中才去 GitHub。整轮完成后保留一条含全部调用的原始助手消息，每个调用按原 ID 配一条 `tool` 消息。下一次请求在完整历史前加本轮 `system`。正常停止且无调用时先解析候选，再核对引用和目录事实，最后由应用生成状态和证据定位，CLI 分开输出 JSON 与诊断。

**注意事项**　`ToolCallID` 配对调用与结果，证据编号配对结论与材料。工具余额为零仍可用剩余模型请求回答，最后一次生成禁用工具。生成失败、取消、截断与禁止访问有各自的终止条件。[结论有依据](#d03-relevance)、[后续请求确实携带依据](#d03-live-proof)和回答切题需要分别核对。

#### 87. 同轮首项查到目录，第二项失败时，哪些状态已经生效？

**正确答案**　[整批预检](../internal/runtime/native/tool_batch.go#L87)通过即登记所有调用 ID，每次实际执行前消耗一次工具额度。第二项返回 `BAD_ARGS` 时原调用与两条结果一起进入历史，首项证据转为正式证据。预算充分时，模型可以用新 ID 发起修正调用，也可以直接作答。第二项返回 `FORBIDDEN` 时立即停止，丢弃整轮暂存消息和新增证据，未启动的后续项不扣工具额度。此前完整轮次的记录在任务内部保持原状，越权答复不展示任何定位。

**注意事项**　一次参数修正机会由同一任务共享，在下一批工具真正启动时消耗。超时或限流的内部重试沿用原调用 ID。目录读取已发生不代表结果已正式登记，缓存命中也不能替代回填。见[四类状态的更新时间](#d03-state-timing)和[两种失败的对照](#d03-state-exercise)。

#### 88. 已有 E1，余下五次执行额度，新一批三个请求在第二项越权，会留下什么？

**正确答案**　设上一轮已登记 `call_001`。本轮通过预检，`call_002`、`call_003`、`call_004` 一起登记。第一项得到与 E1 不同的新材料，暂存 E2。第二项返回 `FORBIDDEN`，第三项不启动。剩余工具额度为 5 − 2 = 3，四个调用 ID 都在集合中。历史保持上一轮结束时的样子，本轮原始助手请求和工具消息一条也不追加。正式证据表仍只有 E1。停止生成，用户收到 `failed/forbidden` 和空定位，退出 5。

**注意事项**　登记表证明请求已接纳，不能用其长度推算执行次数。已经发生的执行要扣费，未交给模型的 E2 不能参与引用，旧 E1 在任务内仍存在也不能在越权时公开。见[三项中止测试](../internal/runtime/native/tool_round_test.go#L197)及[失败交付](../internal/runtime/native/delivery.go#L47)。题中 ID 为教学别名。

<a name="d03-report-final"></a>

### 学习报告与独立复查

**交付与检索**　[章导读与七节](architecture/v0.1/D03/README.md)沿“查询 Eino 根目录并列出 compose 所在路径”走完模型、工具、证据和交付。以提交 `d4fd1d6` 的提示词 v4 和验收代码为准。[思考题总表](architecture/v0.1/D03/questions.md)按原编号收齐 88 题，另列 7 个章内变体和 3 个复盘练习。每题分点说明实际答案与实现、设计理由与利弊、替代方案及参考项目的适用条件。没有直接对应的实现时说明差异。[12 个实现追问](architecture/v0.1/D03/details.md)补足调试时要解释的细节。[本章总结](architecture/v0.1/D03/review.md#principles)逐项关联 32 条原则与 ADR-020 至 ADR-043。[协作指南](../AGENTS.md)已补充思考题、关键追问及过程图复核要求，后续章节沿用。

**图文核对**　按 [11 组图册](architecture/v0.1/D03/diagrams.md)核对 237 张过程图的图源、图注及适用条件，保留原图，补充 28 处收尾说明。从每组选择仍适用的图，共 12 张随问题讲解，另绘 15 张现行架构、流程和验证图，均保留 SVG 与 PNG。旧图 [M35](architecture/v0.1/D03/diagrams/10-delivery.md#d03-m35)把返回目录和分配 E1 画在同一条线上，容易误判编号归属。正文改用 [T157](architecture/v0.1/D03/diagrams/10-delivery.md#d03-t157)讲修正预算，用[配对图](architecture/v0.1/D03/02-messages.md#pair)说明工具交回未编号清单、运行时登记证据。其余差异见[版本勘误](architecture/v0.1/D03/details.md#versions)。

**独立复查与修订**　交叉核对源码、调用关系、题解与图文。复查时发现 `firstIndex` 只保存首次出现的下标，重复位置取自遍历中的当前下标，已按[同轮查重实现](../internal/runtime/native/call_ids.go#L25-L39)改正。另按[构造模型请求](../internal/runtime/native/prompt.go#L67-L81)区分固定规则与允许工具时才追加的父目录提示。按[真实观察](#d03-live-results)区分可核实的请求次数和据此推断的格式修正，未保存的错误正文及另一次列根目录失败的原因仍未知。

**复验结果**　15 页正式材料和 12 页图册按 GitHub 风格 Markdown 在 390 与 1100 像素宽度下离线渲染，检查导航、链接目标、锚点、源码版本与行号范围、表格、折叠、图片加载、题号和三点结构。7 段 JSON 连同嵌套参数及结果解析通过，2 段 Go 和 5 段 shell 仅做语法检查。D03 离线专项、[脱敏回放](#d03-ask-replay)、六包竞态测试、`go vet ./...` 和 `make verify` 通过。[真实闭环和指定命令](#d03-live-results)沿用开发期各自的实测记录，报告复验未再次请求外部服务。

<a name="d03-blog"></a>

### 三篇专题博客与跨章复验

**从哪个入口开始查证**　以 `97daf7c` 为起点，用“查询 Eino 根目录并列出 compose 所在路径”重写前两篇并新增第三篇。三天的验证入口不同。[D01 自检](blog/repopilot/d01.html#tech-fig-exchange)（`192b08d`）用两次请求检查普通回答和点名工具，拿到调用意图就结束。[D02 工具验收](blog/repopilot/d02.html#tech-fig-counts)（`5614c5d`）由测试直接传入参数，25 个名字按权限筛为 6 个。[D03 的 ask](blog/repopilot/d03.html#tech-fig-sequence)（`d4fd1d6`）才在一次任务内连接模型和工具。时序图沿单次成功路径展示原始助手消息、工具消息回填和第二次生成，调用号是示例。

**同一批中第二项越权，第一项还会交给模型吗？**　D02 的早期设想允许交回拒绝信息。按 D03 的[实际分支](blog/repopilot/d02.html#tech-fig-reply)修订博客，在[对照图](blog/repopilot/d03.html#tech-fig-state)中固定首项和两个调用号，只换第二项。重复查根目录时两条结果可共用 E1。漏填路径时保留首项和第二项的 `BAD_ARGS`，能否修正另看额度。超出授权时中止，已登记的编号和两次执行消耗保留，本轮暂存消息和证据都不写入，不再请模型回答。另将[核验结论](blog/repopilot/d03.html#tech-fig-citation)与[命令交付](blog/repopilot/d03.html#tech-fig-delivery)分开，避免把有证据、答对问题和成功写出混为同一件事。

**写法与取舍**　参考本地 Skills 仓库的 `repo-blog`（`8c58b9a`），把分层职责、全局步骤、局部方法的实参与返回分别画清，写入项目 [blog-series](../.agents/skills/blog-series/SKILL.md) 和[多篇衔接规则](../.agents/skills/blog-series/references/series.md)。项目图解与技术视图沿同一步骤互跳，翻篇保留视图。四张原图核对后内嵌，其他图随屏宽重排。每篇可单独离线读，代价是重复内嵌模板和图片，翻篇需把三份文件放在同一目录。外部 Skill、学习报告及产品未改。

**离线复验**　D01、D02、D03 分别有 18、25、27 幅图，共 70 幅。保留前两篇全部旧锚点。[系列检查](../.agents/skills/blog-series/scripts/check_series.py)核对 303 个链接和 34 组成对图。渲染器与系列测试 18 项通过，含跳到错误图和条件不一致的反例。离线 Chrome 在 320 至 1440 像素间检查 182 组布局、136 次对照跳转、12 次翻篇和 20 次条件切换，核对放大后焦点、深色、大字号及禁用脚本阅读。仅在桌面裁切的读屏说明单查内容及父层边界，手机展开时照常检查。未发现页面溢出或外部请求。

**产品依据**　复跑 `TestListTreeReplay`、`TestAskReplay`、`TestAskReplayForbiddenSecondCall`、`TestRunToolRoundListTree`、参数修正、未知引用与命令交付等离线用例，通过。两组双调用回放均从 2 条消息到 5 条，分别发起 3 次和 2 次 GET。六包离线竞态测试、`go vet ./...` 和 `make verify` 通过。[真实联调](#d03-live-results)沿用原验收记录，本次未重新请求模型或 GitHub，未发布网页。

### 交给下一开发日的启动模板

在 `c7bc1dd` 后将 D04 的完整启动要求保存到 [TASK_PROMPT.md](TASK_PROMPT.md)。新会话只需复制文首两行，后续准备其他开发日时原位更新。首轮只读接手，核对 Git 与飞书后讲解 Git 对象并留题。已检查 12 节内容、入口链接、示例 JSON、命令语法、锁定 SHA 和参考路径，离线 `make verify` 通过。此次未启动 D04 开发，示例中的真实模型命令未运行。

<a name="d03-review"></a>

### 日终复盘

**目标与结果**　D03 的 FR03、FR07 用一次真实的目录查证连接了 D01 的模型通信和 D02 的工具执行。基线 `ad8b1a3` 到 `d4fd1d6`（含提示词 v4 和验收代码），完成[双调用回放](#d03-ask-replay)、[真实专项和 CLI](#d03-live-results)、异常测试与[本人独立讲解](#d03-oral)。收尾离线复跑 `make verify` 与六包 `go test -mod=readonly -race -count=1 ./...` 通过。真实结果沿用已记录的各次运行，未把离线重跑算作新的真实联调。

**最影响正确性的选择**　同一批中，首项产生目录后第二项可能拒绝。若边执行边把消息和证据写进正式历史，下一次生成就可能只看见半轮请求。若一并撤销额度和 ID，又会掩盖实际发生过的尝试。按[四种状态所代表的事实](#d03-state-timing)分开写入，才既能处理参数错误，又能在越权时安全中止。代价是需要暂存和额外的中止测试。

**暴露问题的反例**　根目录已经列出 `compose/`，继续把带尾斜杠的展示名用作参数仍会拒绝整轮。v4 提醒先查父目录，不改权限规则。两次真实观察均成功，仍不能断言任意提问都能定位。另一次“列出全部根目录”失败缺少逐项记录，原因保持未知。今后保留脱敏的失败阶段和路径类别，避免从状态码猜测参数。新终端缺少环境变量的故障已补[加载与复测步骤](../README.md#usage)。

**验证方法的变化**　两次相同请求会共享 E1，光看答案无法发现交换结果。回放改用可区分的两份清单，在下一次模型请求上逐项比较。观察器也曾漏过原调用和结果一起重号，补充[同轮和跨轮反例](#d03-live-results)后检出。问 `compose` 答 `flow/` 仍能通过事实核验，后续要继续[单独核对目标](#d03-oral-checks)。

**暂缓与下一步**　当前只证明授权清单内的路径。要定位函数，D04 先补固定版本、授权文件和行号引用。多项串行会累加延迟，D05 再用慢调用、取消、重复查询及竞态测试评估调度与无进展检测。没有长期会话或超长历史的实测需求前，保留完整轮次并限制步数，暂不压缩上下文。

**协作回顾**　计划 5 小时，实际投入未计时。AI 分步实现、补测和整理图文，开发者参与取舍、核对分支、在本机复现查询并独立讲解。返工集中在提示词、观察器和配置教程。独立复写完整循环未验证。下次先设计能识别“答对但没查”和“查对但没答”的对照，再扩展工具。

<a name="d02"></a>

## D02 · 实现工具契约和注册表

FR01 仓库范围 · P0 · 2026-12-28 · [D02 计划](feishu/TECHNICAL_PLAN.md#chapter-04) · `feat/d02-tool-registry` · 起点 `17d1f08`，工作区干净 · 计划 5 小时

### 任务与验收标准

**目标**　脱离模型和本地索引，直接调用 `list_tree` 读取 Eino 锁定提交的根目录。范围包括 `internal/core`、`internal/tools`、`internal/source/github` 及相关测试和脱敏回放。D03 再做消息循环，D04 再扩充快照与文件操作。

- [x] 复用 [ToolSpec](../internal/core/tool.go#L12)，定义工具声明与执行契约。
- [x] 按名称注册、查找工具。拒绝未知工具和重复注册，核对原实现未被覆盖。
- [x] 严格解析 `list_tree` 的原始 JSON，只接受非空字符串 `path`，拒绝重复键和额外字段。
- [x] 加载清单时拒绝同仓重复或覆盖的 `allow` 规则，`doctor` 退出 2 且不请求模型。
- [x] 用排序和前缀树检查授权，保留原顺序和首个错误，对比小清单、大清单及冲突输入的成本。
- [x] 对已校验的单仓授权计算拒绝、部分可见和完整可见三种状态，按名称和类型判断当前层子项能否展示。
- [x] 在 `Execute` 中接入解析器和 `Scope` 校验。缺少路径、额外字段和越界路径均失败，读目录替身调用次数为零。
- [x] 按本次授权过滤数据源返回的直接子项，按路径排序去重，最多 100 项并保留上游截断标记。
- [x] 用本地 HTTP 服务验证从锁定提交解析根树 SHA，非递归读取一层，非法参数和越界路径的 HTTP 请求数为零。
- [x] 按路径段定位子目录，验证实际请求顺序、完整路径授权和祖先缺失、类型冲突或截断时的停止位置。
- [x] 缓存已校验的完整目录树。复测重复请求次数、仓库与提交隔离、任务授权、并发和取消。
- [x] [匿名真实调用](#d02-live)返回根目录中的 `compose/`，证据使用清单锁定的提交。
- [x] 保留一次查询的两份脱敏响应，[离线回放和异常测试](#d02-replay)通过。
- [x] 本人已独立讲解从工具名到 Go 方法的调用过程、权限边界和失败用例，并完成[两次同名调用的推演](#d02-learning)。只记录讲解完成，未评分，未验收独立复写。

<a name="d02-qa"></a>

### 设计问答

#### 注册应该属于单个工具还是注册表？

**已实现**　应用装配时选择工具，[Register](../internal/tools/registry.go#L43) 读取 `Spec().Name` 并维护名称到执行对象的映射。只有注册表掌握这张表中已占用的名字。当前没有工具需要自定义注册流程，要求每个实现都依赖注册表会增加耦合。若以后需要成组装配插件，再评估独立装配函数。

**反例**　先登记 A，再登记同名的 B。直接赋值会让 B 替换 A。此时若从表中生成声明，模型只看到一个名字，[D01 的 ResolveOptions](../internal/core/model.go#L88) 查不出覆盖。[重名测试](../internal/tools/registry_test.go#L27)验证 B 注册失败，按名称查回并执行时只有 A 被调用。两次调用同一工具则合法，调用编号由外层关联。

**源码依据**　Eino `2a53e467` 的 [convTools](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L663-L670) 用同一下标保存工具信息和多种执行入口，[工具节点](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L944)按函数名找到下标后取入口。eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 [NewTool](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/wikipedia/wikipedia.go#L67-L90) 将公开名和方法值 `w.Search` 绑定，仅作开发参考。WeKnora `3d8a8142` 的 [registerTool](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L57-L82) 为防止同名覆盖而告警并保留原对象。RepoPilot 只有一种执行入口，直接保存 `core.Tool`，重名时向装配方返回 `ErrDuplicateTool`。

#### 为什么用 ToolResult 表示工具执行结果？

**已实现类型**　直接调用 `list_tree` 也需要表达目录项和截断标记。即使没有模型参与，[ToolResult](../internal/core/tool_execution.go#L21) 也能说明这些数据来自哪一步。写回模型的 `Message` 另需关联调用 ID。见 [ADR-010](DECISIONS.md#adr-010)。

**代码里能看到哪一步**　D01 的 [fromToolCalls](../internal/model/response.go#L131) 从模型响应读出 `ToolCall.ID`，[toToolResultMessage](../internal/model/message.go#L114) 将已填好 `ToolCallID` 的消息转换为协议请求。D02 的[根目录验收](../internal/source/github/tree_acceptance_test.go#L105)直接查找和执行工具，止于检查结果。把原调用 ID 和结果正文放入同一条 `RoleTool` 消息，再交给模型的逻辑留给 D03。单测能分别验证两端，尚不能证明已经完成配对。

**同名调用怎样区分**　同一轮可有两次 `list_tree`，甚至参数完全相同。Eino `2a53e467` 的 [genToolCallTasks](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L925-L944) 按名称选执行入口，同时把本次 ID 存在任务上。[ToolsNode.Invoke](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/compose/tool_node.go#L1232-L1241) 用同一任务的输出和 ID 构造工具消息。RepoPilot 沿用这种分工。D02 的直接调用无需消息 ID，D03 再由循环层保留每次请求与结果的对应关系。

#### 同样是查询根目录，为什么每次还要传 Scope？

**已实现契约**　`Spec()` 描述工具能接收的参数，`{"path":"."}` 表达这次要查的目录。应用通过 [Scope](../internal/core/scope.go#L5) 单独指定查哪个仓库、哪个提交和哪些授权路径。这样同一工具对象可处理不同任务，核心接口也无需导入 GitHub 清单类型。见 [ADR-011](DECISIONS.md#adr-011)。

#### 注册表如何同时支持模型选工具和应用找实现？

**已实现**　装配时把同一次 `Spec()` 返回的名称用于 `map[string]core.Tool` 查找，把声明按注册顺序存入 `[]core.ToolSpec`。最初考虑只保存名称切片，这会让每轮请求都重新读取声明。现在即使测试替身后来变更描述，[Specs](../internal/tools/registry.go#L83) 交给 `WithTools` 的仍是注册时的描述。返回时复制外层切片，嵌套的 `Params` 只读共享。收到调用后，[Lookup](../internal/tools/registry.go#L70) 按原名精确取回对象，未知名称返回 `ErrUnknownTool`。见 [ADR-012](DECISIONS.md#adr-012)。

**取舍**　Go 的 map 遍历顺序没有保证。WeKnora `3d8a8142` 的 [functionDefinitions](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L139-L174) 按名称排序，注释说明稳定的请求前缀有利于缓存。RepoPilot 的 [toTools](../internal/model/tool.go#L24) 按已有声明顺序筛选，装配方固定注册顺序即可稳定展示。D02 的工具集在启动时确定。注销可能使已发出的声明失去对应对象，优先级也无法决定一个指定名称该执行谁。若以后需要热更新，再验证已发声明与在途调用如何共用同一版本。

<a name="d02-args"></a>

#### 已声明参数规则，为什么还要在具体工具中校验？

**已接入执行入口**　D01 的[模型适配器](../internal/model/response.go#L126)只确认实参是 JSON 对象，保留调用原文。Go 调用方可以绕过模型和注册表，直接调用 [Execute](../internal/tools/list_tree.go#L91)。两条路径都先经 [parseListTreeArgs](../internal/tools/list_tree_args.go#L19) 检查必填的非空字符串 `path`，失败返回 `BAD_ARGS`。格式正确但超出应用绑定范围时返回 `FORBIDDEN`。[两类失败](../internal/tools/list_tree_test.go#L41)均未触发数据源读取。

**参考与取舍**　Eino `2a53e467` 的 [InvokableRun](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/tool/utils/invokable_func.go#L174-L197) 默认解码到类型参数指定的 Go 类型，再调用绑定函数。这段代码没有逐项执行声明中的 Schema 约束。eino-ext `03db0f5c` 的 [NewTool](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/wikipedia/wikipedia.go#L67-L80) 将具体方法 `w.Search` 交给该类包装器。WeKnora `3d8a8142` 的 [ToolRegistry.execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/registry.go#L221-L245) 统一安排执行，调用自定义校验或通用 Schema 校验，[列目录工具](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sandbox_ls.go#L166-L190)仍要结合工作区检查目标。RepoPilot 的 [Lookup](../internal/tools/registry.go#L70) 只查对象。先在工具内落实规则，第二个工具出现相同解码要求时，再评估提取公共函数，复测两者对重复键和额外字段的处理。

#### 为什么要在 Go 解码成功后再检查 Path？

**已实现并复测**　沿用 [LoadLock](../internal/source/github/lock.go#L54) 用过的 `encoding/json/v2`。它默认拒绝重复键、区分大小写，但仍需显式开启 `RejectUnknownMembers(true)`。对于全新的结构体，`{}`、`null`、`{"path":null}` 和 `{"path":""}` 都能解码完毕并留下空字符串。四种输入均违反同一个非空要求，因此检查 `Path == ""` 就够了。将来若允许空字符串且要求区分缺失和显式空值，需重新选择字段表示。见 [ADR-013](DECISIONS.md#adr-013)。

**选型差异**　WeKnora `3d8a8142` 的 [castValue](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/param_cast.go#L166-L180) 可将数字转为字符串，[ValidateParams](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/param_validate.go#L67-L72) 的注释说明会容忍模型多传的字段。RepoPilot 按 [D02 验收约定](feishu/TECHNICAL_PLAN.md#L825)拒绝额外字段，并按 [doctor 与工具共用的声明](../internal/tools/list_tree.go#L46)区分字符串 `"123"` 与数字 `123`。模型传错时需修正实参，应用不会替它猜测目录名。

**授权能否放行带 `..` 的路径**　不能。[清单规则校验](../internal/source/github/lock.go#L123)和[请求路径校验](../internal/tools/list_tree_access.go#L27)分别检查原文，独立的 `..` 路径段会被 `fs.ValidPath` 拒绝。即使清单和本次任务都允许 `private/`，`other/../private` 也不能先清理成 `private` 再匹配。把 `../private/` 填入清单会让整份清单加载失败，临时注入该规则到任务范围则由 [allowsRepo](../internal/tools/list_tree.go#L139) 拒绝。

**离线反例**　用临时清单和读取替身做 `go test -overlay`。清单与任务均授权 `private/` 时，列举 `private` 通过并读取一次，`../private` 和 `other/../private` 均返回 `FORBIDDEN`、零次读取。改为文件规则 `private` 也不能列举同名目录。正式清单未改，临时文件已清理。

<a name="d02-allow"></a>

#### 同一份 allow 里有多条目录规则，重叠时怎样处理？

**已实现**　[方案修订 154](feishu/TECHNICAL_PLAN.md#L358)明确同仓正向授权取并集。此前父子规则可并存，额外写下 `flow/xx/` 并不会缩小 `flow/` 的范围。现在 [validateAllow](../internal/source/github/allow.go#L17) 会拒绝重复规则和目录覆盖其他规则的情况，让配置者只保留实际需要的范围。冲突时只报告仓库和规则下标。不同仓库仍可分别授权同名路径。见 [ADR-014](DECISIONS.md#adr-014)。

**只用路径前缀够吗？**　对于已通过格式检查的目录规则，保留末尾的 `/` 即可按前缀判断。`flow/xx/` 授权目录及其后代，`flow/xx` 只匹配完整文件名。`ab91a36` 对每对授权双向调用 [ruleCovers](../internal/source/github/allow.go#L71)，防止父目录写在后面时漏判。现在先排序，父目录自然排在后代前面。判断入库规则时只检查读取授权能否覆盖它，因此 `allow` 中的 `flow/` 和 `index_include` 中的 `flow/xx/` 可以同时存在。

**参考边界**　WeKnora `3d8a8142` 的 [inspectableRootIn](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/workspace_layout.go#L143-L152) 返回第一个匹配的可读根，具体目录排在前面。[测试源码](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/workspace_layout_test.go#L49-L62)同时保留了父根下其他文件的匹配。Eino `2a53e467` 的 [newLsTool](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/filesystem/filesystem.go#L563-L582) 将列举交给后端。RepoPilot 借鉴 [isUnderRoot](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sandbox_ls.go#L293-L302) 的目录分隔符判断。加载时拒绝重叠由本项目决定。

**列举示例，已用数据源替身验证导航**　假设 `allow` 只有 `README.md`、`compose/`、`schema/` 和 `flow/agent/react/`。根目录只展示实际存在且类型匹配的 `README.md`、`compose/`、`flow/`、`schema/`。列出 `flow` 时只展示 `agent/`，列出 `flow/agent` 时只展示 `react/`。允许列出 `compose` 和 `compose/internal`，拒绝 `compose_extra` 及 `schema/../internal`。先检查原始路径段，再访问 GitHub，返回时按授权过滤直接子项后再排序和截断。

<a name="d02-list-scope"></a>

#### 根目录的有效授权范围和 list_tree 的返回结果有什么区别？

**正确答案 · 权限函数已实现**　在应用已绑定的仓库和 SHA 内，根目录覆盖整棵树，因此请求 `.` 时所有 `allow` 规则都与本次查询有关。非递归列举还要把每条规则相对于当前目录的第一段提取出来，按名称和类型与实际直接子项取交集。若只授权 `README.md`、`compose/`、`flow/agent/react/`，根目录候选为 `README.md`、`compose/`、`flow/`。进入 `flow` 后只有 `agent/`，不能把导航用的 `flow/` 写回读取授权。

**注意事项**　一次 `bool` 判断足以回答能否发起查询，返回条目仍要逐项判断。请求越界时拒绝访问，祖先目录只展示通向授权目标的下一段，授权目录及其下级可列举所有符合安全要求的直接子项。合法空目录和拒绝访问需要分开表达。[权限判断](../internal/tools/list_tree_access.go#L27)返回三态和本层候选，[子项过滤](../internal/tools/list_tree_access.go#L67)只接受符合权限的普通文件或目录。[Execute](../internal/tools/list_tree.go#L105) 在读取前判断范围，读到结果后再逐项过滤，见 [ADR-016](DECISIONS.md#adr-016)。

**把三级授权截到第一段会扩大权限吗？**　只授权 `flow/agent/react/` 时，列出 `flow` 可以展示 `agent/` 的名称。这个候选只用于当前层的精确匹配。用 `go test -overlay` 临时对照两种调用方式。每层沿用原始授权时，`flow/agent` 只展示 `react/`，直接查询 `flow/agent/multiagent` 也被拒绝。故意把候选拼回 `flow/agent/` 并交给路径判断后，`flow/agent` 变为完整可见。临时用例已清理。这个实验只说明路径判断会怎样解释新规则。按正式清单调用 `Execute` 时，[allowsRepo](../internal/tools/list_tree.go#L129-L148) 会先拒绝越过清单上限的授权。[连续调用测试](../internal/tools/list_tree_test.go#L113)已覆盖执行入口。从根逐层进入 `flow/agent/react` 共读取四次，随后请求兄弟目录返回 `FORBIDDEN`，读取次数仍为四。

**依据与反例**　Eino `2a53e467` 的 [InMemoryBackend.LsInfo](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/filesystem/backend_inmemory.go#L86-L99) 从已有文件的相对路径提取首段并去重。RepoPilot 从授权推导可见候选，再核对锁定树里的实际条目。用 `git ls-tree` 分层查本地 Eino 同一提交，确认根下有普通文件 `README.md` 和目录 `compose`、`flow`，后两层分别能找到 `flow/agent` 和 `flow/agent/react`。`compose/internal` 虽在示例授权下，实际 `compose` 树中没有该项，不能凭授权补出目录。这次核对未调用 GitHub。

**为什么要保留目录标记？**　假设 `allow` 同时有文件 `a` 和路径 `a/x.go`，根目录的候选要同时保留 `a`、`a/`。实际条目是文件就按文件检查，是目录就只能导航到 `x.go`。若只按裸名称去重，容易把文件授权扩大为整个目录的读取权。见[同名与去重测试](../internal/tools/list_tree_access_test.go#L67)。

**子项过滤中的两个 mode 分别来自哪里？**　[接收者的 a.Mode](../internal/tools/list_tree_access.go#L75) 由应用授权和请求路径算出，参数 `mode fs.FileMode` 描述数据源返回的这一项。[treeResult](../internal/tools/list_tree.go#L186) 逐项传入 `TreeEntry.Mode`。[GitHub 适配器](../internal/source/github/tree.go#L159) 已对各层树条目的 `type` 和 `mode` 做显式映射。锁定的 Eino 提交中 `agent` 和 `react` 都是 `040000 tree`，都应映射到 `fs.ModeDir`。列出 `flow` 时只用 `agent/` 核对当层名称，下一次列出 `flow/agent` 时从原授权重新得到 `react/`，文件类型本身无法决定访问范围。

**源码与取舍**　WeKnora `3d8a8142` 的 [ListSandboxFilesTool.Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sandbox_ls.go#L164-L191) 先定位会话中的可访问根，再调用列表服务。eino-ext `03db0f5c` 的 [Local.LsInfo](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/adk/backend/local/local.go#L286-L306) 清理路径后调用本地 `ReadDir`。RepoPilot 要检测原始跳转，直接对解码后的路径调用 `fs.ValidPath`，再结合授权判断。请求根目录写 `.`，子目录写 `compose`，末尾的 `/` 用于标记授权和候选中的目录。

**为什么不直接取最终路径？**　[非递归列举](feishu/TECHNICAL_PLAN.md#L652)的目标由本次请求指定。已知完整路径时可以直接请求 `flow/agent/react`，[权限函数](../internal/tools/list_tree_access.go#L40)一次就能判定完整可见。请求 `flow` 时则只能展示下一层。用 `go test -overlay` 临时给出 `flow/agent/react/` 和 `flow/agent/other/` 两条授权，列出 `flow` 只得到一个候选 `agent/`。改用两个剩余路径作为候选后，现有精确匹配会把实际目录 `agent` 隐藏。也可以保留完整规则并在过滤时逐项判断祖先关系，当前选择提前提取和去重，让每个子项只做一次精确查找。临时用例已清理，未测试网络请求次数。

<a name="d02-list-execute"></a>

#### 从工具名到读目录方法，仓库和权限由谁指定？

**已实现并离线验证**　[装配测试](../internal/tools/list_tree_test.go#L147)把读目录方法和锁定仓库交给 `NewListTree`，再把工具注册到 `Registry`。收到 `list_tree` 后，应用用函数名查出 `core.Tool`，把上下文、单仓 `Scope` 和原始实参交给 `Execute`。Go 根据接口里的具体对象调用 `(*ListTree).Execute`。只有校验通过，才调用装配时传入的 `readDir(ctx, repo, sha, dir)`。D03 再由外层按调用 ID 写回结果。

**两份范围的作用**　锁清单规定应用能读到哪里，本次 `Scope` 规定任务实际需要什么。清单允许 `compose/`，任务只允许 `compose/visible.go` 时，列出 `compose` 可以读取一层目录，但只能返回 `visible.go`。若任务还指定了未获授权的 `private/`，则整次拒绝。多仓研究需先为当前步骤选定一个仓库。见 [ADR-017](DECISIONS.md#adr-017)。

**`xx/../yy` 由谁拒绝？**　[allowsRepo](../internal/tools/list_tree.go#L129) 核对本次任务的仓库名、SHA 和全部 `Allow` 规则。规则中出现 `xx/../yy`，即使请求根目录也会拒绝。若任务范围合法，跳转出现在模型的 `path`，则由 [checkListTreePermission](../internal/tools/list_tree_access.go#L27) 拒绝。两处都用 [validTreePath](../internal/tools/list_tree_access.go#L95) 检查原始路径段。先清理路径会抹去 `..`，只看前缀又会误信 `xx/`。用 `go test -overlay` 临时同时授权 `xx/` 和 `yy/`，两类跳转均返回 `FORBIDDEN` 且零读取，直接请求 `yy` 读取一次。测试使用模拟目录，临时文件已清理。

**参考与取舍**　Eino `2a53e467` 的 [newLsTool](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/filesystem/filesystem.go#L563-L583) 把参数交给后端的 `LsInfo`，再把路径拼成文本。eino-ext `03db0f5c` 的 [Local.LsInfo](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/adk/backend/local/local.go#L286-L306) 是一种本地实现，清理路径后调用 `os.ReadDir`。RepoPilot 也把数据读取交出去。当前只需读一层目录，用一个函数就能在测试时替换后端，原始路径必须在工具中先检查。

#### 为什么过滤在前，截断在后？看不到条目时一定是空目录吗？

**已实现并离线验证**　WeKnora `3d8a8142` 的 [ListSandboxFilesTool.Execute](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/sandbox_ls.go#L164-L211) 先判断工作区可访问根，再调用列表服务。源码注释说明按路径排序是为了让重复请求得到稳定的分页结果。RepoPilot 还需对同一目录里的条目分别授权。若第一项是隐藏条目，随后是 100 个可见文件，先截到 100 项会丢掉一个可见文件。[treeResult](../internal/tools/list_tree.go#L183) 先过滤、排序、去重，再按 100 项截断。

**结论边界**　完整响应中没有可见项时返回 `EMPTY`，表示本次授权下无可展示项。上游已截断时，有可见项就返回 `OK` 和已有证据，没有可见项则返回 `UNAVAILABLE`。两种情况都保留 `Truncated=true`，见[不完整响应测试](../internal/tools/list_tree_test.go#L227)。

#### 已有 ToolResult.Truncated，为什么 TreeListing 还要传截断标记？

**正确答案**　[TreeListing](../internal/core/tree.go#L15) 把数据源是否截断的信息交给工具。假设任务只允许 `flow/agent/react/`，列出 `flow/agent` 时只收到 `multiagent/`，过滤后可见项为零。若数据源明确返回完整列表，可以报告 `EMPTY`。若数据源已截断，`react/` 可能还在未返回的部分，只能报告 `UNAVAILABLE`。单凭切片和 nil 错误无法区分这两种结果。

**注意事项**　[readTree](../internal/source/github/tree.go#L209) 用 `*bool` 区分明确的 `false` 和缺失或 null，后两种按无效响应处理。校验后内部用 `bool` 即可。[treeResult](../internal/tools/list_tree.go#L198) 合并上游截断与本地可见项超过 100 条两种情况。权限过滤本身不算截断。见[空集反例](../internal/tools/list_tree_test.go#L227)与[数量边界](../internal/tools/list_tree_test.go#L204)。

<a name="d02-github-root"></a>

#### 读根目录为什么需要两种 SHA？证据应该用哪一个？

**正确答案**　Commit 记录一次提交，包含根树、父提交和提交信息。Tree 描述一层目录，每个条目记录名称、模式及所指向的对象。不同提交可以指向同一棵根树。按[技术方案](feishu/TECHNICAL_PLAN.md#L366)，先用锁定的提交请求 [Get a commit](https://docs.github.com/en/rest/commits/commits#get-a-commit)，核对响应的 `sha`，取 `commit.tree.sha`。再用它请求 [Get a tree](https://docs.github.com/en/rest/git/trees#get-a-tree)，核对返回的树标识。展示的 `Evidence.SHA` 仍用提交号，以便沿同一版本回查目录和文件。

**本地 Git 实证**　对 Eino 锁定提交 `2a53e467` 用 `git rev-parse '<提交>^{tree}'` 得到根树 `0c804213`。再用 `git ls-tree` 逐层核对，根树下的 `compose` 指向 `b66406f4`，`flow` 指向 `e5881700`，其下的 `agent` 指向 `ddf624c6`，再下一层的 `react` 指向 `70a637b1`。这些短标识只作展示。读取 `flow/agent/react` 时，每层只需按目录名找到下一棵树，最后列出 `react` 的直接子项。[逐层定位](#d02-github-path)已用本地 HTTP 服务验证。

**注意事项**　GitHub 的 `recursive` 参数只要出现就表示递归，传 `false` 也会触发。非递归请求须完全省略它。根树只能证明根目录有哪些条目，不能据此断言 `flow` 里一定存在 `agent`。见 [ADR-018](DECISIONS.md#adr-018)。

**参考与取舍**　Eino `2a53e467` 的 [newLsTool](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/filesystem/filesystem.go#L563-L582) 把路径交给 [Backend.LsInfo](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/filesystem/backend.go#L243-L249)。开发参考 eino-ext `03db0f5c` 的 [Local.LsInfo](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/adk/backend/local/local.go#L286-L307) 用 `os.ReadDir` 读当前文件系统。WeKnora `3d8a8142` 的 GitLab [ListResources](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/connector.go#L77-L116) 将默认分支和目录交给 [client.tree](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/client.go#L273-L296) 分页取一层，另由 [walkFiles](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/connector.go#L447-L479) 处理递归。在三仓的 Go 实现中未找到相同的 GitHub 请求链。RepoPilot 沿用工具与后端分工，按锁定版本自行解析 GitHub 树对象。

<a name="d02-github-path"></a>

#### 非递归查询为什么要发五次请求？找到目录名能立刻发下一次吗？

<a name="d02-tree-calls"></a>

**整体调用关系**　以列出 `flow/agent/react` 为例。装配时把 `reader.ReadDir` 传给 `tools.NewListTree`，所以 [ListTree.Execute](../internal/tools/list_tree.go#L113) 调用 `t.readDir` 时会进入 [TreeReader.ReadDir](../internal/source/github/tree.go#L61)。下图展示成功路径，循环内的提前返回见[判断流程](#d02-tree-branches)。

```text
ListTree.Execute()                      校验实参、单仓 Scope 和完整请求路径
    │
    ▼ t.readDir(ctx, repo, sha, "flow/agent/react")
TreeReader.ReadDir()                    从锁定提交逐层定位目标目录
    │
    ├── allowsTreeDir()                 按清单检查能否访问目标目录
    │
    ├── cachedRoot()                    按仓库和提交查根树 SHA
    │     └── 未命中 → rootTreeSHA()    核对提交并取出根树 SHA
    │                    └── getJSON()  GET /repos/{repo}/commits/{sha}
    │
    └── for 循环                        依次读取根、flow、agent、react
          ├── cachedTree()              按仓库和当前树 SHA 取一层 gitTree
          │     └── 未命中 → readTree()  读取并校验一层
          │                   ├── getJSON()   GET /repos/{repo}/git/trees/{treeSHA}
          │                   └── fileMode()  将 Git 类型和模式转换为 Go 文件模式
          │
          ├── 还有路径段 → tree.entries[name]  查找并核对下一级目录，再用其 SHA 继续循环
          └── 已到目标   → tree.listing()      转成 core.TreeListing，保留截断标记
                              │
                              ▼
返回 ListTree.Execute() → treeResult()  按本次授权过滤、排序、去重，最多展示 100 项
```

**正确答案**　一次无缓存查询需要先用提交找到根树。查询 `flow/agent/react` 时，[ReadDir](../internal/source/github/tree.go#L61) 依次读根树找 `flow`、读 `flow` 找 `agent`、读 `agent` 找 `react`、读 `react` 列出直接子项，共 1 次提交查询和 4 次单层树查询。第 4 次请求只拿到了 `react` 的树标识，第 5 次才能知道里面有没有 `callback.go`。这条链有数据依赖，不能事先并行发出。

**为什么整层校验**　一个响应可能先给出目录 `sub`，后面又给出同名链接。若命中首项就发起请求，发现冲突时访问已经发生。[readTree](../internal/source/github/tree.go#L205) 校验整层后才交出名称到对象的映射。下一跳必须精确命中目录，`sub_extra`、普通文件、链接和子模块都不能替代 `sub`。只在适配器内保留对象 SHA，工具仍按原始 `Scope` 筛选证据。

**注意事项**　祖先树被截断时无法排除同名冲突，保守停止并返回 `UNAVAILABLE` 和 `Truncated=true`。完整祖先中缺少目标时，读取器返回 `fs.ErrNotExist`，工具返回 `UNAVAILABLE`，没有得出目标目录为空的依据。若目标树被截断，已验证的可见条目仍可展示，保留截断标记。不同处理的代价与重评条件见 [ADR-018](DECISIONS.md#adr-018)。

#### ReadDir 循环里的 dir 为什么越来越短？为什么要单独写 listing？

<a name="d02-tree-branches"></a>

**循环内的判断流程**　展开上图的 [for 循环](../internal/source/github/tree.go#L73)。以正在读取 `flow` 树的这一轮为例，此时 `dir = "agent/react"`。

```text
cachedTree(ctx, repo, treeSHA) 取当前树，未命中时调用 readTree
    ├── 失败 → 返回读取错误
    ▼ 成功
dir 是 "." 或 "" 吗？
    ├── 是 → 返回 tree.listing()，保留目标树的截断标记
    ▼ 否
当前祖先树被截断了吗？
    ├── 是 → 停止定位，只返回 Truncated=true，工具报告 UNAVAILABLE
    ▼ 否
strings.Cut(dir, "/") → name = "agent"，rest = "react"
    │
    ▼
child, ok := tree.entries[name]
    ├── !ok                    → fs.ErrNotExist    名称不存在
    ├── child.mode.IsRegular() → fs.ErrInvalid     普通文件不能作为目录
    ├── !child.mode.IsDir()    → fs.ErrPermission  禁止跟随链接或子模块
    ▼ 确认为目录
treeSHA, dir = child.sha, rest
    │
    ▼
下一轮读取 agent 树，剩余路径为 "react"
```

**正确答案**　[Execute](../internal/tools/list_tree.go#L105) 用完整路径检查本次任务权限。[allowsTreeDir](../internal/source/github/tree.go#L107) 在联网前用清单上限检查完整路径，返回值只决定能否查询。通过后，[ReadDir](../internal/source/github/tree.go#L73) 用 `treeSHA` 表示当前要读的树，用局部变量 `dir` 表示从这里还要走的路径。每轮从当前树中精确查一个目录名，同时更新这两个变量。调用方的 `args.Path` 和原始授权都保持不变。

**注意事项**　用临时 `go test -overlay` 跟踪[模拟请求](../internal/source/github/tree_path_test.go#L23)。读到 `agent` 树时，`dir` 只剩 `react`。此时查表得到 `react` 的树 SHA，剩余路径为空。还要再读一次树，才拿到模拟的 `callback.go`。[readTree](../internal/source/github/tree.go#L205) 在内部映射中保留子项 SHA，便于继续定位。抵达目标后，[listing](../internal/source/github/tree.go#L192) 只返回名称、模式和截断标记，不再发请求。过早转换会丢掉下一层的查询依据。临时跟踪已清理。

**为什么先看 ok，再判断普通文件和目录？**　[定位下一段](../internal/source/github/tree.go#L86)时，`strings.Cut("react", "/")` 返回 `"react", "", false`，这里的 false 只表示没有分隔符，仍要查找最后一段。查表的 `ok` 则决定条目是否存在。缺失时 Go 返回零值，`fs.FileMode(0).IsRegular()` 为真。先判断 `!ok` 才能区分缺失与同名普通文件。后者不能作为目录，返回 `fs.ErrInvalid`。其余非目录（链接、子模块）按禁止跟随处理，返回 `fs.ErrPermission`。

**反例复测**　用临时 `go test -overlay` 验证[异常停止用例](../internal/source/github/tree_path_test.go#L102)。让缺失项的零值进入普通文件判断，`fs.ErrNotExist` 被误判为 `fs.ErrInvalid`。去掉普通文件分支后，文件也命中 `!IsDir()`，[工具层](../internal/tools/list_tree.go#L158)把结果从 `UNAVAILABLE` 误报为 `FORBIDDEN`。临时文件已清理。

<a name="d02-cache"></a>

#### 同一个目录在 gitTree、TreeListing 和 ToolResult 中分别保留什么？

**正确答案**　两个任务都列出 Eino 提交 `2a53e467` 的 `flow/agent/react`。A 获准访问整个 `flow/agent/react/`，B 只获准访问 `flow/agent/react/callback.go`。两者查询同一棵树，最终可见的文件分别有 6 个和 1 个。RepoPilot 选择在 GitHub 适配器内复用完整的 `gitTree`，每次调用仍按当前任务的授权生成答案。

<a name="d02-cache-flow"></a>

**三个缓存选项在调用链中的位置**　沿[目录查询流程](#d02-tree-calls)看一次成功调用。图中标出三个可以考虑保存数据的位置，当前只在选项一缓存目录内容。

```text
ListTree.Execute()                    校验实参，按当前 Scope 检查完整路径
    │
    ▼
TreeReader.ReadDir()                  核对清单上限，按提交定位根树
    │
    ▼
cachedTree(repo, treeSHA)             每层都查缓存，命中时跳过本层 HTTP 请求
    ├── 未命中 → readTree()           请求 GitHub，校验名称、对象 SHA 和类型
    ▼
gitTree                               ① 适配器内部的目录表，保留子项 SHA
    ├── 尚未到达目标 → 取子目录 SHA，回到 cachedTree()
    ▼ 已到达目标
tree.listing()                        为本次调用新建切片，去掉子项 SHA
    │
    ▼
core.TreeListing                      ② 工具收到的目录列表，A、B 各有 6 项
    │
    ▼
treeResult() → allowsChild()          逐项检查本次授权，再排序、去重、限量
    │
    ▼
core.ToolResult                       ③ 任务答案，证据仍引用锁定的提交 SHA
    ├── A → 6 个文件名
    └── B → 只有 callback.go
```

<a name="d02-cache-comparison"></a>

**三个选项的取舍**　下表假设仓库和提交相同，两个任务都已获准列举目标目录。跨任务复用指共享同一份数据后，仍能为各自的权限范围生成正确答案。

| 对比项 | ① [gitTree](../internal/source/github/tree.go#L178) | ② [core.TreeListing](../internal/core/tree.go#L15) | ③ [core.ToolResult](../internal/core/tool_execution.go#L21) |
| --- | --- | --- | --- |
| 产生位置 | GitHub 适配器的 `readTree` | 目标树的 `listing` | 工具层的 `treeResult` |
| 主要内容 | 名称到文件模式、对象 SHA 的映射 | 名称和文件模式组成的切片 | 状态码、摘要和本次可见项的证据 |
| 能否用子项 SHA 继续定位子树 | 可以，用目录名查出下一层 SHA | 不可以，转换时已去掉 SHA | 不可以，证据中的提交 SHA 只标明版本 |
| 是否已按任务过滤子项 | 否 | 否 | 是 |
| 截断标记 | 记录上游截断，只缓存完整树 | 传递上游截断 | 合并上游截断和本地 100 项上限 |
| 不同授权能否复用 | 可以，适配器内部只读共享 | 可以，须防止调用方改写共享切片 | 不能直接共享，答案取决于当前授权 |
| 选择这一层的代价 | 每次仍需生成列表并过滤、排序 | 已知父目录列表也要另查子目录 SHA | 要区分授权范围并处理权限变化，复用机会减少 |

**反例与验证**　如果只按仓库、提交和路径缓存最终答案，先 A 后 B 会让 B 多看到 5 个文件名，先 B 后 A 会让 A 少看到 5 个。采用选项一后，[本地模拟实验](#d02-cache-tests)按 A → B → A 查询，可见文件数保持 6、1、6，三次新增 GET 分别为 5、0、0。该结果验证了同一读取器内的复用与权限隔离，未测公网耗时。

<a name="d02-cache-tables"></a>

#### roots 和 trees 两张表怎样配合定位目录？

**缓存设计图**　查询 Eino 的 `flow/agent/react`。提交 SHA 固定要分析的仓库版本，树 SHA 标识某一层目录的内容。下图的标识取自本地锁定提交，每行省略相同的仓库名 `cloudwego/eino`，SHA 只展示前八位。实际查表使用仓库名和完整 SHA。

```text
ReadDir(repo, 2a53e467, "flow/agent/react")  先核对清单授权
    │
    ▼
roots   键是 Revision，值是根树 SHA         未命中时查 commits/{提交 SHA}
    └── 2a53e467 → 0c804213
                     │
                     ▼
trees   键是 treeKey，值是单层 gitTree      每缺一层才查一次 git/trees/{树 SHA}
    ├── 0c804213 → 根目录   ──查 "flow"──→ e5881700
    ├── e5881700 → flow    ──查 "agent"─→ ddf624c6
    ├── ddf624c6 → agent   ──查 "react"─→ 70a637b1
    └── 70a637b1 → react   ──到达目标───→ 6 个直接子项
                                            │
                                            ▼
                              listing() 为本次请求新建切片
                              treeResult() 按本次 Scope 筛选
                              证据保留提交 2a53e467 和完整路径
```

**怎样读图**　图中展示的是成功加载后的 `entry.value`。两张表的 [items](../internal/source/github/tree_cache.go#L45) 实际存放 `*objectEntry[V]`，这样加载尚未完成时也能通过同一个条目协调等待者。`roots` 的 V 是 `string`，`trees` 的 V 是 `gitTree`。

**为什么分开存**　只存目录树，每次还得查询提交。只存根树 SHA，仍须请求每一层目录。新建一个 [TreeReader](../internal/source/github/tree.go#L28)，完整读完上图会留下 1 条提交映射和 4 棵树，再查同一路径可省去全部 5 次 GET。同仓另一个提交指向相同根树时，只需再核对该提交。换仓后，即使 SHA 相同也要独立查表。见[版本隔离测试](../internal/source/github/tree_cache_test.go#L178)。

**范围与容量**　[两张表](DECISIONS.md#adr-019)各自持有一把锁，随读取器释放，每张表最多保留 64 个已完成对象。正在加载的占位条目也计入表长，收尾时若超限就移除当前条目。这里没有限制在途请求数或总字节数。即使全部命中，[工具入口](../internal/tools/list_tree.go#L105)仍检查本次授权，[生成证据](../internal/tools/list_tree.go#L183)时仍使用本次提交和路径。见 [D02-P20](#d02-p20)。

**源码对照**　Eino `2a53e467` 的 [loadContent](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/agentsmd/agentsmd.go#L184-L203) 将成功加载的非空内容保留在一次 Run 内，减少重复加载。开发参考 eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 [BingClient.Search](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/bingsearch/internal/bingcore/client.go#L179-L229) 先校验搜索参数，按包含分页等条件的键查缓存，请求成功后写入。WeKnora `3d8a8142` 的 [MCP 工具发现](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/mcp_catalog.go#L730-L741) 先拿目录快照，列举时仍用 [visibleTools](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/tools/mcp_catalog.go#L337-L359) 复核当前策略。RepoPilot 参考其缓存范围、键和可见性分工，具体的 Git 对象键和并发等待逻辑由本项目设计。

<a name="d02-cache-get"></a>

#### 同一棵树尚未读完，第二个调用如何复用第一次请求？

**并发流程图 · 当前使用 Mutex**　[cachedRoot](../internal/source/github/tree_cache.go#L22) 和 [cachedTree](../internal/source/github/tree_cache.go#L34) 都把加载函数传给 [get](../internal/source/github/tree_cache.go#L62)。下面展开查询 `react` 树的那一次 `get`。A、B 使用同一个读取器，查询同一个键。只有在锁内登记条目的调用才执行 [fill](../internal/source/github/tree_cache.go#L106)。

```text
A 首先查询 70a637b1                         B 随后查询 70a637b1
    │                                           │
    ▼                                           │
加锁 → 查表未命中 → 登记 entry → 解锁           │
    │                                           ▼
    ▼                                       加锁 → 取得同一个 entry → 解锁
fill → load → readTree                          │
    │  锁外等待 GitHub，其他键可以查询           ▼
    │                                       select 等待两个事件之一
    │                                           ├─ B 的 ctx 取消 → 仅 B 退出
    ▼                                           │
写入结果或保留 abandoned=true                   │
    ▼                                           │
defer 加锁 → 按需移除条目                       │
    ├─ close(entry.ready) ────────────────────→ 收到关闭信号，复查 B 的 ctx
    ▼                                           ├─ 已取消 → 返回 B 的错误
解锁，完成 A 本次调用                           ├─ abandoned → 回到 get 循环查表
                                                └─ 否则 → 返回 entry.value、entry.err
```

**为什么先解锁再等**　表锁让查找与登记一次完成，防止同键请求各发一次 GET。B 拿到条目指针时，A 可能还没有写入结果。若 B 持锁等 `ready`，A 在收尾时就拿不到锁来关闭通道，双方会相互等待。

**为什么关闭通道**　[close(entry.ready)](../internal/source/github/tree_cache.go#L118) 表示本次加载结束。只发送一个值最多通知一个接收者，关闭通道能让所有等待者继续，后续命中也能立即接收。根据 [Go 内存模型](https://go.dev/ref/mem#Channel_communication)，B 从已关闭的通道接收后，可以安全读取 A 在关闭前写入的字段。结果存在 [entry](../internal/source/github/tree_cache.go#L50) 里，发布后只读。通道关闭本身不保证加载成功。

**同批调用与后续请求**　同批等待者已经持有条目指针。即使从 map 删除该键，指针仍指向这次加载的结果。`abandoned` 决定等待者是否重新查表，`keep` 和表长决定后续请求能否复用。下表假设 B 自己未取消。

| A 的加载结果 | 关闭时 abandoned | B 醒来后的处理 | 本次条目是否保留 |
| --- | --- | --- | --- |
| 完整成功，未超限 | false | 共享只读树，包括完整空树 | 保留 |
| 树被截断 | false | 共享本次结果，保留截断标记 | 移除 |
| 上游限流等普通错误 | false | 返回相同错误，不自动重试 | 移除 |
| 完整成功，收尾时超限 | false | 仍能读取本次完整结果 | 移除 |
| A 取消或 `load` 发生 panic | true | 重新查表，仍未命中才竞争加载权 | 移除 |

A 取消后，要等加载函数退出、`defer` 关闭通道，B 才会收到该信号。`fill` 不会吞掉 panic。见[等待测试](../internal/source/github/tree_cache_test.go#L228)、[恢复测试](../internal/source/github/tree_cache_test.go#L98)和[多等待者实验](#d02-cache-broadcast)。

<a name="d02-cache-lock"></a>

#### 每次 get 都加互斥锁会持续占用 CPU 吗？能否用双重检查锁定（DCL）？

**已确认保留 `sync.Mutex`**　[get](../internal/source/github/tree_cache.go#L69) 在同一张表内串行查找和登记条目。A 登记后就释放锁，B 查到条目后也释放锁。A 请求 GitHub 期间，B 在锁外等 `ready`，C 可以查另一棵树。[fill](../internal/source/github/tree_cache.go#L109) 收尾时再次持锁，按需删除条目并关闭通道。提交表和树表各有自己的锁。

**等待成本**　Go 1.27.4 的 `internal/sync/mutex.go:61–150` 先用 CAS 尝试加锁。竞争时，只有满足多核运行、当前 P 本地队列为空等条件且锁未进入饥饿模式，才会短暂自旋。仍拿不到锁可以入队挂起，等待唤醒，见 `runtime/proc.go:7989` 和 `runtime/sema.go:179–195`。挂起期间该 goroutine 不持续执行指令。高频争抢、短暂自旋和调度唤醒仍会消耗 CPU。源码中的 1 ms 用于判断饥饿状态，不能据此计算自旋时长。

**备选流程 · RWMutex + DCL，仅做过临时实验**　普通 map 可能被并发初始化、插入或删除，即使操作不同键，首次查询也要同步。`RWMutex` 不能把已持有的读锁直接升级为写锁。

```text
RLock → 第一次查表 → RUnlock
    ├── 已有条目 → 等 ready 或自己的 ctx 取消
    ▼ 未命中，期间其他调用可能已登记条目
Lock → 第二次查表
    ├── 已有条目 → Unlock → 等 ready 或自己的 ctx 取消
    ▼ 仍未命中
登记 entry → Unlock → fill 在锁外加载 → 沿用原有收尾流程
```

**为什么复查**　A 和 B 同时在读锁下查到空值，A 先拿写锁登记，B 拿到写锁时如果直接登记，就会覆盖 A 的条目，再发一次 GET。当前实现把查找和登记放在同一次互斥加锁内，没有释放锁的间隙，查一次就够。

**源码对照**　WeKnora `3d8a8142` 的 [getAccessToken](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/im/dingtalk/adapter.go#L626-L656) 在读锁下检查令牌有效期，换写锁后复查，再持锁发起刷新。它管理一个令牌。若整张树表在联网期间持有写锁，无关目录也得排队。临时方案只借鉴两次检查，仍在锁外加载。

**取舍与重评条件**　[当前预算](feishu/TECHNICAL_PLAN.md#L421)为每轮最多 3 个独立只读请求。[全命中实验](#d02-lock-tests)中，3 并发下两版 `get` 吞吐量接近，`ReadDir` 样本范围重叠。10 并发下 DCL 有收益，但读锁需要增减共享计数，写者等待时会阻塞新读者，未命中还要再加锁查表。当前选择见 [ADR-019](DECISIONS.md#adr-019)。若未来多个任务持续并发共享读取器，先确认表锁是瓶颈，再按实际命中率复测 CPU、吞吐和尾延迟。

<a name="d02-replay-design"></a>

#### GitHub 已经真实返回了 compose/，为什么还要回放两份响应？

**正确答案**　根目录查询先从提交响应中取得根树 SHA，再用它请求目录。只保存最终的 `ToolResult` 会跳过提交解析、树类型校验和权限过滤。保存这两次 HTTP 响应中的必要字段，本地就能重走完整链路。真实验收确认当时能访问 GitHub，回放保证固定输入下出现的回归可以反复定位。

```text
                     同一份 repos.lock，同一个根目录参数
                                    │
                 Registry.Lookup("list_tree") → Execute
                                    │
                          TreeReader.ReadDir
                         ┌──────────┴──────────┐
        RP_LIVE=1 的真实测试                独立的回放测试
          api.github.com                  本地 httptest 服务
          ① GET commits/2a53e467          ① eino_commit.json
          ② GET git/trees/0c804213        ② eino_root_tree.json
                         └──────────┬──────────┘
                     同一套解码、校验、过滤和排序逻辑
                                    │
                   核对 1 条证据、提交、路径和全部 6 项
```

**注意事项**　图中省略仓库前缀并缩写 SHA。两种测试各建一个读取器，回放只把 HTTP 地址换成本地服务。期望列表独立给出，避免测试也调用被测过滤函数。若直接把 6 个已过滤的名字当作上游输入，误删权限判断仍可能通过。样本保留 19 个不可见项的位置、类型和模式，替换名称和对象 SHA，仍可检出越权。详见[真实记录](#d02-live)与[离线验证](#d02-replay)。

**参考实现**　开发参考 eino-ext `03db0f5c5bdf69f798db7ca6418fa499cf86a228` 的 [TestResponsesLive](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/ark/v2/responses_live_test.go#L39-L59) 先检查显式开关，默认跳过，启用后才构造客户端并核对响应。[TestDDGS_News](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/duckduckgo/ddgsearch/search_news_test.go#L27-L59) 用本地服务返回固定标识，再检查第二个请求是否带上它。RepoPilot 借鉴开关和两步请求校验，把提交与根树的实际响应脱敏后作为固定输入。试验未引入参考仓库依赖。

<a name="d02-allow-sort"></a>

#### 排序已经能发现重叠，前缀树解决什么问题？

**已实现**　[LoadLock](../internal/source/github/lock.go#L79) 将每个仓库的授权单独交给 [sortAllow](../internal/source/github/allow.go#L27)。按原顺序找到第一条格式错误，只对它之前的合法规则排序。目录保留末尾的 `/`，所有后代构成紧跟它的连续区间，重复项也会相邻。因此只需检查排序副本中的相邻项就能发现冲突。原切片仍用于返回清单和继承入库范围。

**报哪两条**　原始输入为 `["a/z.go","a/b.go","a/"]`。排序后 `a/` 紧邻 `a/b.go`，对应原下标 2 和 1。按清单顺序，第三条覆盖的最早一项却是下标 0。只在发现重叠时才按原顺序向[路径段前缀树](../internal/source/github/allow.go#L87)插入。插入第一条时 `a/` 节点记下 0，第二条共用节点并保留 0，第三条在已有子项的节点结束，报告 0 和 2。若先有父目录，插入后代时遇到旧叶子就能报错。文件 `a` 和目录 `a/` 走不同的边。

**怎样复用排序结果**　授权互不重叠时，若某个目录覆盖目标，它和目标之间的任何其他授权也必在该目录内，已被前一步拒绝。因此 [covers](../internal/source/github/allow.go#L61) 对显式入库规则二分查找，精确命中就通过，否则只检查插入点前一条。省略 `index_include` 仍然复制原清单。只在清单加载期间使用这份索引。见 [ADR-015](DECISIONS.md#adr-015)。

**源码对照**　WeKnora `3d8a8142` 的 GitLab 连接器在 [parseConfig](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/types.go#L58-L68) 里先去除首尾斜杠，再用 [collapsePaths](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/types.go#L90-L115) 排序、查已保留的祖先、跳过重复选择。注释点明 [docs-old 会排在 docs 和 docs/sub 之间](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/datasource/connector/gitlab/overlapping_paths_test.go#L48)，所以要沿父目录逐层查表。RepoPilot 保留 `/` 后顺序变成 `docs-old/`、`docs/`、`docs/sub/`，相邻检查成立。发现冲突时要求配置者修正。

**参考边界**　Eino `2a53e467` 的 [LsInfo](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/filesystem/backend_inmemory.go#L63-L129) 用 `path+"/"` 筛选内存路径，提取直接子项后排序。开发参考 eino-ext `03db0f5c` 的 [Local.GlobInfo](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/adk/backend/local/local.go#L835-L879) 遍历本地目录，计算相对路径、匹配模式后再排序。两者排序的是结果。清单按需建树定位原始冲突由 RepoPilot 自行设计。

<a name="d02-allow-cost"></a>

#### 校验快 38 倍、查询快 26 倍，一次清单加载能快多少？

**正确答案**　先看每个基准计时的工作量。[校验基准](../internal/source/github/allow_test.go#L104)每次处理一整份授权，包含构造排序副本或从头建树。[查询基准](../internal/source/github/allow_test.go#L187)在计时前准备好索引，每次只查一个可命中的目标。估算这两步的合计耗时，可以用「一次校验耗时 + 查询次数 × 平均单次查询耗时」，再比较新旧总耗时。

**注意事项**　[正式清单](../repos.lock)中，Eino 省略 `index_include`，[indexRules](../internal/source/github/lock.go#L97) 直接复制授权，查找 0 次。WeKnora 显式列出 3 项，查找 3 次。两仓分别只有 6、5 条授权，不能套用 [1,024 条合成规则的查询耗时](#d02-allow-bench)。评估真实加载时间还须包含文件读取、JSON 解码等工作，目前没有整次加载的加速数据。

<a name="d02-resident-index"></a>

#### 10 万条规则、每秒 5 万次路径检查、每小时更新一次，服务端如何选索引？

**正确答案 · 场景推演**　按稳定流量算，每次构建后能复用 1.8 亿次。沿用目录保留斜杠且授权互不重叠的约束，可以先用常驻的只读有序切片。二分约需 17 次比较，精确查找未命中时检查前一项。路径段 Trie 走到授权目录即可提前通过，在[本次合成输入](#d02-resident-bench)上查询更快。若实际负载的尾延迟或 CPU 开销受此限制，再比较两者的并发吞吐、P99、常驻内存、GC 和换版峰值。

**注意事项**　更新频率低，适合在后台构建并验证完整新版本，再用 Go 的 `atomic.Pointer` 一次发布。请求开始时只加载一次快照，保证路径判断和返回过滤使用同一份权限。更新失败不能发布半份规则，旧权限能否继续生效要看撤权时限。此处只讨论服务端选型，当前 CLI 仍按 [ADR-015](DECISIONS.md#adr-015) 在清单加载期间使用排序副本。

<a name="d02-principles"></a>

### 设计思想与原则

<a name="d02-p01"></a>

#### D02-P01 · 由持有完整集合的一方在写入前检查唯一性

**已采用并验证**　同一工具可出现在两张独立的表里。同一张表内的名字发生冲突时，单个工具看不到另一项，覆盖后又失去了比较依据。[注册入口](../internal/tools/registry.go#L53)先查重，再同时维护映射和声明。每轮请求的候选名单仍由模型选项层独立检查。见[重名反例](#d02-qa)。

<a name="d02-p02"></a>

#### D02-P02 · 用独立调用场景检验类型名

**已采用的命名**　拿掉 ReAct 循环后，`ToolSpec`、`ToolCall`、`ToolResult` 仍能区分声明、调用请求和执行结果。这个名称适用于工具返回值，不能据此把其他来源的观察数据也归入工具结果。见 [ADR-010](DECISIONS.md#adr-010)。

**职责边界**　工具名选择实现，调用 ID 标识某一次请求。让持有原始请求的调用方负责配对，工具就能在没有模型的情况下独立执行。代价是并发时调用方必须保留每次调用的 ID，不能根据完成顺序猜测归属。见[同名调用测试](../internal/core/message_test.go#L40)和[结果消息转换](../internal/model/message_test.go#L236)。跨消息配对待 D03 验证。

<a name="d02-p03"></a>

#### D02-P03 · 把授权来源和外部输入分开传递

**已验证**　让应用给出仓库版本，模型只提出路径。[契约测试](../internal/core/tool_execution_test.go#L74)固定路径，切换模拟提交。[执行测试](../internal/tools/list_tree_test.go#L147)再核对传给数据源的仓库名、提交和目录，并检查同一工具能随任务切换范围。若调用方指定的 SHA 与装配时的快照不同，拒绝读取。

<a name="d02-p04"></a>

#### D02-P04 · 区分稳定的展示顺序和执行优先级

**已采用并验证**　[候选顺序用例](../internal/model/tool_test.go#L41)先指定 `search_code` 再指定 `list_tree`，发出的声明仍是 `list_tree` 在前。[注册表用例](../internal/tools/registry_test.go#L116)先注册 `read_file` 再注册 `list_tree`，声明顺序不变，查找 `list_tree` 仍取回第二个对象。展示顺序由装配方控制，执行对象由名称决定。

<a name="d02-p05"></a>

#### D02-P05 · 验证写入失败后仍能观察到原有行为

**已验证**　重名注册即使返回预期错误且声明只有一份，也可能改写了执行对象。让两个替身返回不同标记，再按真实调用路径查找、执行并核对次数，能检出这种错误。测试只依赖公开行为，代价是要准备可区分的替身。见[故障注入结果](#d02-tests)。

<a name="d02-p06"></a>

#### D02-P06 · 必需的校验应该放在所有调用路径都会经过的位置。

**已采用并验证**　先列出访问数据的所有入口，再逐条检查能否绕过校验。应用可用 `Registry.Lookup` 查回对象，也可直接向 [ListTree.Execute](../internal/tools/list_tree.go#L91) 传入 `{}`。只在注册表检查，第二条路径就会漏掉缺少 `path` 的错误。现在两条路径都在 `Execute` 内完成实参和权限检查。

**怎样检验**　[两条调用路径](../internal/tools/list_tree_test.go#L41)传入 `{}` 都返回 `BAD_ARGS`，未触发读目录方法。工具声明和解码逻辑仍需分别维护，修改字段时要对照同一组输入复查两者。见 [D01-P04](#d01-p04) 与[实参校验职责](#d02-args)。

<a name="d02-p07"></a>

#### D02-P07 · 等第二个工具出现相同的解码需求时，再提取公共函数，避免过早抽象。

**已采用**　D02 只计划实现 `list_tree`，先用私有函数 [parseListTreeArgs](../internal/tools/list_tree_args.go#L19) 处理它的实参。现在设计通用解析器，容易把“根目录用点号表示”这样的目录规则带给其他工具。暂缓提取的代价是后续可能要迁移两个调用点和对应测试。见 [D01-P02 · 用真实差异决定抽象时机](#d01-p02)。

**何时提取**　第二个工具出现时，先比较两者对相同输入的预期行为。假如 `read_file` 也需要拒绝重复键和未知字段，就可以共用严格解码函数。两个工具都接收 `path`，但 `.` 能表示要列出的根目录，却不能指定要读取的文件。各自保留路径语义，提取前后用两组用例确认共同规则和差异都得到保留。见[工具参数约定](feishu/TECHNICAL_PLAN.md#L605)。

<a name="d02-p08"></a>

#### D02-P08 · 解码成功后仍要检查业务约束，解码失败时要丢弃部分结果。

**已验证**　`{}` 能解码成功，却没有给出目录。反过来，`{"path":".","sha":"main"}` 会在读到 `sha` 时报错，此时 `Path` 可能已经是 `.`。解析器只在全部检查通过后交出参数，其余情况返回零值和固定的字段提示。代价是调用方看不到底层解码细节，收益是不会误用半份参数或回显未经信任的字段。见[故障注入](#d02-args-tests)。

<a name="d02-p09"></a>

#### D02-P09 · 验证一条拒绝规则时，让输入满足其余条件。

**已验证**　单测 `{"limit":10}` 时，即使解码器忽略了额外字段，缺少 `path` 仍会让测试通过。改用 [`{"path":".","limit":10}`](../internal/tools/list_tree_args_test.go#L55)，关闭未知字段检查就会使测试失败。单独验证每条规则后，再用多处错误的输入检查失败顺序或信息泄露。见[故障注入](#d02-args-tests)。

<a name="d02-p10"></a>

#### D02-P10 · 同一层的正向授权取并集，独立的权限上限取交集。

**已采用并验证**　先问每条规则是授予一项能力，还是给已有能力再加一道限制。两条独立目录授权 `compose/` 和 `schema/` 都应生效。任务收窄到 `compose/visible.go` 后，只能展示该文件。若任一任务规则越过清单上限，[整次请求会被拒绝](../internal/tools/list_tree_test.go#L79)。一个反例是把同一列表里重叠的规则自动缩到最窄。删掉 `flow/xx/` 后只剩 `flow/`，删一条授权反而扩大了权限。清单加载时已要求配置者显式消除重叠。见[授权示例](#d02-allow)。

<a name="d02-p11"></a>

#### D02-P11 · 目录导航和内容读取要分别授权。

**已在权限函数中验证**　只授权 `flow/agent/react/` 时，逐层列目录需要看见 `flow/` 和 `agent/`。每层仅显示通向授权目标的直接子项，避免暴露同级文件名。代价是对请求目录和返回条目分别检查。[子项测试](../internal/tools/list_tree_access_test.go#L88)确认 `agent/` 可见，`retriever/` 不可见。[执行测试](../internal/tools/list_tree_test.go#L113)确认直接请求越界目录时没有调用数据源。见[授权示例](#d02-allow)。

**判断边界**　权限决定哪些条目可以显示，锁定的 Git 树决定哪些条目真实存在。显示目录名称会透露该层入口存在。当前允许显示通向授权目标所需的入口，每次请求都从原始授权重新判断。若清单允许整个 `flow/`，任务只允许 `flow/agent/react/`，用展示出来的 `flow/` 替换任务授权会放开兄弟目录。若清单也只允许这条深层路径，提前扩大的任务范围会被拒绝。见[三级授权对照实验](#d02-list-scope)。

**类型转换反例**　通过 `go test -overlay` 验证，直接把 Git 目录 `040000` 或符号链接 `120000` 的八进制值转成 `fs.FileMode`，Go 的 `IsRegular()` 均返回 true。适配器须显式转换类型，遇到未知或不一致的类型不能回退到零值普通文件。临时测试已清理。后续[模式测试](../internal/source/github/tree_test.go#L260)已验证适配器能区分目录、普通文件、可执行文件、链接和子模块。

**请求决定列举哪一层，授权决定该层哪些条目可见。** 已知深层目录时可以直接做权限判断。列出祖先目录时，多条授权可能共用下一段，不能替调用方任意选定其中一个深层目标。见[共用目录的反例](#d02-list-scope)。

<a name="d02-p12"></a>

#### D02-P12 · 目录按路径段前缀匹配，文件按完整路径匹配。

**已用于清单**　`flow_extra/` 以 `flow` 开头，却不在 `flow/` 下。目录规则末尾的斜杠决定了匹配边界。文件 `main.go` 和 `main.go.bak` 也应分别授权。比较前须验证规则格式，遇到 `..` 等非法路径段先拒绝。清单规则之间的覆盖判断不能直接用于未校验的模型实参。见[冲突与相似名称测试](../internal/source/github/lock_test.go#L65)。

<a name="d02-p13"></a>

#### D02-P13 · 优化前先列出调用方能观察到的行为，包括先报告哪一条错误。

**已验证**　批量校验要同时保留输入顺序、首个错误和原始下标。对 `["z/","z/file","../bad"]`，先报最后一条格式错误会掩盖前两条重叠。现在只检查首个格式错误之前的重叠，冲突时再按原顺序建树。额外成本集中在无效配置上。[反例测试](../internal/source/github/lock_test.go#L105)还覆盖两组独立冲突，防止字典序靠前的冲突抢先报出。

<a name="d02-p14"></a>

#### D02-P14 · 选择数据结构时，把构建成本、查询次数和失败位置一起算进去。

**已实测**　清单加载一次，检查几条入库规则就可以丢弃索引。1,024 条合成授权用排序副本只需一次堆分配，每次从头建前缀树需要 1,141 次。当前只在需要定位重叠时建树。大清单提早冲突时，旧版可以更快返回。若以后同一份授权要服务大量在线查询，应按真实命中分布重测构建、复用和内存占用。见[分场景基准](#d02-allow-bench)。

**估算方法**　把各环节的单次耗时乘以实际执行次数，再相加。单独给出的加速倍数不能相乘。见[清单加载成本问答](#d02-allow-cost)。

**服务端推演**　比较常驻索引要分开测构建和查询。把单次节省换算到实际流量下，再决定是否值得增加实现和内存成本。按[混合查询基准](#d02-resident-bench)估算，Trie 每次少用 79.3 ns，每秒 5 万次只节省约 3.97 ms 的单核时间。这个估算无法证明并发请求的 P99 已经达标。

<a name="d02-p15"></a>

#### D02-P15 · 权限判断默认拒绝，放行必须有明确依据。

**已采用并验证**　[权限零值](../internal/tools/list_tree_access.go#L11)表示拒绝。无授权时连根目录也不能列举，遇到未知状态时不展示任何条目。完整可见的目录和拒绝访问都可能没有候选，调用方必须检查状态，不能用空切片推断能否放行。将来增加状态要显式补充判断和测试。见[故障注入](#d02-list-access-tests)。

**查表时先确认存在性**　当 Go 零值本身有业务含义时，先检查 map 查找返回的 `ok`，再解释值。目录条目缺失和文件模式为零可能得到相同的类型判断，见[路径查找反例](#d02-github-path)。

<a name="d02-p16"></a>

#### D02-P16 · 验证拒绝路径时，同时断言受保护的操作没有发生。

**已验证**　先读取再返回 `FORBIDDEN`，错误码和空证据都可能正确，越权读取却已经发生。在实际发生读取的边界加计数，才能检出这种错误。[替身](#d02-list-execute-tests)统计读目录方法的调用次数，[本地 HTTP 服务](#d02-github-root-tests)另计实际请求。一次未缓存的根目录读取需要两次 GET，错误参数和越权输入在两处计数都为零。

<a name="d02-p17"></a>

#### D02-P17 · 从没有看到某一项推断它不存在，必须先确认查询覆盖了目标范围。

**已采用并验证**　一次目录响应只有隐藏项时，要同时看授权和完整性。完整响应能说明本次无可见项，无法说明目录本身为空。截断响应甚至不能排除后面还有可见文件。代价是调用方要处理 `UNAVAILABLE` 和截断标记，不能只看结果长度。见[空集与截断问答](#d02-list-execute)。

**跨层传递**　请求成功与结果完整是两个独立判断。只有数据源知道它是否截断，只有工具知道可见项是否超过展示上限。两者都可能影响调用方能否据此排除某个文件，需在各自的返回值中保留完整性信息。

<a name="d02-p18"></a>

#### D02-P18 · 区分对外引用的版本和内部查询使用的对象。

**已采用并离线验证**　查询 Eino 的根目录要先定位提交，再用根树标识读取目录。两种标识都是 40 位字符串，传反时 Go 编译器无法发现。让模拟提交和根树使用不同值，分别检查第二次请求的 URI 和最终证据里的版本。代价是首次读取需要两次 GET，后续缓存必须保持提交和树的对应关系。见[反例测试](#d02-github-root-tests)。

<a name="d02-p19"></a>

#### D02-P19 · 用外部结果决定下一次访问前，先完成影响该选择的校验。

**已采用并验证**　后续条目可能推翻前面的判断。若同名目录后又出现链接，只检查第一项就会多发一次请求。逐层读树时先校验完整响应，确认名称、类型和对象标识一致，再决定是否进入下一层。代价是必须处理完当前层，即使目标在第一项也不能提早请求。仅展示目标目录时，可以展示已校验的部分结果并声明截断。见[中途停止用例](#d02-github-path-tests)。

<a name="d02-p20"></a>

#### D02-P20 · 共享数据前，先找出哪些输入会改变返回值。

**已采用并离线验证**　同一树的目录项可以复用，展示哪些文件还取决于本次权限。将任务相关处理留到每次调用，省去缓存最终答案时跟踪授权变化的成本。代价是每次仍要生成列表、过滤并排序。若上游数据本身随身份变化，缓存也要按身份隔离。见[调用链中的三个位置](#d02-cache-flow)、[缓存选项对比](#d02-cache-comparison)与[对照实验](#d02-cache-tests)。

<a name="d02-p21"></a>

#### D02-P21 · 保护共享表和合并重复加载需要分别验证。

**已采用并验证**　锁保护 map，按键登记的完成信号让多个调用共享一次加载。只跑竞态检测无法发现重复发出的 GET，只计数又可能漏掉任务拿错数据。并发验收要同时看返回内容、请求次数和竞态报告。代价是还要区分加载者取消、等待者取消和上游失败。见[并发流程](#d02-cache-get)与[实验结果](#d02-cache-tests)。

**复用边界**　可合并同一只读对象的加载，每个调用仍有自己的权限和结果。两次同名同参调用可以只读一份根树，但一次加载不能抵消一个调用 ID。见[两次并发查询](#d02-shared-root)。实际消息配对留给 D03，不能把这个优化套用到有写入副作用的操作。

**优化时的判断**　分清等待时间、每次操作的 CPU 成本和吞吐量。先辨认调用在等表锁还是等加载完成，再按目标并发量测试。换读锁只能让查表并行，不能替代按键登记与结果发布。若两次检查之间释放了锁，获得写锁后必须重新确认创建条件。见[双重检查的反例](#d02-cache-lock)与[锁对比](#d02-lock-tests)。

<a name="d02-p22"></a>

#### D02-P22 · 回放要保留能暴露错误的输入，用独立预期核对输出。

**已采用并验证**　查询根目录时，若只断言包含 `compose/`，多返回 19 个未授权项也能通过。把替换过名称的干扰项留在 HTTP 响应中，使用独立列出的 6 项核对最终证据，同时检查两次 GET 的完整路径。代价是清单版本或授权变化后要重新核对样本和预期。回放只能证明固定输入的处理结果，判断外部接口是否仍可用要看[单独的真实测试](#d02-live)。见[回放设计](#d02-replay-design)和[故障注入](#d02-replay)。

<a name="d02-tests"></a>

### 验收证据

**开工基线**　飞书技术方案修订 150、手册修订 29 与本地一致。方案中 D01 仍未勾选，按[任务清单](#d01)、[真实联调](#d01-live-probes)和合并后复测确认前置能力。`17d1f08` 的产品代码、依赖和锁清单与 `192b08d` 一致。

**开工离线复测**　`GOPROXY=off RP_LIVE=0 make verify` 通过。用 `go test -count=1 -run '^(TestListTreeToolSpec|TestProbeNamedToolReply|TestResolveOptions.*)$' ./internal/core ./cmd/repopilot` 复测既有声明、请求选项和按名探测通过。此时尚未实现 D02 契约和注册表。

**工具结果改名**　用 `lark-cli` 回读飞书修订 151，对照修订 150，`Execute` 签名、结果结构体和错误信封三处仅类型名改变。已同步本地方案。

**工具契约 · `17d1f08` → `fe4dc87`**　新增 [Tool、ToolResult](../internal/core/tool_execution.go)、[Scope、Repo](../internal/core/scope.go) 和 [Evidence](../internal/core/evidence.go)。先运行包外测试，编译器报告缺少这五个类型。补齐后运行 `go test -count=1 -v -run '^(TestToolContract.*|TestListTreeToolSpec|TestToolCallArguments)$' ./internal/core` 通过。测试工具的声明能传给 D01 的 `WithTools`，解析后仍要求 `path`。两次传入相同的根目录实参，返回证据分别带有应用给定的模拟 SHA。

**失败用例与边界**　[测试替身](../internal/core/tool_execution_test.go#L91)收到 `{}` 时返回 `BAD_ARGS`、空证据和 nil 错误。调用前已取消时返回零值结果与 `context.Canceled`。例中的 `compose/` 来自固定样例。尚未验证实际参数校验、权限、在途取消、真实 GitHub 读取与脱敏回放。

**离线回归**　设置 `GOPROXY=off RP_LIVE=0`，`make verify`、四个包的 `go test -count=1 ./...` 和 `go test -race -count=1 ./...`、`go vet ./...`、`go build ./...` 与 `go mod verify` 通过。无新增依赖。

**注册表 · 起点 `fe4dc87`**　新增 [Registry](../internal/tools/registry.go) 和[包外测试](../internal/tools/registry_test.go)，更新本记录和 [ADR-012](DECISIONS.md#adr-012)。用 `lark-cli` 核对方案修订 151、手册修订 29，均与本地一致。实现前测试因缺少非测试 Go 文件而失败。实现后 `go test -count=1 -cover -run '^TestRegistry' ./internal/tools` 六项通过，该包语句覆盖率 100%。覆盖重名、无效工具（含接口内的空指针）、零值、未知名称、声明顺序与副本、并发读取。

**故障注入**　用 `go test -overlay` 分别临时引入两处错误。重名时覆盖映射并仍然返回错误，[重名测试](../internal/tools/registry_test.go#L27)发现原工具与新工具的执行次数从预期的 1/0 变为 0/1。直接返回内部切片时，调用方修改了下一次请求所用的声明，[声明测试](../internal/tools/registry_test.go#L116)也按预期失败。两种改动均未写入工作区，正常实现复测通过。

**注册表离线回归**　设置 `GOPROXY=off RP_LIVE=0`，`make verify`、`go test -race -count=10 ./internal/tools`、五个包的 `go test -count=1 ./...` 和 `go test -race -count=1 ./...`、`go vet ./...`、`go build ./...` 与 `go mod verify` 通过。并发测试只覆盖串行装配后的读取与副本修改。本步未接入实际工具，参数校验、路径权限、真实 GitHub 调用和脱敏回放均待完成。

**参数校验讨论 · 基线 `1838599`**　离线复测 `go test -count=1 -run '^(TestFromToolCalls|TestToolContractFailures|TestListTreeToolSpec)$' ./internal/model ./internal/core` 通过。[模型响应测试](../internal/model/response_test.go#L217)保留了 `list_tree` 额外的 `limit` 字段，[工具替身测试](../internal/core/tool_execution_test.go#L95)拒绝了缺少路径的 `{}`。两项分别验证协议解析和替身行为，实际工具拒绝额外字段仍待验证。

<a name="d02-args-tests"></a>

**严格解析 · 起点 `1838599`**　保留之前未提交的设计问答和原则，新增 [解析器](../internal/tools/list_tree_args.go) 与[专项测试](../internal/tools/list_tree_args_test.go)，补充本记录和 [ADR-013](DECISIONS.md#adr-013)。用 `lark-cli` 核对飞书方案修订 151、手册修订 29，D02 拒绝额外字段的要求与本地一致。先跑测试确认缺少解析器，补齐后 `go test -count=1 -run '^TestParseListTreeArgs' ./internal/tools` 通过，含 6 个保留路径的用例和 21 个拒绝用例。

**故障注入**　用 `go test -overlay` 临时改变三处行为。忽略未知字段时 4 例失败，跳过空值检查时 4 例失败，解码报错后仍交出部分结果时 8 例失败。临时文件已清理，原实现复测通过。测试范围限于解析器，保留 `other/../compose` 原文是为了后续识别跳转，尚未授权访问该路径。

**离线回归**　设置 `GOPROXY=off RP_LIVE=0`，`go test -cover -count=1 ./internal/tools` 语句覆盖率 100%。D01 声明、工具调用解析和 D02 工具替身的专项复测通过。五个包的 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build ./...`、`go mod verify` 与 `make verify` 通过。未执行真实联调或脱敏回放。

<a name="d02-allow-tests"></a>

**授权讨论 · 基线 `416aeed`**　用 `lark-cli` 回读方案修订 151。用 `go test -overlay` 在 `internal/source/github` 临时复用 [loadTestLock](../internal/source/github/lock_test.go#L23) 核对五种配置。父子两条规则互换顺序时均允许 `flow/other/` 入库，单独保留 `flow/xx/` 后拒绝该项。单文件 `flow/xx` 不覆盖 `flow/xx/child.go`。并列的 `compose/` 和 `schema/` 各自覆盖其下文件。五例记录了修改前的行为，临时文件已清理。

**同仓授权冲突检查 · `416aeed` → `ab91a36`**　保留此前未提交的设计问答。先在旧实现运行新增测试，6 个重叠用例都未拒绝冲突，第二个仓库配置冲突时 `doctor` 仍请求了本地模拟服务。改为在 [LoadLock](../internal/source/github/lock.go#L78) 中先校验同仓读取范围，再解析入库范围。复跑 `go test -count=1 -run '^(TestLoadLock.*|TestProjectLock|TestDoctorInvalidLock)$' ./internal/source/github ./cmd/repopilot` 通过。正式清单未改，重复文件、重复目录、父子目录及目录与文件互换顺序均被拒绝。相似前缀、同级目录与跨仓同名仍可用。[命令测试](../cmd/repopilot/doctor_test.go#L38)确认退出 2、无标准输出、错误脱敏且没有模型请求。

**故障注入与回归**　用 `go test -overlay` 分别临时去掉目录末尾斜杠、取消反向比较、让文件也按前缀匹配。相似目录、父目录在后、文件名前缀相同的用例分别检出错误。恢复原实现后专项复测通过。设置 `GOPROXY=off RP_LIVE=0`，`make verify`、`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build ./...`、`go mod verify` 均通过。`internal/source/github` 语句覆盖率 100%。尚未检查运行时授权、真实 GitHub 调用或回放。

**文档同步**　更新 [README 配置说明](../README.md#L42)和 [ADR-014](DECISIONS.md#adr-014)。用 `lark-cli` 从修订 151 起逐段修改飞书技术方案的授权规则、D02 实现和验收，逐次回读，修订 154 的三段与[本地方案](feishu/TECHNICAL_PLAN.md#L358)一致。协作手册仍是修订 29。

<a name="d02-allow-bench"></a>

**授权校验优化 · 起点 `ab91a36`**　先在逐对检查版本上确认[首个错误的五个用例](../internal/source/github/lock_test.go#L105)，再改用[排序和前缀树](#d02-allow-sort)。[对照测试](../internal/source/github/allow_test.go#L30)把 12 种输入组合成 1,728 组三元组，各自再加 8 条无关授权，连同空清单和单条规则共 3,458 例，核对错误、下标及原顺序。[入库测试](../internal/source/github/allow_test.go#L87)用 1,024 个目录的 3,072 个目标对照二分和顺序查找，含精确命中、目录下通配文件和相似前缀拒绝。

**故障注入**　用 `go test -overlay` 临时替换四处行为。改报排序后的下标、提前返回格式错误、二分只接受精确命中、忽略后写的父目录，分别有 2、1、3、1 个断言检出问题。删除临时文件后，`go test -count=1 -run '^(Test.*Allow.*|TestLoadLock.*|TestProjectLock|TestDoctorInvalidLock)$' ./internal/source/github ./cmd/repopilot` 通过。

**基准**　Apple M1 Pro、Go 1.27.4，`go test -run '^$' -bench '^(BenchmarkValidateAllow|BenchmarkAllowLookup|BenchmarkAllowConflict)$' -benchmem -benchtime=200ms -count=3 -cpu=1 ./internal/source/github`。分两次运行[合法输入和查询](../internal/source/github/allow_test.go#L104)及[冲突输入](../internal/source/github/allow_test.go#L160)。表中为每次校验一份合法授权的耗时中位数，单位 ns。前两行用正式清单，其余目录按固定种子打乱。最后一列为单独建树的备选实现。

| 授权输入 | 逐对比较 | 排序后相邻检查 | 每次建前缀树 |
| --- | ---: | ---: | ---: |
| Eino 6 条 | 287.0 | 298.8 | 704.4 |
| WeKnora 5 条 | 274.2 | 284.2 | 1,000 |
| 合成 32 条 | 6,344 | 2,719 | 4,737 |
| 合成 128 条 | 84,921 | 12,100 | 22,753 |
| 合成 1,024 条 | 5,124,707 | 133,543 | 182,464 |

**成本与限制**　最初复制排序对两份正式清单各多一次堆分配。给副本预留 8 个位置后，实测均为 0 次堆分配，耗时仍多约 10–12 ns。1,024 条时排序分配 18,432 B 一次，单独建树分配 125,136 B 共 1,141 次。[查询基准](../internal/source/github/allow_test.go#L187)轮换 1,024 个均能命中的目标，已有索引时每次从顺序查找 1,822 ns 降到二分 70.93 ns。这里只测内存计算，不能推算整个 CLI 的提速。

**失败成本**　同样 1,024 条，若第 2 条就冲突，逐对检查可立即报错，耗时 233 ns，先排序再建树需 128,446 ns。若最后一条冲突，耗时分别为 5,044,570 ns 和 274,106 ns，后者需约 144 KB 临时分配。当前优先优化大批合法规则，接受无效输入可能花费更多时间和内存。见 [ADR-015](DECISIONS.md#adr-015)。

**离线回归**　设置 `GOPROXY=off RP_LIVE=0`，五个包的 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build ./...`、`go mod verify` 和 `make verify` 通过。GitHub 源包语句覆盖率 98.8%，未触发排序判定冲突但前缀树无法定位的防御分支。用 `lark-cli` 核对方案修订 154 和手册修订 29。本步未改变配置、接口或授权语义，未改飞书或正式清单。运行时 Scope、GitHub 真实调用和脱敏回放待验。

<a name="d02-resident-bench"></a>

**常驻索引对照 · 临时实验**　在本仓库通过 `go test -overlay` 给 [allowTrie](../internal/source/github/allow.go#L77) 临时增加只读查询，按保留斜杠的路径段查子节点，遇到已授权叶子通过，缺失或仅到达内部节点拒绝。对照 [sortedAllow.covers](../internal/source/github/allow.go#L61)。用 [shuffledDirs(100000)](../internal/source/github/allow_test.go#L117) 生成 10 万条三层目录授权。命中目标追加 `child/data.go`，拒绝目标在最后一级目录名后加 `_other` 再追加相同文件。每组查询先逐条核对两种实现，再分别计时。

**测量边界**　Apple M1 Pro、Go 1.27.4，`-benchtime=500ms -count=5 -cpu=1 -benchmem`，取中位数。按有序切片和 Trie 的顺序，含格式校验的构建分别为 20.82 和 20.19 ms，分配 1,605,632 和 8,588,896 B。构建分配量不等于常驻内存。预建后全命中查询分别为 181.5 和 90.56 ns，全拒绝为 178.2 和 78.50 ns，每 5 条中第 1 条拒绝、其余命中为 194.7 和 115.4 ns，查询均无堆分配。临时实验代码未落入仓库，未测并发服务、热更新、真实路径分布或尾延迟。见[服务端选型讨论](#d02-resident-index)。

<a name="d02-list-access-tests"></a>

**列目录权限 · `2eb56a9` → `1be2e92`**　保留此前未提交的设计问答，在 `internal/tools` 新增[权限判断](../internal/tools/list_tree_access.go)和[测试](../internal/tools/list_tree_access_test.go)。先运行测试，缺少权限类型和常量，编译失败。实现后 `go test -count=1 -run '^(TestCheckListTreePermission|TestListTreeAccess.*|TestParseListTreeArgs.*)$' ./internal/tools` 通过。16 个路径示例覆盖根、祖先、授权目录及后代、兄弟和相似前缀。另测 18 条非法路径、空授权、同名文件与目录候选、去重、切片隔离及链接和跨层子项。解码后含 `..` 的 JSON 实参通过格式检查，随后被权限判断拒绝。

**故障注入**　用 `go test -overlay` 临时移除目录边界、将祖先视为完整授权、先清理路径、忽略条目类型、完整授权跳过条目检查、未知状态默认放行。六处错误分别被 2、9、9、2、12、2 个断言检出。临时文件已清理，正常实现复测通过，`internal/tools` 语句覆盖率 100%。

**回归与边界**　设置 `GOPROXY=off RP_LIVE=0`，`make verify`、`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build ./...`、`go mod verify` 通过。`lark-cli` 核对技术方案修订 154、手册修订 29，无公开接口、配置或依赖变更。只测已绑定单仓的路径权限，未接入 `Execute`，未测 Git 模式转换、网络请求数、真实调用或脱敏回放。

<a name="d02-list-execute-tests"></a>

**执行入口 · `1be2e92` → `dc69c12`**　先运行包外测试，缺少 `core.TreeListing` 和 `tools.NewListTree`，编译失败。补齐[单层目录结果](../internal/core/tree.go)和[工具实现](../internal/tools/list_tree.go)。[doctor](../cmd/repopilot/doctor.go#L77) 与注册表共用同一份声明定义，探测仍不执行工具。执行 `go test -count=1 -run '^TestListTree' ./internal/tools` 通过。

**拒绝与隔离**　[九组错误实参或路径](../internal/tools/list_tree_test.go#L41)分别直调、查表后调用，均返回预期错误码，读取次数为零。[九种范围反例](../internal/tools/list_tree_test.go#L79)包括错 SHA、上移到父目录、合法和越权规则混用、构造后改写传入的清单。逐层导航后访问兄弟目录未增加读取次数。[并发用例](../internal/tools/list_tree_test.go#L185)让两个任务共享同一个工具和同一层数据，结果分别仅含 `a.go` 和 `b.go`。`go test -race -count=10 -run '^TestListTreeConcurrentScopes$' ./internal/tools` 通过。

**问题与改进**　补测时发现，100 个可见文件多返回一条重复记录就会误报截断并挤掉最后一个文件。改为按展示路径排序去重后再限量，[100 和 101 项测试](../internal/tools/list_tree_test.go#L204)通过。另一项反例用 `errors.Join` 同时返回权限拒绝和超时，原先先判超时会提示重试。调整为权限拒绝优先于数据源超时，[失败测试](../internal/tools/list_tree_test.go#L249)确认返回不可重试的 `FORBIDDEN`，丢弃部分结果且不回显底层错误。[取消测试](../internal/tools/list_tree_test.go#L282)覆盖调用前、读取中和数据源返回取消错误。

**调用流程示例**　给 [Execute 上方的流程图](../internal/tools/list_tree.go#L62)逐步标注同一次请求的输入和输出。用 `go test -overlay` 临时复测，任务只授权 `flow/agent/react/`，查表后请求 `flow`。模拟数据源读取一次，返回目录 `retriever` 和 `agent`，最终证据只含 `agent/`，结果为 `OK` 且未截断。临时测试已清理。

**故障注入**　用 `go test -overlay` 分别引入六种错误。拒绝前先读数据、跳过 SHA 核对、用清单覆盖收窄范围、过滤前截断、忽略上游截断、交出取消后的在途结果，均被对应测试检出。其中第一种仍返回正确的 `FORBIDDEN`，读取计数暴露了问题。

**正式清单与模拟数据**　另用临时测试调用 `github.LoadLock("../..")`，显式转换两份正式授权。给两仓相同的模拟根目录，含 `README.md`、`compose/`、`internal/` 和 `hidden`。两仓都能看见 `README.md`，Eino 另见 `compose/`，WeKnora 另见 `internal/`。两次读取传给替身的仓库、SHA 和证据均与清单一致，请求 `hidden` 均未新增读取。临时测试和故障注入文件已清理。

**离线回归与边界**　设置 `GOPROXY=off RP_LIVE=0`，`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build ./...`、`go mod verify` 和 `make verify` 通过。`go test -count=1 -cover ./internal/tools` 语句覆盖率 100%。用 `lark-cli` 核对方案修订 154、手册修订 29。本步未变更对外协议、配置或依赖。GitHub 非递归请求、树缓存、Git 类型转换、HTTP 次数、真实调用和脱敏回放均待验证。

<a name="d02-github-root-tests"></a>

**GitHub 根目录 · `dc69c12` → `aa41363`**　上一步已提交工具入口、逐步输入输出示例和测试，工作区干净。用 `lark-cli` 核对方案修订 154、手册修订 29。先写 [HTTP 测试](../internal/source/github/tree_test.go#L40)，因缺少读取器等原因编译失败。增加 [TreeReader](../internal/source/github/tree.go#L28)，在测试中把 `reader.ReadDir` 传给 `tools.NewListTree`。运行 `go test -count=1 -run '^TestTreeReader' ./internal/source/github` 通过。

**请求与证据**　本地 `httptest` 服务使用正式清单的仓库与提交、合成的根树和条目。缺少路径、额外 SHA、目录跳转和越权目录均未发出 HTTP 请求。根目录请求按序收到两次匿名 GET，返回的模拟目录经过过滤、排序和去重后只显示 `README.md` 与 `compose/`。证据路径是 `.`，SHA 与锁定提交相同。这里的 `compose/` 不能算真实调用验收。

**异常与边界**　[响应校验](../internal/source/github/tree_test.go#L144)覆盖 14 种错误，第一步返回错提交或无效根树标识时不发第二次请求，第二步出现跨层条目、类型冲突或同名异物时不交出部分结果。[空树测试](../internal/source/github/tree_test.go#L197)区分完整和截断。[HTTP 测试](../internal/source/github/tree_test.go#L217)验证权限、限流、超时、重定向和服务错误均不自动重试。[取消和大小边界](../internal/source/github/tree_test.go#L279)验证首个请求取消时停止读取，合法响应恰好 8 MiB 时通过，多一个空格也拒绝。未测真实网络超时或真实限流。

**故障注入与回归**　用 `go test -overlay` 分别改为按提交号查树、传 `recursive=false`、跳过提交核对、跳过树核对、丢弃截断标记、将链接映射为普通文件、跟随重定向，七种错误均被对应测试检出。临时文件已清理。设置 `GOPROXY=off RP_LIVE=0`，`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build ./...`、`go mod verify` 和 `make verify` 通过。`internal/source/github` 包语句覆盖率 98.1%。当时只支持根目录，后续进展见[子目录验收](#d02-github-path-tests)。

**方法注释与导航 · `15aad0c`**　为 `internal/tools` 和 `internal/source/github` 的 32 个生产函数与方法统一中文注释格式。首行单列方法名，随后写输入、输出和逻辑简述，在权限判断、类型转换等易混淆处补充 `case`。保留 [Execute 的流程图](../internal/tools/list_tree.go#L62)，沿 [ReadDir](../internal/source/github/tree.go#L61) 可以核对提交 SHA 和树 SHA 的用途。同步进度、工程决策和 D01 报告中受影响的源码行号。对照修改前的工作区确认方法实现和示例未变，两个包的 `go test -count=1`、`go vet` 和 `make verify` 通过。

<a name="d02-github-path-tests"></a>

**GitHub 子目录 · `15aad0c` → `39faef8`**　提交根目录读取与注释后工作区干净。`lark-cli` 核对方案修订 154、手册修订 29，与本地一致。新增[子目录测试](../internal/source/github/tree_path_test.go#L23)时，旧实现对合法的 `flow/agent/react` 返回 `errors.ErrUnsupported`，工具报告 `UNAVAILABLE`，零次 HTTP。改为按路径段依次读取树，工具契约、清单和依赖不变。

**请求与权限**　运行 `go test -count=1 -run '^TestTreeReader' ./internal/source/github`。模拟服务逐次核对完整 GET 路径，根、`flow`、`flow/agent` 和 `flow/agent/react` 分别需要 2、3、4 和 5 次。仅授权 `flow/agent/react/` 时，中间两层分别只显示 `agent/` 和 `react/`。模拟目标树截断时保留 `callback.go`、提交号和截断标记。请求兄弟目录、上级跳转或本次任务未授权的 `compose` 均为零次。[直接调用读取器](../internal/source/github/tree_test.go#L111)时也拒绝错版本、非法路径和无关子树，构造后修改原清单不能扩大授权。

**异常停止**　[十组反例](../internal/source/github/tree_path_test.go#L102)查询 `schema/sub`，分别在第 3 次 GET 遇到相似前缀、普通文件、链接、子模块、同名冲突、两种祖先截断、403、504 和调用方取消。全部止于第 3 次请求，没有祖先证据。链接与子模块返回 `FORBIDDEN`，截断保留标记，504 转为 `TIMEOUT`，取消保留 Go 错误。

**本地 Git 对照**　用 `git ls-tree` 只读取得 Eino 锁定提交的四层目录元数据，各有 25、3、4、6 项，转为模拟 HTTP 响应。用临时 `go test -overlay` 核对 5 次 GET 共享同一个 15 秒截止时间，目标 6 个文件名与本地逐项一致，证据保留提交号。未执行参考仓库代码。这是本地模拟，GitHub 真实响应和脱敏回放仍待验。

**故障注入与回归**　另用临时覆盖分别引入提前返回祖先、下一跳用错 SHA、跟随链接、丢弃截断标记、忽略同名模式冲突、按半段前缀放行和共用清单切片，七项均被测试检出。临时文件已清理。设置 `GOPROXY=off RP_LIVE=0`，子目录、异常停止和清单绑定测试用 `-race -count=10` 通过。`internal/source/github` 包语句覆盖率 98.4%。`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build ./...`、`go mod verify` 和 `make verify` 通过。

<a name="d02-cache-tests"></a>

**目录缓存 · `39faef8` → `0912529`**　子目录定位和两张流程图已提交。用 `lark-cli` 核对技术方案修订 154、手册修订 29。用临时 `go test -overlay` 将 Eino 锁定提交的本地 Git 目录元数据转成模拟响应。在同一个读取器上，按整目录、单文件、整目录三种请求顺序查询 `flow/agent/react`，改动前 GET 次数为 5、5、5，改动后为 5、0、0。两次实验展示的文件数均为 6、1、6。临时文件已清理，未请求真实 GitHub，未做真实响应回放。

**隔离与恢复**　[授权测试](../internal/source/github/tree_cache_test.go#L25)核对切换授权、越权、返回切片被修改和缓存命中时取消。[恢复测试](../internal/source/github/tree_cache_test.go#L98)依次模拟 503、树标识错误、截断和完整空树，验证失败与截断后可重新获取，完整空树可复用。[版本测试](../internal/source/github/tree_cache_test.go#L178)用合成提交验证同仓换版、不同提交指向同树、跨仓同 SHA 三种情况。[容量测试](../internal/source/github/tree_cache_test.go#L295)验证第 65 个对象仍可读且不长期保留。

**并发与回归**　[12 次并发列根目录](../internal/source/github/tree_cache_test.go#L141)改动前共 24 次 GET，改动后共 2 次，每次都得到期望条目。[等待测试](../internal/source/github/tree_cache_test.go#L228)用 `testing/synctest` 验证等待者可单独取消、原加载者取消后其他调用可接手、普通上游错误不会触发内部重试。临时忽略提交、跨仓共用树、保留截断树、传播首个调用方的取消和超额保留五种错误都被对应测试检出。设置 `GOPROXY=off RP_LIVE=0`，`go test -race -count=20 -run '^TestTreeCache' ./internal/source/github`、全量测试与竞态检查、`go vet ./...`、`go build ./...`、`go mod verify` 和 `make verify` 通过。GitHub 包语句覆盖率 98.2%。本次对比只计请求数，未测公网耗时和内存峰值。

**逐层复用实验**　另用临时 `go test -overlay` 和 Eino 锁定提交的本地 Git 目录元数据构造 HTTP 响应。新建一个读取器，A 仅获准访问 `flow/agent/react/`，B 只获准访问其中的 `callback.go`。四次调用均核对证据的路径、提交和文件名，结果如下。临时文件已清理。

| 任务和请求目录 | 本次新增 GET | 根树映射数 | 已缓存的树数 | 可见内容 |
| --- | ---: | ---: | ---: | --- |
| A 列出 `flow` | 3 | 1 | 2 | `agent/` |
| A 列出 `flow/agent` | 1 | 1 | 3 | `react/` |
| A 列出 `flow/agent/react` | 1 | 1 | 4 | 6 个文件 |
| B 列出 `flow/agent/react` | 0 | 1 | 4 | 仅 `callback.go` |

<a name="d02-cache-broadcast"></a>

**多等待者实验**　为核对[并发流程图](#d02-cache-get)，临时用 `go test -overlay` 和 `testing/synctest` 阻塞一个加载者，让 8 个同键调用进入等待，再放行加载者。完整成功、截断、限流和满表时，8 个调用均得到同一批结果，随后新请求只在完整且未超限时命中。加载者取消或加载函数 panic 时，8 个等待者合计只补做一次成功加载，后续请求也能命中。测试在调用方捕获并核对 panic，生产代码仍原样传播。六种场景均通过 `-race -count=20`，临时文件已清理。

<a name="d02-lock-tests"></a>

**锁等待与并发命中 · 临时实验**　Apple M1 Pro，Go 1.27.4 darwin/arm64。用 `go test -overlay` 预热一个键后人为持有表锁，核对 1,000 个调用都阻塞在 `sync.Mutex.Lock`。5 轮中位数为等待 301 ms，整个测试进程累计使用 0.155 ms CPU。仅测稳定等待阶段，排除创建、初始竞争与解锁唤醒。这是人为延长临界区的实验。

**两种锁对照**　仅在临时覆盖中将表锁换为 [RWMutex + DCL](#d02-cache-lock)，未命中改用写锁复查，保留原有加载、发布和取消逻辑。两版均通过 `go test -race -count=5 -run '^TestTreeCache' ./internal/source/github`。另用无竞态插桩的 `RunParallel`，并发数等于 `GOMAXPROCS`，每组 250 ms，交替运行 5 轮取中位数。所有调用命中同一键或同一路径。`ReadDir("flow/agent/react")` 每次命中一次提交表和四次树表，返回 6 项。

| 操作 | 并发 | Mutex 耗时 ns/op | DCL 耗时 ns/op | Mutex CPU ns/op | DCL CPU ns/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| `get` | 1 | 63.62 | 63.05 | 63.34 | 62.89 |
| `get` | 3 | 81.90 | 81.71 | 205.7 | 200.6 |
| `get` | 10 | 113.7 | 105.3 | 396.4 | 347.9 |
| `ReadDir` | 1 | 1013 | 1027 | 1004 | 1017 |
| `ReadDir` | 3 | 584.4 | 564.4 | 1627 | 1593 |
| `ReadDir` | 10 | 1094 | 819 | 6301 | 5856 |

**读表边界**　耗时为总墙钟时间除以完成次数，可换算吞吐量，不能作为单请求延迟。CPU 列由进程用户态和内核态累计时间差除以完成次数得到。3 并发时两版 `ReadDir` 样本范围重叠。10 并发时 DCL 吞吐量约高 34%，每次 CPU 时间约少 7%。未测混合读写、真实网络、P99 或实际 CLI 占用率。未替换生产锁，临时文件已清理。

**注释与记录复核**　按 [ADR-019](DECISIONS.md#adr-019) 保留 `sync.Mutex`。补充两张表、占位条目、锁外等待、关闭通道和取消接手的中文注释。对照本轮修改前的 `tree.go` 和 `tree_cache.go`，除注释外代码未变。复跑缓存专项竞态测试 20 轮和 `make verify` 通过，已检查图中标识、章节锚点和缓存源码行号。

<a name="d02-live"></a>

**GitHub 真实验收 · `0912529` → `8544e84`**　缓存提交后工作区干净。用 `lark-cli` 核对技术方案修订 154、手册修订 29，D02 直接调用工具、核对根目录和保留脱敏回放的条件与本地一致。先在 `RP_LIVE=0` 下跑离线测试，再用 `RP_LIVE=1 go test -count=1 -v -run '^TestListTreeLive$' ./internal/source/github` 运行[真实测试](../internal/source/github/tree_acceptance_test.go#L18)。没有使用模型、数据库、本地索引或 GitHub 令牌。

**请求与证据**　采样时用临时 `go test -overlay` 包装测试读取器的 HTTP 传输层。分别核对两个匿名 GET 的主机、路径、顺序和状态，原始响应交回生产代码处理。未保存原始响应、请求头或完整日志。移除临时覆盖后单独运行真实测试通过，另用 `RP_LIVE=1 go test -count=1 -v ./...` 复测通过。

| 顺序 | api.github.com 的 GET 路径 | 实际结果 |
| --- | --- | --- |
| 1 | `/repos/cloudwego/eino/commits/2a53e467b071335fc9010f829f7a9aae76743668` | HTTP 200，提交与清单一致，取得根树 SHA |
| 2 | `/repos/cloudwego/eino/git/trees/0c8042133737f262f8c767372f5fd8267456ab98` | HTTP 200，无查询参数，25 项，未截断 |

[共同断言](../internal/source/github/tree_acceptance_test.go#L98)核对 `Code=OK`、`Truncated=false`，只返回一条 `tree` 证据。仓库为 `cloudwego/eino`，版本为第一步的提交 SHA，路径为 `.`，内容按顺序为 `README.md`、`adk/`、`components/`、`compose/`、`flow/` 和 `schema/`。`flow/` 是通向授权目录的第一段。未联网测试子目录、WeKnora 或真实限流。

<a name="d02-replay"></a>

**离线脱敏回放**　[提交样本](../testdata/github/eino_commit.json)只保留 `sha` 和 `commit.tree.sha`。[根树样本](../testdata/github/eino_root_tree.json)只保留 `sha`、`truncated` 和条目的 `path/type/mode/sha`。19 个不可见条目的名称和 SHA 分别替换为 `redacted-NN` 与编号对应的 40 位十六进制占位值。用本地 Git 对照锁定提交，核对根树 SHA、25 项的顺序、类型和模式、6 项可见名称与对象 SHA。样本保留的是 API 响应结构，替换后的目录内容不能用来重算原始树标识。

**回放与故障注入**　[回放测试](../internal/source/github/tree_acceptance_test.go#L31) 读取样本，独立从第二份样本获取预期树 SHA。本地服务只按顺序接受两次匿名 GET，逐字匹配请求 URI。运行 `RP_LIVE=0 go test -race -count=20 -run '^TestListTreeReplay$' ./internal/source/github` 通过。临时替换树 SHA、增加 `recursive=false`、跳过可见性检查、篡改证据提交、增加跨层条目和误报截断，六种错误均被检出。临时覆盖已清理。

**隔离与回归**　显式开启真实测试并为该进程指定不可用的本地代理，测试按预期失败，没有回退到回放。`RP_LIVE=1 GOFLAGS='-count=1 -v' make verify` 中真实测试显示 SKIP，回放显示 PASS。离线复测额外字段、越界路径、未知工具、重复注册、清单重叠时 doctor 退出 2 且零模型请求，以及 HTTP 失败分类通过。设置 `GOPROXY=off RP_LIVE=0`，全量测试、竞态检测、`go vet ./...`、`go build ./...`、`go mod verify` 和 `make verify` 通过。产品接口、依赖、锁清单与技术方案均未变。

**单测调试**　[launch.json](../.vscode/launch.json) 保留原有的 `Launch Package`，增加根目录回放、选中函数、当前包、缓存组和显式联网五个入口。测试进程在包目录运行，以便按相对路径打开锁清单和样本。通过 Delve 1.28.0 的 DAP 接口验证四个离线配置，回放命中 [Execute 第 95 行](../internal/tools/list_tree.go#L95)，选中 `TestRegistryUnknownTool` 只运行一项，`internal/tools` 包和缓存组分别运行 22 项和 6 项。继续执行均通过。真实测试已用 Go 命令验收，本次未用调试器联网。见[断点使用说明](../README.md#断点调试-go-单测)。

<a name="d02-shared-root"></a>

**两次并发查询 · `5614c5d`**　用临时 `go test -overlay` 在[根目录回放](../internal/source/github/tree_acceptance_test.go#L31)中让两个 `Execute` 共用空缓存读取器，均请求 `.`。本地服务依次暂停提交和根树的响应，在 [get](../internal/source/github/tree_cache.go#L62) 解锁后观察到另一个调用拿到尚未关闭 `ready` 的同键条目才放行。两处放行前均无调用完成，GET 累计分别为 1、2。两份结果逐份核对 `OK`、未截断、提交号与 6 项可见内容。临时测试 `TestD02SharedRoot` 在 `-race -count=20` 下通过，覆盖文件已清理。没有调用模型或构造工具消息。

**收尾复测**　`GOPROXY=off RP_LIVE=0` 下，调用转换、结果消息转换、并发缓存、等待者与脱敏回放专项竞态测试各 5 轮通过，`make verify` 通过。真实 GitHub 的依据为[此前的独立验收](#d02-live)，本轮未重发外网请求。

<a name="d02-learning"></a>

### 学习与自测

#### 1. 一次列目录请求中，工具提供什么，调用方保留什么？

**正确答案**　装配时按 `Spec().Name` 注册对象。调用方用 `ToolCall.Function.Name` 查回 `core.Tool`，把上下文、应用绑定的单仓 `Scope` 和 `Function.Arguments` 交给 [Execute](../internal/tools/list_tree.go#L91)。Go 按接口中的具体类型调用 `(*ListTree).Execute`。在方法内部先检查参数结构、仓库版本和授权上限，再检查请求路径。

**根目录与缓存**　空缓存查 `.` 先请求提交取得根树 SHA，再请求根树的直接子项。`roots` 按仓库和提交 SHA 保存根树 SHA，`trees` 按仓库和任意树 SHA 保存单层目录，根树和子树都可以复用。两表命中时不发 HTTP，每次仍用 [allowsChild](../internal/tools/list_tree_access.go#L67) 核对名称和类型。Eino 的[真实验收](#d02-live)从 25 项中保留 6 项，包括通往 `flow/agent/react/` 的 `flow/`。

**结果与关联**　[ToolResult](../internal/core/tool_execution.go#L21) 包含 `Code`、`Summary`、`Retryable`、`Truncated`、`Evidence`。调用方保存 [ToolCall.ID](../internal/core/message.go#L29)，构造 `RoleTool` 消息时写入 [Message.ToolCallID](../internal/core/message.go#L65)。即使两次调用同名或先后顺序改变，每条结果也要引用自己对应的请求。D01 已验证消息转换，D02 已验证独立执行，循环配对留给 D03。

**同名同参时怎样计数**　设同一轮 `call_001`、`call_002` 均查 `.`，授权相同，共用一个新读取器且两次读取完整成功。[回放](#d02-shared-root)中两次执行共发两次 GET，分别读取提交和根树。每个键先登记的调用负责加载，另一方若遇上在途请求就等 `ready` 关闭，遇上已完成的条目则直接复用。两次执行各有一个结果。按 D03 的约定，原助手消息要保留，另回填两条工具消息，各自的 `ToolCallID` 分别为 `call_001`、`call_002`。编号、抢锁先后与完成顺序互相独立。

**并发反例**　同一轮的 `call_001` 查询根目录，`call_002` 查询 `../private`。临时用 `go test -overlay` 在[本地回放](../internal/source/github/tree_acceptance_test.go#L31)中暂停第一次提交请求。第二次调用先返回 `FORBIDDEN`，没有新增 GET。放行后根目录返回 `OK`，两次 GET 分别读取提交和根树。用 `-race -count=3` 复测通过，临时文件已清理。若按完成顺序给原请求依次分配结果，拒绝就会错配给根目录。当时设想外层在发起执行时保留 ID，连同被拒绝的结果一起按原调用回填。这次实验只验证完成顺序和读取次数。**D03 后续修正**　保留调用身份，但 [FORBIDDEN 中止整轮](architecture/v0.1/D03/review.md#two)，不发布本轮助手消息、工具消息或新增证据。详细对照见[两次 GET 的反例](architecture/v0.1/D02/questions.md#q11)。

**注意事项**　当上下文和单仓授权有效时，`{}` 在参数解析时返回 `BAD_ARGS`。`{"path":"../private"}` 可以解码成非空字符串，[路径权限检查](../internal/tools/list_tree_access.go#L27) 通过 `validTreePath` 拒绝上级跳转，`Execute` 返回 `FORBIDDEN`。两者的 Go 错误都为 nil，要检查结果码。只看是否发起 HTTP 无法区分两个分支。

**离线复核**　用临时 `go test -overlay` 将 `../private` 加入[解析后权限检查](../internal/tools/list_tree_access_test.go#L128)、[直调和查表调用](../internal/tools/list_tree_test.go#L41)及[本地 HTTP 测试](../internal/source/github/tree_test.go#L40)，确认解析通过、权限拒绝、零次目录读取、零次 HTTP。根目录回放、同名调用、结果消息转换和缓存隔离复测通过。临时文件已清理。

**授权判断**　匹配目录时要比较完整路径段。`compose/` 覆盖 `compose/internal`，不覆盖 `compose_extra`。判断祖先目录时还要区分可展示的下一层名称和可读取的内容。完整授权也应检查子项是否为单段路径及允许的文件类型，见 [D02-P11](#d02-p11) 和 [D02-P15](#d02-p15)。

#### 2. 注册表最少需要什么能力，怎样证明重名没有覆盖原工具？

**正确答案**　直接调用需要按名称注册和查找。接入模型时还需要取得工具声明。让两个同名工具返回不同标记，检查第二次注册明确失败，声明只出现一次。再用该名字查找和执行，应得到第一个标记，第二个工具的执行次数为零。

**注意事项**　只检查表长度为 1，无法区分保留原对象与覆盖原对象。[重名反例](#d02-tests)已验证。某一轮只开放部分工具，可按请求筛选声明，直接注销会影响共用注册表的其他请求。查找成功只证明工具已注册。`list_tree` 已检查单仓权限，D03 调用方仍要检查本轮是否开放该工具。

<a name="d02-report"></a>

**学习报告归档**　按产品快照 `5614c5d` 整理[章导读](architecture/v0.1/D02/README.md)、六个技术小节和[独立复盘](architecture/v0.1/D02/review.md)。九张图均保留 SVG 和 PNG。[详细工具调用图](architecture/v0.1/D02/README.md#sequence)从验收发起到结果返回，另以模型问答推演说明缺少的外层调用。小节末尾只做纸上推演。已核对 D02-P01 至 P22、ADR-010 至 019、源码位置、导航、折叠答案和配图。离线渲染在 830 和 375 像素宽度下均成功加载全部配图，窄屏读细节可放大原图。未启动 D03，未发布博客。

<a name="d02-report-checks"></a>

**报告生成后的复查 · 起点 `5614c5d`**　D02 报告的链接能打开、页面能渲染，仍有结论漏写前提。此次只维护 [stage-review](../.agents/skills/stage-review/SKILL.md) 和[终稿复查规则](../.agents/skills/stage-review/references/review.md#final-review)。正文、配图与导航全部写完后，单独从最终文件反查源码和测试，逐篇检查 Markdown 渲染，在授权范围内修正并复验。只审稿仍保持只读。

**初次试审**　独立试审[缓存练习](architecture/v0.1/D02/review.md#practice)时识别出同仓多提交由测试手动构造，以及[取消场景](architecture/v0.1/D02/05-cache.md#waiters)的表头与内容不符。此前审稿另有六处涉及导航授权反例、六项可见的前提、零读取范围、Eino 流式判断、祖先截断的用例链接和回放脱敏时机。当时未改原稿和配图，后续处理见[终稿复验](#d02-report-final)。FR01 验收不变。

**专项验证**　临时样稿中的源码引用指向相邻分支、表格多余单元格消失、下一节被折叠，均在独立试审中被发现。仅修正临时样稿，重新打开并用 cmark-gfm 与 markdown-it-py 核对通过。两份 Skill 文档的 27 处链接、`quick_validate.py` 和离线 `make verify` 通过。未用新版流程重新生成整章，未重跑真实联调。

<a name="d02-blog-views"></a>

**博客双视图 · 起点 `e85e8e5`**　上一版 D01 把查目录的过程和 Go 方法交替讲解。想了解项目的人得先读方法名，查实现的人又很难沿同一次调用看清接口、接收者和返回值。对照本地 `../Skills/repo-blog`（`2fd4019` 加工作区改动），将分开讲任务与实现、逐条核对图中关系、先试读成品再反查证据的做法写入 [blog-series](../.agents/skills/blog-series/SKILL.md)。保留单文件离线阅读，新增独立目录、阅读时长、双向跳转和不写文件的预检。两边需要分别审图，改一处判断也要回看另一边的例子。

**D01 改写**　按[当时的自检流程](architecture/v0.1/D01/review.md)和 `192b08d` 的实现，沿同一次模拟回复编排两组各五幅图。[项目图解](blog/repopilot/d01.html#project-reply)用甲、乙表示同名查询，[技术视图](blog/repopilot/d01.html#call-id)追踪 `call_007`、`call_008` 如何进入一条消息。试读发现“说清了想查哪里”超出了自检能证明的范围。改用[空参数表仍可通过](blog/repopilot/d01.html#arguments)说明只能确认提出了请求，另说明真实转换先拒绝 `null`，直接返回固定消息的测试才会走到调用方的判空。未把 D02 的执行、权限过滤和缓存画进 D01。

**专项验证**　[渲染器测试](../.agents/skills/blog-series/scripts/test_render.py) 14 项、Skill 校验、两种 Markdown 渲染和 36 处本地引用通过。离线 Chrome 用 320–1360 像素间 11 种宽度核对正式页，另在 320 和 1360 像素禁用脚本。复验 8 个旧正文锚点、7 组双向定位、目录、刷新与后退、键盘、图表、明暗和字号。示例页也通过桌面与窄屏检查。模型、自检及核心包离线测试和 `make verify` 通过。未用实体手机或其他浏览器，未重跑外部联调。未修改 D02 报告及产品代码，FR01 状态不变。

<a name="d02-blog"></a>

**D02 双视图博客 · 起点 `e85e8e5`**　按工作区待修订的 D02 学习报告和 `5614c5d` 的产品代码，从 Eino 锁定提交的根目录有没有 `compose/` 展开。[项目图解](blog/repopilot/d02.html#project-route)追踪读取前的权限、两次 GitHub 请求和逐项过滤。[技术视图](blog/repopilot/d02.html#dispatch)把同一查询对应到 Go 的接口分派、方法值、两张缓存表与[目录证据](blog/repopilot/d02.html#evidence)。[模型回填](blog/repopilot/d02.html#reply)只作 D03 推演。已对照实现核查原报告的八处审稿意见，当时只改写博客，原报告的后续修订见[终稿复验](#d02-report-final)。参考 Eino `2a53e467` 的工具节点、eino-ext `03db0f5c` 的 Wikipedia 工具和 WeKnora `3d8a8142` 的注册表。

**补充回放 · 两种授权交替查同一根目录**　此前的[子目录实验](#d02-cache-tests)不能直接证明根目录的结果。临时用 `go test -overlay` 扩展[脱敏回放](../internal/source/github/tree_acceptance_test.go#L31)，固定 Eino 提交、同一读取器、注册表与工具，依次用清单六条授权、仅 `flow/agent/react/`、恢复六条授权查询 `.`。每轮三份结果均为 `OK`，各含一条未截断的根目录证据。逐项核对得 6 项、仅 `flow/`、原 6 项，新增本地匿名 GET 分别为 2、0、0。随后窄授权查 `flow/retriever` 返回 `FORBIDDEN`，无证据、无新增 GET。第三次用来排除第二次过滤破坏共享树的情况。临时用例 `TestD02BlogReplayScopeABA` 通过 `-race -count=20`，属于串行回放，与[两个同权限并发调用](blog/repopilot/d02.html#reply)分开计数。

**交付验证**　[正式 HTML](blog/repopilot/d02.html)含项目图解 7 幅、技术视图 8 幅。预检、7 组双向定位和 49 处页内链接通过。离线 Chrome 在 320–1360 像素间的 11 种宽度复核图表、目录、键盘、字号和明暗模式，另验 320 与 1360 像素禁用脚本、深层链接刷新与后退。终稿复查修正了路径反例、超时来源、多提交测试前提和加载者取消的判断顺序。工具与 GitHub 包竞态测试、根目录回放及 `make verify` 通过。未在实体手机或其他浏览器测试，未发布。真实 GitHub 查询沿用[此前验收](#d02-live)，本次离线运行跳过联网用例。

<a name="d02-report-final"></a>

**D02 报告终稿复验 · 起点 `ee5d537`**　上一次提交只带上了双视图博客和相关记录，分支上的进度仍显示 `IN_PROGRESS`。此次把独立讲解、日终复盘、[D02 图文报告](architecture/v0.1/D02/README.md)和三个入口的导航一起归档。产品代码与 `5614c5d` 一致，以下修订不改变验收结果。

| 对照对象 | 修订与依据 |
| --- | --- |
| [导航授权](architecture/v0.1/D02/03-scope.md#navigation)、[可见项数量](architecture/v0.1/D02/02-arguments.md#arguments) | 区分路径函数与完整入口。正式清单拒绝上移授权，更宽的清单才可能放行。参数图和双调用结果图补上 Eino 六条授权，收窄到一条后根目录只见 `flow/`。 |
| [零读取](architecture/v0.1/D02/review.md#failures)、[流式判断](architecture/v0.1/D02/01-dispatch.md) | 只有读取前的拒绝能直接断言未调用读取器，上游普通 403 也可能返回相同工具码。Eino 默认检查器先遇到纯正文会结束判断，后续才出现的调用可能漏掉。 |
| [祖先截断](architecture/v0.1/D02/04-trees.md#truncation)、[脱敏回放](architecture/v0.1/D02/06-results.md#replay) | 链接改到已看见同名目录的用例，区分测试三次 GET 和练习四次 GET。19 个不可见项在制作样本时就已脱敏，回放服务原样返回。 |
| [版本练习](architecture/v0.1/D02/review.md#practice)、[等待与取消](architecture/v0.1/D02/05-cache.md#waiters) | 同仓多个提交由测试手动装配，读取器只验证目录和请求，证据版本另按工具实现推演。区分加载者、等待者和新请求，说明取消时检查上下文、移除占位和唤醒的次序。 |

**复测边界**　独立复读八篇终稿及两张修订图。用 cmark-gfm 和 markdown-it-py 核对 17 张表格、9 处折叠内容、相对链接及锚点。用本地 Git 对照固定版本的源码链接。离线 Chrome 在 830 和 375 像素宽度检查嵌图和折叠导航。设置 `GOPROXY=off RP_LIVE=0`，工具拒绝与导航、祖先截断与子目录、缓存版本与等待、根目录回放共 8 项通过 `-race -count=10`。全量 `go test -race -count=1 ./...`、`go vet ./...`、`make verify` 通过。真实 GitHub 用例跳过，沿用[既有真实验收](#d02-live)，未请求模型。

<a name="d02-report-qa"></a>

**D02 题库与过程图补编 · 接续 `e792acd`**　FR01 原题 1、2 自 `fe4dc87` 起沿用原编号。[13 题索引](architecture/v0.1/D02/questions.md)加入六节纸上推演、两道闭卷题、综合题和两个跨版本追问。按原顺序整理[22 个设计问答](architecture/v0.1/D02/details.md)，逐题列出当时实现、判断理由与代价、其他解法和适用范围。以前的专题练习按问题关联，未改写 HTML。D02 的 `5614c5d` 和 D03 的 `d4fd1d6` 分开陈述。

**图与实现的差异**　[九幅原图对照表](architecture/v0.1/D02/figures.md#originals)注明当时的验收入口和今天的实现。将七幅开发期文字图整理为独立的 SVG 与 PNG，逐图链接原记录、调用点和测试。读写锁加双重检查是实验方案，产品仍用 `sync.Mutex`。原并发实验只观察工具行为。D03 采用串行调度，越权时不回填整轮，已在[原题](#d02-learning)旁加注。403 的判断也有变化，D03 内部保留限流和等待时长，只有最终需要回填时才映射为不可用。见[第 12 题](architecture/v0.1/D02/questions.md#q12)。

**复验范围**　独立复查修正了 nil 接口与空接口的区别，明确“上游返回了名字”和“用户可见”是不同状态，补齐参考实现中普通任务的构造位置。11 页按 390 和 1100 像素宽度离线渲染，核对 16 组图、表格、折叠、三点答案、链接、锚点与源码行号。RepoPilot `5614c5d` 导出快照五包离线测试、当前工具与读取器专项、[脱敏回放](#d02-replay)、D03 整轮中止与配对、六包竞态测试、`go vet ./...` 和 `make verify` 通过。真实 GitHub 和真实模型沿用原验收记录，没有重复外呼。

<a name="d02-review"></a>

### 日终复盘

**目标与结果**　从 `17d1f08` 到 `5614c5d`，FR01 在 D02 的范围已完成。直接调用工具从 GitHub 的 25 项中返回 6 项，提交号、路径和可见内容均有[真实结果](#d02-live)和[回放预期](#d02-replay)。原先只看是否出现 `compose/` 会放过泄漏额外名称的实现。保留 19 个脱敏干扰项并核对完整输出后，跳过过滤的故障注入被检出。子目录的定位与并发行为只做了离线验证。

**最影响结果的判断**　给 `flow/agent/react/` 授权后，根目录应能显示 `flow/`，也必须阻止枚举其全部兄弟路径。拿这个入口替换任务授权，在本次清单下会被拒绝。若清单上限更宽，替换后的任务就可能访问其他分支。保留原始规则、只用首段筛选本层后，可在共享树上为不同任务分别生成结果。[逐层复用实验](#d02-cache-tests)中第二个任务没有新增 GET，仍只看到一个文件。代价是每次命中都需重新过滤。

**实现与纠偏**　[清单冲突](#d02-allow-tests)曾让错误配置继续请求模型。现在提前拒绝，并从命令入口检查退出码和零请求。优化时保留原始错误下标，接受少数早期冲突变慢的代价。[读写锁对照](#d02-lock-tests)也说明全命中高并发的局部收益不能直接代表当前 CLI。保留互斥锁，若实测表锁等待升高再用真实混合负载复测。

**下次怎样检验**　D01 只验证消息转换，D02 可单独执行并在读取层合并请求。外层仍需保留每个调用的身份。D03 应在下一次模型请求的历史中核对两次同名同参和第二次先被拒绝两种输入，分别查消息数、ID 和结果正文，避免只数 GET 就认定配对正确。

**协作回顾**　计划 5 小时，实际耗时未计。开发者参与职责与锁选型、核对路径与截断分支并完成独立讲解，AI 分步实现、补反例、做回放与调试检查。根据核对结果补写方法说明和调用示例，独立复写未验。下一次在实现循环前先画两项调用与返回的对应关系。

<a name="d01"></a>

## D01 · 锁定仓库与模型协议

FR01 起点 · 2026-12-25 开工，12-26、12-27 有后续提交 · [D01 计划](feishu/TECHNICAL_PLAN.md#d01) · 从 `main` 的 `3a83d71` 新建 `feat/d01-model-protocol` · 计划 5 小时

### 任务与验收标准

**目标**　能从 Go 消息和工具声明推演 HTTP 请求，解释模型如何返回工具调用，用 `doctor` 验证一个真实模型的非流式文本和按名调用能力。

- [x] 固定两个仓库的版本和访问范围，建立消息、工具参数及模型接口。
- [x] 在适配层验证 `tool_choice` 的字段省略、字符串策略和指定函数对象。
- [x] 将两种参数定义转换为 SDK 的 `FunctionParameters`，验证无参、嵌套约束和大整数。
- [x] 将单个 `ToolSpec` 组装为 SDK 函数工具，验证 `list_tree` 完整声明。
- [x] 按 `AllowedToolNames` 过滤工具列表，验证声明顺序、策略组合和转换失败路径。
- [x] 转换单条普通文本请求消息，发送历史回复时排除 `ResponseMeta`。
- [x] 将带 `ToolCalls` 的 assistant 历史消息转为 SDK 请求消息，验证同名调用和参数编码。
- [x] 转换单条工具结果，验证结果正文和调用 ID 的映射。
- [x] 按原顺序组装历史消息列表，验证错误链和消息下标。
- [x] 将非流式普通文本回复转换为 `core.Message`，区分未知用量与明确零用量。
- [x] 将 SDK 返回的函数调用列表转成 `[]core.ToolCall`，验证参数编码和整批失败行为。
- [x] 将调用列表与可选正文、响应元数据组装成一条助手消息，检查结束原因与列表是否一致。
- [x] 组装并离线验证两种完整的 Chat Completions 请求。
- [x] 实现非流式 `Model.Generate`，在本地 HTTP 服务验证文本请求、响应及错误路径。
- [x] 在本地 HTTP 服务验证按名强制调用 `list_tree` 的请求与响应。
- [x] 按显式配置构造 Chat 模型，验证双实例隔离、配置错误脱敏和重定向保护。
- [x] 在 CLI 读取配置并装配客户端。`doctor` 缺配置时仅显示缺失变量名，非零退出。
- [x] 在 doctor 中接入普通文本探测，验证一次请求不带工具、正常结束，输出实际模型 ID 与脱敏结果（本地模拟）。
- [x] 用真实模型完成一次非流式普通文本探测，取得服务端模型 ID（开发者实测）。
- [x] 在 doctor 中单独发起指定 `list_tree` 的请求，逐项核对调用并输出脱敏结果（本地模拟）。
- [x] 用同一份真实配置依次通过文本与指定 `list_tree` 的探测，验证函数名、非空调用 ID 和可解码的参数对象（开发者实测）。
- [x] 在 doctor 中读取两份锁定仓库信息并输出完整的脱敏结果（项目清单与本地模拟模型）。
- [x] 接入清单后用真实模型复测 `go run ./cmd/repopilot doctor`，确认同时显示两份锁定仓库、实际模型 ID 和脱敏结果，完整通过时退出 `0`。
- [x] 切换第二份配置验证装配（两组本地 HTTP 模拟，均验证了文本和按名调用，第二个真实模型未联调）。
- [x] 本人独立讲解普通文本与按名调用的协议流程、关键取舍和失败路径。

D01 只验证调用协议。D02 执行工具，D03 编写原生循环。D10 再准备数据库与 Embedding，最近一次检查在 PATH 中未找到 Docker。P1 和 A+ 均未启动。

<a name="d01-design"></a>

### 设计与选型

| 场景与问题 | 选择与理由 | 已验证的效果与边界 |
| --- | --- | --- |
| 一轮可以两次调用 `list_tree`，按函数名无法区分结果 | 将方案的扁平 `Call` 拆成 `ToolCall` 和 `FunctionCall`，分别表达调用身份和函数内容 | 同名调用可按 ID 读回各自的参数。实参用 `json.RawMessage` 保留，执行前另行校验 |
| doctor 需要实际模型 ID，用量缺失不能算零消耗 | [ADR-004](DECISIONS.md#adr-004) 让单条回复携带 `ResponseMeta`，`Usage` 用指针表示是否有记录 | 本地服务返回的 ID 可以不同于请求别名。历史消息不回传响应信息 |
| `list_tree.path` 只需非空字符串，复杂工具可能需要组合约束 | [ADR-005](DECISIONS.md#adr-005) 保留简写和完整 Schema，统一由 `ToJSONSchema()` 输出 | 两种声明生成相同的 `list_tree` 定义。嵌套定义只读共享，完整入口只检查顶层对象类型 |
| 并发请求的工具策略不同，单个名称也无法表示候选子集 | [ADR-006](DECISIONS.md#adr-006) 每次解析函数式选项，分开表示是否调用与候选范围 | 并发隔离与策略切换测试通过。复制切片会多分配内存 |
| 仅看回复分不清强制任意工具和指定某个函数 | [ADR-007](DECISIONS.md#adr-007) 在适配层用 SDK 联合类型编码不同形状，见[四种方案对比](#d01-tool-choice) | 本地 HTTP 测试能检出按名对象退化成字符串。升级 SDK 需要复测最终 JSON |
| 同一进程中两个服务的地址和凭据必须隔离 | [ADR-008](DECISIONS.md#adr-008) 由 `ChatConfig` 显式构造 `core.Model`，拒绝重定向 | 两个本地实例互不影响。调用方需提供可信最终地址，同一份真实配置的文本和按名探测均已通过。见[多厂商设计时机](#d01-provider-design) |
| 直接运行二进制时可能未做工程检查，错误清单也会触发付费请求 | [ADR-009](DECISIONS.md#adr-009) 在第一次模型请求前校验完整清单，只展示 `Revision` | 四种无效清单均退出 2 且没有请求。清单有效仅证明格式与声明范围通过检查 |

**参考源码**　Eino 锁定版本 `2a53e467` 的 [Generate 与工具绑定](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L32-L103)、[FunctionCall 与 ToolCall](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L144)、[消息字段](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L503-L532)。

<a name="d01-tool-choice"></a>

#### `tool_choice` 的四种表示方式

同一字段在普通文本请求中可以省略，在强制任选时是字符串，在点名调用时是函数对象。开发者提出用 `any` 或沿用 `ParamsOneOf` 的思路。适配层最终复用官方 SDK 的联合类型，既能给每种形状明确的 Go 类型，也省去重复维护编码器的工作。回退见 [ADR-007](DECISIONS.md#adr-007)。自己用 `net/http` 可以直接控制请求字节、减少依赖，但也要自行维护协议字段、序列化和错误转换。

| 方案 | 优点 | 代价与适用边界 |
| --- | --- | --- |
| `any` | 可直接编码字符串和对象，适合原型 | 数字、布尔值等错误类型也能编译，调用方需自行校验 |
| `OneOf` 结构体（SDK 采用） | 每个分支有明确类型，统一编码，调用方可复用构造函数 | 仍可同时填写多个字段，需要运行时检查互斥。字符串分支也不能保证枚举合法 |
| 封闭接口 | 非导出标记方法限制包外直接实现，一个接口值只持有一种动态类型，具体值可直接编码 | 包外可通过嵌入获得方法集。若需解码，还要识别 JSON 形状。自建接口需再转换为 SDK 参数 |
| 泛型类型约束 | 编译期限定可接受的类型，适合复用泛型函数 | 约束不能直接用作普通字段。不同类型实参生成不同请求类型，按运行时策略切换较繁琐 |

**协议反例**　只有 list_tree 一个候选时，`"required"` 也可能让模型选中它，但只能证明模型接受强制调用。doctor 必须发送 `{"type":"function","function":{"name":"list_tree"}}`，再检查返回的函数名、调用 ID 和参数。SDK 用 `OfAuto` 表示字符串分支，`OfFunctionToolChoice` 表示指定函数分支，二者同时设置时 `json.Marshal` 返回错误。

#### 设计备忘 · 可选参数与 Go 零值

**何时需要额外状态**　假设将来支持 `Temperature`，省略该字段表示沿用服务端默认值，显式传 `0` 表示请求使用零值。普通 `float64` 无法区分这两种意图，直接加 `omitempty` 还会丢掉显式的零。判断依据是业务能否区分这两种输入。

| 表示方式 | 能表达的状态 | 取舍 |
| --- | --- | --- |
| `T` | 值本身 | 最简单。当前 `MinLength` 省略和设为零都不限制字符串长度 |
| `*T` | 未设置、已设置（含零值） | 适合少量字段。`Usage == nil` 表示未知，`&TokenUsage{}` 表示有记录且各计数为零 |
| 自定义 `Optional[T]` | 用 `value T` 和 `set bool` 区分未设置与已设置 | 可跨字段复用，需维护构造、取值和映射逻辑。两态本身无法独立表达显式 null |
| SDK 的 `param.Opt[T]` | 省略、显式 null、已设置（含零值） | 配合 SDK 的字段标签和编码器使用。仅放在适配层，仍需确认服务是否接受 null 和具体取值 |

**源码与反例**　见锁定版本的 [Opt、NewOpt 和 Valid](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/param/option.go#L11-L43)。`param.Opt[string]{}` 和 `openai.String("")` 的 Value 都是空字符串，后者标记为已设置。`Valid()` 只说明有非 null 值，不能证明空字符串是合法的 `tool_choice`。只有请求中整个联合类型未设置时，SDK 才通过 `omitzero` 省略该字段。

**当前取舍**　D01 保留 `ToolChoice` 的自动默认值和 `Usage` 指针。[用量测试](../internal/model/response_test.go) 已能区分未上报与显式三个零。`Temperature` 只是举例，提前引入通用类型会多出一套构造和映射规则，目前没有额外状态需要它来表达。将来多个参数需要保留显式零值时，再评估在 core 引入两态 `Optional[T]`，由适配器转换到 SDK。仅当业务还要区分显式 null 时再考虑三态。

<a name="d01-qa"></a>

### 设计问答

#### 两次调用同一个函数，为什么还要区分 ToolCall 和 FunctionCall？

模型在一条 assistant 消息里请求两次 `list_tree`，分别查 `compose` 和 `schema`。函数名相同，甚至允许参数相同，按名称关联结果会有歧义。参考 Eino [ToolCall 与 FunctionCall](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L144)，[core.Message](../internal/core/message.go) 的 `ToolCalls` 保存请求列表。每个 `ToolCall.ID` 标识一次调用，`FunctionCall` 描述要调用什么和用什么参数。回填时每条 tool 消息只有一个 `ToolCallID`，指向对应的请求。

扁平 `Call` 也能存下这三个值。拆开的理由是让读代码的人能区分“关联哪次结果”和“怎样解析函数参数”，代价是访问多一层 `Function`。[同名调用测试](../internal/core/message_test.go) 验证序列化后 `call_1` 仍对应 `compose`、`call_2` 对应 `schema`。实际执行和跨消息配对分别留给 D02、D03。

角色用 `RoleType` 常量统一写法，减少分散的字符串拼写。Go 仍允许传入未知角色，[消息转换测试](../internal/model/message_test.go) 验证了拒绝路径。当前只接收非流式函数调用，没有分片要靠 `Index` 拼接，也没有第二种调用类型需要分派，暂不在核心层加入 `Index`、`Type` 或 `Extra`。协议要求的 `type` 由适配器负责。

#### 为什么用 map 声明参数，转换时又要排序和检查指针？

`list_tree` 的 `path` 是对象的一个具名字段。参考 Eino [ParameterInfo 和 ToJSONSchema](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/tool.go#L250-L334)，`map[string]*ParameterInfo` 以字段名为键，值描述类型和约束。这样无需在每个值里再存一次名称。Go 遍历 map 的顺序不稳定，[parameterSchema](../internal/core/tool.go) 按名称排序后生成 `properties` 与 `required`，避免相同定义在请求或回放中出现无关差异。

指针允许 `from`、`to` 共用一份枚举，也允许误把子节点指回父节点。全局去重会把前一种合法复用误判成循环。转换只标记当前递归路径，返回时删除标记。进入类型分支前还要拦截约束错配，否则整数的 `MinLength` 会被静默丢掉。[嵌套与非法定义测试](../internal/core/tool_test.go) 验证两个字段均被保留，`required` 按 `from`、`to` 排列，循环和不匹配的约束会报错。共享定义须保持只读。

#### 为什么保留多个工具名，却暂缓 Eino 的泛型模型接口？

假设某轮声明三个工具，只允许模型在 `list_tree` 和 `read_file` 中选。只取第一个名字会误删 `read_file`，强制模式下甚至会把“从两个候选中至少选一个”变成“只能点名一个”。参考 Eino [WithToolChoice](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L154-L164)，[ResolveOptions](../internal/core/model.go) 保留完整名单，等所有选项合并后再检查名称是否非空、唯一且已声明。强制模式下，两个候选对应两个工具声明和 `"required"`，显式指定一个名字才生成点名对象。[选项测试](../internal/core/model_test.go) 与[请求测试](../internal/model/tool_test.go) 验证了候选过滤和替换。

泛型解决的是另一处变化。Eino [BaseModel](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L26-L39) 让输入和输出使用同一种消息类型，[AgenticModel](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L105-L109) 是它针对 `*schema.AgenticMessage` 的别名。D01 的普通文本、工具调用和结果都能用 `core.Message` 表达。提前抽象会增加类型约束与接口适配工作，当前没有第二种消息来检验设计。等两种独立消息都需要同样的生成接口时再评估，届时要迁移调用方并复跑两套消息的测试。

#### SDK 最终接收 `map[string]any`，为什么还要先定义 Schema？

**结论**　开发者提出，先用 Schema 可以明确参数结构。RepoPilot 让核心层定义工具接受什么参数，适配层负责把这份定义转换成服务商要求的格式。这样既能让 Go 编译器检查字段写法，也能把 SDK 变化限制在适配层。

- **类型安全**　用 `map[string]any{"tyep": "string", "minLength": "1"}` 声明字段可以通过编译，但键名拼错了，长度也写成了字符串。改用 [ParameterInfo](../internal/core/tool.go) 后，Go 编译器能发现字段名和类型错误。给整数设置 `MinLength` 在 Go 中仍然合法，简写入口会在 `ToJSONSchema()` 转换时拒绝这种组合。
- **分层与复用**　`core.ToolSpec.Params` 支持字段简写和完整 Schema。两种写法都能生成相同的 [list_tree 参数定义](../internal/core/tool_test.go)，例如 `path` 必填且长度至少为 1。只有 `internal/model` 需要了解 SDK 的 `openai.FunctionParameters`。以后更换 SDK 可以沿用工具定义，执行前的实参校验也可复用这份契约。
- **校验边界**　按 [ADR-005](DECISIONS.md#adr-005)，完整 Schema 入口只检查顶层对象类型。模型仍可能返回 `{"path":""}`，这段 JSON 能解码却违反最小长度约束。D02 执行工具前还要校验实际参数。

**转换方案**　逐字段手写映射容易漏掉嵌套约束和扩展字段，反射还要处理标签和自定义编码。实际采用 [toFunctionParameters](../internal/model/tool.go) 复用 Schema 的 `MarshalJSON`，只拆开顶层对象并遍历赋值。每个值保留为 `json.RawMessage`。代价是一次额外的编解码和分配，换来对布尔 Schema、扩展字段和数字原文的保留。

#### 为什么只用 `UseNumber()` 仍然不够？

将工具声明中的 `maximum: 9007199254740993` 转成 SDK 参数时，最初计划用 `UseNumber()` 避免大整数通过 `float64` 时舍入。它能保住解码时的数字文本，但 openai-go v3.111.0 的编码器把标准库 `json.Number` 当作字符串，连 `minLength` 这样的约束也会改变类型。改为逐项保留原始 JSON 后，测试在 SDK 编码完成后用 `UseNumber()` 读取结果，确认 `maximum` 仍是数字 `9007199254740993`，没有被舍入或加上引号。见[嵌套大整数回归测试](../internal/model/tool_test.go)。

#### 为什么按声明顺序先过滤再转换？

`AllowedToolNames` 只限定本轮候选范围，没有优先级含义。[toTools](../internal/model/tool.go) 用 map 查询名称，遍历 `opts.Tools` 保持声明顺序。先过滤可以跳过未入选工具的 Schema 转换。若入选工具转换失败，返回 `nil` 和带工具名的错误，避免调用方拿到不完整的声明列表。

空名单表示保留全部声明。禁止调用时仍保留声明，由 [toToolChoice](../internal/model/tool_choice.go) 发送 `"none"`。没有声明时两个字段都省略。[批量转换测试](../internal/model/tool_test.go) 中，`read_file` 的 Schema 无效时，只选 `list_tree` 可以成功，两个都选则整批失败。过滤只控制模型能看到的声明，执行工具时仍要独立校验权限。

#### 为什么有正文的消息也可能不能走普通文本转换？

模型可以一边回复“我先查看目录”，一边发起 `list_tree` 调用。只保留正文会丢失调用 ID，后续工具结果就无法与请求对应。[toTextMessage](../internal/model/message.go) 只接受不带调用信息的 system、user 和 assistant 消息。工具调用和结果需要专门转换。按 [ADR-004](DECISIONS.md#adr-004)，响应元数据只供本地使用，因而直接按角色和正文构造 SDK 请求消息，无需清空原消息上的 `ResponseMeta`。[历史消息测试](../internal/model/message_test.go) 中，调用前说明与 `call_1` 同时出现在请求里，结束原因留在本地。

#### Eino 在哪里把历史消息转成 OpenAI 请求？

主仓库的 [AssistantMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1126-L1132) 构造通用消息。实际请求转换见独立扩展仓库 eino-ext（参考提交 `03db0f5c`）的 [toOpenAIRole](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L261-L274) 和 [Client.genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L689-L723)。该版本用同一个结构体填入正文和工具字段，未知角色透传。RepoPilot 使用官方 SDK 的角色联合类型，普通文本分支拒绝未知角色及工具信息。双方构造请求时都不复制 `ResponseMeta`，扩展在 [buildGenerateResponse](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818) 中填入响应元数据。

#### 为什么 RepoPilot 用 `ChatCompletionMessageParamUnion`，Eino-ext 用 `ChatCompletionMessage`？

两边的核心消息分别是 [core.Message](../internal/core/message.go) 和 Eino 的 `schema.Message`。差异来自适配层依赖的 SDK。eino-ext 的 [go.mod](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/go.mod#L10) 使用 go-openai 的分支版本，按 `Role` 及相关字段构造消息。RepoPilot 使用官方 openai-go v3.111.0，[请求的 Messages](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L3889-L3896) 要求每个元素是一个角色联合类型。单条消息选择一个角色，整个切片可以混合多种角色。与普通结构体相比，各角色的可用字段更明确，代价是需要做分支转换，同时填写多个分支仍要到编码时才报错。

官方 SDK 的 [ChatCompletionMessage](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L2592-L2612) 表示模型返回的助手消息。[ToParam](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion_helpers.go#L51-L58) 可把它转回请求的 `OfAssistant` 分支。RepoPilot 在核心层保存通用历史，再由 [toMessages](../internal/model/message.go) 转换，避免把具体 SDK 类型传给循环层。

#### 为什么调用参数可以直接用 `string(args)`？

已核对本地 Eino `2a53e467`、eino-ext `03db0f5c` 和 WeKnora `3d8a8142`。Eino 的 [FunctionCall.Arguments](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L129) 已是字符串。eino-ext 的 [toOpenAIToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L370-L390) 按序映射调用，再交给 `genRequest` 组装消息。WeKnora 的 [OllamaChat.toolCallFrom](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L383-L409) 则把参数解成 Ollama 的参数对象。协议差异应留在适配器中。

RepoPilot 沿用调用列表与消息分开转换的做法。[toToolCalls](../internal/model/message.go) 检查实参是合法 JSON 对象后，直接把 `json.RawMessage` 的原始字节转为字符串，交给 SDK 编码外层请求。先对字符串做 `json.Marshal` 会多包一层引号。解成通用 map 再编码则可能改变数字精度和格式。[调用往返测试](../internal/model/response_test.go) 保留了大整数、引号和原始空格。具体工具的 Schema 校验留到执行前，整轮 ID 配对留到循环层。

#### `toToolCalls` 处理哪个方向？为什么助手可以省略正文？

发送下一轮请求时，[toToolCalls](../internal/model/message.go) 把已保存在历史里的调用转成 SDK 请求参数。接收模型响应时才从 SDK 提取调用，可对照 eino-ext 的 [toMessageToolCalls 与 toOpenAIToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L390)。两种转换都不执行工具。

Chat Completions 的 [assistant 消息契约](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L718-L731) 允许用 `tool_calls` 完整表达本轮动作。RepoPilot 有正文就保留，空正文则省略。tool 结果需要 `content` 和 `tool_call_id`。参考 Eino [ToolMessage](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L1158-L1169)，调用 SDK 时先传正文再传 ID。两个参数都是字符串，传反仍能编译。[请求测试](../internal/model/message_test.go) 核对了只有调用时省略正文，而结果正文为空时仍发送 `content`，并将 `"007"` 原样写入 `tool_call_id`。

#### 为什么 `OfFunction` 分支可以不写 `Type`？

eino-ext 显式设置 `ToolTypeFunction`。RepoPilot 的 SDK v3.111.0 在 [函数调用参数类型](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L2865-L2875) 中规定零值编码为 `"function"`。显式写 `Type: "function"` 便于直接查看 Go 字段，但重复了分支信息。当前沿用默认值，通过[请求序列化测试](../internal/model/message_test.go) 确认请求中始终带有 `type`。

#### 为什么用消息角色和调用列表一起分派？

[toMessages](../internal/model/message.go) 参考 eino-ext 的 `Client.genRequest` 按序逐条转换。assistant 可能只有正文，也可能同时带有正文和调用。只按角色或正文分派会混淆两种情况。tool 角色始终走结果转换，即使缺少 ID 也能给出明确的结果错误。每条输入恰好对应一条输出，因此按输入长度分配切片并按下标写入。RepoPilot 选择在本地拒绝空历史，任一条失败都丢弃整批，并用 `%w` 保留错误类别。[历史转换测试](../internal/model/message_test.go) 中六条消息保持原序，第二条消息的首个调用非法时错误同时指出 `messages[1]` 和 `tool_calls[0]`。跨消息的调用 ID 配对仍由 D03 循环层保证。

#### 为什么响应不能直接取 `Choices[0]`，也不能用数值判断是否返回了用量？

`Model.Generate` 只返回一条回复，参考 eino-ext 的 [buildGenerateResponse](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818)，约定选取服务端编号为 0 的候选。切片可能乱序，缺失的编号也会得到 Go 零值。[fromResponse](../internal/model/response.go) 先检查 `choice.JSON.Index.Valid()`，找不到零号候选时返回错误，不改选其他候选。[乱序响应测试](../internal/model/response_test.go) 中第一项是编号 1 的正常回复，第二项才是编号 0 的截断回复，最终取到后者并保留 `length`。

排查回复不完整时，检查零号候选的 `finish_reason`。缺少结束原因会报错。有正文时仍可能因 `length` 或 `content_filter` 中断，转换成功只说明拿到了文本，需结合 `ResponseMeta.FinishReason` 判断能否使用。相关判断旁已补充中文注释，后续按[协作指南](../AGENTS.md)记录关键分支的依据和后果。

官方 SDK 的 `Usage` 是值类型，字段缺失与显式零值可能得到相同的计数。按 [ADR-004](DECISIONS.md#adr-004)，用 [Field.Valid](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/packages/respjson/respjson.go#L63-L66) 检查用量对象和三个计数字段。缺失、null、计数不完整或超出非负 int 范围时，保留文本并将用量记为未知。明确返回三个零时保留非空的 `*core.TokenUsage`。测试从 JSON 解码，直接手填 SDK 结构体无法模拟字段是否出现。

#### 为什么 SDK 已经解码了响应，还要检查函数参数？

参考 eino-ext [toMessageToolCalls](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L348-L368) 按原顺序转换调用。OpenAI 的 `arguments` 是字符串，SDK 解开外层转义后，字符串内仍可能是截断的 JSON、数组或重复编码的对象。[fromToolCalls](../internal/model/response.go) 先核对原始字段类型，再用收发共用的 [validToolArguments](../internal/model/message.go) 检查内层 JSON 对象。直接转成 `json.RawMessage` 保留参数原文，具体工具的字段校验留给 D02。

WeKnora 的 [OllamaChat.toolCallTo](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L413-L437) 收到参数对象，需要先编码，还允许用下标补 ID。D01 要验证服务端确实返回了调用 ID，缺失时整批失败，错误只标明下标和原因。[HTTP 模拟测试](../internal/model/generate_test.go) 确认缺 ID 和参数截断两种 200 响应都返回消息零值与 `errInvalidResponse`。

#### 结束原因与工具调用列表冲突时怎么办？

参考 eino-ext 的 `buildGenerateResponse`，正文、工具调用和元数据可以同时保存在一条助手消息中。WeKnora 的 [executeToolCalls](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/agent/act.go#L254-L263) 在执行前拦截被截断的调用。RepoPilot 目前在适配层的 [validateChoice](../internal/model/response.go) 提前检查一致性。

- 仅当 `finish_reason=tool_calls` 且列表非空、各项转换成功时，返回调用。正文可以缺失、为 null 或为空串，有说明文字则保留。
- `length` 或 `content_filter` 可能截掉后续调用，即使眼前的参数能解码，也拒绝整批。没有调用时仍保留非空文本及结束原因。
- `stop` 与非空列表冲突时按协议错误处理。这个选择可能拒绝宽松实现的兼容服务。本次真实探测没有遇到这种冲突。第二个调用转换失败时，也不能把第一个调用或“我先查看目录”这样的说明当作完整结果交给上层。

#### 为什么 `stop` 加空调用列表可以通过？由哪一层判断探测结果？

`stop` 表示本次生成自然结束或命中了指定的停止序列。若有非空正文且没有新调用，[validateChoice](../internal/model/response.go) 可将其视为文本回复。典型例子是上一轮已拿到工具结果，本轮直接回答用户。空调用列表只描述本轮。[文本响应测试](../internal/model/response_test.go) 已验证 `stop`、非空正文与 `tool_calls: []` 的组合可通过。

[Generate](../internal/model/generate.go) 将服务端响应交给 `fromResponse(resp)`，这个转换函数只接收响应。若在这里一律拒绝空调用列表，普通问候和拿到工具结果后的最终答复都会被误拒。若一律接受为探测成功，又会漏掉指定工具却只返回文本的情况。因此 [doctor](../cmd/repopilot/doctor.go) 根据各自的探测目标作出判断，见[同一回复的两种验收结果](#d01-probe-boundary)。

强制策略还有一条跨场景的约束。若将来多个调用方都要求 `Generate` 成功时保证满足候选名单和强制策略，可在同时持有请求选项与响应的位置统一校验，避免每个入口重复实现。当前 D01 只在 doctor 验收按名能力，尚未引入这项通用保证。

#### 为什么把组装请求和发送 HTTP 分开？

参考 eino-ext `03db0f5c` 的 [Client.genRequest](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L565-L576) 与 [Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L760)，以及 WeKnora 的 [OllamaChat.buildChatRequest](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L117-L127)。RepoPilot 的 [buildRequest](../internal/model/request.go) 每次只解析一次选项，`tools` 和 `tool_choice` 共用同一份已校验的候选名单。消息或工具转换失败时返回请求零值并保留错误原因，`Generate` 直接返回错误，避免发送不完整的请求。

例如先声明 `read_file` 和 `list_tree`，再按名强制调用 `list_tree`，发出的请求应与一开始只声明并点名 `list_tree` 完全相同。[完整请求测试](../internal/model/request_test.go) 离线比较 SDK 编码后的 JSON，可以发现多发的声明、遗漏的约束或错误的策略。本次[真实探测](#d01-live-probes)只声明并指定了一个工具，未覆盖多候选筛选。

#### 已经收到 `list_tree` 调用，为什么还要检查发出的 HTTP 请求？

Eino `2a53e467` 的 [WithToolChoice](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/option.go#L154-L164) 分开保存策略和候选名单。强制模式下，eino-ext `03db0f5c` 的 [populateToolChoice](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L1067-L1103) 会根据唯一候选或唯一声明推断函数名。RepoPilot 的 [namedToolChoice](../internal/model/tool_choice.go) 只在显式指定一个名称时生成指定函数对象。只声明一个工具但不点名时发 `"required"`，两种请求都可能得到相同的函数调用。

WeKnora `3d8a8142` 的 [TestOllamaToolCallIDsSurviveAgentRounds](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama_native_id_test.go#L16-L80) 用本地服务模拟两轮流式响应，检查第一轮 ID 是否进入第二轮的助手调用和工具结果。RepoPilot 借鉴它在 HTTP 两端核对数据的做法。[TestGenerateNamedTool](../internal/model/generate_test.go) 只走一轮非流式请求，服务端检查工具声明和指定函数对象，客户端检查返回的 `call_007`、函数名、解开外层转义后的 `{"path":"."}` 和响应元数据。开发者的[真实 doctor 结果](#d01-live-probes)另行确认了服务接受点名请求并返回匹配调用。

#### 一次非流式生成中，接口、适配器和 SDK 各做什么？

以用户发出“请简短问好”为例。Eino `2a53e467` 的 [BaseModel.Generate](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L31-L39) 约定输入消息历史和选项，等待一条完整消息。eino-ext `03db0f5c` 的 [Client.Generate](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L792) 先让 `genRequest` 转换历史和选项，再由 SDK 的 `CreateChatCompletion` 发请求，最后用 `buildGenerateResponse` 转回通用消息。开始、出错和结束回调让框架能观察这次调用。

WeKnora `3d8a8142` 的 [OllamaChat.Chat](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama.go#L159-L218) 关闭流式后，通过 Ollama 的回调读取正文、调用和用量，最终返回一份 `ChatResponse`。即使有正文也保留 `DoneReason`，上层才能区分正常结束与长度截断。这里的回调用来接收响应，和 eino-ext 的调用过程通知用途不同。

RepoPilot 的 [Generate](../internal/model/generate.go) 沿用三段分工。官方 SDK 的 `ChatCompletionService.New` 直接返回整个响应，`fromResponse` 校验候选并保留结束原因和服务端实际返回的模型 ID。本地测试请求别名 `chat-alias`，收到 `chat-v1`，确认上层看到后者。D01 只验收完整回复，提前引入流式接口还需约定分片合并和中途失败的处理。等出现逐段消费回复或观察调用过程的实际需求时，再分别评估流式接口和框架回调。

#### 为什么要关闭 SDK 自动重试？

openai-go v3.111.0 的 [WithMaxRetries](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/option/requestoption.go#L109-L122) 默认最多重试两次。一次 `Generate` 遇到 429 时，上层若只记一次调用，实际网络尝试可能达到三次。D01 选择关闭自动重试，将重试决策留给后续共享预算。单次 HTTP 调用先设 30 秒上限，调用方更早的期限或取消仍然生效。本次真实探测的两项请求均在时限内完成，尚未评估高延迟场景。`requestError` 用 `Unwrap` 保留错误原因，对外显示取消、超时或 HTTP 状态码等摘要。[本地服务测试](../internal/model/generate_test.go) 验证 429 只收到一次请求，已过期上下文不发请求，在途取消可返回。代价是一次短暂限流也会直接报给上层。

#### 为什么单独定义 ChatConfig，不直接在 Generate 里读取环境变量？

以同一进程同时使用两个兼容服务为例。Eino 的 [BaseModel](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L31-L39) 约定调用方式。eino-ext `03db0f5c` 的 [NewChatModel](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L198-L248) 选择 HTTP 客户端并转换配置，再交给 [NewClient](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L227-L259) 适配普通 OpenAI 或 Azure。后续生成复用这个客户端。WeKnora 的 [ConfigFromModel 和 NewChat](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/chat.go#L116-L158) 先统一数据库与表单的字段映射，再按来源选择本地或远程实现，让配置测试与运行时共用一条路径。

RepoPilot 目前只接一种协议。装配层决定配置来源，[NewChatModel](../internal/model/client.go) 只接收三个具名字段，避免三个字符串传反。构造时按值接收配置，直接创建 [ChatCompletionService](https://github.com/openai/openai-go/blob/c372dfc40fc461905317483dd4786ae069ff77c2/chatcompletion.go#L28-L49)，不受 `OPENAI_CUSTOM_HEADERS` 等进程配置影响。每次 `Generate` 只接收本轮的上下文、消息与选项。两个实例能并发使用各自的模型和凭据，切换配置只需重新构造实例。[CLI 配置读取](../cmd/repopilot/config.go) 已接入构造函数。

**反例**　同一网关的 `/v1` 和 `/another-service` 可能属于不同服务。HTTP 307 可以把原 POST 正文带到新路径。客户端拒绝重定向，错误提示检查基地址，不回显目标。调用方仍需保证最初传入的地址可信。

#### RepoPilot 采用了 Eino 的双层设计吗？

要区分核心契约与适配器内部的分工。RepoPilot 用 [core.Model](../internal/core/model.go) 约定调用方式，由 [chatModel](../internal/model/generate.go) 实现，这与 Eino 的接口和实现分离一致。接口本身不执行请求。适配器内部，RepoPilot 的 `chatModel` 直接持有官方 SDK 的 `ChatCompletionService`，没有额外包装一个自研协议客户端。

eino-ext `03db0f5c` 的 [OpenAI 组件](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L240-L257) 和 [Qwen 组件](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/qwen/chatmodel.go#L221-L230) 各自处理模型差异，再委托给同一个 [协议客户端的实现](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L777)。例如 Qwen 先[转换思考模式参数](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/qwen/chatmodel.go#L285-L307)，两个组件都能复用消息转换和 SDK 调用。D01 的两组配置只有地址、模型和凭据不同，同一实现可直接复用。若以后多个组件都需处理专属选项，又共享协议逻辑，再评估拆分。仅增加一个构造函数不会产生这种职责边界。

<a name="d01-provider-design"></a>

#### 将来接入多个厂商，现在应该预留什么？

**当前问题**　D01 的 doctor 要用一个配置完成普通文本和按名调用 `list_tree`，换配置后还要能复测。将来会接入更多厂商，但目前只实现了一种非流式 Chat Completions 协议。两组本地配置已经覆盖基地址、模型 ID 和凭据的变化。尚不知道下一家服务会在哪些协议细节上不同。

**现在做什么，为什么不能都等到以后**　[core.Model](../internal/core/model.go) 用通用消息和选项约定一次生成，[NewChatModel](../internal/model/client.go) 接收具名的 `ChatConfig`，把 SDK 类型和配置留在适配器里。若直接把 SDK 消息交给调用方，后续历史回填和模型循环都可能依赖它，换协议时改动会向外扩散。若每次生成都从同一组进程环境变量取配置，两个实例难以同时指向不同服务。前者影响未来改动范围，后者现在就能用并发测试检验。代价是今天就要维护双向消息转换和配置校验。

**已经验证的范围**　[双实例测试](../internal/model/client_test.go) 在同一进程并发访问两个本地服务，各自只收到预期的路径、模型和凭据，调用方也拿到了对应的返回模型 ID。这个结果证明实例可以隔离。随后[真实联调](#d01-live-probes)确认一份配置接受指定函数对象并返回匹配调用，其他服务仍待验证。当前构造方式见 [ADR-008](DECISIONS.md#adr-008)。

**为何暂缓进一步抽象（设计分析，待真实接入验证）**　提前设计需要先猜对差异发生在哪里。猜错会让每个新实现都兼容一套错误的假设。推迟同样有成本，首个例外出现时可能要调整装配、迁移转换逻辑并补回归测试。下面按实际变化判断这笔改造是否值得。

| 拟增加的设计 | 现在缺少的依据与提前做的代价 | 何时重评，怎样验证 |
| --- | --- | --- |
| 按厂商枚举分派的工厂 | 两个厂商可能共用一个协议，同一厂商也可能提供 Chat Completions 和 Responses。按品牌分支会重复配置映射，还要定义默认值与未知厂商的处理 | 只换地址、模型和凭据时，先换 `ChatConfig` 复测。消息、调用或结果回填的协议确有差异时，再由装配层按协议选择独立的 `core.Model` 实现 |
| 厂商组件与共享协议客户端两层 | 当前只有一个适配器。再拆一层只能预先决定哪些字段要转交，尚无第二个组件证明这个分工能复用 | 两个组件各有专属选项，又重复同一段消息转换和 HTTP 调用时，先用各自的请求样例固定差异，再抽取相同部分，比较抽取前后的请求与响应 |
| 通用 `Extra map[string]any` | 调用方必须知道厂商字段名、类型和嵌套位置。把布尔值 `true` 写成字符串 `"true"` 仍能编译，出错可能拖到服务端 | 首次遇到专属参数时，先在相应适配器定义有类型的字段，测试最终 JSON 的类型和位置。只有多个实现的业务语义一致时才考虑提升到公共选项 |
| 动态注册表 | 目前没有外部组件自行注册的需求。加入注册表就要规定重名、注册时机和未知名称的行为 | 当实现需要独立接入、装配处无法集中选择时再评估，补测重复注册、未知名称和配置隔离 |

**参考实现为什么会分层**　eino-ext `03db0f5c` 的 [Qwen 组件](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/qwen/chatmodel.go#L285-L307) 处理 `enable_thinking` 在顶层和 `chat_template_kwargs` 中的写法，随后复用 [OpenAI 协议客户端](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L754-L777)。WeKnora `3d8a8142` 的 [NewRemoteChat](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/chat.go#L197-L251) 依据解析出的 API 选择 Chat Completions、Responses 等客户端。前者解决同一协议下的参数差异，后者解决协议本身的差异。

**下次接入先找反例**　用普通文本、指定函数、错误与取消这组用例比较两个服务，工具闭环具备后再验证结果回填。若某服务只接受 `"required"`，即使恰好返回 `list_tree`，也不能通过按名验收。应报告能力缺口，不能用降级掩盖差异。判断抽象时机的关键是能否给出一条会失败的用例，以及晚做时还能否把修改限制在适配器和装配层。

#### 为什么 CLI 和模型构造函数各检查一次配置？

`RP_CHAT_KEY` 只有空格和 `RP_CHAT_BASE_URL` 为空时，用户需要一次知道缺哪两项。[chatConfigFromEnv](../cmd/repopilot/config.go) 按固定顺序读取三个变量，用 `strings.TrimSpace` 统一处理空白。未设置和空串的处理相同，`os.Getenv` 已足够。任一项缺失就返回零值配置和缺失名称，防止半份凭据继续流转。地址格式、模型 ID 和密钥内部空白的校验仍由 [NewChatModel](../internal/model/client.go) 负责，其他入口直接构造客户端也能得到相同保护。

Eino `2a53e467` 的 [BaseModel](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L31-L39) 规定如何调用模型。eino-ext `03db0f5c` 的 [main](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/examples/generate/generate.go#L30-L53) 从环境读取值填入具名配置，交给 [NewChatModel](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/chatmodel.go#L198-L248) 转换并创建客户端。WeKnora `3d8a8142` 的 [ConfigFromModel](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/chat.go#L116-L158) 让表单测试和数据库加载走同一套字段映射，随后由 `NewChat` 选择实现。RepoPilot 借鉴入口集中映射、构造与调用分开的分工。一次列出缺项和退出码是本项目 CLI 的要求。

[命令测试](../cmd/repopilot/main_test.go) 覆盖缺项优先和错误脱敏。CLI 缺项或格式错误返回 `2`，构造成功后才通过 `Generate` 发出文本请求。仅构造客户端无法验证服务是否接受凭据。见 [D00-P03](#d00-p03)。

<a name="d01-doctor-text"></a>

#### 为什么 Generate 已返回消息，doctor 还要判断结束原因？

给模型发“请简短问好。”时，可能收到 HTTP 200、非空正文和 `finish_reason=length`。通用适配器保留了这段可读取的文本和结束原因。若 doctor 只查 `err == nil`，就会把截断的回答算作正常完成。反过来，若适配器对所有截断文本都直接报错，其他需要展示部分结果的调用方会丢掉正文。

Eino `2a53e467` 的 [BaseModel.Generate](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L31-L39) 接收历史和可选参数。eino-ext `03db0f5c` 的 [main](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/model/openai/examples/generate/generate.go#L53-L62) 用一条用户消息直接调用 `Generate`，[buildGenerateResponse](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/libs/acl/openai/chat_model.go#L795-L818) 将结束原因放入响应元数据。WeKnora `3d8a8142` 的 [checkChatModelConnection](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/handler/initialization.go#L2294-L2335) 复用正式客户端，以一个 token 的预算检查连通性和鉴权。它允许部分非鉴权类 HTTP 400 通过，避免因参数不兼容就判断连接失败。这种探测不能证明生成了完整文本。

RepoPilot 的 [probeText](../cmd/repopilot/doctor.go) 同样复用正式调用路径，不传工具选项。FR01 要验证完整的普通回复，因此要求助手正文非空、没有调用、实际模型 ID 非空且结束原因为 `stop`。不依赖具体问候语或用量。代价是可能拒绝采用其他结束标识的兼容服务。若实际接入时确认语义等价，先补服务样例，再评估适配层映射。

[本地测试](../cmd/repopilot/doctor_test.go) 验证文本请求别名 `chat-alias` 对应的输出 ID 为 `chat-v1`，没有发出 `tools` 或 `tool_choice`。含正文的截断回复、意外调用与 HTTP 400 均退出 `3`。`ae0674a` 只探测文本，成功后退出 `4`。接入按名探测后，文本通过才继续发第二次请求。

<a name="d01-doctor-tool"></a>

#### 为什么复用同一客户端，却给第二次探测单独构造消息并记录模型 ID？

要判断同一份配置能否正常对话和按名调用，第一轮的问候与第二轮查询目录没有上下文依赖。[probeChat](../cmd/repopilot/doctor.go) 复用客户端和取消信号，每次调用 `Generate` 都传一份新的消息列表。只有第二次通过 `WithTools` 声明工具、通过 `WithToolChoice` 指定函数。这样能定位失败的阶段，代价是成功路径需要两次请求。与 [WeKnora 的连续对话测试](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/models/chat/ollama_native_id_test.go#L16-L80) 相比，这里同样检查第二次请求的实际内容，但要求它只含查询目录的消息。工具执行和历史回填分别留给 D02、D03。

同一请求别名也可能对应不同模型。[模拟服务](../cmd/repopilot/doctor_test.go) 对两次 `chat-alias` 请求分别返回 `chat-v1` 和 `tool-v1`。只保留第一个 ID 会把按名能力归给未经该项测试的模型。因此保留原来的 `model_id` 表示文本响应，新增 `tool_model_id` 表示工具响应。不同 ID 只能说明服务报告的值不同，不能据此断定实际路由方式。

点名约束的是函数名，返回列表可能含多个调用。[probeNamedTool](../cmd/repopilot/doctor.go) 要求至少一项，并逐项检查名称、非空 ID 和参数对象。直接用 `json.Unmarshal` 解到 map 时，`null` 会返回 nil 错误和 nil map，须额外拒绝。即使 `{}` 能通过 D01 的格式检查，仍缺少执行所需的 `path`。D02 执行前再检查字段和授权范围。

<a name="d01-report"></a>

#### 每完成一个小步就写文章，还是等 Dxx 完成后再写？

开发者选择在整日任务完成后统一成文。小步中保留问题、反例、决策和验证依据，避免打断结对。收尾时用 [stage-review](../.agents/skills/stage-review/SKILL.md) 按知识依赖组织整章，用 [tech-article](../.agents/skills/tech-article/SKILL.md) 写小节、[tech-figure](../.agents/skills/tech-figure/SKILL.md) 集中配图。章末用一个例子串起模块，里程碑另追踪跨模块行为。代价是跨会话讨论可能遗失，因此按原始问答和原则编号查漏，缺证的动机保留未知。

#### 开始写之前，哪些事由 AI 规划，哪些要问开发者？

开发者希望刚接触 Agent 的读者也能看懂。AI 先查资料，自己选好例子、讲解顺序和配图，在对话中说清本次要写什么、画到哪一步、交付到哪里。范围清楚就继续。若“当时版本”可能指只测文本或已加按名探测的版本，图中会相差一次请求，应先说明差异，等开发者选定再写。整章沿用同一份[图文计划](../.agents/skills/stage-review/references/teaching.md)，无须每节重复确认。

#### 怎样借鉴长篇图文 Skill，又让一次小修只读相关规则？

已采用按任务选读的组织方式。文章和图片规则覆盖写作、审稿、制图和网站发布。如果每次都读完整译文，检查一个调用编号也会读到双语发布和品牌角色。现在三个入口各自决定范围，正文、插图共用[活体范本](../.agents/skills/stage-review/references/exemplar.md)。新写长篇先选 Wine & Chord 的一个相关片段，局部审稿直接查[读者审稿](../.agents/skills/stage-review/references/review.md)。技术图沿用可核对的图源，独立 HTML 仍由博客 Skill 处理。

拆开后要维护跨文件引用，还要验证哪些文件确实被读了。首次试写纯文字短文时，入口已说可以省略配图，后面的教学要求却仍让写作者读完整小节模板。现在按成品范围决定是否加载模板、练习和制图流程。审整章才查整组图与原则去向。外部范文只用于编辑和构图，离线时用本地示例。见[专项核对](#d01-skill-checks)。

<a name="d01-blog"></a>

#### RepoPilot 在个人网站上做成一个专题，整章转网页要放进现有 Skill 吗？

开发者确认个人网站只展示静态网页。用独立的 [$blog-series](../.agents/skills/blog-series/SKILL.md) 按需生成，每个完整 Dxx 对应一篇 HTML，与日终 Markdown 归档分开。原先考虑按小节拼成一页，但初学者无法跟随仓内链接和源码阅读。改为从[章导读、六节与复盘](architecture/v0.1/D01/README.md)提取知识，必要时对照当时的实现。先说明范围和图意，再沿一个读者问题重写，保留真实结论、设计代价与反例。

[D01 博客](blog/repopilot/d01.html)初版用三幅图说明模型提出请求和真正执行的区别。[修订版](#d01-blog-revision)沿着同一份查询展开项目全貌、请求和回复的转换，以及两种失败各自的停止点。单文件可以离线打开，更新时要重新核对 Markdown 和人工改动。保留[初版验收](#d01-blog-tests)，尚未发布。

#### 怎样让第一次来的读者看懂项目，也能判断一次查询在哪里停下？

旧页试读者能解释“自检通过还没有文件名”，却说不清项目最终要帮谁查证什么。讲解点名和填写规则时分成两节，又容易让人以为按名探测要发两次请求。[新写法](../.agents/skills/blog-series/references/writing.md)先用一个问题交代用途，说明当前版本的停止点。再沿同一例子画出实际调用，把一次发送的内容放在一起。这样增加了绘图和校对成本，读者可以直接在图中验证先后关系。见[试读和网页检查](#d01-blog-quality)。

<a name="d01-lock"></a>

#### 为什么不直接把 repos.lock 解码到 doctor 的输出结构里？

`doctor` 只展示仓库和版本，加载时却必须检查读取范围和索引规则。例如 `allow` 含 `agent/` 时，`agent/search*.go` 可以入库，`agent_extra/search.go` 已越界。若只读取报告字段，两个输入的输出完全相同。按 [ADR-009](DECISIONS.md#adr-009)，[LoadLock](../internal/source/github/lock.go) 校验完整条目，任一项失败就返回空结果。[CLI](../cmd/repopilot/main.go) 只将 `repo.Revision` 加入报告，不把清单交给模型。

`index_include` 省略时复制 `allow`，显式 `[]` 保持空数组，`null` 报错。直接解码到切片时，省略与 `null` 都会得到 nil。用 `jsontext.Value` 保留原始字段即可区分这两种输入，代价是显式配置要再解码一次。[测试](../internal/source/github/lock_test.go)还会修改继承后的切片，确认读取权限没有跟着改变。

三个参考仓库中未找到同款锁清单。Eino `2a53e467` 的 [List](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/adk/middlewares/skill/filesystem_backend.go#L66-L78) 从完整对象提取元数据，`Get` 再按名称返回完整对象。这里借鉴按用途选择返回字段。WeKnora `3d8a8142` 的 [parseGitHubURL](https://github.com/Tencent/WeKnora/blob/3d8a814284a4622f48c9353df37044d3c8265142/internal/application/service/tenant_skill_source.go#L401-L435) 支持从链接解析版本与子目录，默认使用 HEAD。RepoPilot 的版本只取清单 SHA，拒绝额外路径。eino-ext `03db0f5c` 的 [safeResolvePath](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/components/tool/commandline/sandbox/sandbox.go#L436-L451) 在拼接工作目录前检查路径。清单中的路径遵循 Git 的斜杠语义，使用 `fs.ValidPath` 检查原始路径段，保留目录末尾的斜杠。

<a name="d01-principles"></a>

### 设计思想与原则

<a name="d01-p01"></a>

#### D01-P01 · 一个好的架构，应该让未来的重构成本足够低。

讨论多厂商接入时，真正需要估算的是换一次协议会迫使多少调用方一起改。若模型循环直接保存 SDK 消息，以后更换 SDK 就可能连历史回填一起改。RepoPilot 让调用方使用 `core.Model` 和 `core.Message`，由适配器承担双向转换。今天多维护一份映射，换取将来局部修改的可能。

**怎样检验**　接入第二种协议时，记录实际改动的包，并用同一组文本和工具调用样例验证原有行为。如果差异仅在传输格式，预期只需改适配器和装配代码。若业务本身需要新的消息语义，核心契约也应重新评估。[双实例测试](../internal/model/client_test.go) 只证明配置隔离，尚未测量跨协议重构成本。见[多厂商取舍](#d01-provider-design)。

<a name="d01-p02"></a>

#### D01-P02 · 用真实差异决定抽象时机

过早抽象容易让我们按照假设设计接口，后续遇到真实协议差异时还需要重新调整。一个判断方法是先给出当前接口表达不了的输入，再估算推迟修改会影响多少调用方。

单名选项会把两个允许的工具缩成一个，改变模型可选范围，因此立即改为候选名单，[多候选测试](../internal/model/tool_test.go) 已验证请求保留两项。多厂商目前只有两组配置，尚无两个组件重复实现同一段协议逻辑。暂缓共享客户端意味着首次出现例外时可能要迁移代码。等专属参数各异、消息转换却重复时，再对照请求样例提取共性。见 [ADR-006](DECISIONS.md#adr-006) 与[暂缓理由](#d01-provider-design)。

<a name="d01-p03"></a>

#### D01-P03 · 把变化周期不同的状态分开

地址、模型和凭据随实例确定，工具与策略每次请求都可能改变。把策略写进共享客户端会让并发调用互相覆盖。构造时显式传入配置，每次生成单独解析并复制选项切片，多付出一些分配成本。[配置隔离](../internal/model/client_test.go)和[并发复用](../internal/core/model_test.go)测试通过。嵌套 Schema 仍只读共享，不能据此推断并发修改也安全。

<a name="d01-p04"></a>

#### D01-P04 · 用类型保留业务含义，在协议边界验证真实数据

工具定义直接使用通用 map 时，拼错字段或把长度写成字符串也能编译。核心层用类型描述参数，适配层再转换成 SDK 所需格式。类型检查仍挡不住整数设置字符串长度、SDK 改写数值或模型返回非法实参。[参数测试](../internal/core/tool_test.go) 验证简写会拒绝错配的约束，[编码测试](../internal/model/tool_test.go) 核对最终 JSON 的数字类型。D02 执行前仍要校验实际参数。

<a name="d01-p05"></a>

#### D01-P05 · 业务会区别对待的状态，数据结构就要能区分

模型没有上报用量与明确上报零消耗，对统计的含义不同。用 `Usage == nil` 表示未知，用非空指针保留三个零，[响应测试](../internal/model/response_test.go) 已验证两者可区分。反过来，字符串的最小长度省略或设为零都不限制长度，普通整数就够用。只有出现新的业务含义时才值得增加可选状态。见 [ADR-004](DECISIONS.md#adr-004)。

<a name="d01-p06"></a>

#### D01-P06 · 区分一次操作的身份与操作内容

同一轮两次调用 `list_tree`，名称甚至参数都可以相同。函数名说明做什么，调用 ID 才能说明结果属于哪一次。助手消息保存调用列表，每条工具结果只引用一个 ID。[同名调用测试](../internal/core/message_test.go) 验证按 ID 能读回各自的路径。D03 还需在循环中验证重复 ID 和跨消息配对。

<a name="d01-p07"></a>

#### D01-P07 · 在能区分正确实现与错误实现的位置做断言

只有一个工具时，点名对象和 `"required"` 都可能得到 `list_tree`。仅检查回复无法识别发错策略。让本地服务核对最终请求体，客户端再检查响应。临时去掉点名参数且保持模拟回复不变时，[测试确实失败](#d01-fixes)。开发者[实测](#d01-live-probes)确认服务接受点名请求并返回匹配调用。单工具场景仍无法判断服务在多个候选中能否严格按名选择。

<a name="d01-p08"></a>

#### D01-P08 · 按后果决定能否接受部分结果

用量缺失不妨碍读取正文，可以保留回复并标记用量未知。第二个工具调用的参数截断时，若只交出第一个调用，上层可能执行一组不完整的动作。即使都是只读操作，漏查一个目录也会改变结论。适配器因此在执行前[拒绝整批并保留错误下标](#d01-batch)。[响应测试](../internal/model/response_test.go) 已覆盖两种情况。后续若允许部分执行，需要先定义如何逐项报告失败、恢复及安全重试。

<a name="d01-p09"></a>

#### D01-P09 · 让掌握总预算的一层决定重试

SDK 默认重试可能让一次生成产生三次 HTTP 尝试，上层若只按一次扣减就会低估成本。D01 关闭自动重试并传播取消，[本地服务测试](../internal/model/generate_test.go) 验证 429 只请求一次。代价是短暂限流也会直接失败。上层共享预算尚未实现，未来增加重试时要同时验证实际尝试次数、剩余时间与取消。

<a name="d01-p10"></a>

#### D01-P10 · 在知道输入来源的地方提示用户，在所有调用方共用的边界保证有效性

环境变量缺失时，只有 CLI 知道该提示哪个变量名。基地址不合法时，任何创建模型的入口都应拒绝它。分开这两项检查，既能一次列出所有缺项，又让模型构造函数独立保护直调路径。代价是两处都要识别空值，[入口测试](../cmd/repopilot/main_test.go)与[构造测试](../internal/model/client_test.go)分别验证了提示和拒绝行为。只有在接入其他配置来源时才需要增加新的映射。

<a name="d01-p11"></a>

#### D01-P11 · 保留协议事实，让使用结果的一层判断是否达标

同一条带正文的 `length` 回复可以给用户展示部分内容，却不能证明模型完整答复。把结束原因随消息向上传递，让 doctor 按探测目标决定是否接受。代价是调用方需要明确自己的验收条件。[适配器测试](../internal/model/response_test.go)保留截断文本，[CLI 测试](../cmd/repopilot/doctor_test.go)拒绝将其记为通过。协议本身矛盾或调用不完整时仍应在适配器拦截。见[文本探测取舍](#d01-doctor-text)。

同样，读取[仓库清单](#d01-lock)只能证明声明自洽。即使两个 SHA 格式都正确，仍需要 GitHub 的提交记录确认它们存在。报告把 `tool_execution` 列入未启用能力，防止把调用请求误解为已执行的操作。

判断规则归属时，固定响应，只改变调用目的。若结论随目的变化，验收条件应由知道目的的调用方持有。例如 `stop` 和完整正文能通过[文本探测](#d01-probe-boundary)，却无法证明服务返回了指定调用。若响应自身矛盾，如 `finish_reason=tool_calls` 却没有调用，适配器即可拒绝。分别保留[两次探测](#d01-doctor-tool)的模型 ID，避免把不同响应的证据归给同一个模型。

判断工具调用时，依次检查响应格式、本轮工具选择约束和任务目标。每一步需要不同的证据。函数名能解码，仍可能不在本轮候选中。即使选中了允许的函数，也要看结果能否回答用户的问题。见[双工具示例](#d01-required)。

<a name="d01-p12"></a>

#### D01-P12 · 在问题发生时留证，等完整行为可验证时再组织讲解

例如单测能证明参数转换正确，不能证明 CLI 发出了指定请求。开发时及时保存两处证据，写章时再按一次请求串起它们，区分实际接入、模拟和真实结果。[本次约定](#d01-report)只控制正式成文的时间，独立指定的文章和插图仍可单做。

**公开讲解 · 已采用**　[博客专题](#d01-blog)沿用 Markdown 的事实和版本，把源码分支改写为读者可以预测的情况。例如同样是第二项有误，参数截断时适配器拒绝整批，工具错名时由自检程序拒绝。拿掉源码后仍能分清两个停止点，才保留了原来的设计理由。页面交互已验证，读者能否独立判断仍待反馈。

<a name="d01-p13"></a>

#### D01-P13 · 用同一个例子把技术判断讲回读者关心的结果

单说“按名探测通过”，初学者容易以为目录已经查过了。先让读者找图中的返回箭头，再讲 [probeNamedTool](../cmd/repopilot/doctor.go) 检查了哪些字段，最后回到原问题。模型发来了查目录的请求，程序还没拿到文件清单。通俗总结要保留这个区别。能否学会还需读者换一个例子独立判断。见[图文示例](../.agents/skills/stage-review/references/teaching.md)和[真实联调的验收边界](#d01-live-probes)。

**图文 Skill 的应用 · 已采用**　写作与验收都要追同一个值。两个片段分别成立，合起来仍可能让人误解。例如正文的第二项是 `call_008`，练习却直接从 `"007"` 开始。先交代换了一组输入，固定合法参数和测试入口。要验证前导零，检查字符串 `"007"` 是否原样往返。要检验类型，比较字符串 `"7"` 和数字 `7`。对照[审稿方法](../.agents/skills/stage-review/references/review.md)和[专项核对](#d01-skill-checks)。读者能否独立完成练习仍需另验。

**博客试读 · 已采用**　同一个词可能指不同方向的动作。程序第二次向模型提问，模型在这一条回复里又能提出两项查询。只写“第二次请求”容易让人把这两种计数混在一起。先点明谁发给谁，再追第二项的编号。看[图文样例](../.agents/skills/blog-series/assets/example-body.html)时，可以分别遮住图或正文，检查还能否指出失败后谁拿到了什么。

<a name="d01-changes"></a>

### 实现与变更

下表按提交回看每次变更解决的问题。对风险和改造成本的分析依据现有代码补写。测试结果来自当时记录或后续回归，协作规则的效果需要后续实践检验。

| 提交与入口 | 当时的场景与问题 | 采取的做法、结果与影响 |
| --- | --- | --- |
| `00b550c`、`3803254` · [协作指南](../AGENTS.md) | D01 要边实现边讨论。一次给出全部协议练习，开发者难以在某一步停下来核对理解 | 从干净分支复查工程和配置。确认无 Go 包、缺模型配置，先按知识点推进离线练习，保留独立讲解环节 |
| `1153cef` · [message.go](../internal/core/message.go) | 一次回复可多次请求同名函数，按函数名回填会混淆调用 | 定义角色常量、`ToolCalls` 和单条结果的 `ToolCallID`。两个 `list_tree` 调用按 ID 回读出不同路径，实参未被重复编码 |
| `496ec08` · [原文与本地路径](../README.md) | 只保留飞书链接时，Git 无法显示某次实现依据的文档变化 | 固定两份 Markdown 路径并纳入 Git，技术方案双向核对，手册只从飞书同步。无下载权限的白板保留原链接 |
| `ce18446` · [repos.lock](../repos.lock) | 本地 WeKnora HEAD 与原锁定版本不同，按旧版引用代码会与开发者看到的版本错位 | 将 `291ca9f5` 更新为 `3d8a8142`，核对公开提交和 D02 要读的两个文件。两文件内容未变，权限范围未扩大 |
| `ce18446` · [message.go](../internal/core/message.go) | 一条助手消息还需记录实际模型和结束原因，缺失用量不能算零 | 新增 `ResponseMeta` 与可选的 `TokenUsage`。本地序列化回读可区分未上报和显式零值 |
| `ce18446` · [tool.go](../internal/core/tool.go) | 常用参数希望简写，组合约束又超出简写能力 | 锁定 `github.com/eino-contrib/jsonschema v1.0.3`，两种入口生成相同的 `list_tree` 定义。模型实参仍需另验 |
| `ce18446` · [model.go](../internal/core/model.go) | 文本请求和强制调用共用客户端，单名选项丢失其余候选 | 用函数式选项逐次解析策略和名单，校验最终组合。多候选、切换和并发复用测试通过 |
| `9e173a1` · [依赖](../go.mod) · [校验和](../go.sum) | `"required"` 只要求调用工具，无法明确点名 `list_tree` | 引入 `github.com/openai/openai-go/v3 v3.111.0`，`namedToolChoice` 仅为显式指定一个名称的强制请求生成函数对象，编码测试核对名称 |
| `6823fee` · [tool_choice.go](../internal/model/tool_choice.go) | 无工具、禁止调用和强制多候选的请求含义不同 | `toToolChoice` 在无工具时省略字段，其余情况复用点名分支或用 `OfAuto` 编码 `auto`、`required`、`none`。测试确认冲突分支编码失败 |
| `e7a5005` · [协作指南](../AGENTS.md) | D01 跨会话推进，设计讨论与验证结果分散，开发者希望说“继续”即可推进一小步 | 按开发日归档设计问答与验证证据，默认由 AI 实现、验证并讲解当前小步，开发者可随时接手 |
| `bb8e1d9` · [tool.go](../internal/model/tool.go) | 工具声明经过 SDK 编码后，数值约束可能变成字符串 | 转换时保留每个顶层值的原始 JSON。最终请求中的 `9007199254740993` 仍是精确数字 |
| `8d62dc4` · [tool.go](../internal/model/tool.go) | 只允许部分工具时，先转换全部声明可能被未入选工具的错误 Schema 阻断 | `toTools` 按声明顺序先过滤，`toTool` 再按需设置描述与参数。未入选的错误定义被跳过，入选项失败则整批返回带工具名的错误 |
| `5bb859b` · [协作指南](../AGENTS.md) | 参考仓库拆分了通用契约与适配实现，只看核心接口容易漏掉真正的协议转换 | 约定先核对本地版本与函数，再说明借鉴点和差异。eino-ext 只作开发参考，产品权限不变 |
| `a7e3346` · [message.go](../internal/model/message.go) | 助手可能同时发出正文和调用，只发正文会丢掉关联 ID | 文本、调用、结果分别走 `toTextMessage`、`toToolCallMessage` 和 `toToolResultMessage`。编码测试确认正文可选、同名调用顺序和结果 ID 保留，拒绝非法字段组合 |
| `15bafa2` · [message.go](../internal/model/message.go) | 历史中间一条无效时，跳过它可能留下孤立的工具结果 | `toMessages` 按序转换。六条混合历史保持原顺序，失败时丢弃整批并报告消息和调用位置，便于定位且无需输出正文 |
| `de48fca` · [协作指南](../AGENTS.md) | 排查缺失候选时，单看 `Index == 0` 无法知道为何不能改选第一条 | 约定在关键判断旁说明依据和失败后果。[响应代码](../internal/model/response.go) 已注明单条回复为何选零号及缺失时如何处理 |
| `aee769b` · [response.go](../internal/model/response.go) | 候选可能乱序，有正文也可能是调用前说明或截断文本 | 将 `fromTextResponse` 扩展为 `fromResponse`，查找显式零号候选并由 `validateChoice` 核对结束原因。保留实际模型、正文、调用与可选用量，拒绝冲突的调用列表 |
| `aee769b` · [response.go](../internal/model/response.go) | 外层 HTTP 200 仍可能包含缺 ID 或内层参数截断的调用，部分返回会让上层误执行 | `fromToolCalls` 按序核对函数类型、ID、名称与参数。第二项无效时整条消息返回零值，错误链保留调用下标与类别 |
| `386366e` · [request.go](../internal/model/request.go) | 分别计算 `tools` 与 `tool_choice` 容易让点名对象和候选集合不一致 | `buildRequest` 校验模型 ID，使用同一份已解析选项组装完整请求。多工具筛选后与只声明并点名一个工具的请求等价，组装失败返回零值 |
| `38972f1` · [协作指南](../AGENTS.md) | 仅有参考路径，开发者仍需自行还原代码调用链 | 约定先用实例解释参考实现的分工、收益和代价，再说明 RepoPilot 的选择。保留固定版本和函数入口供核对 |
| `95c2012` · [generate.go](../internal/model/generate.go) · [当前能力](../README.md) | 离线编码无法覆盖 HTTP 状态、取消和 SDK 自动重试 | `chatModel.Generate` 串起组装、发送、响应校验，关闭自动重试并限制时长。本地服务验证实际模型 ID、429 只请求一次和在途取消，当时由测试装配客户端 |
| `a463fbf` · [generate_test.go](../internal/model/generate_test.go) · [request_test.go](../internal/model/request_test.go) | 模拟服务可对错误策略返回同一调用，仅核对响应会漏检 | 组装和 HTTP 测试共用 `list_tree` 请求预期。请求退化能定位到字段，缺调用 ID 或参数截断会被拒绝，未执行工具 |
| `f4aec69` · [client.go](../internal/model/client.go) · [generate.go](../internal/model/generate.go) · [README](../README.md) | 直接装配测试客户端无法验证两个实例的地址与凭据是否隔离，重定向还可能转发请求 | 加入 `ChatConfig`、`NewChatModel` 和 `ErrInvalidChatConfig`。两组模拟服务并发隔离、非法配置脱敏和同主机 307 拦截通过。该提交尚未接入 CLI 或真实模型 |
| `5a97434` · [协作指南](../AGENTS.md) · [工程决策](DECISIONS.md) | 旧记录常把原因、改动和验证分散在不同章节，读者无法从单条记录判断为何当时做或暂缓 | 补查 D00、D01 和 8 条 ADR，将关键原因、结果与边界放回原条目。今后记录暂缓项时写明提前做的代价、延后风险和重评条件 |
| `5a97434` · [协作指南](../AGENTS.md) | 设计思想分散在具体问答和复盘中，按提交汇总容易漏掉只讨论过的原则 | 在 [D00](#d00-principles)、[D01](#d01-principles) 按天提炼原则并编号。统一报告可按主题合并，再按编号回查应用场景、反例与未测边界 |
| `427e50c` · [config.go](../cmd/repopilot/config.go) · [main.go](../cmd/repopilot/main.go) · [README](../README.md) | 构造函数只接收具名配置，无法指出缺了哪些环境变量。此前只有 Makefile 检查变量是否非空 | CLI 汇总缺项并调用 `NewChatModel` 校验完整配置。缺项只报变量名，非法格式返回脱敏错误。配置检查阶段只构造客户端，随后再接入文本探测 |
| `ae0674a` · [doctor.go](../cmd/repopilot/doctor.go) · [测试](../cmd/repopilot/doctor_test.go) | 构造客户端无法证明能收到完整文本，直接打印回复还会暴露对话 | 通过 `core.Model.Generate` 发出无工具请求。检查正文、调用、结束原因和实际模型 ID，仅编码报告字段。模拟服务下文本通过仍标记部分完成，按名调用尚未接入 |
| `adde540` · [probeNamedTool](../cmd/repopilot/doctor.go) · [命令入口](../cmd/repopilot/main.go) · [测试](../cmd/repopilot/doctor_test.go) | 真实文本成功仍无法判断服务能否按名调用。旧模拟服务只会回复问候 | 第二次独立请求显式点名 `list_tree`。检查每个调用，失败只报告阶段和脱敏原因。两项通过时分别报告实际模型 ID，保留 `partial` 直到接入清单。两组本地配置均已验证 |
| `192b08d` · [lock.go](../internal/source/github/lock.go) · [main.go](../cmd/repopilot/main.go) · [Makefile](../Makefile) | 按名调用成功后仍返回部分完成，尚未检查仓库版本与授权 | 配置校验后、模型调用前加载清单。两种仓库写法按同一名称核对。检查全部通过后输出两份版本、两次模型 ID 和未启用能力并退出 0 |
| `dcde188` · [学习报告](#d01-report) · [协作指南](../AGENTS.md) | 同一 Dxx 可跨多次会话，逐步出文会重复修改章节和配图 | 新增三个中文 Skill 和日章、小节、系统复盘模板。在 Dxx 完成并写完日终复盘后才归档，产品 FR01 验收条件不变 |

<details>
<summary>版本核对与文档同步证据</summary>

- D01 开工需要先确认锁定版本与验收依据。用 lark-cli 核对方案修订 144 的开篇、第 01–03、04（D01）、11 章及手册修订 29 的第 02 章。当时方案第 02 章清单与本地 `repos.lock` 逐字节一致。
- 开发者希望直接阅读本地 WeKnora，原锁定版本与本地 HEAD 不同。将 `291ca9f5` 更新为 [`3d8a8142`](https://github.com/Tencent/WeKnora/commit/3d8a814284a4622f48c9353df37044d3c8265142)。GitHub 提交页与本地 SHA 一致，公开 README 的 Git blob ID 也一致。D02 参考的 `registry.go` 和 `param_validate.go` 两版无差异。Eino 版本、读取和索引范围不变。
- WeKnora 更新和消息结构拆分后，方案中的旧 SHA 与扁平 `Call` 已无法对照实现。[修订 145](https://my.feishu.cn/wiki/JHgRwiXceiCvmRkUUA9c4pmBn9c#doxcnwTZsdguxrgQ6wD7GmJVp6b) 同步锁清单、命令、引用及第 03 章消息类型，回读 38 个更新块的文字和链接。同步 AGENTS.md、README 和接手 Skill，后续接手可从本地文件核对原文。
- 工具参数新增完整 Schema 入口后，修订 147 更新工具声明，回读 5 个变更块。请求选项支持多候选和禁止模式后，修订 150 更新模型接口，回读 3 个变更块。两次均同步本地方案第 02–04 章，避免示例继续沿用旧类型。
- 为确认 Markdown 下载后仍然可以导航和查看示例，用 `lark-cli docs +fetch --scope full --doc-format markdown` 复取两份文档，核对 106 个标题、24 个代码块、52 张表格和 36 处文内跳转。手册第 1.4 节白板缺少下载权限，保留飞书直达链接。手册只从飞书同步。

</details>

<a name="d01-tests"></a>

### 验收证据

| 状态 | 命令或入口 | 结果与边界 |
| --- | --- | --- |
| 通过 | `make verify` · `go mod verify` · `go vet ./internal/...` | 开工时无 Go 包，测试跳过。现已执行 core 和 model 两个包的离线测试 |
| 通过 | `go test -count=1 -cover ./internal/core` · `go test -race -count=1 ./internal/core` | [消息](../internal/core/message_test.go)、[选项](../internal/core/model_test.go)及[参数](../internal/core/tool_test.go)测试通过，含并发切片隔离、名单替换、空白及重复名称、未声明工具、嵌套与循环、顶层类型冲突、组合约束和扩展字段 |
| 通过 | `GOPROXY=off go test -count=1 -cover -v ./internal/model` | [请求序列化测试](../internal/model/tool_choice_test.go)含 6 个按名分支用例和 8 个策略映射用例。已验证多分支冲突报错。工具选择阶段该包语句覆盖率 100%，未创建客户端 |
| 通过 | `GOPROXY=off go test -count=1 -cover ./internal/...` | [参数转换测试](../internal/model/tool_test.go)覆盖两种 list_tree 写法、无参与显式空对象、嵌套数组、扩展字段、大整数及错误链。加入转换后 model 语句覆盖率 96.3% |
| 通过 | `go test -count=1 -run '^TestToTool' ./internal/model` | [单工具声明测试](../internal/model/tool_test.go)核对完整 list_tree、无描述无参数时的字段省略和非法 Schema 的错误链 |
| 通过 | `GOPROXY=off go test -count=1 -v ./internal/model -run '^TestToTools'` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [批量转换测试](../internal/model/tool_test.go)含 6 个请求字段组合和 2 个非法 Schema 用例。未入选时跳过，入选时整批返回错误。core 语句覆盖率 100%，model 97.9% |
| 通过 | `GOPROXY=off go test -count=1 -run '^TestToTextMessage' -v ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [文本消息测试](../internal/model/message_test.go)的 3 个角色与 5 个拒绝用例通过。核对完整消息字段、正文空白和引号。core 语句覆盖率 100%，model 98.2% |
| 通过 | `GOPROXY=off go test -count=1 -run '^TestToToolCallMessage' -v ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [工具调用消息测试](../internal/model/message_test.go)含 2 个编码用例和 9 个拒绝用例。覆盖可选正文、同名调用、引号、大整数、重复编码和错误脱敏。core 语句覆盖率 100%，model 98.6% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestToTool(Call\|Result)Message' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [调用和结果转换](../internal/model/message_test.go)共 18 个用例。新增 7 个用例覆盖 JSON 正文、数字形式 ID、显式空正文和 4 种错误。core 语句覆盖率 100%，model 98.7% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestToMessages' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [列表测试](../internal/model/message_test.go)核对混合历史的完整请求字段、空历史和三类中途失败。错误保留消息及调用下标，未泄露正文或参数。core 语句覆盖率 100%，model 98.9% |
| 通过 | `GOPROXY=off go test -count=1 -run '^TestFromResponse' -v ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [统一响应测试](../internal/model/response_test.go)覆盖乱序候选、6 种用量情况、4 种调用正文形式、结束原因冲突和第二项失败。core 语句覆盖率 100%，model 99.4% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestFromToolCalls' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [工具调用列表测试](../internal/model/response_test.go)覆盖同名调用往返、空列表和 13 个失败用例，含参数截断、错误类型及错误脱敏。core 语句覆盖率 100%，model 99.3% |
| 通过 | `GOPROXY=off go test -count=1 -v -run '^TestBuildRequest' ./internal/model` · `GOPROXY=off go test -count=1 -cover ./internal/...` | [完整请求测试](../internal/model/request_test.go)核对普通文本、按名强制和多工具筛选。空白模型 ID、强制调用但未声明工具、空历史、非法 Schema 均返回请求零值和可识别的错误。core 语句覆盖率 100%，model 99.4% |
| 通过 · 本地模拟 | `GOPROXY=off go test -count=1 -run '^TestGenerate' -v ./internal/model` · `GOPROXY=off go test -race -count=3 -run '^TestGenerate' ./internal/model` | [HTTP 测试](../internal/model/generate_test.go)验证 POST 路径、完整文本请求、响应元数据、无效选项和已过期上下文不发请求、429 只请求一次、错误脱敏、200 缺少候选、在途取消。竞态检查通过。全包离线复测 `go test -count=1 -cover ./internal/...`，core 语句覆盖率 100%，model 99.5% |
| 通过 · 本地模拟 | `GOPROXY=off go test -count=1 -run '^TestGenerateNamedTool$' -v ./internal/model` | [按名调用测试](../internal/model/generate_test.go)验证完整请求与助手消息。HTTP 200 但缺少调用 ID 或内层 JSON 截断时返回消息零值和 `errInvalidResponse`。`TestGenerate` 系列竞态检查通过，全包复测 core 100%，model 99.5% |
| 预期失败 | `make doctor` | 离线检查发现缺少 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY`，仅列缺失变量名并非零退出。未发起模型请求 |
| 通过 · 本地模拟 | `GOPROXY=off go test -count=1 -v -run '^TestNewChatModel' ./internal/model` · `GOPROXY=off go test -race -count=3 -run '^Test(NewChatModel\|Generate)' ./internal/model` | [客户端测试](../internal/model/client_test.go)覆盖双实例并发、不同路径前缀、环境默认值隔离、12 个无效配置和同主机 307。各服务仅收到一次请求，返回的模型 ID 与预期一致。全包覆盖率复测 core 100%，model 99.5% |
| 通过 · 记录复核 | 对照 `git log --oneline`、历史差异和本地测试，检查相对链接、锚点、表格与引用行号 | 开发记录涵盖截至 `a463fbf` 的 25 个提交，ADR-001 至 ADR-008 均保留。核对三个参考仓库的提交与引用行范围。只核对历史材料，未重演 D00 的 DNS、远端查询或临时故障 |
| 通过 · 原则索引 | 从文首按开发日提取原则，与全文编号逐条比对，检查编号唯一、锚点和证据链接 | 本次补录的 D00 三条、D01 九条均可从索引定位，保留了原有设计问答和决策。检查只覆盖已写入的条目，报告汇总前仍需对照原始记录查漏 |
| 通过 · 当前工作区 | `GOPROXY=off make verify` · `GOPROXY=off go test -count=1 -cover ./internal/...` · `GOPROXY=off go test -race -count=1 ./internal/...` | 配合记录复核重跑两个包，core 语句覆盖率 100%，model 99.5%。竞态检查、`go vet ./internal/...`、`go mod verify` 和 Git 差异检查通过。模型请求只访问本地模拟服务 |
| 通过 · 接入探测前的配置检查 | `GOPROXY=off go test -count=1 -cover -v ./cmd/repopilot` · `go build -o <临时路径>/repopilot ./cmd/repopilot` 后运行 `doctor` | [配置映射](../cmd/repopilot/config_test.go) 与 [命令测试](../cmd/repopilot/main_test.go) 通过。二进制在隔离环境中分别测试未设置、纯空白、非法地址和完整虚拟配置，退出码依次为 2、2、2、4。标准输出为空，标准错误只含预期提示。清空三项后执行 `go run ./cmd/repopilot doctor` 显示 `exit status 2`，Go 命令自身退出 1 |
| 通过 · 接入探测前的 CLI 回归 | `GOPROXY=off make verify` · `go build ./...` · `go test -count=1 -cover ./...` · `go test -race -count=1 ./...` · `go vet ./...` | CLI 语句覆盖率 95.7%，core 100%，model 99.5%。本地服务验证构造成功也没有发出 HTTP 请求，尚未验证模型能力 |
| 通过 · 文本探测（本地模拟） | `GOPROXY=off go test -count=1 -run '^TestDoctor' -v ./cmd/repopilot` · `go test -count=1 -cover ./...` · `go test -race -count=1 ./...` · `go vet ./...` · `go build ./...` | 完整请求、实际模型 ID、缺失用量、截断、过滤、未知原因、空白正文、缺模型 ID、意外工具调用、HTTP 400、取消与报告写入失败均已覆盖。CLI 语句覆盖率 92.3%，core 100%，model 99.5% |
| 通过 · 文本阶段二进制复测（本地模拟） | 构建临时二进制，在隔离环境运行 `doctor`，本地 HTTP 服务核对路径、认证和请求体 | 缺配置退出 2 且无请求。两组不同路径、模型和测试凭据分别得到匹配的实际 ID，文本通过退出 4。HTTP 400 和截断退出 3，在途 SIGINT 退出 4。失败或中断未输出成功报告，未回显测试凭据或正文。当时只验证文本 |
| 通过 · 真实模型（开发者实测） | `go run ./cmd/repopilot doctor` | 开发者提供的终端结果为 `model_id=MiniMax-M3.1-Flash`、`text_available=true`。按 [probeText](../cmd/repopilot/doctor.go) 的成功条件，收到非空助手正文、无工具调用且 `finish_reason=stop`。AI 未重复发起真实请求 |
| 通过 · 按名探测（本地模拟） | `GOPROXY=off go test -count=1 -run 'TestDoctor\|TestProbe' ./cmd/repopilot` · `make verify` · `go test -count=1 -cover ./...` · `go test -race -count=1 ./...` · `go vet ./...` · `go build ./...` | 文本失败只收到一次请求。第二次请求仅含查询目录的用户消息、模型别名、工具声明和点名对象。只回文本、调用错名、第二项错名、缺 ID、参数截断、HTTP 400 均退出 3，不输出成功报告。CLI 语句覆盖率 94.9%，core 100%，model 99.5% |
| 通过 · 两组配置与失败路径（本地模拟） | 临时二进制运行 `doctor`，切换两组本地 HTTP 配置，另测错误函数名和第二次请求中断 | 四次运行共收到 8 次本机请求。两组配置均通过两项探测并退出 4。错误函数名退出 3，中断退出 4。请求与脱敏检查通过。将按名策略临时改成 `"required"`，模拟回复不变，CLI 测试仍能检出第二次请求错误 |
| 通过 · 真实文本与按名调用（开发者实测） | `go run ./cmd/repopilot doctor` | `text_available` 和 `named_tool_available` 均为 `true`，`model_id` 和 `tool_model_id` 均为 `MiniMax-M3.1-Flash`。当时仓库清单待接入，整体退出 `4` |
| 通过 · 清单与 CLI 离线回归 | `GOPROXY=off make verify` · `go test -count=1 -cover ./...` · `go test -race -count=1 ./...` · `go vet ./...` · `go build ./...` | [清单测试](../internal/source/github/lock_test.go)覆盖重复键、额外 JSON、仓库名、SHA、范围继承、空数组和越权。语句覆盖率 source/github 100%，CLI 95.5%，core 100%，model 99.5%。单独检查 Makefile 的仓库名表达式接受 GitHub HTTPS 地址，拒绝其他主机和重复仓库 |
| 通过 · 项目清单与本地模拟模型 | `go run ./cmd/repopilot doctor`，模型地址指向本机 HTTP 服务 | 退出 0，`status=ok`，两项能力为 true，工具执行未启用。报告中的两个 SHA 与本地 Eino 和 WeKnora 的 HEAD 一致。两次请求都未包含仓库名和 SHA。临时二进制另测四种错误清单，均退出 2、标准输出为空、未请求模型 |
| 通过 · 接入清单后的真实联调（AI 复测） | `192b08d` · `go run ./cmd/repopilot doctor` | `status=ok`，退出 0。两份仓库名和完整 SHA 与清单逐项一致，两次模型 ID 均为 `MiniMax-M3.1-Flash`，`text_available` 和 `named_tool_available` 均为 true，`disabled_capabilities` 仅含 `tool_execution` |
| 通过 · 收尾离线复测 | `GOPROXY=off make verify` · `GOPROXY=off go test -count=1 -run '^Test(FromResponseInvalidSecondCall\|FromToolCallsInvalid\|FromResponseConflictingFinishReason\|GenerateNamedTool)$' ./internal/model` | 第二项参数截断时，转换结果为消息零值，错误指向 `tool_calls[1]`。另验 13 种非法调用、结束原因冲突和本地 HTTP 请求往返。未重复请求真实服务 |

<a name="d01-live-probes"></a>

**两次真实联调的区别**　开发者在 `adde540` 实测两项模型探测通过，因清单尚未接入，整体仍为 `partial`，退出 4。AI 在 `192b08d` 复测时，当前终端未继承 Chat 变量，首次 `make doctor` 离线检查提示缺项。在隔离进程中加载本机配置，仅将三项 Chat 配置传给命令，离线检查通过后运行了一次完整 doctor。两份仓库版本与 [repos.lock](../repos.lock) 匹配，三项检查全部通过，退出 0。CLI 本身仍只读环境变量。

**验收边界**　按 [probeNamedTool](../cmd/repopilot/doctor.go) 的成功条件，第二次回复以 `tool_calls` 结束，至少包含一次调用，每项函数名均为 `list_tree`、ID 非空、参数能解码成 JSON 对象。报告未展示实参，无法据此确认 `path` 的值。程序没有执行工具或访问 GitHub，清单检查仅验证本地声明。

**学习报告专项验证**　三项 `quick_validate.py`、`GOPROXY=off make verify` 和 `GOPROXY=off go test -count=1 ./...` 通过。隔离样例中，已完成日生成全书、篇、章目录及小节和独立复盘，两个原则均可追到正文，未完成日未建目录。已明确同一请求按日分别判断。样例使用表格，当时未实测生图和真实里程碑归档，D01 尚未收尾。

**初学者图文规则 · 起点 `adde540`**　开发者希望先了解要讲什么，再开始写和画。三个入口与模板已共用[写作约定](../.agents/skills/stage-review/references/teaching.md)。复核了整章、独立文章和单图的说明顺序，以及版本有歧义时等答复的规则。三项 Skill 校验、相对链接、`GOPROXY=off make verify` 和示例相关的 `TestProbeNamedToolReply`、`TestDoctorTextAndNamedTool`、`TestDoctorNamedToolFailures` 本地测试通过。当时未在新会话实际出图或验证读者理解。

**D01 正式归档 · 代码快照 `192b08d`**　[六节学习材料](architecture/v0.1/D01/README.md)和[独立复盘](architecture/v0.1/D01/review.md)已串起目录查询，核对 13 条原则、ADR-004 至 ADR-009、源码定位及导航。两张图均保留 SVG 和 PNG，已检查原尺寸和 760 像素宽的可读性。以临时 `go test -overlay` 让本地 HTTP 服务返回文中的双调用样例。两项均完整、第二项为 `{}` 时各退出 0，第二项截断与错名时各退出 3，错误分别指向参数格式和指定函数。样例测试未写入产品代码。四个包的非缓存测试、竞态检查、`go vet ./...`、`go build ./...` 与 `go mod verify` 通过。读者能否独立复现尚未验证。

<a name="d01-skill-checks"></a>

**图文 Skill 专项核对 · 起点 `192b08d`，含既有工作区改动**　D01 收尾工具维护，FR01 验收不变。将 Rememorio `9e94806` 的适用规则译写进 [stage-review](../.agents/skills/stage-review/SKILL.md)、[tech-article](../.agents/skills/tech-article/SKILL.md) 和 [tech-figure](../.agents/skills/tech-figure/SKILL.md)。核对 Wine & Chord `63aa5d8` 的页面源码，查看原文引用的四张图，分别用于[分组、分流、恢复和路线比较](../.agents/skills/tech-figure/references/production.md)。三个入口从 57、37、49 行调整为 35、34、26 行。新增细则按任务选读，未测实际上下文用量。

三个 `quick_validate.py`、入口行数、19 份 Markdown 的引用可达性、源码行号、表格和围栏检查通过。[代码块示例](../.agents/skills/tech-article/references/code.md)的两段外层 JSON 均可解析，第二段参数在内层按预期失败。用 `GOPROXY=off RP_LIVE=0 go test -count=1` 选跑 `TestFromToolCalls`、`TestFromResponseInvalidSecondCall`、`TestGenerateNamedTool`、`TestDoctorNamedToolFailures`、`TestProbeNamedToolReply` 通过，离线 `make verify` 通过。未重发真实请求。

用旧稿走查时，[第五节](architecture/v0.1/D01/05-response.md)从开头的第二项编号切换到文末练习时缺少换例说明。当时的两幅图能解释探测停止点和整批拒绝，按[D01 校准](../.agents/skills/tech-figure/references/d01.md)还缺类型包含、编号往返和错名与截断的不同拒绝位置。该轮只审稿，未改文章或网页。换例和补图见[后续整章修订](#d01-report-revision)。

**第二轮复查 · 同一基线，仅维护三个 Skill 和本记录**　以独立任务试用后，将只审、只拟提纲、局部修订和完整制作分开。入口现为 41、34、26 行。产品验收、报告完整性、单图准确性分别判断。删除审稿规则中直接给出旧稿错处的例子，改用新材料复测。

| 任务 | 观察到的结果 |
| --- | --- |
| 只查归档或审整章 | D01 具备成文条件，D02 缺工具契约，未生成章节。复审 D01 时识别了两幅图之间缺少的拒绝位置。当时的[综合练习](architecture/v0.1/D01/review.md#practice)还未明确截断和错名各自从同一正常输入出发。 |
| 独立审稿与短文 | 新稿中，审稿者区分了把 30 秒写成覆盖上游 2 秒的事实错误和练习悄然换成 5 秒的跳步。只审正确的 429 限流片段时未误报。180 字纯文字复测未加载小节模板或制图规则。 |
| 只审图与试画单图 | 只审时打开两张 PNG，保留准确的局部图。另在仓库外试画 [WithTools 的两次切片复制](../internal/core/model.go#L44)，核对调用方、并发请求和只读共享的参数定义。SVG、PNG 原尺寸和 640 像素宽预览已检查。 |

用临时 `go test -overlay` 复核[列表转换](../internal/model/response_test.go#L217)。原样例保留 `"007"`，传给 [fromResponse](../internal/model/response.go#L19) 则先因缺模型标识失败。补齐标识后，字符串 `"007"` 和 `"7"` 均原样保留，数字 `7` 被拒，内层返回 nil 切片，外层返回消息零值。另用本地 HTTP 服务等待取消，[Generate](../internal/model/generate.go#L24) 在上游 2 秒期限到达后返回超时，服务端观察到取消。临时测试和样图均未写入仓库。

三项 Skill 校验、19 份 Markdown 的本地引用与示例、上述五项专项测试、选项隔离及请求失败与取消的四项竞态测试、离线 `make verify` 均通过。未触发真实模型请求。尚未验证自动选择 Skill、独立生成整章、多图风格一致性或初学者实际掌握程度。

<a name="d01-report-revision"></a>

**D01 图文报告修订 · 写作规则 `5a91591`，产品代码 `192b08d`**　旧稿只画出了两次探测和整批校验，读者需要翻源码才能串起请求的组装、响应的转换与两处拒绝。按新版 stage-review、tech-article 和 tech-figure 原位修订[导读和六节](architecture/v0.1/D01/README.md#sections)，[单页报告](architecture/v0.1/D01/review.md)内嵌七张图。复用两张，新增项目架构、请求组装、消息结构、编号往返和两种拒绝位置，均保留 SVG 与 PNG。小节在相关判断旁给出折叠答案，不在末尾要求读者结合代码验证。

用临时 Go 测试和本地 HTTP 服务复测[双调用对照](architecture/v0.1/D01/review.md#failures)。问候与点名请求各一次。第二项 `call_008` 的正常值为 `list_tree` 与 `{"path":"schema"}`，整次退出 0。各自从正常输入出发，单独截断参数、改名为 `read_file`、换成空对象，依次退出 3、3、0。前两组都没有成功输出，分别止于列表转换与按名检查。[短编号往返](architecture/v0.1/D01/01-messages.md#roundtrip)单独列明缺少模型标识的局部输入，补齐标识后再区分字符串 `"7"` 和数字 `7`。没有把局部转换当作完整请求。

核对了 10 份 Markdown 的导航、锚点、固定版本源码位置、9 个 JSON 示例、13 条原则和 ADR-004 至 ADR-009。七张图均检查原尺寸和正文显示。将导读、六节和独立报告离线渲染，在 760 与 350 像素正文宽度下检查图片加载与折叠答案，窄屏可从报告的图前链接打开原图。

本轮离线 `make verify`、四个包的非缓存测试和竞态测试、`go vet ./...` 均通过。沿用当日真实联调记录，未重发模型请求。读者独立掌握程度未测，博客网页与产品验收不变。

<a name="d01-report-qa"></a>

**D01 思考题与过程图补编 · 起点 `8c46915`**　按 D03 收尾新增的[协作约定](../AGENTS.md)复查 FR01。对照 `00b550c` 开工记录和 `ce18446` 之后的自测，两个第 2 题分别询问同名调用的编号与按名选择的证明，合并时保留两版。[21 个题目入口](architecture/v0.1/D01/questions.md)含开工画图、原自测、学习四问、六节变体、复盘和已有专题练习。[35 个设计追问](architecture/v0.1/D01/details.md)覆盖 33 项设计问答和两项选型备忘。新编号只用于查找。每题列实现依据、利弊和可替代的做法。七幅原图按历史快照核对，在[图解](architecture/v0.1/D01/figures.md)中区分当日入口与现行命令分发。

**同一参数的两个独立入口**　临时 `go test -overlay` 在 RepoPilot 的 `192b08d` 和 `5614c5d` 导出快照分别调用自检与工具，再在 D03 收尾版复验。按 `{`、`{}`、`{"path":".."}`、`{"path":"."}` 的顺序，使用 [本地 HTTP 替身](../cmd/repopilot/doctor_test.go#L80) 让每次自检完成问候再收到一次点名回复，退出码为 3、0、0、0。另用 [目录读取替身](../internal/tools/list_tree_test.go#L29) 直接传相同的四组字节，返回 BAD_ARGS、BAD_ARGS、FORBIDDEN、OK，读取次数 0、0、0、1。两版分别一致。自检没有执行工具，工具实验没有访问 GitHub。图中两次 GET 的依据另见 [D02 回放](#d02-replay)。没有将实验代码加入产品。

**增补后独立复查**　把查重、编号、协议与执行的结论逐项对回源码。修正了“对象必须非空”的歧义，明确两层分别检查 JSON 格式和解码后 map 是否为 nil。307 的 B 客户端题按场景推演，单客户端拒绝重定向才是原测试所验。修复一个空起始行和一个越界行号，并区分历史四种错误清单与 D02 新增的第五种。11 页按 390、1100 像素离线渲染，复核 8 组图、章节导航、题目三点结构、锚点和源码行号。历史 `192b08d` 四包离线测试、现行模型与自检专项竞态测试、核心契约竞态测试和 `make verify` 通过，未请求外部服务，未改博客。

<a name="d01-blog-quality"></a>

**博客 Skill 复查 · 起点 `5a91591`，含既有工作区文件**　D01 写作工具维护，FR01 验收不变。将 [blog-series](../.agents/skills/blog-series/SKILL.md) 分成 37 行入口与写作、配图、网页、审稿四份参考。沿用 Rememorio 的读者用语检查与逐图核验方法，借鉴 Wine & Chord 的长文层次和左侧吸顶目录。保留单文件、离线阅读和原有猫头标志。未改旧网页、学习报告和产品代码。

- [渲染器](../.agents/skills/blog-series/scripts/render.py) 的 `--full-article` 检查折叠区外是否标出全貌、结构、流转、调用和决策，默认模式保留原三项。标记只能查漏。首次试画时第二个失败分支在桌面上掉到了下一行，宽度检查仍通过。固定判断与失败结果各自所在的列后，复查实际位置和窄屏顺序通过。
- 试稿一用四幅图讲自检。独立 AI 试读能追踪 `call_008`，区分参数截断、工具错名和空参数表，仍指出“第二次请求”的歧义，已在样例中改写。另一次独立试写用三幅图讲[两个客户端的隔离](../internal/model/client_test.go#L17)，分清并发模拟和日常自检。两份 HTML 均在仓库外，未发布。尚未让真人初学者独立复述。
- `quick_validate.py`、25 处本地链接、[五项渲染测试](../.agents/skills/blog-series/scripts/test_render.py)和旧文件保护检查通过。两页均在离线 Chrome 的 320、390、640、768、961、980、1360 像素下核对目录、分支位置、字号、明暗、键盘展开与溢出，另验 320 和 1360 像素禁用脚本。相关模型与自检专项 `go test -race -count=1`、`GOPROXY=off RP_LIVE=0 make verify` 通过，未重发真实模型请求。

<a name="d01-blog-revision"></a>

**D01 博客重写 · 报告 `780b8b6`，产品代码 `192b08d`，blog-series `80ab19a`**　旧页把点名和填写规则分开讲，容易误读为先后两次发送。新版[单页博客](blog/repopilot/d01.html)从找 README 开始，用六幅图追踪输入、两次独立提问、第二次提问的三个组成部分、方法调用、同名查询与失败位置。沿用本地模拟的 `call_008`，从同一正常回复分别截断参数、改错名称或传空表。按编号回填另标为以后的动作，真实结果只说明当次自检通过。

用 `--full-article` 生成，保留猫头页眉和七个原章节锚点。预览时发现两栏布局刚启用时放大字号会拆开首图的角色名。调整查询单宽度后复查，图中文字能完整显示。离线 Chrome 在 320 到 1440 像素间检查 13 种宽度、明暗和字号切换，另在 390 与 1440 像素核对目录、锚点、键盘展开与禁用脚本。分支对齐、表格重排与页面宽度检查通过，未观察到外部请求。五项渲染测试和四个 Go 包的离线测试通过。未重新请求模型，未做真人试读。

<a name="d01-blog-tests"></a>

**专题博客 · 起点 `192b08d`**　仅新增博客 Skill 与 [D01 网页](blog/repopilot/d01.html)，同步协作说明和本记录，FR01 状态未变。`quick_validate.py`、`GOPROXY=off RP_LIVE=0 make verify` 及本地模型响应和 doctor 专项测试通过。临时样例验证了图片内嵌、转义、旧页保护和 15 个错误输入。在离线 Chrome 中检查了 320、390、768、980、1360 像素宽度的七个目录锚点、三幅图、键盘展开答案与明暗切换。修正放大字号后阅读位置变化的问题，复测通过。另测关闭脚本后正文、目录和折叠答案可用。未重发真实模型请求，未在个人站点部署验证。

**专题标志**　按开发者要求移除纸飞机，初版的罗盘再改为[暖色猫头](../.agents/skills/blog-series/assets/repopilot.png)。圆节点变成眼睛，四芒星变成鼻子，分支线变成微笑的猫嘴。采用焦糖棕、杏桃粉与巧克力棕。[模板](../.agents/skills/blog-series/assets/page.html)沿用同一图片路径，渲染时内嵌到单文件网页。D01 只有页眉图片变化。浅色、深色、桌面 36 像素与手机 29 像素均已检查。

<details>
<summary>内置图像生成工具使用的提示词，依次为罗盘初稿、猫头造型和暖色定稿</summary>

为 RepoPilot 设计一枚原创的正方形透明底图标。粗钴蓝色罗盘外环里，一条简洁的代码分支连接两个蓝色圆节点，右上分支以一颗橙色四芒星指路。图形居中占满画布，扁平矢量感，轮廓粗而圆润，缩到 29 像素仍清晰。只画一个标志，无文字、无底板、无阴影、无渐变、无箭头、无飞机。

把参考图里的 RepoPilot 图标改成一张正面、对称、聪明亲切的猫脸。保留原图的钴蓝色与橙色、粗圆线条和扁平矢量风格。彻底移除圆环、罗盘和所有刻度，让外轮廓本身就是一颗猫头，顶部两只明显的小三角猫耳，圆润脸颊和下巴。把原有的代码分支图案重新排列成五官：两个同样大小的蓝色圆形节点左右对称，成为一双带白色小高光的眼睛。唯一一颗橙色四芒星居中，稍低于眼睛，作为小鼻子。从鼻尖向下的蓝色分支一分为二，向左右弯成圆润、微笑的猫咪 W 形嘴巴。五官就是分支图案本身，不再额外放任何图案。轮廓清楚，五官间留足空隙，缩到 29 像素也能清晰识别。单独一个图标，正方形透明画布，猫头占满画面但不要裁切，脸内和脸外都保持透明。不要身体、胡须、字母、文字、底板、阴影、渐变或装饰。

仅给参考图标更换配色，保留猫脸的全部几何结构、线宽、两只耳朵、圆眼睛、四芒星鼻子和带圆形端点的微笑猫嘴。风格可爱温暖，像奶油焦糖小猫。猫头外轮廓换成烤焦糖棕色 #BF6038，眼睛换成深巧克力棕 #623626，保留眼里的白色圆高光，嘴巴和分支端点用温暖栗棕色 #A84C2F，鼻子是甜美醒目的蜜桃珊瑚粉 #FF7281，三角内耳填充浅杏桃粉 #FFC0A0。脸的中央和外部都保留透明背景。扁平纯色，轮廓干净，保持原图的小图标辨识度，不添加其它东西。不留蓝色、紫色，不要文字、阴影、渐变、背景色块。

</details>

<a name="d01-fixes"></a>

### 问题与改进

| 场景与现象 | 原因与风险 | 改进 | 复测结果与影响 |
| --- | --- | --- | --- |
| 清单缺失、JSON 损坏、第二个 SHA 无效或索引越权时，新增测试都观察到模型请求 | 旧入口只检查 Chat 配置，独立运行时不会经过 Makefile | [命令入口](../cmd/repopilot/main.go) 在探测前校验整份清单，失败只报告位置和原因 | [四个反例](../cmd/repopilot/doctor_test.go) 复测均退出 2，请求数为零。成功用例调换仓库顺序、替换 SHA，报告随之变化 |
| 开发者运行 doctor 时提示缺少三个变量，退出 `2`，项目中已有 `.env` | [配置读取](../cmd/repopilot/config.go) 只读进程环境，文件中的赋值不会自动传给 Go 子进程 | 在启动 CLI 的终端导出三个 Chat 变量，先用 `make doctor` 检查是否齐全，再运行模型探测 | 隔离环境下离线检查通过。开发者随后实测文本成功，退出码 `4` 表示仍有验收项未执行。新终端需重新确认环境 |
| 接入第二次请求后，原文本成功和报告写入失败两个用例未通过 | 原模拟服务对每次请求都返回问候，第二次探测提前失败，无法走到报告写入分支 | [setupDoctorProbes](../cmd/repopilot/doctor_test.go) 按请求顺序校验完整请求并返回不同的响应，另用失败用例保留“第二次只回文本” | 两个用例恢复通过。写入失败能到达预期错误分支，第二次只回文本则准确指向按名探测失败 |
| 一轮声明三个工具，只允许任选其中两个，原接口只保留第一个名称 | `ToolName` 只能保存一个值，强制模式会把合法候选子集缩成单个目标 | 把策略和 `AllowedToolNames` 分开，合并选项后校验最终名单 | 多候选、名单替换和并发复用通过。请求 JSON 只含候选工具且按声明顺序排列，真实服务未测 |
| 新增 `ToolChoiceForbidden` 后，离线解析仍报未知策略 | 常量不会自动改变 `ResolveOptions` 的分支。若切换时沿用旧名单，还会出现“禁止但指定了名称”的冲突 | 补齐禁止模式校验，让每次设置策略同时替换名单 | 从按名强制切到禁止不残留旧名称。有工具时保留声明并发送 `"none"`，禁止时另传候选会在本地报错 |
| 按名验收中，单看返回的 `list_tree` 无法确认请求是否正确 | 只有一个工具时，`"required"` 和点名对象都可能得到相同调用，错误实现也可能通过测试 | 本地 HTTP 服务核对最终 `tool_choice`，用 `go test -overlay` 临时去掉点名参数并保持模拟响应不变 | 反例按预期报 `tool_choice` 不符，恢复原用例后通过。测试能检出请求退化。真实 doctor 在显式点名时收到匹配调用 |
| 工具 Schema 的 `maximum` 在 SDK 编码后变成字符串 `"9007199254740993"` | `UseNumber()` 保护解码精度，但该版本 SDK 把 `json.Number` 编成字符串，数值约束随之改变类型 | 参数转换用 `json.RawMessage` 保留每个顶层值，把断言放到 SDK 编码后 | 最终 JSON 的嵌套 `maximum` 是精确数字 `9007199254740993`，同时避免了 `float64` 舍入和额外引号 |
| 响应含数字 ID 或数字函数名，本应拒绝的两个用例首次测试失败 | SDK 将数字转成字符串后 `Field.Valid()` 仍为真，仅看解码后的值会接受协议类型错误 | `isJSONString` 额外核对字段的原始 JSON 是否为字符串 | 数字 `7` 和 `42` 被拒绝，合法字符串 ID `"007"` 往返不变，未把前导零丢掉 |
| D01 更新 WeKnora 时，GitHub 匿名提交 API 首次返回 403 | 响应头显示剩余额度为 0，无法据此判定新 SHA 无效 | 等额度重置后重试 `GET /repos/Tencent/WeKnora/commits/{sha}` | 返回 200，完整提交 SHA 和根目录树 SHA 均与本地一致，确认可继续使用新锁定版本 |

<a name="d01-learning"></a>

### 学习与自测

#### 查询仓库根目录时，模型和 Go 程序如何协作？

**正确答案**

1. Go 程序把本轮问题和需要的历史消息传给 `Model.Generate`。[适配器](../internal/model/request.go)按顺序转换 `messages`，用 `tools` 声明函数名、描述和参数 Schema，用 `tool_choice` 指定选择策略，随后由 SDK 发送 HTTP 请求。
2. 要求调用 `list_tree` 时，传入 `WithToolChoice(ToolChoiceForced, "list_tree")`。[适配器](../internal/model/tool_choice.go)将其编码为 `"tool_choice":{"type":"function","function":{"name":"list_tree"}}`。
3. 模型在助手消息的 `tool_calls` 中返回调用请求。每项包含调用 ID、函数名和参数。应用程序负责校验并执行获准的调用，每条工具结果用 `tool_call_id` 关联对应请求。当前 [D01 doctor](../cmd/repopilot/doctor.go) 只校验请求，尚未执行工具或回填结果。

**注意事项**

- **强制调用与按名指定。** RepoPilot 在强制模式下，只有显式指定一个名称才发送函数对象。未指定名称或指定多个候选时发送 `"required"`。只有一个候选时，两种策略可能得到相同结果，需[检查实际请求体](#d01-p07)。
- **上下文由调用方提供。** 复用客户端不会自动带上上轮对话。doctor 的问候和目录查询各自只传一条消息。`stop` 加非空正文且无工具调用可以通过文本探测，在按名探测中会因缺少调用而失败。
- **调用列表与单次实参。** `tool_calls` 是列表，单次调用的 `function.arguments` 是包含 JSON 的字符串。外层响应能解码，内层仍可能截断。即使 `{}` 通过对象格式检查，执行 `list_tree` 前仍要校验必填的 `path` 和读取权限。见[响应转换](../internal/model/response.go)。

<a name="d01-required"></a>

#### 用户要列出根目录，模型选择了其他工具，是否违反 `tool_choice="required"`？

**正确答案**　假设本轮实际发送的 [tools](../internal/model/tool.go) 只有 `list_tree` 和 `read_file`。`"required"` 要求至少提出一次调用，且每次调用都必须指向允许的工具。仅就工具选择而言，返回 `read_file` 符合要求，但读取一个文件不足以证明已列出目录。若返回未声明的函数，即使 JSON 格式正确，也超出了本轮候选范围，应用应拒绝执行。

**注意事项**　按本轮候选精确核对每个函数名，不能只检查 `len(tool_calls) > 0` 或本地是否注册过该工具。若必须选择 `list_tree`，应显式点名并[检查返回名称](../cmd/repopilot/doctor.go)。只凭一次工具选择无法确定任务偏差的原因，还需核对提示、工具描述和上下文。

<a name="d01-probe-boundary"></a>

#### 两次探测都收到“好的，我来帮你查询。”，为什么只有一次通过？

**正确答案**　假设模型 ID 和候选编号等字段有效，助手返回非空正文、`finish_reason=stop` 和空的 `tool_calls`。[适配器](../internal/model/response.go) 能把它转换成一条完整的文本消息。[doctor](../cmd/repopilot/doctor.go) 的两个探测都检查调用列表，但通过条件不同。

| 探测 | 调用列表的要求 | 这条回复的结果 |
| --- | --- | --- |
| `probeText` | 必须为空。有正文又有调用同样失败 | 通过。探测只验证能否正常生成纯文本，不给问候语的相关性打分 |
| `probeNamedTool` | 至少一项，每项都须点名 `list_tree` 并通过 ID 和参数格式检查 | 失败。列表为空时直接返回“未收到助手的工具调用”，CLI 退出 3 |

**注意事项**　正文表达的意图不能替代结构化调用。若把结束原因改成 `tool_calls` 却仍返回空列表，响应自身矛盾，适配器就会返回错误。可对照[适配器反例](../internal/model/response_test.go)与[两次探测的测试](../cmd/repopilot/doctor_test.go)定位判断发生在哪一层。

<a name="d01-batch"></a>

#### HTTP 200 且第一项有效，第二项的参数截断，能否交出第一项？

**正确答案**　拒绝这条助手消息中的整批调用。外层 JSON 中的 `"arguments":"{"` 是合法字符串，解开后只有一个左花括号，无法构成 JSON 对象。[fromToolCalls](../internal/model/response.go#L106) 在第二项返回 `nil` 和带 `tool_calls[1]` 的错误。[fromResponse](../internal/model/response.go#L38) 返回 `core.Message{}` 和原错误，既不交出首项，也不把调用前的说明当作最终答复。

**注意事项**　判断依据是能否完整交付这一轮。漏掉第二项可能使查证不全，保留原调用却只回填第一项又会缺少对应结果。RepoPilot 选择先校验、后交付，发生错误时尚无工具执行或事务回滚。OpenAI 协议没有要求应用采用这套整批失败策略。用[第二项失败测试](../internal/model/response_test.go#L204)核对错误类别、下标与消息零值，用[非法调用测试](../internal/model/response_test.go#L259)核对参数脱敏。

**自测题**

1. HTTP 200 且外层响应能解码，为什么 `function.arguments` 仍可能无效？
2. 为什么 doctor 的第二次请求只传 `tool_choice=required` 无法验证按名称选择函数？

<a name="d01-review"></a>

### 经验与日终复盘

**目标与结果**　FR01 在 D01 的 25 项清单已完成。由 `3a83d71` 的工程基线推进到 `192b08d` 的完整 doctor。早期 `partial` 表示当时尚缺验收项。接入清单后[真实联调](#d01-live-probes)退出 0，证明本地声明通过检查，一份真实配置能完成两种探测。报告明确列出未启用的工具执行，无法凭它判断根目录有哪些文件。

**最值得保留的验收方法**　只有一个工具时，即使错发 `"required"` 也可能收到同名调用。将断言移到 HTTP 接收端后，临时去掉点名参数就能让测试失败。反向转换时也要检查实际边界，SDK 读出的字符串可能来自数字，完整的外层 JSON 也可能藏着截断的参数。按[错误下标和零值](#d01-batch)验收，才能发现只报错却仍交出部分调用的实现。详见[故障与复测](#d01-fixes)。

**从失败用例检查变更是否完整**　增加禁止调用策略时，Go 常量已定义，解析器仍把它当作未知值。补上解析分支和名单替换后，强制切到禁止不再保留旧名称，SDK 也能在保留声明时发送 `"none"`。以后增加策略，沿“常量定义 → 选项解析 → 请求 JSON”逐层检查，至少准备一个合法请求和一个策略切换反例。

**怎样判断现在要不要加抽象（回看）**　多候选有能复现的信息丢失，单名选项会改变请求含义，值得立刻改。多厂商目前只有两组配置，隔离测试通过，尚无证据说明共享客户端该拆在哪里。下一次遇到“以后可能需要”时，先写出当前接口表达不了的输入，再估算晚做会改动哪些调用方。若差异仍可限制在适配器内，就保留回归样例，等真实差异出现再选方案。

**下次怎样验证**　此前错误清单仍触发模型请求，把检查提前到 CLI 首次发请求前后，四个反例的请求数都降为零。D02 把同一方法用于工具入口。先用本地替身确认缺字段、额外字段和越界路径都无法触发 GitHub 请求，再用获准的根目录查询核对锁定版本与结果。

**协作回顾**　计划 5 小时，实际投入、人工核对及返工耗时未知。开发者参与选型、增加禁止模式、核对候选名单并实测两项模型能力。AI 按委托实现、补反例、复测并整理文档。独立讲解见任务清单，独立复写整条链路尚未验证。下次先约定一个能区分错误实现的断言。

<a name="d00"></a>

## D00 · 工程准备

2026-12-25 · 准备阶段单独验收 · macOS arm64 · Go 1.27.4 · Git 2.50.1 · GNU Make 3.81

### 任务与验收标准

- [x] 从干净检出建立 Go 模块和离线验证入口，不依赖模型密钥或数据库。
- [x] 锁定两个参考仓库和权限范围，验证错误清单会导致检查失败。
- [x] 建立 Git 工作流、接手流程与项目记忆。独立新会话自动接手仍待实测。

### 设计与选型

| 场景与问题 | 选择、原因与影响 | 分支与提交 |
| --- | --- | --- |
| 空仓库没有 Go 业务包，也没有模型配置，仍要能从新目录判断工程是否可用 | [ADR-001](DECISIONS.md#adr-001) 先建立离线检查，按任务引入 SDK。`go.mod` 从初始化的 `1.27.4` 调整为最低 `1.27.0`，实际复测用 1.27.4。干净检出通过，无产品测试时明确显示跳过 | `chore/d00-bootstrap` 从 `main` 的 `fb499ff` 开始，`28a5f51` 建立基线，`1c0ec86` 修复检查，`502c484` 记录复测 |
| 结对过程可能中断，仅看 Git 提交无法还原未提交工作、测试结果或本人讲解 | [ADR-002](DECISIONS.md#adr-002) 约定 AI 维护记忆，按差异与复测补记。将 AGENTS.md 命名为《RepoPilot 开发与 AI 协作指南》，同步 README 与 task-bootstrap。格式校验通过，新会话自动触发仍待实测 | `docs/d00-ai-handoff` 从 `502c484` 到 `99030c8` |
| 托管地址尚未确定，若沿用临时路径，后续内部包可能大量引用占位名称 | [ADR-003](DECISIONS.md#adr-003) 采用个人域名 `xunznux.top/repopilot`，托管平台可单独选择。隔离副本导入成功，公开安装需要另外维护域名和 HTTPS 映射 | `chore/d00-module-path` 从 `99030c8` 到 `3a83d71` |

<a name="d00-principles"></a>

### 设计思想与原则

以下从 D00 留存的验收与故障记录回看归纳。

<a name="d00-p01"></a>

#### D00-P01 · 判断是否为同一对象，先选对比较依据

从 `/tmp` 下运行检查时，符号链接让同一个 `go.mod` 出现两种路径写法，字符串比较误拒了合法目录。改用 `test -ef` 比较文件身份后，[干净检出复测通过](#d00-fixes)。这种判断适合确认两个路径是否指向同一文件，无法替代读取权限与路径范围检查。

<a name="d00-p02"></a>

#### D00-P02 · 验收入口也要经得起反例

空工程的 `make verify` 成功时，业务测试实际被跳过。为了验证错误能否传到总入口，在隔离副本分别放入错误 SHA 和故意失败的测试，两次都阻止了验收。[这些反例](#d00-fixes) 证明检查会拦截对应错误，不能算作产品功能通过。D01 在[按名调用验收](#d01-p07)中沿用了这一思路。

<a name="d00-p03"></a>

#### D00-P03 · 结论只覆盖实际走过的路径

个人域名作为模块路径时，本地包导入成功，D00 的 DNS 查询却返回 NXDOMAIN。本地导入无需访问远端，因此可以继续开发，同时把公开安装列为未验证。发布前要在干净环境重新检查域名、HTTPS 映射与安装结果。见 [ADR-003](DECISIONS.md#adr-003)。

<a name="d00-tests"></a>

### 验收证据

| 状态 | 操作 | 观察结果 |
| --- | --- | --- |
| 通过 | `git clone --no-local . <新目录>`，检出 `1c0ec86`，执行 `make setup`、`make verify` | 新目录检查通过，复查工作区干净 |
| 通过 | 关闭代理执行 `go list -m`，在隔离副本测试内部包导入 | 返回 `xunznux.top/repopilot`，内部导入成功。当时仓库尚无 Go 业务代码 |
| 通过 | `cmp` 比对资料包、当时的飞书方案第 02 章和 `repos.lock`，执行 `git check-ignore` | 清单逐字节一致。Eino 省略 `index_include`，索引范围继承 `allow`，WeKnora 仅索引 README、agent 目录和 service 下的 `knowledgebase_search*.go`，均在 allow 内。环境文件、本地运行记录和 bin 被排除，`.env.example` 可提交 |
| 通过 | Skill 的 `quick_validate.py`、文档链接、README 两条 lark-cli 查询及本地检查 | 格式和查询可用。未验证独立 Codex 新会话的自动触发和中断补记 |
| 跳过 | `make test` | 无 Go 包，显示 SKIP。隔离副本的临时测试用于验证失败传播，不计入产品测试 |
| 预期失败 | `make doctor` | 缺 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY` 时仅报变量名并非零退出。虚拟值重跑成功且未回显值。未安装 SDK、调用模型或访问数据库 |

<a name="d00-fixes"></a>

### 问题与改进

| 当时的场景与问题 | 原因与判断依据 | 做法、结果与影响 |
| --- | --- | --- |
| 从 `/tmp` 下的新检出目录执行 `make setup`，明明在模块根目录却被拒绝 | `go env GOMOD` 与 `pwd -P` 可能用不同路径表示同一个 `go.mod`。原检查直接比较两个路径字符串，符号链接别名导致误判 | `1c0ec86` 将检查改为用 `test go.mod -ef "$(go env GOMOD)"` 比较文件身份，并为失败提供根目录提示。重新干净检出后 `make setup` 和 `make verify` 都通过 |
| 正常的 `repos.lock` 能通过，但无法据此判断格式错误能否被拦截 | 只看成功路径无法确认 jq 失败会传递给 Make，旧检查也没有指出具体失败类别 | `1c0ec86` 为 JSON 与版本、仓库名、SHA 与 allow 分别增加提示。在隔离副本把 SHA 改成 `bad`，`verify` 如期失败。该检查仅覆盖清单结构，尚未验证运行时越权拦截 |
| 正式仓库没有 Go 包，`make verify` 成功时实际跳过了业务测试 | 空工程无法证明 `go test` 失败时总入口会一起失败 | 在隔离副本放入故意失败的测试，确认 `verify` 被阻止。改成通过后复测成功。临时测试未入库，D00 产品测试仍记跳过 |
| D00 核对两个锁定提交时，GitHub 匿名查询返回 403 | 响应头显示剩余额度为 0，暂时无法从远端确认 SHA | 额度重置后重试两仓 `GET /repos/{repo}/commits/{sha}`，均返回 200，完整 SHA 与 D00 当时清单一致。此结果只覆盖当时的两个版本 |
| D00 选择个人域名作模块路径时，本地包能导入，HTTPS 请求却失败 | 当时尚无 Git 远端，本机和 Google 公共 DNS 查询 `xunznux.top` 均返回 NXDOMAIN。本地模块内导入无需解析域名，外部安装仍需发现仓库 | 保留当前模块路径继续本地开发。公开安装未验证，发布前需重新核对实际远端、DNS、HTTPS 静态映射和干净环境安装结果 |

### 学习与自测

本人尚未口述，未评分。

1. 为什么 WeKnora 的 `internal/models/api/embeddings.go` 允许读取却不会入库？
2. 怎样证明 A 的可运行性不依赖 Graph？

<a name="d00-review"></a>

### 经验与复盘

**日终复盘 · 依据 D00 留存证据补记**　目标是让新检出目录在没有服务凭据时也能验收。首次在 `/tmp` 下运行暴露了路径字符串比较的误判，改为比较 `go.mod` 的文件身份后，干净检出的检查通过。原目录里测试不出这个差异，今后涉及路径的检查要保留换目录复现。

**怎样判断检查本身有效**　D00 仓库没有 Go 包，`make verify` 成功只能说明已执行的工程检查通过。隔离副本中的错误 SHA 和失败测试都使命令非零退出，证明两类错误能传到总入口。虚拟配置同样能通过离线 doctor，因此 D01 应分别报告工程检查、实际执行的测试、本地模拟和真实服务结果。

**协作回顾**　D00 约定由 AI 维护进度和接手流程，已通过格式与链接检查。模块公开安装、新会话自动接手及中断补记仍需单独验证。实际耗时、人工核对与返工耗时、本人独立复现情况未知。下次交接分别核对提交、工作区和复测，防止把已记录的计划当成已具备的能力。
