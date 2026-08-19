# Spectral Calibration Hub

Spectral Calibration Hub 是一个本地 Go HTTP 服务，用于协调实验室中的光谱标定批次。实验操作员创建批次并配置探测器，录入参考光源读数；质量审阅员检查样本覆盖和偏差；交接协调员在批次准备完成后获取稳定的交接报告。

## 项目结构

- `cmd/spectralhub`：服务启动入口，提供带演示数据的本地 HTTP 服务。
- `internal/domain`：标定批次、探测器、读数、质量规则、计划和交接报告等业务对象。
- `internal/repository`：进程内并发安全的数据存储与查询快照。
- `internal/service`：状态流转、质量评估、读数检索、能力矩阵和交接导出等应用逻辑。
- `internal/httpapi`：JSON HTTP API、请求校验和演示数据装配。

## 运行

```bash
PORT=8080 go run ./cmd/spectralhub
```

默认端口为 `8080`。服务启动时会创建一个已准备好的演示批次，其标识为 `run-0001`。

## API 入口

- `GET /healthz`：服务健康状态。
- `POST /runs`、`GET /runs`：创建和查询标定批次。
- `POST /runs/{id}/detectors`、`GET /runs/{id}/detectors`：配置探测器。
- `POST /runs/{id}/readings`、`GET /runs/{id}/readings`：录入和查询读数。
- `POST /runs/{id}/evaluate`：计算质量决策。
- `GET /runs/{id}/report`、`POST /runs/{id}/publish`：查看交接报告与发布批次。
- `GET /runs/{id}/insights`、`GET /runs/{id}/metrics`：查看覆盖、偏差和采集进度。

## 构建与测试

```bash
go build ./...
go test ./...
```

项目使用内存存储，不需要数据库、消息队列或外部网络服务。运行时可通过 `PORT` 环境变量指定监听端口。
