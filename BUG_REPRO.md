# Bug 复现

## Bug 是什么

并发令牌重放。

## 如何触发

在 Bug 环境执行：

```bash
go test -race ./internal/application -run '^TestRefreshOnlyOneConcurrentRotationSucceeds$' -count=20
```

## 错误信息

20 次均失败，典型错误为 `refresh token rotated 24 times, want exactly 1`。
