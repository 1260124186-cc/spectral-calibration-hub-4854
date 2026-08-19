# 修复前故障复现（Docker）

## 项目与标准命令
在项目根目录执行 `go test ./internal/service -run '^TestPolicyChangeReevaluatesCachedAssessment$' -count=1`。

## 环境构建与编译
埋错环境可正常编译；故障出现在质量报告读取阶段。

## 故障触发步骤
先按默认策略录入两个红光读数并完成一次质量评估，再把最低样本数调整为 3，随后读取同一批次报告。

## 实际错误输出
```text
--- FAIL: TestPolicyChangeReevaluatesCachedAssessment (0.00s)
    policy_cache_test.go:49: decision after policy change = ready, want blocked
FAIL
```

## 期望行为
策略提高最低样本数后，报告应重新计算并显示 `blocked`。
