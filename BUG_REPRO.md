# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。构建镜像：`docker build -f benzhi.Dockerfile -t go-spectral-calibration-hub__011-bug:20260819 .`。

## 环境构建与编译

当前 arm64 平台镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：`go test ./internal/service -run '^TestRecordReadingRejectsDetectorFromAnotherRun$' -count=1`。

## 实际错误输出

```text
--- FAIL: TestRecordReadingRejectsDetectorFromAnotherRun (0.00s)
    cross_run_detector_test.go:29: reading from another run's detector was accepted
FAIL
```

## 期望行为

来自其他采集批次的探测器编号不能写入当前批次。
