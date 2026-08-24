# hb-pipe：Herschel–Bulkley 非牛顿流体的圆管层流压降核算命令行工具

hb-pipe 读入屈服应力 τy、稠度系数 K、流变行为指数 n、管径 D 与流量 Q（JSON），反求壁面剪应力 τw、未屈服核半径 r0 与压降梯度 Δp/L，并给出是否流动；n=1、τy=0 时严格退回牛顿 Hagen–Poiseuille。

## 构建 / 运行 / 测试

```text
go build ./...
go run . drop example/mud-laminar.json
go test ./...
```

其他子命令见项目 `README.md`：`check`、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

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
