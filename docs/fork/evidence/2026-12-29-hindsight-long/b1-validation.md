# B1 开发验证归档

[归档索引](README.md) · [现行测试入口](https://github.com/skygunner/hindsight-extensions#run-the-offline-tests)

原型基于 Hindsight API Slim 1.4.1、OpenAI SDK 2.24.0 和 Python 3.11。`fe451debf` 引入自定义流式 provider，首轮 12 项离线测试通过。`e42f76fca` 增加去重分流测试，合计 13 项。原型测试覆盖流式终态、断流、重试、超时、取消和输出隔离。

合成测试使用本地模拟上游。首选只发心跳时，后备接管并返回结构化结果。另一次首选持续产生增量，含启动共 96.94 秒，后备未触发。该测试验证计时机制，未测量真实业务提速。

本分支的历史测试检查了出站请求的模型名。独立项目还检查成功和失败时的模型归属，见[路由说明](https://github.com/skygunner/hindsight-extensions/blob/main/docs/model-routing.md)。
