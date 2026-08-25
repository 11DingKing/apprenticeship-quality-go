# BENZHI_README

这是一个 Go 后端服务，面向职业本科学生企业顶岗实习的后端协同服务。

## 项目说明

- 项目：11DingKing/apprenticeship-quality-go
- 项目用途：面向职业本科学生企业顶岗实习的后端协同服务。系统覆盖企业岗位容量、学生资格、三方协议、岗前培训、到岗与出勤、导师指导、阶段证据、安全事件、岗位终止/重启、申诉和学分认定。
- Go 工具链：`golang:1.25.0`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run .

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-55-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-55-arm64 linux/arm64
docker run -it benzhi-task-55-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-55-arm64:latest
```

## 题目验证命令

1. 预期退出码 0：`go test ./service -run '^TestFailedPlacementDoesNotLeakReservedCapacity$' -count=1`
2. 预期退出码 0：`go test ./...`
3. 预期退出码 0：`GOTOOLCHAIN=local go build -buildvcs=false ./... && GOTOOLCHAIN=local go vet ./...`
