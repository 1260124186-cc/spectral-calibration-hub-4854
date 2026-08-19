# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。构建镜像：`docker build -f benzhi.Dockerfile -t go-spectral-calibration-hub__019-bug:20260819 .`。

## 环境构建与编译

当前 arm64 平台镜像构建成功，容器内执行 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：`go test ./internal/repository -run '^TestListEventsOrdersEqualTimestampsByID$' -count=1`。

## 实际错误输出

```text
equal-time events ordered as [event-0002 event-0001], want event-0001 then event-0002
```

## 期望行为

相同时间戳的事件应按稳定的事件 ID 顺序返回，保证审计时间线可复核。
