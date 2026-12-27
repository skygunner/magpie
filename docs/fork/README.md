# Magpie fork 维护入口

当前补丁见 [PATCHES.md](../../PATCHES.md)，源清单为 [patches.yaml](../../patches.yaml)。[正式生产记录](production.json) 绑定实际构建、镜像与观察证据。历史迁移前的逐轮说明见 [归档](archive/patches-through-7744-p4.md)。旧部署流程仅供追溯。

## 入口与分工

| 工作位置或引用 | 用途 |
|---|---|
| `~/Projects/magpie-fix` | 共用 Git 仓库，可能停留在旧修复分支。保留用户的暂存区和本地工作。 |
| `~/Projects/magpie` | 旧工作台和说明入口。 |
| `~/Projects/magpie-integration` | 固定工作树，维护 `integration/nightly`、台账和部署证据。 |
| `main`、`upstream/main` | 上游跟踪用途，无本地补丁。实际基线以核实过的上游标签与提交为准。 |
| `fix/*`、`feat/*` | 每个 Agent 单独分支与工作树。任务完成并验收后再集成。 |
| `candidate/<version>` | 在源码门通过后冻结候选，记录构建 SHA。记录提交可以随后前进。 |
| `refs/heads/production/stable` | 最近正式晋级的构建。旧 `refs/tags/production/stable` 永久保留，禁止使用歧义短名。 |
| `refs/tags/deployed/<version>` | 只创建一次，指向该轮构建。旧 prod 系列仅供追溯。 |

### 准备集成

从固定工作树运行。需要 Git、Python 3.11+、PyYAML、gh 和已配置的 upstream 与 origin。以下示例中 VERSION 是已选上游版本，不含 v。

```bash
git worktree list
python3 -B scripts/forkctl.py status
python3 -B scripts/watch_magpie.py
git fetch --no-tags upstream "refs/tags/v$VERSION:refs/tags/v$VERSION"
git rev-parse "refs/tags/v$VERSION^{commit}"
git worktree add -b "integrate/$VERSION" "$HOME/.cache/magpie-worktrees/integrate-$VERSION" refs/heads/integration/nightly
cd "$HOME/.cache/magpie-worktrees/integrate-$VERSION"
git merge --no-ff --no-commit "refs/tags/v$VERSION"
```

先复核目标 SHA、上游提交、相关 Issue/PR 和贡献规则。对每个冲突检查调用方、同输入断言与真实行为。已吸收的补丁移除，语义冲突先暂停，保留经过验证的差异。纯上游对照使用额外的干净工作树。不要对生产分支执行 rebase。修复分支同样从集成线分出，和正在运行的 Agent 隔离。

### 变更与门禁

1. 提交源码和针对性测试。每项在 `patches.yaml` 登记唯一 ID、决策、受影响文件、测试文件或函数、检索词和可追溯的提交。共享文件可属于多项。老 ID 退役时保留并改状态。升级还需更新 upstream 与 commit。测试符号使用 `路径#函数名`。记录历史依据时只列本分支的祖先提交，移植来源写入 reason。
2. 执行 `python3 -B scripts/forkctl.py check` 定位遗漏。确认所有受影响项后运行 `python3 -B scripts/forkctl.py sync --reviewed ID1 ID2`。钉住的上游改变时逐项复评全部 ID。提交清单、`docs/fork/patch-lock.json` 和 `PATCHES.md`。生成物不要手改。脚本对比相对上游的最终文件及 blob，无法只凭 Git 判断某个函数的行为。
3. 干净工作树执行 check、`python3 -B scripts/test_forkctl.py`、`python3 -B scripts/test_production_gate.py`、`python3 -B scripts/test_deploy_docker1.py`。升级时验证部署入口语法、ShellCheck、相应 Go、竞态、插件与 UI 回归。PyYAML 只用于维护工具。检查测试存在不等于运行通过。#10412 必须在两端实际运行 TestLateInvalidPromptKeepsCode 与 TestPolicyRefusalShapes。UI 的 BASE_REF 使用目标上游标签。插件测试使用与 Magpie 要求一致的 Bun。
4. 在固定工作树执行 `git merge --ff-only integrate/$VERSION`。若集成线已前进，在任务工作树合入最新集成线并重新验证。任何失败均先查明原因。冻结候选并保存源码归档和 SHA-256。不要从私有工作目录或脏树直接构建。

### 正式晋级

在授权的生产切换前执行独立容器预验收，使用已测入口、锁、停机备份、完整 ID、预审快照及 `--accept-only --no-rollback`。遇到失败保留现场，通知所有者，在新版本前向修复。每次尝试都在 [evidence](evidence/) 留脱敏说明。原始资料留在私有目录，禁止提交密钥、请求、配置或原始日志。

入口返回成功后，从干净的固定工作树执行以下命令。RELEASE 含 -pN，BUILD 是完整构建提交，RUN 为私有轮次目录。按工作站升级说明保留 remote、image、source.tar.gz、build.exit、smoke.exit。Docker 主机同一目录保留 source.tar.gz 和 build.log，部署单元名与远程目录末级相同。

```bash
python3 -B scripts/production_gate.py observe "$RELEASE" "$BUILD" "$RUN"
python3 -B scripts/production_gate.py record "$RELEASE" "$BUILD" "$RUN"
python3 -B scripts/forkctl.py sync
git add docs/fork/production.json PATCHES.md
git diff --cached --check
git commit -m "release: record $RELEASE production evidence"
python3 -B scripts/production_gate.py promote "$RELEASE" "$BUILD" "$RUN"
python3 -B scripts/forkctl.py status
```

observe 一次写入全新 observation.log，已有观察日志用 verify。record 生成脱敏记录。promote 再核对 Docker 主机、真实推理、事务成功退出、ACCEPTED 回执、源归档、11 个间隔约一分钟且跨度至少 600 秒的样本及实时 HTTPS。所有样本须为同一容器和镜像，健康、零重启、无 OOM、可信 HTTPS 200。通过后本地原子更新分支及标签。保留真实回执，独立观察无需改写为内置 PASSED。检查日志错误和跨进程验收结果，部署授权与发布授权分开。

仅在获准同步 GitHub 后运行。先校验 origin、远端基线、拟公开内容及自动工作流。非快进或已有异名同版本标签冲突时停止，不强推。

```bash
git -c push.followTags=false push --atomic origin refs/heads/integration/nightly:refs/heads/integration/nightly refs/heads/production/stable:refs/heads/production/stable "refs/tags/deployed/$RELEASE:refs/tags/deployed/$RELEASE"
git ls-remote --refs origin refs/heads/integration/nightly refs/heads/production/stable "refs/tags/deployed/$RELEASE"
```

### 日常监测

工作站用户定时器 `magpie-upstream-review.timer` 生成 `~/.local/state/magpie-rounds/upstream.md`。扫描上游主线、最新数字标签、最近更新的最多 300 条 Issue/PR 标题、同路径变化、冲突预演，以及本地和远端生产引用与实机差异。仅抓取对象至专用监测引用，不自动合并、切换或发布。报告变化时尝试桌面通知。上游标签和关键词命中不等于正式发布或已吸收。发生网络或认证错误时查看用户服务日志，保留最近一次成功报告。
