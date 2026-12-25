# Git 工作流

## 开始一项任务

先看 `git status --short --branch`、`git log -1 --oneline`、`git diff --stat` 和 `git diff --cached --stat`。工作区有改动时先分清归属，保留未提交文件。继续原任务就沿用当前分支，不自动清理、暂存或重置他人修改。

独立任务从已验证的 main 开短分支，记录起始提交和已有改动。以下示例用于工作区干净且已开始 D01 的情况。

```sh
git switch main
git rev-parse HEAD
git switch -c feat/d01-model-protocol
```

分支按用途使用 `feat/`、`fix/`、`docs/` 或 `chore/`，附任务号和简短主题。一次提交只解决一个问题，提交示例为 `test(D01): 覆盖工具调用缺少 ID 的响应`。

## 审查与合并

1. 单步对照记录的起点执行 `git diff <起始提交>`，另用 `git status --short` 清点未跟踪文件。逐文件 `git add -- <路径>`，检查 `git diff --cached`。排除密钥、本地样例、原始会话和构建产物。
2. 跑 `make verify` 及当天专项验收。把结果、失败和未测项写回 [进度](PROGRESS.md)，重要取舍写入 [决策](DECISIONS.md)。审查最终差异后提交。
3. 分支累计审查看 `git log --oneline main..HEAD` 和 `git diff main...HEAD`，未提交部分单列。本地线性历史审查通过后可在 main 执行 `git merge --ff-only <分支>`，再复测。无法快进时先检查分叉原因。远端协作按仓库 PR 规则，未经明确授权不推送、不发布。

## 里程碑与回退

D07、D14、D21、D24 验收通过后分别关联 v0.1、v0.2、v0.3、v1.0-a，标签指向可复现提交，附运行命令、快照和限制。D00 不打产品标签。A+ 用独立的 `feature/graph` 分支，保留可检出的 A。

回看旧版可用 `git worktree add --detach <新目录> <提交或标签>`。需撤销已合并改动时先评估影响，再在修复分支用 `git revert <提交>` 并重跑验收。避免改写共享历史。
