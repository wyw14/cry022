# Bug 复现

## Bug 是什么

请求取消后仍产生写入副作用。

## 如何触发

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestCanceledInviteLeavesNoSideEffects$' -count=20
```

## 错误信息

20 次均失败：请求已返回 `deadline exceeded`，延迟结束后仍出现邀请或审计副作用。
