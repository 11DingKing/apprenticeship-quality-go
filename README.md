# Apprenticeship Quality Go

面向职业本科学生企业顶岗实习的后端协同服务。系统覆盖企业岗位容量、学生资格、三方协议、岗前培训、到岗与出勤、导师指导、阶段证据、安全事件、岗位终止/重启、申诉和学分认定。

## 运行

需要 Go 1.23 或更新版本。`HTTP_ADDR`、`DB_PATH` 和 `SESSION_TTL` 通过环境变量配置。

```bash
GOTOOLCHAIN=local go run .
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/readyz
```

## API

- `POST /v1/login` 登录并获得可撤销 Bearer 会话。
- `POST /v1/logout` 撤销会话。
- `GET/POST /v1/placements` 查询或创建实习安排。
- `POST /v1/evidence` 提交阶段成果证据。
- `POST /v1/safety` 报告安全事件。

所有请求带请求 ID；错误响应包含稳定错误码、消息和请求 ID。SQLite migration 在启动时按版本执行，数据库重启后保留业务与审计数据。后台 worker 负责通知任务重试和停止。

## 验证

```bash
GOTOOLCHAIN=local go test ./... -count=1
GOTOOLCHAIN=local go test -race ./... -count=1
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go build ./...
```
