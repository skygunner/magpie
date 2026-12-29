# Hindsight 记忆整合专用路由

2026-12-29 UTC。当前为 [B1 流式生产试运行](b1-trial.md)，沿用方案 A 的专用组。下文记录切换至 B1 前的非流式配置与基线。Magpie 0.1.7994-p3 和 Hindsight 1.4.1 均沿用原镜像。这是运行配置记录，不改变正式构建引用。

## 方案 A 的变更与边界

Hindsight 使用 `openai-responses`。仅为记忆整合设置如下环境变量。

```diff
+HINDSIGHT_API_CONSOLIDATION_LLM_MODEL=group/hindsight-long
```

1.4.1 的 `engine/consolidation/consolidator.py` 中，`consolidation` 和 `consolidation_dedup` 都取 `_consolidation_llm_config`，所以两者一起切换，作用于实例内各库。提取、反思、页面刷新仍使用 `group/smart-split`。保留每次上游尝试 240 秒的上限和实例配置的并发 4。重试另行计时。只重建了 Hindsight，健康接口约 56 秒不可用。Compose 文件、镜像和数据挂载均未改变。

Magpie 采用 `order`，整答时限 `nonStreamTimeout=90` 秒，流式首内容时限 `firstToken=34` 秒。方案 A 的请求为非流式。B1 使用 34 秒首内容预算，收到有效进展后由扩展实施 90 秒无进展超时。无显式客户端预算时，可安全重放且还有可用后备的普通候选，在连续超时后依次获得约 90、72、60 秒。最后一个候选、已提交响应及显式预算另有规则。前三段合计 222 秒，调度也需要时间，240 秒内未必走完所有候选。机制见 [P5 等待策略及对照](../2026-12-28-7744-p5/README.md)、[等待计算](../../../../internal/gateway/request_budget.go) 和 [分组回退](../../../../internal/gateway/gateway.go)。

## 生产成员快照

19:55 从实际配置读回的顺序如下。19:30 启用时为第 1、2、6、7 项，19:43 在两个 Sol 之后加入第 3 至 5 项。19:54:53 起观察到包含第 8 项的路由，加入时间和原因未单独核实。恢复前先读现状，避免覆盖后续调整。

1. `codex/gpt-6.2-sol:low+medium`
2. `openai/gpt-6.2-sol:low+medium`
3. `volcengine/deepseek-v4.1-flash-1214`
4. `autoclaw/zai_glm-5.3-flash`
5. `commandcode-plan/tencent/hy4.1-flash`
6. `codex/gpt-6-luna`
7. `commandcode-plan/gpt-6-luna`
8. `commandcode-plan/meta/muse-ember-1.1`

新增的三个非 GPT 通道均通过小型合成 JSON Schema 请求。约一天的历史成功调用中，312 条整合成功记录有 251 条按结束时间和耗时唯一匹配到路由。DeepSeek 同渠道只有 2 个成功样本。GLM 和 HY 系列的成功证据来自其他渠道，原通道探测时返回 429，不能据此认定替换通道已稳定处理长整合。第 8 项未做单独验证。多条候选可能共用一个供应商额度。

## 验证与限制

切换前，客户端 240 秒超时可对应到 Magpie 的 499。原 general 的 50 秒计时覆盖完整回答，连续超时会把后备等待缩短为 40、33.33 秒。用量里的 `candidate_budget` 和 `nonstream_timeout` 是尝试结果。核对最终结果应按路由 ID 合并，区分已转交的 504、请求最终状态和整合批次结果。连接失败单列。

启动时整合连接探测在 10 秒取消。随后健康检查通过，召回返回 8 条，试提取复测返回 3 条事实。首个整合调用耗时 58.68 秒。19:30:29 至 19:55:00，按 Hindsight 调用结束时间统计，整合 19 次成功，13 次超过 50 秒，中位 59.006 秒，最长 83.939 秒。去重 182 次成功，中位 7.387 秒。两个 scope 均未记录失败。按 Magpie 路由开始时间统计，同窗口已完成的 201 次业务请求均为 HTTP 200，首选 GPT-6.2 Sol 一次返回，首候选 `waitMs=90000`。四、七、八个候选的路由分别为 89、107、5 次。该窗口没有验证真实后备接管，也不能据此估计全天可靠性。

复核时分开统计两类调用的成功率、耗时、重试、最终 499、429、已完成批次和积压量。窗口边界不同可能导致两端计数不同。只保留脱敏汇总，不复制记忆正文、原始请求或账户信息。

## 回退

从 B1 回到 A 时，[撤销 provider 覆盖和模块挂载](b1-trial.md)，保留专用组。

如需从 A 恢复到最初的共享路由，先核对当前配置与变更前备份，只撤销上述环境变量并用原镜像重建 Hindsight。验证两类调用恢复默认组且数据库健康。组可保留，删除前须核对其他引用并另行授权。只撤销候选扩充时，移除第 3 至 5 项并保留后来增加的成员，无需重建 Hindsight。
