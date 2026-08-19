# Bug 复现：仅大小写不同的序列号可以重复登记

## 项目与标准命令

本项目为 Spectral Calibration Hub。本条题目的定向复现命令：

```bash
go test ./internal/service -run '^TestRegisterDetectorRejectsCaseInsensitiveDuplicateSerial$' -count=1
```

## 环境构建与编译

在仓库根目录执行：

```bash
go build ./...
```

构建应完成；随后执行上面的定向复现命令。

## 故障触发步骤

1. 创建红光批次，先登记序列号 `Spec-07`，再登记仅大小写不同的 `spec-07`。
2. 执行定向复现命令观察结果。

## 实际错误输出

当前含 Bug 的基线会失败，关键输出如下：

```text
duplicate_detector_test.go:21: case-insensitive duplicate serial was accepted
```

## 期望行为

同一批次先登记 `Spec-07` 后，再以 `spec-07` 登记时应被当作重复设备拒绝。
