# Bug 复现

## Bug 是什么

多步状态变更失败后部分提交。

## 如何触发

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestOwnershipTransferFailureKeepsOriginalOwner$' -count=20
```

## 错误信息

20 次均失败：注入写入错误后，社团所有者或成员角色已发生部分变化。
