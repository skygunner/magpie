# B1 整合流式扩展 · 开发验证

2026-12-29 UTC，基线 `ba8546027`，分支 `feat/hindsight-streaming-b1`。[评估](streaming.md) 中的 B1 已在开发分支实现，生产沿用[方案 A](README.md) 的模型组，已进入 [B1 试运行](b1-trial.md)。

## 使用边界

[扩展模块](../../../../integrations/hindsight/magpie_extensions/streaming_responses.py) 继承 Hindsight 1.4.1 的 OpenAIResponsesLLM，传输层使用 SSE。客户端要求 `stream=true` 和 `store=false`。仅接受成功终态和完整助手输出。缺少终态输出数组时，只允许用索引连续且与已见索引一致的完整输出项恢复。拒答、原生工具项、未完成消息以及断流时的部分 JSON 不能交给业务解析器。调用方原有 schema、用量、并发许可和重试逻辑继续生效。

首内容等待交给 Magpie。收到有效 delta 或完整输出项后开始 90 秒无进展计时，每次新进展重新计时。心跳不能延长该窗口。单次尝试仍有 240 秒墙钟限制。90 秒是本次开发初值，须依据真实长整合的静默间隔复核。关闭 SDK 自动重试，保留父类重试。流式错误映射不附带上游错误正文。无法承诺跨尝试只计费一次。

## 复现离线验证

在仓库根目录运行。测试使用 httpx.MockTransport，不需要生产凭据、数据库或模型。

```sh
HINDSIGHT_API_EMBEDDINGS_PROVIDER=openai HINDSIGHT_API_RERANKER_PROVIDER=rrf \
  uv run --no-project --python 3.11 --with hindsight-api-slim==1.4.1 --with openai==2.24.0 \
  python -B -m unittest discover -s integrations/hindsight -v
uvx ruff check --no-cache integrations/hindsight
uvx ruff format --check --no-cache --line-length 110 integrations/hindsight
```

[13 项测试](../../../../integrations/hindsight/test_streaming_responses.py) 通过，覆盖自定义类加载、整合与去重、去重模型分流、推理分离、终态缺失、取消、并发隔离、重试、日志脱敏及超时。Ruff 检查和格式检查通过。生产镜像与测试 wheel 的 llm_wrapper.py 和 openai_responses_llm.py 校验和一致。

## 合成验证

- 真实 Magpie 入口，专用组短输入的 A 与 B 都通过。16,373 个输入 token、900 条合成记录，非流式 2.10 秒，流式两次首正文 1.46 和 1.57 秒，完成用时 1.84 和 2.09 秒。三次返回的 ID 集合均符合预期。输出短、样本小，不用于推算生产延迟或判断性能优劣。
- DeepSeek、GLM、HY 三条后备渠道分别直测一次，均返回合格的结构化结果。这些请求使用合成数据，不涉及实际记忆。没有在生产制造候选故障。
- Go 1.26.12 运行 15 项网关定向回归全部通过。系统 Go 1.27.5 在 TestResponsesEncoderStreamAsMarshalled 对非法 UTF-8 替换字符的字面值检查失败，实际为 U+FFFD，期望为 JSON 转义形式。网关 Go 源码与基线一致。
- 使用临时 Go 测试 overlay、真实 Magpie Handler、Hindsight 自定义 provider、OpenAI SDK 和两个本地模拟 Chat 上游。首候选仅发心跳时，测试组将首内容阈值缩短到 1 秒，两候选各调用一次，2.88 秒取得后备正确结果。第二组使用 34 秒首内容和 90 秒非流式整答配置，首选立即返回 JSON 开头，每隔 19 秒发送增量，最后完成。包含 Python 启动耗时共 96.94 秒，首选调用一次，后备零次，最终值正确。单独的 SDK 模拟流也连续运行 95.38 秒并成功关闭。临时长耗时试验与上面的常规单测分开执行。

## 部署配置与兼容性

将 `integrations/hindsight/magpie_extensions` 目录只读挂载至 API 和 worker 的 Python 导入路径中，例如生产镜像的 `/app/api/magpie_extensions`。先在隔离容器确认扩展可以导入，保留 Magpie 地址、认证、默认 provider 和模型。只给整合操作设置以下两项，其中模型项沿用方案 A。

```dotenv
HINDSIGHT_API_CONSOLIDATION_LLM_PROVIDER=magpie_extensions.streaming_responses:StreamingResponsesLLM
HINDSIGHT_API_CONSOLIDATION_LLM_MODEL=group/hindsight-long
```

整合和去重共享上述 provider 设置，影响所有库。可选设置 `HINDSIGHT_API_CONSOLIDATION_DEDUP_LLM_MODEL`（默认 `group/fast-cheap`）把 `scope="consolidation_dedup"` 的模型单独改写；扩展在 `call()` 中记录请求局部 scope，并在 `_create_response()` 中只对去重请求替换模型。生产自 2026-12-31 UTC 将去重指向 `group/fast-cheap`，普通整合仍用 `group/hindsight-long`，见 [并发与去重分流](p0-p1-20270101.md)。不要改全局 provider。上线前应核对自定义工厂未直接转发的 service tier 和 cache affinity、监控中的 provider 名、真实工作负载下的首内容分布及失败重试开销。更新 Hindsight 版本时应复查私有方法签名和 SDK 事件模型。

本次部署已重建 Hindsight 并验证健康、整合及去重。回退时移除整合 provider 覆盖和扩展挂载，保留方案 A 模型并重建。无需数据库迁移或重启 Magpie。
