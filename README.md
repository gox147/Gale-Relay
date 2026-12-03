# Gale-Relay — 串流服务端（信令中继 + Sunshine 控制面）

Gale-Relay 是游戏远程控制的**服务端**仓库，包含两个可独立部署的组件：

1. **`relay`** —— WebSocket 信令中继，转发被控端（Gale）与控制端之间的视频帧和控制指令；
2. **`sunshine-ctl`** —— Sunshine 4K60 竞技串流的 Gox 控制面，负责配对、游戏库、竞技配置下发与启动命令生成。

> **架构边界**：Gox 主仓只提供运行时与标准库 API，不内嵌远程控制业务。被控端/控制端在 [`Gale`](https://github.com/gox147/Gale) 仓库；本仓库是服务端。

## 架构分工（路线三：Moonlight/Sunshine 混合）

```
Gale (控制面/业务 UI) ──┐
sunshine-ctl (本仓库) ──┼──→ Sunshine 服务 (GPU 零拷贝抓帧 + NVENC/AMF/QSV 硬编 + UDP/FEC)
                        │        │
                        │        └──→ Moonlight 客户端 (硬解 + GPU 上屏 + 原生输入)
relay (本仓库) ─────────┘  (中低分辨率 / 一般远控场景的信令转发)
```

## 快速开始

```bash
# 构建两个二进制
go build -o relay ./cmd/relay
go build -o sunshine-ctl ./cmd/sunshine

# 信令中继（本地开发演示，无认证/TLS，勿暴露公网）
./relay
# 端点: /agent  (被控端)  /view  (控制端)

# Sunshine 控制面脚本
./sunshine-ctl testdata/sunshine_control_demo.js
```

## 信令中继优化

- 每连接独立写 goroutine + 有界队列，慢客户端不阻塞其他订阅者；
- 视频帧队列深度 2，满则丢最旧帧（延迟优先）；
- 控制指令走独立高优先级队列（深度 32），不被视频帧淹没；
- 写超时防止半开连接挂死。

## gx/sunshine 控制面 API

```js
import { createClient, competitiveConfig, moonlightLaunchCmd } from "gx/sunshine";

const sun = createClient({ host: "<host>", user: "admin", password: "<pwd>", insecure: true });
await sun.config();             // 探活 / 读配置
await sun.setConfig(JSON.stringify(competitiveConfig({ vendor: "nvenc" })));
await sun.restart();            // 重启生效
await sun.clients();            // 已配对客户端
await sun.apps();               // 游戏库
moonlightLaunchCmd({ host: "<host>", app: "Apex", codec: "h265" });
```

完整方法：`apps` / `addApp` / `deleteApp` / `closeApp` / `clients` / `pair` / `unpair` / `unpairAll` / `config` / `setConfig` / `logs` / `restart`。

## 文档

- `docs/sunshine-hybrid-deploy.md` —— 路线三部署指南、API 速查、真机验证清单、常见问题
- `docs/sunshine-competitive.conf` —— Sunshine 4K60 竞技配置模板（NVENC p1/ull/GOP=1/80Mbps）

## 构建

```bash
go build ./...
go test ./...
GOOS=windows GOARCH=amd64 go build ./...
GOOS=darwin GOARCH=amd64 go build ./...
```
