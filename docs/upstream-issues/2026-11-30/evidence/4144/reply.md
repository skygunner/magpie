已把从后续完整帧恢复读取的方案更新到 [fork 提交 `86f02fc5`](https://github.com/skygunner/magpie/commit/86f02fc5ac6b934b2351d711b4fcb0dd11405dad)。普通压缩测试样本中，旧实现遇到损坏帧后停在原偏移；更新后保留损坏前的记录，恢复后续完整帧中的会话和用量，后续追加也能继续增量读取。没有后续完整帧时会保留尾部等待。

Sessions 和 Usage 整包测试、定向竞态测试及 Linux `nogui` 构建通过。此次验证使用本地压缩样本，未用现场损坏文件验证。
