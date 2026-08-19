# 修复前故障复现（Docker）

## 项目与标准命令
在项目根目录执行 `go test ./internal/service -run '^TestInvalidExportFormatDoesNotEvaluateRun$' -count=1`。

## 环境构建与编译
埋错环境可正常编译；故障由不支持的导出格式触发。

## 故障触发步骤
创建批次并登记启用探测器后，使用 `csv` 作为导出格式请求导出。

## 实际错误输出
```text
--- FAIL: TestInvalidExportFormatDoesNotEvaluateRun (0.00s)
    export_validation_test.go:34: invalid export changed run status to blocked
FAIL
```

## 期望行为
不支持的格式应直接被拒绝，批次仍保持 `collecting`。
