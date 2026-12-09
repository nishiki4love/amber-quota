# Amber Quota

基于 [MyGo](https://mygo.run/zh) 原生 UI（GPU 自绘，纯 Go 无 CGO）构建的桌面配额监控应用演示项目。

## 特性亮点

- 纯 Go 原生界面：采用 MyGo 1.0 信号响应式模型，零 WebView 依赖，支持 Metal / Direct3D / Vulkan GPU 硬件加速。
- 琥珀金品牌主题：内置浅色与深色琥珀金配色方案，支持跟随系统或窗口内实时切换。
- 实时配额仪表盘：包含总体使用率、已用与剩余预算、预警服务计数三项核心指标，卡片列表支持按关键词搜索与状态筛选。
- 细粒度交互演示：支持单条服务模拟调用消耗（`+10%`）、单项重置、全局重置以及动态新增自定义配额项。
- 完备自动化测试：使用 `ui.NewTester` 在无窗口模式下验证交互行为、信号追踪和 Effect 生命周期。

## 环境要求

- Go 1.27 及以上版本（纯 Go 编译，无需 CGO）
- macOS 12+ / Windows 10+ / Linux（GTK 4）

检查本机环境是否就绪：

```bash
make doctor
```

## 常用开发命令

本项目已在 `go.mod` 中将 `mygo` 固定为 Go tool，无需额外依赖外部路径即可直接运行：

```bash
# 启动热重载开发模式
make dev
# 或直接执行：go tool mygo dev

# 运行无窗口原生 UI 测试
make test
# 或直接执行：CGO_ENABLED=0 go test -v ./...

# 运行 Go 与 MyGo 1.0 原生 UI 静态分析
make vet
# 或直接执行：go tool mygo vet .

# 打包当前平台桌面应用（产物输出至 build/）
make build
# 或直接执行：go tool mygo build
```

## 项目结构

```text
amber-quota/
├── main.go          # 应用入口、响应式状态模型与原生 UI 视图
├── main_test.go     # 基于 ui.NewTester 的无窗口交互与响应式规范测试
├── mygo.json        # 应用名称、Bundle ID、版本号与构建配置
├── go.mod           # Go 模块声明与固定版本的 mygo CLI 工具
├── Makefile         # 常用开发、测试、检查与打包快捷命令
├── .vscode/         # VS Code / Cursor 的 Go 环境与任务配置
└── resources/
    └── icon.png     # 应用图标（1024x1024 PNG）
```
