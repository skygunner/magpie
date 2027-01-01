# Magpie fork 维护入口

当前补丁见 [PATCHES.md](../../PATCHES.md)，源清单为 [patches.yaml](../../patches.yaml)。[正式生产记录](production.json) 绑定实际构建、镜像与观察证据。历史迁移前的逐轮说明见 [归档](archive/patches-through-7744-p4.md)。旧部署流程仅供追溯。

Hindsight 扩展已迁至 [skygunner/hindsight-extensions](https://github.com/skygunner/hindsight-extensions)。本分支保留 [B1 历史记录](evidence/2026-12-29-hindsight-long/README.md) 供追溯。扩展变更和回归测试在独立项目维护，网关自身的修改仍按本仓库流程处理。

## 入口与分工

| 工作位置或引用 | 用途 |
|---|---|
| `~/Projects/magpie` | 唯一日常入口。默认分支为 `integration/nightly`。日常开发在此切分支，归档证据和台账也在此维护。 |
| `main`、`upstream/main` | 上游跟踪用途，无本地补丁。实际基线以核实过的上游标签与提交为准。 |
| `fix/*`、`feat/*` | 在干净目录用 `git switch -c` 开任务分支。验收后快进集成。 |
| `candidate/<version>` | 在源码门通过后冻结候选，记录构建 SHA。记录提交可以随后前进。 |
| `refs/heads/production/stable` | 最近正式晋级的构建。旧 `refs/tags/production/stable` 永久保留，禁止使用歧义短名。 |
| `refs/tags/deployed/<version>` | 只创建一次，指向该轮构建。旧 prod 系列仅供追溯。 |

### 准备集成

工作站上从 `~/Projects/magpie` 进入。先确认当前目录干净且没有其他进程在此工作。有未提交内容就保留现场。主工作树直接持有 `~/Projects/magpie/.git`。用 `git rev-parse --path-format=absolute --git-common-dir` 核实位置。历史目录无需重建，私有部署记录和请求样本保留在仓库外。

普通修复使用 `git switch -c fix/<name> integration/nightly`。只有多 Agent 并发、工作区已占用或必须同时跑基线与候选时才在 `~/.cache/magpie-worktrees/` 创建临时工作树。确认已交接、没有进程占用且没有遗留文件后，用 `git worktree remove` 收回自己创建的工作树，保留分支。

需要 Git、Python 3.11+、PyYAML、gh 和已配置的 upstream 与 origin。以下示例中 VERSION 是已选上游版本，不含 v。

```bash
git status -sb
git worktree list
git switch integration/nightly
python3 -B scripts/forkctl.py status
python3 -B scripts/watch_magpie.py
git fetch --no-tags upstream "refs/tags/v$VERSION:refs/tags/v$VERSION"
git rev-parse "refs/tags/v$VERSION^{commit}"
git switch -c "integrate/$VERSION" integration/nightly
git merge --no-ff --no-commit "refs/tags/v$VERSION"
```

先复核目标 SHA、上游提交、相关 Issue/PR 和贡献规则。对每个冲突检查调用方、同输入断言与真实行为。已吸收的补丁移除，语义冲突先暂停，保留经过验证的差异。同一时间需要纯上游对照时才另开临时工作树。不要对生产分支执行 rebase。修复分支同样从集成线分出，和正在运行的 Agent 隔离。

### 变更与门禁

1. 提交源码和针对性测试。每项在 `patches.yaml` 登记唯一 ID、决策、受影响文件、测试文件或函数、检索词和可追溯的提交。共享文件可属于多项。老 ID 退役时保留并改状态。升级还需更新 upstream 与 commit。测试符号使用 `路径#函数名`。记录历史依据时只列本分支的祖先提交，移植来源写入 reason。
2. 执行 `python3 -B scripts/forkctl.py check` 定位遗漏。确认所有受影响项后运行 `python3 -B scripts/forkctl.py sync --reviewed ID1 ID2`。钉住的上游改变时逐项复评全部 ID。提交清单、`docs/fork/patch-lock.json` 和 `PATCHES.md`。生成物不要手改。脚本对比相对上游的最终文件及 blob，无法只凭 Git 判断某个函数的行为。
3. 干净工作树执行 check、`python3 -B scripts/test_forkctl.py`、`python3 -B scripts/test_production_gate.py`、`python3 -B scripts/test_deploy_docker1.py`。升级时验证部署入口语法、ShellCheck、相应 Go、竞态、插件与 UI 回归。PyYAML 只用于维护工具。检查测试存在不等于运行通过。#10412 必须在两端实际运行 TestLateInvalidPromptKeepsCode 与 TestPolicyRefusalShapes。UI 的 BASE_REF 使用目标上游标签。插件测试使用与 Magpie 要求一致的 Bun。
4. 验收完毕，确认工作区干净后执行 `git switch integration/nightly`，再执行 `git merge --ff-only "integrate/$VERSION"`。若集成线已前进，在任务工作树合入最新集成线并重新验证。任何失败均先查明原因。冻结候选并保存源码归档和 SHA-256。不要从私有工作目录或脏树直接构建。

### 正式晋级

在授权的生产切换前执行独立容器预验收，使用已测入口、锁、停机备份、完整 ID、预审快照及 `--accept-only --no-rollback`。遇到失败保留现场，通知所有者，在新版本前向修复。每次尝试都在 [evidence](evidence/) 留脱敏说明。原始资料留在私有目录，禁止提交密钥、请求、配置或原始日志。

docker1 使用 Kiri，主卷 magpie-config 挂载到 /config。请求归档单独从
/mnt/docker-data/magpie-request-archive 读写挂载到 /config/magpie/request-archive。
首次分离才使用 --split-archive 和 --no-rollback。停止唯一写入者后同盘重命名，
后续升级自动沿用挂载。主卷下的同名目录必须为空。恢复旧版也要重建双挂载，
不要直接启动分离前的单卷容器。旧备份中的归档不可覆盖当前目录。

停机备份只打包主卷，文件为 volume.tar.zst，使用 zstd -1 -T2，启动前用
tar -tf 校验。隔离恢复时先把主卷解包到空卷，检查 UID 和权限，再挂载独立归档。
旧版 volume.tgz 继续保留。新备份不含历史请求归档，归档仍由应用按容量淘汰。


入口返回成功后，在干净的 `integration/nightly` 分支执行以下命令。RELEASE 含 -pN，BUILD 是完整构建提交，RUN 为私有轮次目录。按工作站升级说明保留 remote、image、source.tar.gz、build.exit、smoke.exit。Docker 主机同一目录保留 source.tar.gz 和 build.log，部署单元名与远程目录末级相同。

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

### 上游反馈

先检查上游 README 和相同 Issue。以核实过的上游提交单独建 `fix/*`，提交最小范围的改动并独立复测。对外操作需要授权。当前上游限制社区直接开 PR，在自有 fork 推送修复分支并确认远端 SHA 后，优先在已有 Issue 回帖，必要时再新开 Issue。仅附公开复现步骤、对照结果和提交链接，避免混入生产分支、私有日志或本地治理。

### 日常监测

在 `integration/nightly` 上将 `scripts/review-nightly.sh` 安装到 `~/.local/libexec/magpie-review-nightly`。定时器从仓库外调用已审查的副本，唯一位置参数为 `~/Projects/magpie`。更新启动脚本后同步安装。当前目录在其他分支或有改动时，脚本临时检出本地集成提交，检查结束后收回。不会切换用户分支或暂存用户文件。

工作站用户定时器 `magpie-upstream-review.timer` 生成 `~/.local/state/magpie-rounds/upstream.md`。扫描上游主线、最新数字标签、最近更新的最多 300 条 Issue/PR 标题、同路径变化、冲突预演，以及本地和远端生产引用与实机差异。仅抓取对象至专用监测引用，不自动合并、切换或发布。报告变化时尝试桌面通知。上游标签和关键词命中不等于正式发布或已吸收。发生网络或认证错误时查看用户服务日志，保留最近一次成功报告。

## 上游贡献复评

每次升级固定目标 release 后、合并前，在仓库根目录执行以下只读复评（TARGET 为已核实的目标 tag 或完整 SHA）。缺少贡献提交时先获取对应 origin/fix 分支。

    python3 -B scripts/check_contributions.py "$TARGET"

逐条核对 patches.yaml 的 contributions、Issue 最新回复、目标源码和测试。脚本成功只表示完成扫描。未知、关闭、祖先命中、文件未变都不能单独证明等价。对改写、拆分和部分吸收逐行为检查。#10079 仅直接对应首提交，后续展示独立判定。

使用相同隔离夹具对照旧 fork、纯目标上游及去掉重复实现的候选，覆盖 verify、关联 ID 的 tests、负例和相关回归。记录目标 SHA、替代提交、命令、结果和剩余差异到 docs/fork/evidence。通过后在候选移除重复实现，完整覆盖且无剩余职责才将原 ID 标为 absorbed，保留历史和贡献映射。部分覆盖缩小 active 范围，失败或证据不足保留并报告。提交源码后按既有 sync --reviewed 流程重生成台账和锁，提交并运行 check。不得自动删除贡献分支或晋级生产。
