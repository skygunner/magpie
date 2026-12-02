# #3302 embedding index 核查

## 结论

fork 的 `02a461098b32babecff8eedf07c52dee1328c0b2` 给成功的 embedding 列表补缺失或 null 的 `data[i].index`；核查的 upstream 未发现等价实现。普通 OpenAI 兼容 embedding vendor 的响应缺字段时，网关仍会把缺字段的响应传给客户端。

版本说明：题述 `62408e7520c3b9bf8a193aa69ff3e5041db1d75d` 是有效上游提交，但核查时 GitHub API 返回的 upstream main 已前进到 `6b6292a0bcbe5b011ed2cac9d3a2bfb1f60b0e40`。下述两个关键文件在这两个版本的 Git blob 完全相同，因此行号和结论对二者都适用：`embeddings.go` blob `20ee515f134737a2b7d7c5afa75eb05a06589b57`，`media_group.go` blob `b68ddfc7924704deb3762d37193e02cb2ab6fe02`。其他仓库范围搜索针对最新 main 检出。

## fork 修复 diff

`git show 02a461098`：修改 `internal/gateway/embeddings.go`，新增 `internal/gateway/embedding_indices_test.go`，并调整 `internal/gateway/embeddings_test.go` 的测试 vendor。原分支提交链接：https://github.com/skygunner/magpie/commit/02a461098b32babecff8eedf07c52dee1328c0b2 。本地记录的 `origin/fix/3302-embedding-indices` 现为后续提交 `57f9e22ca`，包含该提交。

- 在 `serveRetrieval` 写回前，仅对 `path == "/embeddings"` 且 HTTP 200 的 body 调用 `embeddingIndices`。
- helper 解析顶层 `object: "list"` 和 `data` 数组，对非 null 对象中缺失或值为 null 的 `index` 填入数组位置；保留已有非 null index，包括 0 和非顺序值。非匹配或不能解析的响应、无需改动的响应原样返回；有改动时重新编码 JSON。null 数组元素会跳过。
- 测试覆盖两个 URL 别名、缺失和 null、保留既有 index、向量及 usage、rerank、无须修改和无效 JSON。此处为静态核查，未重新运行测试；提交说明中的历史测试结果不作为本次运行结果。

## 上游调用路径与证据

上游源码链接以实际核查的提交固定：

- [`gateway.go:1313-1314`](https://github.com/yetone/magpie/blob/62408e7520c3b9bf8a193aa69ff3e5041db1d75d/internal/gateway/gateway.go#L1313)：`/v1/embeddings` 和 `/embeddings` 均注册到 `s.retrieve("/embeddings", "embeddings")`。
- [`embeddings.go:24-48`](https://github.com/yetone/magpie/blob/62408e7520c3b9bf8a193aa69ff3e5041db1d75d/internal/gateway/embeddings.go#L24)：`retrieve` 构造 `jsonRetrieval` 并调用 `serveRetrieval`；注释明确 vendor 答复按原样返回。
- [`embeddings.go:91-97`](https://github.com/yetone/magpie/blob/62408e7520c3b9bf8a193aa69ff3e5041db1d75d/internal/gateway/embeddings.go#L91)：`jsonRetrieval.answerType` 只返回 `application/json`；`forModel` 修改的是请求模型字段，不处理响应 index。
- [`embeddings.go:313-324`](https://github.com/yetone/magpie/blob/62408e7520c3b9bf8a193aa69ff3e5041db1d75d/internal/gateway/embeddings.go#L313)：普通 JSON embedding 走 `retrieveAs`；native 转换分支只在请求实现 `nativeRetrieval` 时使用，`jsonRetrieval` 未实现该接口。`retrieveAs` 在 [429-443 行](https://github.com/yetone/magpie/blob/62408e7520c3b9bf8a193aa69ff3e5041db1d75d/internal/gateway/embeddings.go#L429)读取 vendor body。
- [`embeddings.go:380-387`](https://github.com/yetone/magpie/blob/62408e7520c3b9bf8a193aa69ff3e5041db1d75d/internal/gateway/embeddings.go#L380)：非流式结果设置 content type 和状态后直接 `w.Write(b)`，没有补 index。这里的结论针对 vendor body 和 index；请求/响应遮罩等其他网关处理不在此结论范围内。
- [`media_group.go:29-43, 57-111`](https://github.com/yetone/magpie/blob/62408e7520c3b9bf8a193aa69ff3e5041db1d75d/internal/gateway/media_group.go#L29) 负责模型组成员、模型种类和列表选择，不处理响应 data 或 index。对最新 upstream 工作树搜索 `embeddingIndices`、embedding 与 index/indices 的相关名称未发现等价实现；结合上述完整响应写回路径，未发现其他等价补全位置。

未推送、未发帖，也未修改任何仓库代码。

## 2026-12-02 跟进：rebase 到上游 main 6b6292a0 并推送

- 新 worktree：/tmp/magpie-followup.17838/worktrees-3302（任务给的 worktrees/3302 路径被同名普通文件占用，改用此路径；原工作区未动）。
- 基于上游 main 6b6292a0bcbe5b011ed2cac9d3a2bfb1f60b0e40 建分支 fix/3302-embedding-indices，cherry-pick 旧头 57f9e22ca 干净落地为新头 b6c05c3a58031cf9bd47d153a6eb64b7389e5216。上游自旧基线 d257a524 对 embeddings.go 仅 1 行无关改动（noteRulesAlone），无冲突。
- 红绿测试：干净 main 上 TestEmbeddingsSupplyMissingIndices FAIL（"indices were not filled"），恢复修复后 PASS；TestEmbeddingIndicesPreserveOtherAnswers PASS。
- gofmt 干净；go vet -tags nogui ./internal/gateway/ 通过；Linux nogui go build ./... 通过。
- internal/gateway 定向测试（TestEmbeddings*/TestRetrieval* 共 9 个）全 PASS。
- 全包测试 600s 超时一次；590s 重跑唯一 FAIL 为 TestClaudeClientCacheAbsentUnchanged（0.00s），另一次在 TestRateLimitedKeysHeldUntilTheirReset 处 panic 超时。核实：TestClaudeClientCacheAbsentUnchanged 在干净 main 上 2/2 FAIL（预存，与修复无关）；TestRateLimitedKeysHeldUntilTheirReset 单独 2/2 PASS（全包超时为环境负载/竞态）。全包未完整绿灯，如实注明。
- 推送：force-with-lease=57f9e22ca882648521a3315e772a758023b5f400 推送成功，远端头 b6c05c3a5（API/gh 读回确认 parent=6b6292a0b）。curl 公共 IP 限流，改用 gh。
- 回帖：en，comment id 7331145497，author_id 84759（skygunner），https://github.com/yetone/magpie/issues/3302#issuecomment-7331145497 ，2026-12-02T00:57:16Z。逐字读回 diff 为空（BYTE-IDENTICAL）；正文 SHA-256 = f56a6ba7e84dcc9af2493dc146aa46626bb79730701ab135eadc982c22ea4d16（reply.md 与 readback-body.md 相同）。
- 证据文件：reply.md、posted.json、readback-body.md、readback-meta.json、gateway-full-rerun.log（590s 全包日志）。
