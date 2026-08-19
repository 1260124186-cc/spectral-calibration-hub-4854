# Bug 复现：停用探测器仍可录入读数

## 项目与标准命令

本项目为 Spectral Calibration Hub。本条题目的定向复现命令：

```bash
go test ./internal/service -run '^TestRecordReadingRejectsDisabledDetector$' -count=1
```

## 环境构建与编译

在仓库根目录执行：

```bash
go build ./...
```

构建应完成；随后执行上面的定向复现命令。

## 故障触发步骤

1. 创建蓝光批次和一个已停用的探测器，然后尝试录入新的参考读数。
2. 执行定向复现命令观察结果。

## 实际错误输出

当前含 Bug 的基线会失败，关键输出如下：

```text
disabled_detector_test.go:22: disabled detector reading was accepted
```

## 期望行为

对已停用的蓝光探测器录入读数应返回业务错误，且不得写入新的读数。
