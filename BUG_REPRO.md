# 修复前故障复现（Docker）

## 项目与标准命令

项目为 Spectral Calibration Hub。镜像内执行：

```bash
go test ./internal/service -run '^TestPublishedRunRejectsNewReading$' -count=1
```

## 环境构建与编译

在当前平台使用 `golang:1.26.2` 构建镜像，镜像构建和容器内 `go build ./...` 均通过。随后执行定向测试复现故障。

## 故障触发步骤

1. 创建红光批次并登记启用的红光探测器。
2. 录入满足质量策略的两笔参考读数并发布交接。
3. 发布后再次向同一批次录入一笔红光读数。
4. 执行定向测试观察结果。

## 实际错误输出

```text
--- FAIL: TestPublishedRunRejectsNewReading (0.00s)
    published_run_test.go:55: published run reading error = <nil>, want published run is immutable
FAIL
FAIL	github.com/1260124186-cc/spectral-calibration-hub/internal/service
```

## 期望行为

批次发布后再次录入参考读数应被拒绝，并保持已发布状态。
