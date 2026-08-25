# cpm-float — Go CPM/PERT 网络计划核算命令行与 HTTP API 服务

cpm-float 对给定活动工期与前置关系的网络 JSON 做正反向递推，输出每项活动的 ES/EF/LS/LF/TF/FF、关键路径与项目工期；PERT 三点估计给出完成概率。

## 构建 / 运行 / 测试

```text
go build ./...     # 编译
go run . -http :8080   # 启动 HTTP API 服务
go run . plan example/house.json
go test ./...      # 测试
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
