# 方案 B 评估 · Hindsight 在内部消费 Responses 流

2026-12-29 UTC，本文记录设计评估。B1 已完成[开发验证](b1-validation.md)，并沿用[方案 A](README.md) 的专用组进入[生产试运行](b1-trial.md)。目标是让已经开始生成的长回答有机会完成，整合和去重仍各收到一个完整结果。流式传输不会缩短模型的计算时间。

## 可用入口

生产镜像 1.4.1 的 `engine/providers/openai_responses_llm.py`、`engine/llm_wrapper.py` 与上游 v1.4.1 对应文件的 SHA-256 分别一致。本机 Hindsight 检出 `3aaebfbd4` 的两个文件均不同。检查时最新发布为 v1.4.1，上游 main `f96517530ee9` 的 Responses 文件仍与生产一致。以下 Hindsight 路径相对于 `hindsight-api-slim/hindsight_api/`，行号基于 v1.4.1。

- `engine/providers/openai_responses_llm.py:374–410` 的默认实现直接等待 `responses.create`，后续读取完整 Response。单靠 `extra_body` 增加 `stream=true` 缺少事件消费和终止判断。Magpie 即使为供应商改发流式请求，下游整答仍走 [非流式等待](../../../../internal/gateway/gateway.go#L7053)。
- `engine/llm_wrapper.py:582–616,705–715` 接受 `package.module:ClassName`。将只读模块放在 API 和 worker 均能导入的位置，继承 `OpenAIResponsesLLM`，覆盖 `_create_response`。只对 `HINDSIGHT_API_CONSOLIDATION_LLM_PROVIDER` 指定该类，保留 `group/hindsight-long`。实现见 [StreamingResponsesLLM](../../../../integrations/hindsight/magpie_extensions/streaming_responses.py)。该方法是私有接口，每次升级需重新核对。
- `engine/memory_engine.py:3646–3687` 分别继承地址和密钥。自定义工厂传入模型、超时、推理力度、额外请求体和默认请求头，未直接传入内置分支的 `openai_service_tier` 与 `cache_affinity`。上线前核对这两项、认证目标及按 provider 名称统计的监控。组名不命中父类的 GPT 型号判断，保持现有参数行为，避免凭实际首选型号给所有后备强加推理参数。
- `engine/consolidation/consolidator.py:1967,3075–3076` 确认同一配置覆盖整合与去重。若只要长整合流式，可在子类 `call` 按传入的 `scope` 选择传输，使用请求局部状态，禁止修改共享实例字段。仅覆盖 `_create_response(params)` 无法直接看到 scope。

## 传输和失败处理

1. 参考 `engine/providers/chatgpt_llm.py:198–279` 的事件消费方式，保留原 Magpie 客户端、认证和请求参数，不引入 ChatGPT 登录或专用参数过滤。生产 SDK 为 OpenAI Python 2.24.0。用异步上下文管理流，显式处理终止事件。只等 SDK 的 `get_final_response()` 会将缺少 completed 的情况归为运行时错误，丢失具体失败类别。
2. 以 `response.completed` 且状态成功的完整响应为准。保留 usage、输出项和 phase。若终态缺 output，只在完整、无冲突的 `response.output_item.done` 能按索引恢复时补齐。既无可靠终态又只收到增量时，丢弃本次结果。不要把 reasoning、commentary、工具参数拼进 JSON。沿用父类 `_reply_text`、严格 schema 或 json_object、解析和调用方校验。v1.4.1 的 `tools_via_schema.py` 通过响应 schema 表达工具选择，整合不应执行原生工具调用。遇到拒答或意外工具项应明确失败。
3. `response.incomplete` 的输出上限和内容过滤分别沿用 `OutputTooLongError` 和 `ProviderContentPolicyError`。检查 completed 内嵌的异常状态。区分 `response.failed`、`error`、SDK 抛出的 APIError、连接中断和缺终态 EOF。仅临时故障转为 `RetryableResponsesError`，交给已有重试层从头请求。认证失败、策略拒绝不重试。取消立即关闭连接并向上传播。禁止在终态前交给 JSON 修复器或写入业务数据。
4. 保留父类每次尝试 240 秒的墙钟上限、并发许可与退避，SDK 重试保持关闭。退避和新的尝试会增加总时长。首内容之后另测无进展超时，只由有效进展刷新，不能用 SSE 注释或心跳续期。无进展阈值按实测间隔定，避免静默推理时误杀。记录失败分类与时延，避免记录输入、推理和记忆内容。

## 何时值得切换

[首内容识别](../../../../internal/gateway/ttft.go#L541) 包括非空正文、推理增量和部分工具事件。HTTP 200、心跳和 response.created 不能证明已有内容。可重放且有后备时，首选通常先等 34 秒。连续未命中还会缩短等待。若首内容在 34 秒内到达，后续生成可以超过 90 秒，仍受客户端超时等限制。若模型静默思考 45 秒、60 秒整答，A 能成功，B 可能已换候选。已有非流式耗时不能推算真实流式首内容时间。

[网关持有响应时](../../../../internal/gateway/fallback.go#L5651) 在可重放条件下可以尝试后备，首内容计时结束和对外转发是两个时点。实际内容一旦发出，不能再把另一候选拼到同一条流。此时 Hindsight 必须丢弃部分结果，重试也可能再次选中同一模型。核对 [Magpie 翻译流终态](../../../../internal/gateway/responses.go#L3468) 和原生透传两条路径。

如不装 Hindsight 扩展，可让专用代理向 Magpie 请求 SSE、聚合后再返回整答，代价是新增服务、认证边界及超时处理。另一条路是改 Magpie 为专用组区分上游进展与下游提交，可保留整答前切换，但需改网关并覆盖各渠道。B1 采用自定义 provider，维持共享组策略。

## 验证范围与回退

- 已做源码核对和三组合成多消息选取检查，覆盖 final_answer 在前、在后及缺 phase 的情况。流式集成测试结果见[开发验证](b1-validation.md)。
- 离线参考 `tests/test_custom_llm_provider.py`、`test_chatgpt_provider.py`、`test_openai_responses_provider.py`。用模拟 SSE 验证上述各种终态、半段合法 JSON 后断流、只有心跳、取消、重试、许可归还，以及结果只交付一次。
- 隔离环境使用合成的长整合与短去重输入，对同一批输入比较 A 和 B。逐渠道测首内容、首正文、最长静默、整答时间、结构校验、重试、总用量和完成批次。专测首内容早于 34 秒而整答晚于 90 秒、首内容晚于 34 秒、内容发出后卡死，以及真实后备接管。若长任务没有改善或短去重恶化，保留 A。
- 本次试运行已重建 Hindsight 容器，加载模块和新的 provider 配置。回退时撤销该 provider 覆盖和模块挂载，保留 A 的模型变量，恢复原镜像并重建，检查健康及两个 scope。无需数据库迁移或重启 Magpie。
