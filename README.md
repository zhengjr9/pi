# pixel-agents-go

用 Go 实现的 Pixel Agents 核心：一个 AI 多智能体可视化游戏引擎 + WebSocket 服务器。

将 AI coding agent（Claude Code）的对话过程变成像素风格的办公室动画。

## 核心功能

- **WebSocket 服务器** (`:3100`) — 广播智能体状态事件
- **办公室引擎** — 格子地图、BFS 寻路、角色FSM、Canvas渲染
- **Hook 适配器** — 支持 Claude Code Hooks 协议
- **终端适配器** — 解析 JSONL transcript 文件

## 架构

```
pixel-agents-go/
├── core/          — 核心逻辑（角色、地图、渲染、协议）
├── adapters/      — 适配层（Claude Hook、terminal）
├── cmd/server/    — 程序入口
├── web/           — 前端（React）
└── assets/        — 静态资源
```

## 运行

```bash
go run ./cmd/server
# 访问 http://localhost:3100 查看可视化界面
```