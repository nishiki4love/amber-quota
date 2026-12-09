.PHONY: dev test vet build doctor

# 启动原生 UI 热重载开发模式
dev:
	CGO_ENABLED=0 go tool mygo dev

# 运行无窗口原生 UI 自动化测试（含竞态检查）
test:
	CGO_ENABLED=0 go test -v ./...

# 运行 Go 与 MyGo 1.0 原生 UI 静态分析检查
vet:
	CGO_ENABLED=0 go tool mygo vet .

# 打包当前平台桌面应用到 build/ 目录
build:
	CGO_ENABLED=0 go tool mygo build

# 检查本机 MyGo 开发环境依赖
doctor:
	go tool mygo doctor
