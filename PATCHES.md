# Magpie 补丁与发布台账

由 `python3 scripts/forkctl.py sync` 生成。改动请登记在 [patches.yaml](patches.yaml)。

当前正式生产为 **0.1.7744-p5**，构建 `101be4dfebcbccac6a230fe4cfa16829c14703ee`，镜像 `sha256:5ed138885b24d603cb2dcb68c776898b97b11389f35d3ab2b6e85628e5018dea`。
集成基线为 `v0.1.7744`，提交 `9f6f77c1ec74d525636d44458b4fb5b4c106ed96`。
生产引用只指向构建提交。即时验收后须通过独立十分钟观察，保留原始 ACCEPTED 回执。
[晋级证据](docs/fork/production.json) · [流程](docs/fork/README.md) · [部署报告](docs/fork/evidence/) · [迁移前台账](docs/fork/archive/patches-through-7744-p4.md)

升级时优先采用上游实现。已吸收的增量移除，语义冲突先暂停，功能缺口用回归测试确认。
每轮须在上游与候选各验证 #10412 的两个测试，确认测试实际执行。

| 补丁 | 状态 | 决策 | 回归依据 |
|---|---|---|---|
| whole-reply | active | P2 · #3788 缩小到独立整答时限，流式首字与取消语义保持不变 | `TestNonStreamTimeoutFallsBack`, `TestNonStreamTimeoutClientCancel`, `TestAdminAPIGroupNonStreamTimeout` |
| deadline | active | P3 · 消费客户端预算，覆盖上传和排队，已提交响应不可重放 | `TestRequestBudgetSocketUpload`, `TestRequestBudgetHeader`, `TestAdaptiveCandidateNoReplay` |
| recent-slow | active | P3 · 同优先级慢候选降权，保留费用、过期、速度档及探测 | `TestSmartBudgetedGroupIgnores499`, `TestRecentSlowExpiringPriority`, `TestRecentSlowFastPriority` |
| peer-handoff | active | P5 · 同级优先异源，无显式预算时首次超时后保留 80%，之后至少保留三分之二 | `TestPeerHandoff`, `TestPeerWaitBounds` |
| nested-pace | active | P4 · 子组慢分按路径隔离，尊重置顶、规则与重放限制 | `TestNestedPace`, `TestNestedPaceBoundaries` |
| first-token | active | 首次首字超时退避，保留模型与账号隔离 | `TestSlowStartBackoffToOneHour` |
| chat-tool | active | 工具与思考冲突重试 Responses（源 e6b80acf0） | `TestChatToolConflictResponses` |
| nvidia | active | 同步可选参数并保留等价 reasoning 设置 | `TestNvidiaRedundantReasoningCompatibility` |
| parameter-fallback | active | 明确拒绝参数列表时切换，避免账号误罚 | `TestGroupFailsOverUnsupportedParameterList` |
| tool-limit | active | 工具数超过上游限制时保留完整工具回退 | `TestGroupFailsOverAToolCountLimit` |
| raccoon-chat | active | 折叠重复的推理别名 | `TestRaccoonReasoningRelay` |
| raccoon-schema | active | JSON Schema 绕开不兼容候选，保留原始 schema | `TestRaccoonSchemaGroup` |
| reply-diagnostics | active | 只保留有限响应检查和已提交 HTTP 状态 | `TestProtocolFailureKeepsHTTPStatus` |
| usage-route | active | P5 · 标记中途转交与重试成功，同页关联唯一最终状态，保留原始错误 | `usage-ledger-detail.test.cjs`, `ledger-retried.test.cjs`, `TestSearchRowKeepsRouteAndArchive` |
| route-navigation | active | 从用量进入时展示所选路由 | `usage-routing-visible.test.cjs` |
| wheel-scroll | active | 恢复被打断的像素滚动 | `view-open-wheel.test.cjs` |
| version | active | -pN 版本按上游基础版本比较 | `TestNewerTreatsAProdBuildAsItsBase` |
| queued-model-3213 | active | 上游 #3213 · 明确点名当前模型队列的 5xx 只暂停该模型，保留原有重试、过载与整账号额度判定 | `TestQueuedModelRestsAlone`, `TestQueuedModelScope`, `TestQueuedModelPrecedence`, `TestQueuedModelOnTwoMates`, `TestQueuedModelFallback` |
| claude-fixture-3280 | active | #3280 · 用 printf 原样记录 Claude 测试数据，检查解码后的提示、缓存标记与工作目录说明。仅测试，保留默认 shell 和 xpg_echo 覆盖。 | `TestClaudeClientCacheAbsentUnchanged`, `TestClaudeCodeEnvironmentInAUserTurnIsTheCallers` |
| fixture-compat | active | 保留现有跨环境夹具调整，逐轮核对上游 | `TestAgyShell`, `TestGrokReasoningGoesBackThroughOtherAPIs` |
| docker1 | active | 生产部署事务与回执 | `test_mismatch_preserves_candidate_and_field_diff` |
| governance | active | 分支、登记、监测及晋级工具 | `test_replaced`, `test_unregistered` |
| 10412 | absorbed | 上游已保留 invalid_prompt，升级时双端复验 | `TestLateInvalidPromptKeepsCode`, `TestPolicyRefusalShapes` |
| 3035 | suspended | 遵循上游格式能力与 schema 错误分类 | 升级复评 |
| 3487 | suspended | 不覆盖余额解释 | 升级复评 |
| 3791 | suspended | 499 不计入慢候选惩罚 | 升级复评 |
| cooldown | suspended | 不并行引入另一套休息规则 | 升级复评 |
| 3417 | absorbed | 上游提供重置提前量 | 升级复评 |
| 7864 | absorbed | 沿用上游工具调用 ID 清理 | 升级复评 |
| 7867 | absorbed | 沿用上游 reasoning sampling | 升级复评 |
| plugin-366 | external | 独立插件仓库管理 | 升级复评 |
