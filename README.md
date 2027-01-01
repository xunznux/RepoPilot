# RepoPilot

开源工程实践助手，面向希望核实依赖行为的 Go 开发者。比如两个参数都是 string，即使传反也能编译。RepoPilot 的目标是从固定版本的定义、调用点和测试核对实参含义，给出可回读的依据，缺少上下文时指出未知项。

**使用教程**　[首次配置](#usage) · [新开终端后查询 flow](#run-ask) · [输出与退出码](#ask-cli) · [真实模型验收](#ask-live)

**读当前代码**　[项目结构与职责边界](docs/PROJECT_STRUCTURE.md) · [跟一次 ask 查目录](docs/PROJECT_STRUCTURE.md#ask) · [按模块找源码](docs/PROJECT_STRUCTURE.md#modules) · [离线验证调用链](docs/PROJECT_STRUCTURE.md#checks)

**D01 已完成。** `doctor` 已通过本地仓库清单检查，真实模型也通过了普通文本和按名调用 `list_tree` 两项探测。第二份配置只用本地 HTTP 模拟验证。`doctor` 仅检查调用请求，不执行工具。详见[验收记录](docs/PROGRESS.md#d01-live-probes)。

**D02 已完成。** `list_tree` 已通过 Eino 锁定提交的 [GitHub 根目录真实验收](docs/PROGRESS.md#d02-live)和[脱敏回放](docs/PROGRESS.md#d02-replay)。子目录查询和[目录树缓存](docs/PROGRESS.md#d02-cache-tests)已用本地 HTTP 服务验证。

**D03 已完成。** `ask` 已接通原生 ReAct 循环和 `list_tree`。[命令入口离线测试](docs/PROGRESS.md#d03-ask-cli-tests)、[双调用脱敏回放](docs/PROGRESS.md#d03-ask-replay)和[真实模型闭环](docs/PROGRESS.md#d03-live-results)分别通过。[本人独立讲解与复盘](docs/PROGRESS.md#d03-review)已完成。

[工程学习笔记](docs/architecture/README.md) · [D01 从查询根目录读懂工具调用](docs/architecture/v0.1/D01/README.md) · [D01 复盘与闭卷练习](docs/architecture/v0.1/D01/review.md) · [D02 详细工具调用图](docs/architecture/v0.1/D02/README.md#sequence) · [D02 独立报告](docs/architecture/v0.1/D02/review.md) · [D03 原生 ReAct 循环](docs/architecture/v0.1/D03/README.md) · [88 道思考题](docs/architecture/v0.1/D03/questions.md) · [关键实现图解](docs/architecture/v0.1/D03/details.md)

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
- `verify` 检查协作文件、锁清单基本结构、已暂存和未暂存的 Git 差异，调用 `make test`。已有 Go 包时执行 `RP_LIVE=0 go test ./...`，失败会中止检查。`[no test files]` 表示该包尚无测试文件。
- `make doctor` 仅离线检查 D01 三个环境变量是否非空。缺少时列出变量名并非零退出，不影响 D00。即使返回成功也不能证明模型支持工具调用。

<a name="usage"></a>

## 使用教程

以下命令适用于 macOS 的 zsh 和 Linux 的 Bash。请在 RepoPilot 仓库根目录运行，当前目录应有 `go.mod`、`Makefile` 和 `repos.lock`。**已有填好的 `.env` 时，直接从[第 2 步](#run-ask)开始。**

### 1. 首次配置模型

仅在还没有 `.env` 时，从模板创建本地文件。用编辑器填写配置，避免把密钥写进终端历史。

```sh
test -f .env || cp .env.example .env
chmod 600 .env
nano .env
```

在文件中找到下面三项，换成同一模型服务提供的实际值。每行一个赋值，等号两侧不留空格。使用英文单引号可避免 shell 展开值中的 `$` 等字符。

```dotenv
RP_CHAT_BASE_URL='https://example.invalid/compatible-mode/v1'
RP_CHAT_MODEL='替换为模型名称'
RP_CHAT_KEY='替换为该服务的密钥'
```

示例地址不可用。基地址保留服务商要求的路径前缀，去掉末尾的 `/chat/completions`。模型需支持原生工具调用。`.env` 已由 Git 忽略，请勿提交或分享。使用 nano 时，按 Ctrl+O、回车保存，按 Ctrl+X 退出。

<a name="run-ask"></a>

### 2. 在当前终端加载配置并检查

**每次新开终端或修改 `.env` 后，重新执行下面这组命令。** `source` 会执行文件中的 shell 语句，只加载自己维护且可信的 `.env`。下面只显式导出 Chat 所需的三项变量。

```sh
source ./.env &&
  export RP_CHAT_BASE_URL RP_CHAT_MODEL RP_CHAT_KEY &&
  make doctor
```

看到 `变量已设置，未请求模型` 后，在**同一终端**继续。这个检查不联网，只确认三项变量非空。首次接入或切换模型时，可先用 `go run ./cmd/repopilot doctor` 真实探测文本和工具调用能力，可能产生费用。日常提问无需重复探测。

### 3. 查询 Eino 根目录中的 flow

`ask` 会请求真实模型，可能产生费用。模型请求目录工具且授权通过时，应用会匿名访问 GitHub。运行命令无需设置测试开关 `RP_LIVE=1`。

```sh
go run ./cmd/repopilot ask \
  --repo cloudwego/eino \
  --ref 2a53e467b071335fc9010f829f7a9aae76743668 \
  "查询根目录并列出 flow 所在路径"
```

查证成功时，检查 JSON 中的 `status` 为 `answered`、`stop_reason` 为 `complete`，结论包含 `flow/`。结论引用的 `tree` 证据应指向根目录 `.` 和命令中的完整 SHA。后续可以直接换问题，保留同一组仓库和提交参数。

**如果提示缺少三项变量并显示 `exit status 2`**，说明程序在创建模型客户端前就停止了。[配置读取函数](cmd/repopilot/config.go#L11)只读取进程环境，不会自动加载 `.env`。单独执行 `source` 也可能只设置了 shell 内部变量。请核对当前目录、配置文件中的变量名和非空值，再完整执行第 2 步。不要打印密钥排查。

<a name="ask-cli"></a>

## D03 用 ask 查证目录

按[使用教程](#run-ask)加载配置后，可以在同一终端查询 `compose`。每次提问独立运行，最多生成 6 次、执行工具 12 次，默认总时限 120 秒。不会额外运行 `doctor`。

```sh
go run ./cmd/repopilot ask \
  --repo cloudwego/eino \
  --ref 2a53e467b071335fc9010f829f7a9aae76743668 \
  "查询根目录并列出 compose 所在路径"
```

两个必填选项各出现一次，放在一个非空问题之前。仓库和完整提交必须匹配 `repos.lock` 中同一条记录。D03 只核对目录可见的路径事实。查询根目录得到 `compose/` 时，结论写明 `compose/`，证据的 `path` 是实际读取的根目录 `.`，`sha` 是完整提交。

任务启动后，标准输出写一份含 `run_id`、`status`、`stop_reason`、`claims`、`evidence` 和 `unknowns` 的 JSON。标准错误另写运行编号和诊断。启动前校验失败时，标准输出留空。脚本要取得实际退出码，可先执行 `go build -o ./bin/repopilot ./cmd/repopilot`，再用 `./bin/repopilot ask` 加上相同参数。可用 `> answer.json` 单独保存结果。

| 退出码 | 含义 |
| --- | --- |
| 0 | 完整回答，或正常说明证据不足。后者仍需检查 `unknowns`。 |
| 2 | 参数、仓库、提交、清单或模型配置有误。 |
| 3 | 依赖、装配、持续格式错误或答复写入失败。 |
| 4 | 部分回答、取消、超时或预算耗尽。 |
| 5 | 越权或引用核验失败，应停止自动操作。即使同时写入失败也保留 5。 |

正常写入的失败答复仍可能带有已完成轮次的定位。写入报错时结果可能不完整，程序不会重发。第一次 Ctrl+C 请求取消任务。若下游管道持续阻塞，可再次按 Ctrl+C 强制退出，此时不能保证 JSON 完整或收到表中退出码。

不请求外部服务的命令入口测试可运行 `RP_LIVE=0 go test -count=1 -run '^Test(RunAsk|FinishAsk)' ./cmd/repopilot`。

### 离线回放同一轮的两次工具调用

```sh
RP_LIVE=0 go test -count=1 -v -run '^TestAskReplay$' ./cmd/repopilot
```

[回放测试](cmd/repopilot/ask_replay_test.go#L22)从命令分发入口执行同一个问题。模型响应由测试固定，GitHub 响应取自[目录样本](testdata/github/)，HTTP 请求在内存中处理。无需凭据或本地参考仓库。两组都应看到消息数从 2 变为 5，输出的 `compose/` 只引用根目录 `E1`。

- 先查根目录，再查 `compose`。提交、根树和子树各读取一次，两条结果分别携带 `E1` 和 `E2`。
- 连查两次根目录。提交和根树各读取一次，按助手给出的 `call_002`、`call_001` 顺序返回两条结果，共用 `E1`。

提交和根树沿用 D02 的脱敏响应。子树样本按锁定提交的 Git 目录元数据构造，只含文件名、类型、模式和对象编号。换版本时需一起复核树编号、授权和预期清单。

<a name="ask-live"></a>

### 单独验收真实模型的自主查证

先设置上面的三项 Chat 环境变量。下面的命令会向模型服务发送问题和获准展示的工具结果，也会匿名请求 GitHub，可能产生费用。只为本次测试开启联网。

```sh
RP_LIVE=1 go test -count=1 -v -run '^TestAskLive$' ./cmd/repopilot
```

[TestAskLive](cmd/repopilot/ask_live_test.go#L29) 使用同一个问题和锁定提交。它核对模型在 `auto` 下发起调用、工具实际执行、下一次请求携带配对的原始调用和目录证据、最终结论引用该证据。直接猜中仍失败。测试只输出轮次、路径类别、结果码和核验摘要。未开启或缺配置时显示 `SKIP`，只有该用例显示 `PASS` 才算通过。联调失败不会改用固定样本。

## D02 根目录验收

从仓库根目录运行，均无需模型、索引和 GitHub 凭据。两种测试都从 [repos.lock](repos.lock) 取得 Eino 的提交与读取范围，注册并查找 `list_tree`，执行 `{"path":"."}`。预期仅返回一条未截断的根目录证据，提交号与清单一致，可见项为 `README.md`、`adk/`、`components/`、`compose/`、`flow/`、`schema/`。

```sh
# 离线回放。仅请求本地测试服务，make verify 也包含这项检查。
RP_LIVE=0 go test -count=1 -v -run '^TestListTreeReplay$' ./internal/source/github

# 真实验收。新建读取器，向 api.github.com 匿名请求提交和根树。
RP_LIVE=1 go test -count=1 -v -run '^TestListTreeLive$' ./internal/source/github
```

真实测试默认显示 `SKIP`。`-count=1` 避免复用上一次测试结果。显式开启后，超时、限流或证据不符会使测试失败，不会自动回退到回放。两种测试均不改写[脱敏样本](testdata/github/)。变更锁定提交或授权时，需重新核对预期可见项和样本版本。

### 断点调试 Go 单测

用已安装 Go 扩展和 Delve 的编辑器打开仓库根目录。在 [Execute](internal/tools/list_tree.go#L95) 设置断点，从「运行和调试」选择 [UT · list_tree 根目录回放（离线）](.vscode/launch.json)，按 F5。进入 [ReadDir](internal/source/github/tree.go#L67) 创建超时上下文后，断点暂停也会消耗 15 秒的查询期限。

调试任意单测时，在 `*_test.go` 中只选中函数名（例如 `TestTreeCacheWaiters`），选择「UT · 选中的测试函数名（离线）」并按 F5。也可直接选择当前 Go 包或目录树缓存组。只有名称标为「联网」的配置会启用 GitHub 真实验收。

## 开发配置

项目内包统一使用 `xunznux.top/repopilot` 作为导入前缀。本地开发直接使用仓库根目录的 [go.mod](go.mod)，无需配置 DNS。按模块路径远程安装前，需在个人域名上配置指向实际 Git 仓库的 HTTPS `go-import` 元数据，详见 [ADR-003](docs/DECISIONS.md)。

[.env.example](.env.example) 列出各阶段变量。按[使用教程](#usage)向启动进程导出变量，项目不会自动加载 `.env`。不要把凭据粘贴到聊天、终端命令历史或版本库。

D01 需要 `RP_CHAT_BASE_URL`、`RP_CHAT_MODEL`、`RP_CHAT_KEY`。所选服务须支持原生 tools 及按名称强制选择函数。

**仅检查变量是否齐全时运行 `make doctor`。** 完整检查从仓库根目录运行 `go run ./cmd/repopilot doctor`。配置和清单通过后会向所配模型服务顺序发送最多两次请求，可能产生费用。每次请求的超时上限为 30 秒。

1. 读取当前目录的 [repos.lock](repos.lock)，检查版本、仓库名、SHA 格式和路径规则。只做本地检查，未联网确认提交是否存在。
2. 发送“请简短问好。”，省略 `tools` 和 `tool_choice`。要求完整的纯文本回复。失败时停止探测。
3. 用一条独立消息请求查询根目录，声明并按名指定 `list_tree`。要求至少一个调用，逐项检查函数名、非空调用 ID 和可解码为 JSON 对象的参数。清单内容不会发送给模型，探测期间不执行工具。

- 缺失、空串和纯空白都视为未配置。一次列出所有缺失变量名，程序退出码为 `2`。配置齐全但格式无效时也返回 `2`，提示错误字段，隐藏输入值。
- 清单缺失或无效时退出 `2`，不请求模型。版本 1 要求 Eino 和 WeKnora 各出现一次，接受清单内的仓库名及对应的 GitHub HTTPS 仓库地址。SHA 必须是 40 位小写十六进制。
- 同一仓库的 `allow` 规则不能重复或互相覆盖。目录以 `/` 结尾，文件按完整路径授权。例如 `flow/` 和 `flow/xx/` 只能保留需要的一条，`flow/` 和 `flow_extra/` 可以并列。不同仓库可以分别授权 `README.md`。
- `index_include` 省略时继承 `allow`，空数组表示不索引。索引规则只允许在文件名使用 `*`，不得超出读取范围。
- 任一请求失败、回复截断、普通问候意外返回调用或按名探测仅返回文本时，程序退出 `3`。按 Ctrl+C 中断探测时退出 `4`。错误写入标准错误流，标明失败阶段，不回显正文、调用 ID 或参数。
- 全部通过时退出 `0`。标准输出只有一份 JSON，`status` 为 `ok`，`repos` 依照清单顺序列出仓库名和完整 SHA。`model_id` 和 `tool_model_id` 分别来自两次响应，`text_available` 和 `named_tool_available` 均为 `true`。`disabled_capabilities` 中的 `tool_execution` 表示本阶段尚未启用工具执行。
- `go run` 在子程序非零退出时会显示 `exit status N`。脚本如需直接读取程序退出码，请先执行 `go build -o ./bin/repopilot ./cmd/repopilot`，再运行 `./bin/repopilot doctor`。

基地址填写可信服务的 HTTP(S) 地址，例如 `https://example.invalid/compatible-mode/v1`，远程服务建议使用 HTTPS。保留服务商的路径前缀，去掉末尾的 `/chat/completions`，不要包含用户名、密码、查询参数或片段。[模型构造函数](internal/model/client.go) 只使用显式传入的配置，不继承 `OPENAI_*`。请求不跟随重定向，请填写最终服务的基地址。

D02 的 GitHub 读取只使用匿名请求，尚未接入 `RP_GITHUB_TOKEN`。遇到限流时等待额度恢复后再做真实验收。D10 再准备 Embedding、PostgreSQL 16 和 pgvector。

## 交付路线

| 阶段 | 交付目标 |
| --- | --- |
| D01–07 · v0.1 | 原生工具循环、源码与历史查证、5 题基线 |
| D08–14 · v0.2 | AST 和 Markdown 切片、BM25 与向量混合检索、召回对照 |
| D15–21 · v0.3 | 主动查证、上下文管理、单文件核验、研究计划、有限复核与断点恢复 |
| D22–24 · v1.0-a | 全新环境验收、8 道留出题、三类产品报告与故障验证 |
| D25–28 | 优先修复 A，满足门槛才对照检索 DAG |
| D29–30 | 冻结实际版本、演示、闭卷复现与面试 |

`ask` 用于查证。后续的 `research` 用于追溯经验和比较方案，`verify` 用于核验单份脱敏 Go 输入。三者计划共享原生执行循环与版本证据。A 关闭 Graph、MCP 和重排仍应独立运行。[repos.lock](repos.lock) 固定 Eino 和 WeKnora 的版本与范围，没有引入它们的运行时。

## 接手入口

开始一个开发日时，复制[开发日启动 Prompt](docs/TASK_PROMPT.md)开头的两行到新会话。以后在同一份文档里更新任务、验收条件和第一道思考题。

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
