# Bug 复现

## Bug 是什么

私有活动通过检索、活动流和统计泄露。

## 如何触发

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestClubViewsRespectEventVisibility$' -count=20
```

## 错误信息

20 次均失败，典型错误为 `search leaked or hid events: got 3, want 2`；私有活动同时污染活动流和统计。
