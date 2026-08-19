# spectral-calibration-hub__004 Docker 交付说明

## 项目概览
- Spectral Calibration Hub 是一个本地 Go HTTP 服务，用于协调实验室中的光谱标定批次。实验操作员创建批次并配置探测器，录入参考光源读数；质量审阅员检查样本覆盖和偏差；交接协调员在批次准备完成后获取稳定的交接报告。
- Go module: `github.com/1260124186-cc/spectral-calibration-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/spectralhub
```

## Docker 构建

```bash
./build_benzhi_docker.sh spectral-calibration-hub__004-benzhi linux/amd64
docker run --rm -it spectral-calibration-hub__004-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`
