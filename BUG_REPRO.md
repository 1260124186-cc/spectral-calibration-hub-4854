# 修复前故障复现（Docker）

## 项目与标准命令

项目为 Spectral Calibration Hub。镜像内执行：

```bash
go test ./internal/service -run '^TestMetricsDoesNotCompleteWhenOneBandIsMissing$' -count=1
```

## 环境构建与编译

在当前平台使用 `golang:1.26.2` 构建镜像，镜像构建和容器内 `go build ./...` 均通过。随后执行定向测试复现故障。

## 故障触发步骤

1. 创建包含红光和蓝光的双波段批次。
2. 只登记红光探测器，并连续录入四笔红光读数。
3. 不录入任何蓝光读数，查询采集完成状态。
4. 执行定向测试观察结果。

## 实际错误输出

```text
--- FAIL: TestMetricsDoesNotCompleteWhenOneBandIsMissing (0.00s)
    coverage_metrics_test.go:47: collection reported complete while the blue band had no readings
FAIL
FAIL	github.com/1260124186-cc/spectral-calibration-hub/internal/service
```

## 期望行为

任一目标波段没有达到最低样本数时，整体采集状态不应显示完成。
