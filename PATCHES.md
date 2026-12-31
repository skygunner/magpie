# Magpie 补丁与发布台账

由 `python3 scripts/forkctl.py sync` 生成。改动请登记在 [patches.yaml](patches.yaml)。

当前正式生产为 **0.1.8105-p2**，构建 `e8949256ec106c2a6f08ba7378091e1ab49e111e`，镜像 `sha256:2dbb85b404daeca4b58f52319d16c1ebdd3a588f58bb89d0c325044bdd3249a2`。
集成基线为 `v0.1.8105`，提交 `05f6df746c057d332bb23a04f0bdbd91ecb66694`。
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
| reply-diagnostics | active | 只保留有限响应检查和已提交 HTTP 状态 | `TestProtocolFailureKeepsHTTPStatus`, `TestReplyWritersSayWhatIsBeneath` |
| usage-route | active | P5 · 标记中途转交与重试成功，同页关联唯一最终状态，保留原始错误 | `usage-ledger-detail.test.cjs`, `ledger-retried.test.cjs`, `routing-deciding.test.cjs`, `TestSearchRowKeepsRouteAndArchive` |
| route-navigation | active | 从用量进入时展示所选路由 | `usage-routing-visible.test.cjs` |
| wheel-scroll | active | 恢复被打断的像素滚动，沿用上游 1578a9649 的页面导航 | `view-open-wheel.test.cjs` |
| version | active | -pN 版本按上游基础版本比较 | `TestNewerTreatsAProdBuildAsItsBase` |
| queued-model-3213 | active | 上游 #3213 · 明确点名当前模型队列的 5xx 只暂停该模型，保留原有重试、过载与整账号额度判定 | `TestQueuedModelRestsAlone`, `TestQueuedModelScope`, `TestQueuedModelPrecedence`, `TestQueuedModelOnTwoMates`, `TestQueuedModelFallback` |
| claude-fixture-3280 | active | #3280 · 用 printf 原样记录 Claude 测试数据，检查解码后的提示、普通请求无缓存标记（4ec4db8bd）与工作目录说明。仅测试，保留默认 shell 和 xpg_echo 覆盖。 | `TestClaudeClientCacheAbsentUnchanged`, `TestClaudeCodeEnvironmentInAUserTurnIsTheCallers` |
| fixture-compat | active | 保留现有跨环境夹具调整，逐轮核对上游 | `TestAgyShell`, `TestGrokReasoningGoesBackThroughOtherAPIs` |
| docker1 | active | 保留 magpie_net 和独立请求归档挂载，停机时只用 zstd 备份主卷 | `test_mismatch_preserves_candidate_and_field_diff`, `test_preserve_magpie_network`, `test_archive_split_and_next_backup`, `test_existing_archive_remains_mounted`, `test_split_rejects_existing_destination_before_stop` |
| governance | active | 分支、登记、监测及晋级工具 | `test_replaced`, `test_unregistered` |
| 10412 | absorbed | 上游已保留 invalid_prompt，升级时双端复验 | `TestLateInvalidPromptKeepsCode`, `TestPolicyRefusalShapes` |
| 11920 | active | Responses 组内遇到 Command Code 仅指向 input 的通用拒绝时，安全可重放的请求交给下一候选，原账号不冷却 | `TestGroupUnnamedInputFallback`, `TestGroupUnnamedInputAfterOutput` |
| 3035 | suspended | 遵循上游格式能力与 schema 错误分类 | 升级复评 |
| 3487 | suspended | 不覆盖余额解释 | 升级复评 |
| 3791 | suspended | 499 不计入慢候选惩罚 | 升级复评 |
| cooldown | suspended | 不并行引入另一套休息规则 | 升级复评 |
| 3417 | absorbed | 上游提供重置提前量 | 升级复评 |
| 7864 | absorbed | 沿用上游工具调用 ID 清理 | 升级复评 |
| 7867 | absorbed | 沿用上游 reasoning sampling | 升级复评 |
| plugin-366 | external | 独立插件仓库管理 | 升级复评 |

## 上游贡献跟踪

贡献仅覆盖相关 ID 的部分行为。按[升级复评](docs/fork/README.md)逐项验证。

- [#3788](https://github.com/yetone/magpie/issues/3788#issuecomment-8131549974) · whole-reply · [fix/3788-whole-reply-timeout](https://github.com/skygunner/magpie/tree/fix/3788-whole-reply-timeout) · [05849030c](https://github.com/skygunner/magpie/commit/05849030c8be36fdc98d498664c73487e70c5c1b), [b29694ba0](https://github.com/skygunner/magpie/commit/b29694ba08d905988d762b69262397832b8236df), [c157184bc](https://github.com/skygunner/magpie/commit/c157184bc372f08dd3c379abe3c1a815c8beedfa) · 整答超时、取消、提交边界、OTLP和编辑器
- [#10079](https://github.com/yetone/magpie/issues/10079#issuecomment-8131550358) · usage-route · [fix/usage-retry-outcomes](https://github.com/skygunner/magpie/tree/fix/usage-retry-outcomes) · [2360847d9](https://github.com/skygunner/magpie/commit/2360847d9d9d913eec57b90a60085f3ebd8b56c6), [b854c2542](https://github.com/skygunner/magpie/commit/b854c2542ea52d4184372ba777d50f74616a86b7) · 7d8ef3e3a 已覆盖中英文双速度断言。独立验证重试和客户端处理展示
- [#11734](https://github.com/yetone/magpie/issues/11734) · deadline · [fix/client-request-deadline](https://github.com/skygunner/magpie/tree/fix/client-request-deadline) · [5240c719a](https://github.com/skygunner/magpie/commit/5240c719a9479e76658020f87a05701baebb5ae5) · 上传、排队、重试共享预算，剥离头且不延长父截止时间
- [#11735](https://github.com/yetone/magpie/issues/11735) · peer-handoff · [fix/timeout-provider-tie](https://github.com/skygunner/magpie/tree/fix/timeout-provider-tie) · [5e27516a6](https://github.com/skygunner/magpie/commit/5e27516a6c0edb2724d296f696a3d7d08a68bb1e) · Smart同级换供应商，手动顺序与已提交流不变
- [#9639](https://github.com/yetone/magpie/issues/9639#issuecomment-8136669727) · recent-slow, nested-pace · [fix/scoped-slow-ties](https://github.com/skygunner/magpie/tree/fix/scoped-slow-ties) · [966154d9f](https://github.com/skygunner/magpie/commit/966154d9f9538ccd1048b4bdc5b016e43ddc3009) · 三策略优先级、路径隔离、恢复及启用条件
- [#2670](https://github.com/yetone/magpie/issues/2670#issuecomment-8136668862) · chat-tool · [fix/isolate-tools-conflict](https://github.com/skygunner/magpie/tree/fix/isolate-tools-conflict) · [0e6e839f3](https://github.com/skygunner/magpie/commit/0e6e839f31e4ef376d8936936184cdc9bcb9557c) · 工具冲突后普通Chat不改道，保留仅Chat回退
- [#3948](https://github.com/yetone/magpie/issues/3948#issuecomment-8136669302) · reply-diagnostics · [fix/protocol-reply-evidence](https://github.com/skygunner/magpie/tree/fix/protocol-reply-evidence) · [8d6788730](https://github.com/skygunner/magpie/commit/8d67887306f7576eba0ca5f1dd546b39935581e7) · 畸形200记协议错误，保留响应，截断和流式不误判
- [#11920](https://github.com/yetone/magpie/issues/11920#issuecomment-8207058653) · 11920 · [fix/command-code-input-fallback](https://github.com/skygunner/magpie/tree/fix/command-code-input-fallback) · [24a848ad7](https://github.com/skygunner/magpie/commit/24a848ad71634e1249b099a9f0d35342e1c84936) · 400 和 422 组内切换、账号不冷却、透传与有状态请求保护、部分输出后不重放
