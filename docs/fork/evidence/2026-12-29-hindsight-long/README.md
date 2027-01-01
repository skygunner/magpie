# Hindsight 路由与流式扩展归档

2027-01-01 起，Hindsight 扩展的源码、测试和使用说明在 [Hindsight Extensions](https://github.com/skygunner/hindsight-extensions) 维护。已有 B1 实例先看[迁移指南](https://github.com/skygunner/hindsight-extensions/blob/main/docs/migration.md)。拆仓不会改变已有部署。

本分支保留原型源码及当时的补丁登记。最后一版 B1 代码见 `f3cd05544`。请勿把这条分支作为扩展更新合入 Magpie 的集成线。网关超时、协议兼容和候选回退仍由 Magpie 维护。

## 历史索引

- 2026-12-29 的方案 A 使用非流式专用路由。完整回答受整答期限约束，接近该期限的长回答促成了[流式设计评估](streaming.md)。
- [B1 开发验证](b1-validation.md)和[首次试运行](b1-trial.md)覆盖流式整合与去重共用模型的阶段。
- [后续限频与去重分流](p0-p1-20270101.md)说明旧实现的统计限制和恢复注意事项。

这些记录只描述对应时点。部署清单、渠道顺序、备份路径和恢复步骤由各部署方私下维护。
