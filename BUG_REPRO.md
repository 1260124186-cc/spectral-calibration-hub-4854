# Bug 复现：红光读数异常未阻断质量评估

## 项目与标准命令

本项目为 Spectral Calibration Hub。本条题目的定向复现命令：

```bash
go test ./internal/service -run '^TestEvaluateBlocksRunWhenBandContainsOutlier$' -count=1
```

## 环境构建与编译

在仓库根目录执行：

```bash
go build ./...
```

构建应完成；随后执行上面的定向复现命令。

## 故障触发步骤

1. 创建包含三笔红光读数的批次，其中最后一笔显著高于前两笔，然后触发质量评估。
2. 执行定向复现命令观察结果。

## 实际错误输出

当前含 Bug 的基线会失败，关键输出如下：

```text
quality_outlier_test.go:32: decision = ready, want blocked; reasons=[]
```

## 期望行为

红光波段存在明显离群读数时，质量评估应返回 blocked，并记录对应的异常原因。
