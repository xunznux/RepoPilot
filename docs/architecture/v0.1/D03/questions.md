# D03 · 88 道思考题总表

[章导读](README.md) · [关键实现追问和过程图](details.md) · [复盘与综合练习](review.md) · [开发日原题](../../../PROGRESS.md#d03-learning)

统一案例是“查询 Eino 根目录并列出 compose 所在路径”。按原题号检索，点开题目可以依次核对 **答案与实现、设计取舍、其他方案**。其中参考项目的源码说明它实际做了什么，适用条件与优劣是结合当前案例的判断。CLI 退出码、目录证据和权限上限以 RepoPilot 的实现为准。

复习时可以先任选一条路线，遮住答案，画出最早出现不同结果的位置，再换一个输入检查自己的判断。

- **工具已经返回，接下来怎么做**　[01](questions/01-loop.md#q01) → [07](questions/01-loop.md#q07) → [10](questions/01-loop.md#q10) → [80](questions/04-cli.md#q80)。
- **第二项出错，前面的结果怎么办**　[16](questions/01-loop.md#q16) → [双调用详解](review.md#two) → [87](questions/02-recovery.md#q87) → [三调用中止](questions/02-recovery.md#q88)。
- **回答真实却没回答问题，哪里能发现**　[39](questions/03-answer.md#q39) → [49](questions/03-answer.md#q49) → [82](questions/04-cli.md#q82) → [受控反例](05-answer.md#fact)。

## 01–17 · 从模型回复到执行和写入

- [01 · 第一次生成请求查根目录，Go 已拿到清单。第二次请求要带什么？](questions/01-loop.md#q01)
- [02 · 已经有结果和调用 ID，能删掉提出请求的助手消息吗？](questions/01-loop.md#q02)
- [03 · 一次调用成功后，第二次生成前要保留哪些状态？](questions/01-loop.md#q03)
- [04 · 模型返回了正文，生成错误为 nil，可以给用户交付吗？](questions/01-loop.md#q04)
- [05 · 同轮两次 list_tree，第二项可能缺号或与首项同号，何时检查？](questions/01-loop.md#q05)
- [06 · 上轮用过 call_001，本轮或另一次提问还能再用吗？](questions/01-loop.md#q06)
- [07 · ToolResult 已经返回，工具、原生循环和模型适配器谁负责变成消息？](questions/01-loop.md#q07)
- [08 · 工具只说“已列出可见的直接子项”，能据此确认 compose/ 吗？](questions/01-loop.md#q08)
- [09 · 模型传入空对象，缺少 path，工具返回 BAD_ARGS 和 nil，如何继续？](questions/01-loop.md#q09)
- [10 · 两项同名同参的查询能共用 E1 吗？](questions/01-loop.md#q10)
- [11 · 工具各自从 E1 起号可以吗？如果构造消息失败，编号算用掉了吗？](questions/01-loop.md#q11)
- [12 · E1 可查，能用它证明 compose/ 存在和内部采用某种调度吗？](questions/01-loop.md#q12)
- [13 · 只剩一次工具额度，模型同轮要求两次查根目录，能先执行一项吗？](questions/01-loop.md#q13)
- [14 · 第一个工具已查到，第二个名称未知，第一项会执行吗？](questions/01-loop.md#q14)
- [15 · 第二项请求未获授权的 schema，能否先回传第一项的根目录清单？](questions/01-loop.md#q15)
- [16 · 初始五次工具额度，两项均进入 Execute，第二项失败，还剩多少？](questions/01-loop.md#q16)
- [17 · 首项暂存 E1，第二项分别返回 BAD_ARGS 或 FORBIDDEN，哪些状态要等整轮？](questions/01-loop.md#q17)

## 18–33 · 模型预算、参数修正和内部重试

- [18 · 已发五次模型请求，工具还剩八次。第六次选 Auto 还是 Forbidden？](questions/02-recovery.md#q18)
- [19 · 假设第六次仍允许查根目录，已经执行并写入结果，能再请求一次模型吗？](questions/02-recovery.md#q19)
- [20 · 第五次生成后工具余额恰好归零，已有 E1 包含 compose/，要马上停止吗？](questions/02-recovery.md#q20)
- [21 · 最后一次生成超时，模型额度在进入 Generate 前扣，还是成功返回后扣？](questions/02-recovery.md#q21)
- [22 · 连续两次参数错误，第三次传对了路径并且还有余额，能执行吗？](questions/02-recovery.md#q22)
- [23 · 每次改参数都换了 ID。修正额度应按 ID、工具名、参数还是任务计算？](questions/02-recovery.md#q23)
- [24 · 同一批两个请求都返回 BAD_ARGS，模型已经用掉几次修正机会？](questions/02-recovery.md#q24)
- [25 · 两次都叫 list_tree，能用助手正文判断新请求在修正哪一次旧调用吗？](questions/02-recovery.md#q25)
- [26 · 同轮先查根目录再查 compose，初始只有两次执行。首项超时后应重试吗？](questions/02-recovery.md#q26)
- [27 · 根目录首次超时，余量足够再试。要重新登记或更换 call_001 吗？](questions/02-recovery.md#q27)
- [28 · 根目录首次超时、第二次成功，回填几条消息、登记几份证据、扣几次额度？](questions/02-recovery.md#q28)
- [29 · 工具说超时可以重试，谁最终决定要不要等、要不要执行？](questions/02-recovery.md#q29)
- [30 · 提交查询成功，根树 GET 返回 429。需要增加独立的错误码吗？](questions/02-recovery.md#q30)
- [31 · Retry-After 是 5 秒，配额却要 30 秒后才恢复。谁来解析和传递？](questions/02-recovery.md#q31)
- [32 · 已经取得等待时长，要把这个值也放进 tool 消息吗？](questions/02-recovery.md#q32)
- [33 · 服务端要求等 30 秒，整次任务还剩 15 秒，是否等到任务截止？](questions/02-recovery.md#q33)

## 34–37 · 系统指令与授权

- [34 · 只开放 compose/ 和 list_tree，系统提示在循环外写一次就够了吗？](questions/01-loop.md#q34)
- [35 · 更新剩余次数时，追加一条 system，还是原地改掉上次那条？](questions/01-loop.md#q35)
- [36 · 已有 ToolSpec，系统提示还要重复哪些工具信息？](questions/01-loop.md#q36)
- [37 · 提示写明只允许 compose/，为什么仍要检查 Scope？](questions/01-loop.md#q37)

## 38–57 · 答案格式、引用、事实与交付

- [38 · 同一份根目录清单，四种候选分别走哪条分支？](questions/03-answer.md#q38)
- [39 · JSON 合法，E1 也查得到，结论就有依据吗？](questions/03-answer.md#q39)
- [40 · Go 可以确定性地检查到哪一步？](questions/03-answer.md#q40)
- [41 · 正常停止后正文格式错误，允许改几次？还查目录吗？](questions/03-answer.md#q41)
- [42 · 一条引用 E1，另一条同时引用 E2 和 E9，能保留什么？](questions/03-answer.md#q42)
- [43 · 一条结论写了两次 E1，是否整条拒绝？](questions/03-answer.md#q43)
- [44 · 两条不同结论能否共用 E1？](questions/03-answer.md#q44)
- [45 · 新任务没查目录，模型猜中 compose/ 并写 E1，怎样识别？](questions/03-answer.md#q45)
- [46 · 一份未截断的根目录清单，能确认哪四件事？](questions/03-answer.md#q46)
- [47 · 可见三项不变，改成 Truncated=true 后还能证明什么？](questions/03-answer.md#q47)
- [48 · 只允许看三项，清单完整就能排除 workflow/ 吗？](questions/03-answer.md#q48)
- [49 · 如何挡住 decompose/、否定句和夹带的实现判断？](questions/03-answer.md#q49)
- [50 · 修正输出格式时，必须把错误正文也发回去吗？](questions/03-answer.md#q50)
- [51 · 谁提出格式要求？为什么不能再填一条 tool？](questions/03-answer.md#q51)
- [52 · 还有 11 次工具额度，重写 JSON 时能再查一次根目录吗？](questions/03-answer.md#q52)
- [53 · 重写后的 JSON 只引用未知 E9，还能再修正格式吗？](questions/03-answer.md#q53)
- [54 · 取得 E1、E2、E3，最后应该列出几份定位？](questions/03-answer.md#q54)
- [55 · 有结论、有缺口和异常停止，分别选什么状态？](questions/03-answer.md#q55)
- [56 · RunID 何时确定？首次生成之前已经超时也要给吗？](questions/03-answer.md#q56)
- [57 · 已有 E1、E2，第三次生成同时返回正文和网络错误，如何交付？](questions/03-answer.md#q57)

## 58–69 · 命令输入、装配与隔离

- [58 · 能否用 `--repo`、`--ref` 直接生成 `Scope`？](questions/04-cli.md#q58)
- [59 · 仓库对了，提交不匹配，谁拒绝？](questions/04-cli.md#q59)
- [60 · 清单有两个仓库，本次请求、工具和读取器分别拿什么？](questions/04-cli.md#q60)
- [61 · 把 ask 放入 HTTP 服务，哪些对象能复用？](questions/04-cli.md#q61)
- [62 · 直接导出 `taskState` 和 `runAndBuildAnswer` 就能让 CLI 安全启动吗？](questions/04-cli.md#q62)
- [63 · 哪些字段真正属于 `Runtime`？](questions/04-cli.md#q63)
- [64 · 应用与运行时各负责哪些初始状态？](questions/04-cli.md#q64)
- [65 · A 用完工具额度，B 又收到 `call_001`，能执行吗？](questions/04-cli.md#q65)
- [66 · ask 应按什么顺序装配？中途失败怎么办？](questions/04-cli.md#q66)
- [67 · TreeReader、ListTree 与任务如何共同限制权限？](questions/04-cli.md#q67)
- [68 · 为什么 reader.ReadDir 能复用同一个对象？怎样验证？](questions/04-cli.md#q68)
- [69 · 第一次 ask 是否应该自动运行 doctor？](questions/04-cli.md#q69)

## 70–77 · 输出、错误与进程

- [70 · 已有 E1、E2，第三次生成失败，遇到 err 直接返回会丢失什么？](questions/04-cli.md#q70)
- [71 · 完整回答、缺证、部分回答、普通依赖故障各向哪里写？](questions/04-cli.md#q71)
- [72 · 为什么不直接编码 `core.Answer`？](questions/04-cli.md#q72)
- [73 · `status`、`stop_reason`、error 和退出码分别给谁？](questions/04-cli.md#q73)
- [74 · 本地参数无效与第三次生成失败，何时写 JSON？](questions/04-cli.md#q74)
- [75 · 已经 `answered`，`stdout` 写入失败怎么办？](questions/04-cli.md#q75)
- [76 · 模型请求与写出答复都失败，是否重试？](questions/04-cli.md#q76)
- [77 · 同为 `failed` / `invalid_output`，如何区分格式错误与引用错误？](questions/04-cli.md#q77)

## 78–85 · 回放和真实联调

- [78 · 双调用回放应该替换哪一层？](questions/04-cli.md#q78)
- [79 · 最终回答正确能证明两次 `list_tree` 的配对吗？](questions/04-cli.md#q79)
- [80 · 首次回复含两个调用，第二次模型请求共有几条消息？](questions/04-cli.md#q80)
- [81 · 交换两个结果 ID，固定模型仍答对，测试怎样发现？](questions/04-cli.md#q81)
- [82 · 答复中有 E1 能证明真实模型主动查过吗？](questions/04-cli.md#q82)
- [83 · 在哪些位置观察返回、执行和回填？](questions/04-cli.md#q83)
- [84 · 只记录调用总数足以证明严格配对吗？](questions/04-cli.md#q84)
- [85 · 怎样保留验收依据又不泄露敏感内容？](questions/04-cli.md#q85)

## 86–88 · 独立讲解与整轮推演

- [86 · 从 ask 启动到交付，哪些信息必须随这一次提问延续？](questions/02-recovery.md#q86)
- [87 · 同轮第一项查到根目录，第二项失败，哪些状态已经生效？](questions/02-recovery.md#q87)
- [88 · 上一轮已有 E1，工具剩五次。新一批三项在第二项越权，最终留下什么？](questions/02-recovery.md#q88)

## 从原题延伸的练习

下面的变体沿用原理，另列在这里，方便遮住右侧答案练习。参考项目链接指向本章核过源码的位置。涉及不同运行条件的数字不能跨行合并。

| 题设与详细推演 | 1. 答案与实现 | 2. 设计取舍 | 3. 其他方案 |
| --- | --- | --- | --- |
| [末次生成又要查目录](01-loop.md#practice) | 禁用后收到调用即拒绝，若交来合规答案仍可完成。 | 留一次回答机会，代价是不能补查。 | [WeKnora 的收尾条件](01-loop.md#budget)允许普通任务在循环外再整理，需另算请求开销。 |
| [只交换两份结果正文](02-messages.md#practice) | 两份内容相同无法检出，换成根和子目录，在第二次 POST 逐项核对。 | 能辨别配错路径，需维护异参样本。 | [Eino 的模型替身](questions/04-cli.md#q78)便于精确控制回复次数，覆盖不到真实编码。 |
| [执行中越权改为预检重号](03-tools.md#predict) | 新号登记从三个变为零，工具剩余从三变五。 | 提前阻断避免无谓访问，需要预查全批。 | [Eino 的执行任务](07-reference.md#eino)也先形成按项任务，是否把跨轮重号当作拒绝条件仍由应用定义。 |
| [先参数错，后重试耗尽额度](04-recovery.md#predict) | 三次额度正好用完，首条 retryable 改为 false。四次额度时仍可修正。 | 提示与实际余额一致，代价是等到整批结束再确认。 | 可预留专门修正额度，但会挤占初次执行。对照[同号重试与其他项目的处理位置](questions/02-recovery.md#q29)。 |
| [删掉唯一完全有效的引用](05-answer.md#predict) | 每条结论都带未知号时，退出码从 4 变 5。 | 允许保留独立成立的结论，不能靠删除坏编号挽救同一句。 | 可整份拒绝以简化判断，却丢掉有效部分。[对照其他引用策略](questions/03-answer.md#q42)。 |
| [两次 POST、两次执行和两次 GET](06-proof.md#predict) | 次数相同也可能第二项参数不合法，要核对每项真实结果。 | 验证更强，记录原值时必须控制泄露风险。 | [eino-ext 的回调](questions/04-cli.md#q83)适合观察模型往返，工具执行还需另外证明。 |
| [假设后发工具先完成](07-reference.md#practice) | D03 仍串行。并发时应按原调用下标归集并保留 ID。 | 结果稳定，但可能要等待慢项。 | [WeKnora 的并发分支](07-reference.md#engine)让合适的读操作并行，遇到串行项再等待。 |
| [复盘闭卷一](review.md#practice) | 同一清单也应有两条工具结果，第二次请求共五条。 | 重复上下文有开销，但不丢配对。 | [Eino 对每个结果构造消息](07-reference.md#eino)。批量合并需下游协议支持。 |
| [复盘闭卷二](review.md#practice) | 唯一引用错误退出 5。合法编号却缺少直接依据可正常缺证退出 0。 | 将协议错误和事实不足分开，调用方要检查业务状态。 | 可把两者都处理成拒绝，却难区分查无依据与虚构引用。[其他实现的证据边界](questions/03-answer.md#q39)。 |
| [复盘综合推演](review.md#practice) | 越权、参数错误、首项取消后分别余 3、2、4 次工具额度。 | 接纳、执行和写入各有时机，暂存不能撤回已发请求。 | [Eino 可保留中断状态](questions/04-cli.md#q62)，需处理恢复时的有效性和重复执行。 |

[返回章导读](README.md) · [按图追问实现](details.md) · [两道闭卷题与综合练习](review.md#practice)
