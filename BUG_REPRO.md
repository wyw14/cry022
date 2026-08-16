# Bug 复现

## Bug 是什么

活动并发幂等创建失效。

## 如何触发

在 Bug 环境执行：

```bash
go test -race ./internal/application -run '^TestRepeatedCreateReturnsSingleEvent$' -count=20
```

## 错误信息

20 次均失败，典型错误为 `idempotent requests returned different IDs`，存储中产生重复活动。
