已在 [fork 的更新提交](https://github.com/skygunner/magpie/commit/d6c06f1d64dc27bb0f3a9b79b8a220753d62e662) 补上之前答应的双协议回归。上游已经接入 DeepSeek Search API，这次处理的是 flash 的搜索路由：只有 Responses 路径时使用 Magpie 搜索；同时配置 Anthropic 路径时，把 Responses 搜索请求翻译到 DeepSeek 的 Anthropic 原生搜索。

用本地模拟服务验证。恢复旧逻辑后，前一个用例没有执行搜索，后一个仍错误地请求 `/v1/responses`。恢复修复后，两项回归和相邻搜索用例都通过，`go vet` 与 Linux `nogui` 构建通过。未使用真实 DeepSeek 账号或密钥。
