# 贪吃蛇多人在线游戏

一个基于WebSocket的多人在线贪吃蛇游戏。

## 功能特点

- 多人在线对战
- 三种游戏模式：生存模式、合作模式、对战模式
- 实时排行榜
- 房间系统
- 响应式UI设计

## 技术栈

- **前端**: React + TypeScript + Vite + Tailwind CSS
- **后端**: Go + Gorilla WebSocket
- **数据库**: SQLite

## 快速开始

### 开发环境

1. 启动后端服务器：
```bash
cd server
go run cmd/main.go
```

2. 启动前端开发服务器：
```bash
cd client
npm install
npm run dev
```

3. 访问 http://localhost:3000

### 生产环境部署

#### 方式一：使用部署脚本

```bash
./deploy.sh
cd deploy
./start.sh
```

访问 http://localhost:8080

#### 方式二：使用Docker

```bash
docker-compose up -d
```

访问 http://localhost:8080

#### 方式三：手动构建

1. 构建前端：
```bash
cd client
npm run build
```

2. 编译服务器：
```bash
cd server
go build -o snake-server cmd/main.go
```

3. 运行：
```bash
cd server
./snake-server
```

## 项目结构

```
贪吃蛇/
├── client/              # 前端代码
│   ├── src/
│   │   ├── components/  # React组件
│   │   ├── game/        # 游戏逻辑
│   │   ├── hooks/       # React Hooks
│   │   ├── store/       # 状态管理
│   │   └── types/       # TypeScript类型
│   └── package.json
├── server/              # 后端代码
│   ├── cmd/             # 入口文件
│   └── internal/        # 内部包
│       ├── config/      # 配置
│       ├── game/        # 游戏逻辑
│       ├── room/        # 房间管理
│       ├── user/        # 用户管理
│       └── ws/          # WebSocket
├── Dockerfile           # Docker配置
├── docker-compose.yml   # Docker Compose配置
└── deploy.sh            # 部署脚本
```

## 配置

服务器配置在 `server/internal/config/config.go` 中：

```go
func Default() *Config {
    return &Config{
        Port:         ":8080",
        MaxRooms:     100,
        MaxPlayers:   16,
        GameTickRate: 10,
    }
}
```

## API接口

- `GET /api/rooms` - 获取房间列表
- `GET /api/user` - 获取用户信息
- `POST /api/user` - 注册用户
- `WS /ws` - WebSocket连接

## 许可证

MIT
