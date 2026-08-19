# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。构建镜像：`docker build -f benzhi.Dockerfile -t go-spectral-calibration-hub__014-bug:20260819 .`。

## 环境构建与编译

当前 arm64 平台镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：`go test ./internal/httpapi -run '^TestOverviewDoesNotEvaluateCollectingRun$' -count=1`。

## 实际错误输出

```text
--- FAIL: TestOverviewDoesNotEvaluateCollectingRun (0.00s)
    overview_evaluation_test.go:35: overview changed run status to blocked
FAIL
```

## 期望行为

读取总览只能展示进度，不应改变仍在采集中的批次状态。
