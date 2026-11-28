谢谢补充和交接。更正我上一条：#2301 已在我们的跟进清单里，无需重新加入。我也把原因说错了：Sessions 页没有枚举 MiniMax Code 会话文件，也没有对应的 parser 分支。Usage 已经通过单独的读取路径读取这批文件，所以路径含空格或模型 ID 都无法解释这里的差异。

现有 [fix/2301-minimax-code](https://github.com/skygunner/magpie/tree/fix/2301-minimax-code)（`1ce1eca8`）覆盖 `messages.jsonl`。#7070 补充的仅有 `ledger.jsonl` 的目录属于尚未验证的格式，交给维护者决定支持范围。后续以本帖为准。