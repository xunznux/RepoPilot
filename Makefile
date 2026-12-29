.PHONY: help setup doctor test verify

help:
	@echo 'setup   检查本地工具与 Go Module'
	@echo 'doctor  检查 D01 环境变量是否齐全（离线）'
	@echo 'test    运行离线 Go 测试，无包时明确跳过'
	@echo 'verify  检查工程文件、锁清单、Git 差异和 Go 测试'

setup:
	@git --version
	@go version
	@command -v curl >/dev/null
	@curl --version | head -1
	@jq --version
	@test go.mod -ef "$$(go env GOMOD)" || { echo '请在 Go 模块根目录运行'; exit 1; }
	@go list -m

doctor: setup
	@missing=0; for name in RP_CHAT_BASE_URL RP_CHAT_MODEL RP_CHAT_KEY; do \
		if ! printenv "$$name" | grep -q '[^[:space:]]'; then \
			echo "缺少 $$name"; missing=1; \
		fi; \
	done; \
	test "$$missing" = 0 && echo '变量已设置，未请求模型'

# verify 复用此目标。即使终端导出了 RP_LIVE=1，本地回归也不应发起真实请求。
test:
	@packages=$$(go list ./...) || exit 1; \
	if test -z "$$packages"; then \
		echo 'SKIP 无 Go 包，未执行 go test'; \
	else \
		RP_LIVE=0 go test ./...; \
	fi

verify: setup test
	@for file in AGENTS.md README.md docs/PROGRESS.md docs/DECISIONS.md \
		docs/GIT_WORKFLOW.md .agents/skills/task-bootstrap/SKILL.md .gitignore .env.example; do \
		test -s "$$file" || { echo "缺失或为空 $$file"; exit 1; }; \
	done
	@jq -es 'length == 1 and .[0].schema_version == 1' repos.lock >/dev/null \
		|| { echo '请检查 repos.lock 的 JSON 和 schema_version'; exit 1; }
	@jq -e '[.repos[].repo | ltrimstr("https://github.com/")] | sort == ["Tencent/WeKnora","cloudwego/eino"]' repos.lock >/dev/null \
		|| { echo '请检查 repos.lock 的两个仓库名'; exit 1; }
	@jq -e 'all(.repos[]; (.sha | test("^[0-9a-f]{40}$$")) and (.allow | type == "array" and length > 0))' repos.lock >/dev/null \
		|| { echo '请检查 repos.lock 的 SHA 和 allow 列表'; exit 1; }
	@git diff --check
	@git diff --cached --check
	@echo 'OK 本地工程检查完成，未调用外部服务'
