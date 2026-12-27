# RepoPilot

开源工程实践助手，面向希望核实依赖行为的 Go 开发者。比如两个参数都是 string，即使传反也能编译。RepoPilot 的目标是从固定版本的定义、调用点和测试核对实参含义，给出可回读的依据，缺少上下文时指出未知项。

**D01 开发中。** `doctor` 已接入普通文本和按名调用 `list_tree` 两项探测。两项均已通过本地 HTTP 模拟和开发者的真实模型验证。CLI 还未检查仓库清单，探测期间不执行工具。[进度](docs/PROGRESS.md)记录验收证据和下一任务。

## 在仓库根目录复现

macOS 或 Linux，Go 1.27.x、Git、GNU Make、curl 和 jq 1.6+。D00 不需要密钥、数据库或 SDK。

D01 的工具声明使用 `github.com/eino-contrib/jsonschema v1.0.3`，模型适配层使用官方 `github.com/openai/openai-go/v3 v3.111.0`。版本与校验信息见 [go.mod](go.mod) 和 [go.sum](go.sum)。首次验证需要下载缺少的 Go 模块。缓存齐全后可以离线测试，无需模型密钥。

```sh
git status --short --branch
git log -1 --oneline
make setup
make verify
```

- `setup` 检查工具及当前模块，预期显示 `xunznux.top/repopilot`。目录检查失败时用 `go env GOMOD` 核对路径。
- `verify` 检查协作文件、锁清单基本结构、已暂存和未暂存的 Git 差异，调用 `make test`。已有 Go 包时执行 `go test ./...`，失败会中止检查。`[no test files]` 表示该包尚无测试文件。
- `make doctor` 仅离线检查 D01 三个环境变量是否非空。缺少时列出变量名并非零退出，不影响 D00。即使返回成功也不能证明模型支持工具调用。

## 开发配置

项目内包统一使用 `xunznux.top/repopilot` 作为导入前缀。本地开发直接使用仓库根目录的 [go.mod](go.mod)，无需配置 DNS。按模块路径远程安装前，需在个人域名上配置指向实际 Git 仓库的 HTTPS `go-import` 元数据，详见 [ADR-003](docs/DECISIONS.md)。

[.env.example](.env.example) 列出各阶段变量。用本机安全方式向启动进程导出变量，项目不会自动加载 `.env`。不要把凭据粘贴到聊天、终端命令历史或版本库。

D01 需要 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY`。所选服务须支持原生 tools 及按名称强制选择函数。

**仅检查变量是否齐全时运行 `make doctor`。** 在仓库根目录运行 `go run ./cmd/repopilot doctor` 时，配置通过校验后会向所配模型服务顺序发送最多两次请求，可能产生费用。每次请求的超时上限为 30 秒。

1. 发送“请简短问好。”，省略 `tools` 和 `tool_choice`。要求完整的纯文本回复。失败时停止探测。
2. 用一条独立消息请求查询根目录，声明并按名指定 `list_tree`。要求至少一个调用，逐项检查函数名、非空调用 ID 和可解码为 JSON 对象的参数。此时不检查路径权限、不访问 GitHub。

- 缺失、空串和纯空白都视为未配置。一次列出所有缺失变量名，程序退出码为 `2`。配置齐全但格式无效时也返回 `2`，提示错误字段，隐藏输入值。
- 任一请求失败、回复截断、第一步意外返回调用或第二步仅返回文本等情况，程序退出 `3`。按 Ctrl+C 中断探测时退出 `4`。错误写入标准错误流，标明失败阶段，不回显正文、调用 ID 或参数。
- 两项通过后，标准输出只有一份 JSON，例如 `{"status":"partial","model_id":"chat-v1","text_available":true,"tool_model_id":"chat-v1","named_tool_available":true}`。`model_id` 和 `tool_model_id` 分别来自文本和工具请求的响应，可能与配置别名不同。仓库清单尚未检查，程序暂时退出 `4`（部分完成）。
- `go run` 在子程序非零退出时会显示 `exit status N`。脚本如需直接读取程序退出码，请先执行 `go build -o ./bin/repopilot ./cmd/repopilot`，再运行 `./bin/repopilot doctor`。

基地址填写可信服务的 HTTP(S) 地址，例如 `https://example.invalid/compatible-mode/v1`，远程服务建议使用 HTTPS。保留服务商的路径前缀，去掉末尾的 `/chat/completions`，不要包含用户名、密码、查询参数或片段。[模型构造函数](internal/model/client.go) 只使用显式传入的配置，不继承 `OPENAI_*`。请求不跟随重定向，请填写最终服务的基地址。

GitHub 公开读取可先匿名，限流时等待重置或使用只读 `RP_GITHUB_TOKEN`。D10 再准备 Embedding、PostgreSQL 16 和 pgvector。

## 交付路线

| 阶段 | 交付目标 |
| --- | --- |
| D01–07 · v0.1 | 原生工具循环、源码与历史查证、5 题基线 |
| D08–14 · v0.2 | AST 和 Markdown 切片、BM25 与向量混合检索、召回对照 |
| D15–21 · v0.3 | 主动查证、上下文管理、单文件核验、研究计划、有限复核与断点恢复 |
| D22–24 · v1.0-a | 全新环境验收、8 道留出题、三类产品报告与故障验证 |
| D25–28 | 优先修复 A，满足门槛才对照检索 DAG |
| D29–30 | 冻结实际版本、演示、闭卷复现与面试 |

计划中的 `ask` 用于查证，`research` 用于追溯经验和比较方案，`verify` 用于核验单份脱敏 Go 输入。三者共享原生执行循环与版本证据。A 关闭 Graph、MCP 和重排仍应独立运行。[repos.lock](repos.lock) 固定 Eino 和 WeKnora 的版本与范围，没有引入它们的运行时。

## 接手入口

先读 [AGENTS.md](AGENTS.md)、[进度](docs/PROGRESS.md)、[决策](docs/DECISIONS.md) 和 [Git 工作流](docs/GIT_WORKFLOW.md)。可在 Codex 中输入 `$task-bootstrap 只检查 RepoPilot 当前状态，给出下一任务和验收条件`，也可按 [Skill 原文](.agents/skills/task-bootstrap/SKILL.md) 手动执行。

开发任务结束或暂停时，AI 负责更新进度、记录已确定的决策并同步使用说明，无需手填。仓库没有后台监听。若会话意外关闭，下一次继续开发时 AI 会对照 Git 和复测结果补记。仅请求检查时保持只读。

| 开发参考 | Git 跟踪的 Markdown | 飞书原文 |
| --- | --- | --- |
| 技术方案与实施计划 | [本地方案](docs/feishu/TECHNICAL_PLAN.md) · [D01](docs/feishu/TECHNICAL_PLAN.md#d01) | [技术方案](https://my.feishu.cn/wiki/JHgRwiXceiCvmRkUUA9c4pmBn9c) |
| AI 辅助开发手册 | [本地手册](docs/feishu/AI_GUIDE.md) | [协作手册](https://my.feishu.cn/wiki/ZNt6w2aD0iGDzmkdn8kca1Lfn2e) |

文首标明对应的飞书修订号。方案与开发者当前确认的选择冲突时，按当前选择实现，由 AI 同步更新本地方案和飞书原文。手册从飞书同步到本地。两份资料仅供开发参考。接手时可用本地 lark-cli 只读查询，例如

```sh
lark-cli docs +fetch --doc https://my.feishu.cn/wiki/JHgRwiXceiCvmRkUUA9c4pmBn9c --scope keyword --keyword 'D01' --context-after 3 --doc-format markdown
lark-cli docs +fetch --doc https://my.feishu.cn/wiki/ZNt6w2aD0iGDzmkdn8kca1Lfn2e --scope outline --doc-format markdown
```

资料包按阶段取用，D07 从 `RepoPilot-guide.zip` 的 `RepoPilot/testdata/questions/dev.jsonl` 取前五题，金标仅供独立评分。当前无需解压到工作区。
