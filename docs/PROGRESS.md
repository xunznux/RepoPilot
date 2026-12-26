# 当前进度

2026-12-26 · 路线 A · 尚无产品版本。D00 单列准备，D01–30 计划 150 小时，实际投入未计时。[技术方案](feishu/TECHNICAL_PLAN.md)修订 145，[AI 手册](feishu/AI_GUIDE.md)修订 29。开发者当前确认的实现选择优先，冲突时按 AGENTS.md 同步本地 Markdown 和飞书技术方案。

## D00 · DONE · 工程准备

从 main 的 `fb499ff` 在 `chore/d00-bootstrap` 建立工程基线。主变更 `28a5f51`，检查修复 `1c0ec86`，见 [ADR-001](DECISIONS.md)。用 `git log -1 --oneline` 确定交接提交，现场状态以 `git status --short --branch` 为准。

### 复现记录

- **协作更新**　`docs/d00-ai-handoff` 从 `502c484` 开始。AGENTS.md 标题改为《RepoPilot 开发与 AI 协作指南》，按 [ADR-002](DECISIONS.md) 由 AI 维护记忆。已更新 README 和 task-bootstrap，`make verify` 和 Skill 格式校验通过。新会话中断补记尚未实测。
- **模块路径已确定**　`chore/d00-module-path` 从 `99030c8` 开始，按 [ADR-003](DECISIONS.md) 使用 `xunznux.top/repopilot`。关闭代理后 `go list -m` 返回新路径，隔离副本中临时内部包导入测试通过。仓库仍无 Go 业务代码。
- **远程安装未验证**　本机和 Google 公共 DNS 查询 `xunznux.top` 返回 NXDOMAIN，HTTPS 请求未成功。当前无 Git 远端。公开安装前需确认真实仓库地址、DNS 和 HTTPS 静态映射，均不阻塞 D01。
- **通过**　macOS arm64，Go 1.27.4、Git 2.50.1、GNU Make 3.81。用 `git clone --no-local . <新目录>` 检出 `1c0ec86`，从新目录执行 `make setup` 和 `make verify`，复查工作区干净。首次在 /tmp 下因路径别名误判，现用文件身份比较，已复测。
- **通过**　Skill 的 `quick_validate.py` 校验通过。按接手步骤核对 Git、文档链接和本地检查。README 的两条 lark-cli 查询可用。未在独立 Codex 新会话验证自动触发。
- **通过**　`cmp` 逐字节比对资料包、飞书方案第 02 章与仓库的 repos.lock。Eino 省略索引规则，WeKnora 仅索引 README、agent 目录及 service 下的 knowledgebase_search*.go，均在 allow 内。临时副本把 SHA 改为 bad，检查按预期失败。用 `git check-ignore` 验证 .env、本地运行记录和 bin 被排除，.env.example 可提交。
- **负例与跳过**　仓库没有 Go 包，`make test` 显示 SKIP。在隔离副本放入临时 Go 测试，确认失败会阻止 verify，改为通过后检查成功。临时测试不入库，无产品测试成绩。
- **未联调**　当前进程缺下面三项，`make doctor` 仅报缺失变量名并非零退出。用虚拟值重跑成功且未回显值。没有调用模型、安装 SDK 或访问数据库。

### 学习记录

本人尚未口述，未评分。

1. 为什么 WeKnora 的 `internal/models/api/embeddings.go` 允许读取却不会入库？
2. 怎样证明 A 的可运行性不依赖 Graph？

## 当前任务 · D01 · IN_PROGRESS · FR01 起点

从干净的 main `3a83d71` 新建 `feat/d01-model-protocol`。本轮只更新本记录，尚未创建 Go 包或安装 SDK。已用 lark-cli 核对方案修订 144 的开篇、第 01–03、04（D01）、11 章和手册修订 29 的第 02 章。第 02 章的清单与本地 repos.lock 逐字节一致。

- **文档同步**　两份飞书文档已导出至 `docs/feishu/` 并加入 Git 跟踪。用 `lark-cli docs +fetch --scope full --doc-format markdown` 复取核对，106 个标题、24 个代码块、52 张表格和 36 处文内跳转已检查。手册第 1.4 节的白板缺少下载权限，保留飞书直达链接。后续在相同路径更新，手册只从飞书同步。
- **开工复测**　`make verify` 工程检查通过，无 Go 包，测试跳过。`make doctor` 离线检查按预期非零退出，当前进程缺 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY`。协议设计和离线测试可继续。CLI 尚未实现，回放未测，真实联调受阻。

- **本人先做**　对照 Eino [Generate 与工具绑定](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/components/model/interface.go#L32-L103)、[FunctionCall 与 ToolCall](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L124-L144)、[消息字段](https://github.com/cloudwego/eino/blob/2a53e467b071335fc9010f829f7a9aae76743668/schema/message.go#L503-L532)，画普通文本与指定工具两条请求/响应，标出内部类型、协议转换点和失败输入。先独立解释，再动手。
- **AI 配合**　先讨论按请求传 tools 与绑定客户端的取舍，审查协议草图和反例。D01 开发范围仅限命令装配、core 消息及 Model 契约、model 适配、相关测试和依赖。按分工协助样板，不代写核心逻辑。
- **停止条件**　实现后才运行 `go run ./cmd/repopilot doctor`。显示两个锁定仓库、实际模型 ID 和脱敏结果。真实非流式文本与强制 `list_tree` 均须通过，检查名称、非空调用 ID 与可解码参数。缺配置仅报变量名并非零退出。第二配置可用回放验证装配，须标明未联调。本人能解释后再记完成。D02 才执行工具，D03 才写循环。

### D01 学习与复盘

AI 已核对固定提交的模型接口、工具绑定和消息字段。上一轮一次给出三项练习，开发者要求逐步讨论，已写入 AGENTS.md。下一步只画普通文本探测的一次请求与响应，等本人反馈后再继续。耗时、人工核对与返工、口述和独立复现情况未知，未评分。

1. HTTP 200 且外层响应能解码，为什么 `function.arguments` 仍可能无效？
2. 同一轮两次调用同名函数时，哪个字段能让后续结果准确归属？

## 后续风险与交接习惯

GitHub 匿名提交查询曾返回 403，响应头显示剩余额度为 0。重置后重试两仓的 `GET /repos/{repo}/commits/{sha}` 均返回 200，完整 SHA 与锁清单一致。D02 若再遇限流，可等额度重置或在本地配置只读 `RP_GITHUB_TOKEN`。D10 再准备数据库和 Embedding，当前 PATH 未找到 Docker。P1 及 A+ 均未启动。

每次收尾更新任务状态（TODO / IN_PROGRESS / PARTIAL / BLOCKED / DONE）、分支与提交、变更范围、实测证据、失败及未测项、学习缺口和下一步。D01 起另记一行协作复盘，包含耗时、AI 工作、人工核对与返工、主要错误、独立复现情况和下次改进。未知项留空。
