# Bug 复现：样本不足却显示覆盖完整

## 项目与标准命令

本项目为 Spectral Calibration Hub。本条题目的定向复现命令：

```bash
go test ./internal/service -run '^TestInsightsMarksBandWithTooFewSamplesAsCoverageGap$' -count=1
```

## 环境构建与编译

在仓库根目录执行：

```bash
go build ./...
```

构建应完成；随后执行上面的定向复现命令。

## 故障触发步骤

1. 创建蓝光批次并录入一笔读数，然后查询该批次的洞察结果。
2. 执行定向复现命令观察结果。

## 实际错误输出

当前含 Bug 的基线会失败，关键输出如下：

```text
insights_coverage_test.go:29: one reading for a two-sample policy must leave a coverage gap
```

## 期望行为

质量策略要求每个波段至少两笔读数时，只有一笔蓝光读数的洞察应标记为 partial，并报告覆盖缺口。
