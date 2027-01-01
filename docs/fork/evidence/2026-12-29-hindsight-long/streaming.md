# B1 流式设计评估归档

[归档索引](README.md) · [现行传输说明](https://github.com/skygunner/hindsight-extensions/blob/main/docs/streaming-responses.md)

2026-12-29，评估目标是让已经开始返回内容的长整合获得完成机会。网关负责首段内容等待和可重放请求的候选切换，Hindsight provider 在内部消费 Responses 事件流，业务层仍接收完整的结构化结果。

原型保留每次尝试的总时间限制，并在收到有效进展后启用 90 秒无进展计时。心跳不能延长计时。断流时丢弃部分输出，重试会产生额外请求。流式传输本身不会缩短推理时间。

结果见[开发验证](b1-validation.md)。升级 Hindsight 时应重新核对私有传输接口和 SDK 事件格式。
