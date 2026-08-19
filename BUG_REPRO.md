# 修复前故障复现（Docker）

## 项目与标准命令
在项目根目录执行 `go test ./internal/service -run '^TestPublishedRunKeepsQualityDetailsReadable$' -count=1`。

## 环境构建与编译
埋错环境可正常编译；故障发生在发布后的质量详情读取。

## 故障触发步骤
创建单波段批次，录入满足最低样本数的读数并发布，随后读取该批次质量详情。

## 实际错误输出
```text
--- FAIL: TestPublishedRunKeepsQualityDetailsReadable (0.00s)
    published_quality_test.go:39: run state does not allow this operation
FAIL
```

## 期望行为
发布只应禁止修改批次数据，已经生成的质量评估仍应可读。
