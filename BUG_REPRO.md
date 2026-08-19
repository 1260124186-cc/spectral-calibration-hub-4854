# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。构建镜像：`docker build -f benzhi.Dockerfile -t go-spectral-calibration-hub__013-bug:20260819 .`。

## 环境构建与编译

当前 arm64 平台镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：`go test ./internal/service -run '^TestRecordReadingRejectsObservationOutsideCollectionWindow$' -count=1`。

## 实际错误输出

```text
--- FAIL: TestRecordReadingRejectsObservationOutsideCollectionWindow (0.00s)
    observation_window_test.go:22: reading outside the scheduled collection window was accepted
FAIL
```

## 期望行为

采集窗口结束后的观测不能进入当前批次。
