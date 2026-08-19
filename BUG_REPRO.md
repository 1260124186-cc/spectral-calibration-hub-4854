# Bug 复现：最大值筛选未排除超过上限的读数

## 项目与标准命令

本项目为 Spectral Calibration Hub。本条题目的定向复现命令：

```bash
go test ./internal/service -run '^TestSearchReadingsHonorsMaximumValue$' -count=1
```

## 环境构建与编译

在仓库根目录执行：

```bash
go build ./...
```

构建应完成；随后执行上面的定向复现命令。

## 故障触发步骤

1. 创建含数值 100 和 180 的两笔红光读数，并以最大值 120 执行读数查询。
2. 执行定向复现命令观察结果。

## 实际错误输出

当前含 Bug 的基线会失败，关键输出如下：

```text
reading_search_test.go:32: maximum filter returned 2 readings, want exactly 1
```

## 期望行为

对包含 100 和 180 两笔红光读数的批次设置最大值 120 查询时，只应返回数值 100 的读数。
