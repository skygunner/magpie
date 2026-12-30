# #11920 · Responses 组内输入拒绝

[上游报告](https://github.com/yetone/magpie/issues/11920)和[修复回复](https://github.com/yetone/magpie/issues/11920#issuecomment-8207058653)均已回读。上游基线为 `b2671372a678645b4c1df83fad28d7b3a9208fec`，[独立提交](https://github.com/skygunner/magpie/commit/24a848ad71634e1249b099a9f0d35342e1c84936) 只含网关代码、测试和路由说明。fork 从 `ba85460272a9970e77cec228f20621b2071db433` 分出，源码提交为 `ec6604567649cbc8654e598f6c82fc38c9ddefea`。本轮未部署。

## 行为和边界

普通工具轮次在第一成员收到 Command Code 的通用 `invalid_value` 或 `invalid_request_error`，只点名 `input`。原行为直接结束请求。无法据此推断上下文超限。#5181 涉及压缩，#9908 涉及单端点重试。这里保留原有修复顺序，只在仍有下一候选时沿用 `failShape` 分支，保留失败成员的状态码且不冷却账号。详见[路由说明](../../../subsystems/gateway-routing.md)。

限于尚未交付的 Responses 组请求，检查 HTTP 400/422、现有两个拒绝判定和重放条件。保留明确的透传规则、固定路由和严格亲和。fork 复用 `canRetryInference` 和 `noReplay`，并检查可能覆盖工具列表的额外字段。纯上游没有这两个 fork 函数，独立补丁在本地判断重放条件。升级时用相同测试核对两条路径。

## 验证

- Linux x86_64，Go 1.26.12，两个本地模拟上游。对纯上游和 fork 各自只加[同一份用例](../../../../internal/gateway/input_fallback_test.go)，流式 400、整答 422 和结构化 400 均失败，第一成员调用一次，第二成员零次。修复后各调用一次，返回 200，首成员无冷却。已覆盖具体原因、其他字段、普通非法输入、透传、存储、后台任务、会话、前序响应、托管工具和已输出正文。未重放用户请求。
- 上游修复分支定向回归通过 74 项（含子测试）。固定版本 v0.1.7994 和 fork 均执行 #10412 两项保护回归。fork 复核 67 个顶层测试（gateway 64、gui 1、routes 2），含子测试共 179 项，无跳过或失败。
- 现有 10 项登记共享 gateway.go。queued-model-3213 因共享路由文档也更新指纹，其模型队列逻辑未变。已逐项核对所登记用例。保留原超时、预算、同级选路、工具兼容与错误显示策略。

从仓库根目录复核。第一条用于固定版本，第二条用于独立修复，第三条用于 fork 候选。

```sh
GOTOOLCHAIN=go1.26.12 go test ./internal/gateway -count=1 -run '^Test(LateInvalidPromptKeepsCode|PolicyRefusalShapes)$' -v
GOTOOLCHAIN=go1.26.12 go test ./internal/gateway -count=1 -run '^Test(GroupUnnamedInput.*|GroupFailsOver.*|UnsupportedParameterListEscaped|LateInvalidPromptKeepsCode|PolicyRefusalShapes|UnnamedRefusal.*|CommandCodeSubagentTurnTranslated|CodexCompactCommandCodeInput|PassCodesReachTheAgentAtOnce|ListedCodesAskAgainButNoRefusal|ProviderRetryRulesOverSettings|InputItemRefusalWordings|UnsupportedInputItemTranslated|InputTypeWhitelistTurnTranslated|GroupFirstTokenFailsOver|NonStreamTimeout.*|AdaptiveCandidateHandoff)$' -v
GOTOOLCHAIN=go1.26.12 go test ./internal/gateway ./internal/gui ./internal/routes -count=1 -run '^Test(GroupUnnamedInput.*|QueuedModel.*|GroupFailsOver.*|UnsupportedParameterListEscaped|LateInvalidPromptKeepsCode|PolicyRefusalShapes|UnnamedRefusal.*|CommandCodeSubagentTurnTranslated|CodexCompactCommandCodeInput|PassCodesReachTheAgentAtOnce|ListedCodesAskAgainButNoRefusal|ProviderRetryRulesOverSettings|InputItemRefusalWordings|UnsupportedInputItemTranslated|InputTypeWhitelistTurnTranslated|GroupFirstTokenFailsOver|NonStreamTimeout.*|AdaptiveCandidateHandoff|NonStreamTimeoutFallsBack|NonStreamTimeoutClientCancel|AdminAPIGroupNonStreamTimeout|RequestBudgetSocketUpload|RequestBudgetHeader|AdaptiveCandidateNoReplay|SmartBudgetedGroupIgnores499|RecentSlowExpiringPriority|RecentSlowFastPriority|PeerHandoff|PeerWaitBounds|NestedPace|NestedPaceBoundaries|SlowStartBackoffToOneHour|ChatToolConflictResponses|NvidiaRedundantReasoningCompatibility|RaccoonSchemaGroup|ProtocolFailureKeepsHTTPStatus|ReplyWritersSayWhatIsBeneath)$' -json
```
