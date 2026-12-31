# 0.1.8105 升级复评

从 0.1.7994-p3（75135dbea）与 nightly ba8546027 出发，先快进已登记的 #11920 分支 0fc9e96f6，再用 97ea3a8db 合入 v0.1.8105（05f6df746c057d332bb23a04f0bdbd91ecb66694）。相对 v0.1.7994 新增 212 提交。目标是构建的祖先，反向遗漏数为 0。紧急修复涉及的 Claude schema 实现、第三方库及回归文件与目标相同，五项 TestAnswer 检查通过。

## 构建

- p1 的 8ff163d2d589f7714703b6a8f7f3f80db170c6ba 生成 sha256:3353b927506c40903c704c66543838f232ed59b6189e727260f01a73affd5aac。请求详情的分类器耗时在上游通过、候选失败。未切换，无生产回执。
- p2 构建 e8949256ec106c2a6f08ba7378091e1ab49e111e，原始 git archive 摘要 9938adcf33cc851ed35f78f4cf6b4e41cc454becf58fb863e31c57c1afc57767。Kiri 用独立 Dockerfile，唯一调整为 go build 的 GOMAXPROCS=2。与 p1 相比，76822a52f 删去覆盖共享路由读取的旧代码，保留取消时刷新。f2da855 改用已有 reader 滚动到可点击位置，避免窄屏固定页头挡住按钮。

## 补丁去留

逐项范围与测试见 [台账](../../../PATCHES.md)。执行 python3 -B scripts/check_contributions.py v0.1.8105，检查 8 组贡献、关联 Issue 回复、近期 PR 和目标差异。上游限制维护者开 PR，未对外提交。

| 项目 | 取舍与依据 |
|---|---|
| whole-reply、first-token | 保留独立整答时限与首字退避。合并动态路由的排除项、策略字段和插件未加载状态，保留超时编辑与保存。 |
| deadline、peer-handoff | 保留预算与同级换源。continuation 和 void_more 采用 e207f50e8 的小输出处理，保留有客户端期限时禁止额外尝试的保护。 |
| recent-slow、nested-pace | 保留同级降权、子组路径隔离。上游新增 Dynamic 与现有三种策略的同级排序分开。 |
| chat-tool、nvidia、parameter-fallback、tool-limit | 保留工具和思考冲突时的协议处理、可选参数修复、显式拒绝后的组内切换及完整工具列表。 |
| raccoon-chat、raccoon-schema、queued-model-3213 | 保留推理转发、结构化输出兼容与按模型处理排队。上游本次调整的 Antigravity 配额分类不替代 Qoder 行为。 |
| 11920 | 同一个 input_fallback_test.go 以 go test -overlay 对照 75135dbea 和纯上游，stream、whole、structured 均失败。候选通过，保留已输出后不重放。 |
| reply-diagnostics、usage-route | 保留协议错误、客户端结果、转交与最终状态、尝试链。#10079 中英文双速度采用上游 7d8ef3e3a，继续独立验证重试。 |
| route-navigation、wheel-scroll | 保留选中路由定位和滚动修复。view-open-wheel 使用上游 1578a9649 的 openPage 和清理方式，只附加上下文释放断言。 |
| claude-fixture-3280、fixture-compat | 按 4ec4db8bd 检查普通首条消息无缓存标记，保留 shell 原样写入与 JSON 解码。纯上游 TestClaudeClientCacheAbsentUnchanged 失败，候选通过。保留现有兼容夹具。 |
| version、docker1、governance | 保留生产后缀、双挂载与晋级校验，部署脚本与线上构建一致。 |
| 10412、3417、7864、7867 | 继续使用上游实现。#10412 的 TestLateInvalidPromptKeepsCode 与 TestPolicyRefusalShapes 在纯上游和候选均通过。 |
| 3035、3487、3791、cooldown、plugin-366 | 前四项继续暂停，保留上游格式、余额及冷却规则。插件仍独立维护。 |

## 验证结果

- python3 -B scripts/forkctl.py check 通过。部署入口 bash -n 和 ShellCheck 通过。python3 -B -m unittest discover -v -s scripts -p 'test_*.py' 通过 104 项。go vet -tags nogui ./internal/gateway ./internal/gui ./internal/update 和 CGO_ENABLED=0 go build -tags nogui,grpcnotrace 通过。
- 隔离 HOME，go test -v -count=1 -tags nogui 运行台账用例和关联回归，87 项通过，必查名称全部命中。gateway 与 routes 的定向 -race 通过 16 项。internal/plugin 整包通过。
- go test -short -tags nogui -count=1 -timeout 12m ./... 未全绿。初始候选在 Go 1.27.5 下有 13 个包失败，41 个顶层失败用例均在纯目标复现。对 agent、appdir、claudetui、cli、edit、gui、proc 跑上游整包，其余按失败名复查。涉及文件权限、已装客户端、WSL、Node、OCR、序列化和会话测试。TestKiroCrewSessionAPI、TestSessionReadsRoutes、TestEndProbesThenExitLeavesNothing 两端单跑通过，整包失败。网关整包 720 秒超时，TestGeminiErrorBeforeStreamIsItsStatus 分别单跑约 61 秒通过，不能视为整包通过。Go 1.26.12 下复测 JSON 差异的 6 项、#10412 两项和 #11920 两项，全部通过。p2 未修改 Go 代码。
- Node 和 Playwright 1.60.0 对照 Chromium、WebKit。routing-deciding 40 项与 group-first-token 24 项在修复后全过。usage-ledger-detail 的 Chromium 测试在旧 fork、目标、候选分别通过 5、3、5 项。WebKit 返回原位置的英中断言在目标和候选同为 179 对 210，未解决。view-open-wheel 的三个失败场景单独复测通过，保留整轮曾失败的记录。另运行 click-scroll、ledger-retried、usage-routing-visible、usage-speed-every-row。

## docker1 部署

Kiri 构建镜像 sha256:2dbb85b404daeca4b58f52319d16c1ebdd3a588f58bb89d0c325044bdd3249a2。隔离预验收、生产验收快照无差异，194 个模型、42 个供应商、54 个组。旧版 cooldown 接口未返回数据。general、fast-cheap、ultra 组与调用权限通过核对。隔离容器、卷和临时环境文件已清理。

采用 --accept-only --no-rollback。UTC 05:50:43.206 旧容器停止，05:50:54.355 新容器启动，相隔 11.15 秒。05:51:03 已确认健康及可信 HTTPS 200。保留旧容器和 volume.tar.zst（1,419,814,017 字节，写入时间约 6.9 秒），tar 清单 71,894 项，无独立请求归档文件。旧归档可读，新归档写入独立目录。

UTC 05:52:31 真实推理返回 200 且正文非空，原回执 ACCEPTED，事务成功。group/fast-cheap 共 8 次尝试，6 次 429 和 1 次 75 秒整答超时均为中途转交，最后一次成功，合计 89.163 秒，接近验收 90 秒时限。转发模板由 OnSuccess 触发并成功结束，转发未变。server-init 的 kiri_health.py --remote docker1 通过。

独立观察从 UTC 05:52:49 开始，602.248 秒内 11 次采样均为相同容器及镜像、运行中、健康、零重启、无 OOM，工作站 HTTPS 均为 200。详见[晋级记录](../../production.json)。即时验收后按 UTC 05:52:32 至 06:02:58 的用量记录核对，38 条最终 200，2 条客户端取消（499）。4 次 504、2 次 429 是转交尝试，所属请求最终均为 200。部分请求仍慢，最长一条成功请求约 157 秒。
