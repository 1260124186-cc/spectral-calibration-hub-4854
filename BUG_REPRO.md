# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。构建镜像：`docker build -f benzhi.Dockerfile -t go-spectral-calibration-hub__015-bug:20260819 .`。

## 环境构建与编译

当前 arm64 平台镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：`go test ./internal/service -run '^TestRegisteringEnabledDetectorReopensBlockedCollection$' -count=1`。

## 实际错误输出

```text
--- FAIL: TestRegisteringEnabledDetectorReopensBlockedCollection (0.00s)
    reopen_collection_test.go:32: status after new detector = blocked
FAIL
```

## 期望行为

阻塞批次登记启用设备后应恢复采集状态。
