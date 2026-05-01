# 构建阶段
FROM node:20-alpine AS frontend-builder
WORKDIR /app/client
COPY client/package*.json ./
RUN npm ci
COPY client/ .
RUN npm run build

FROM golang:1.21-alpine AS server-builder
WORKDIR /app/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ .
RUN CGO_ENABLED=1 GOOS=linux go build -o snake-server cmd/main.go

# 运行阶段
FROM alpine:latest
RUN apk add --no-cache sqlite-libs ca-certificates

WORKDIR /app

# 复制服务器二进制文件
COPY --from=server-builder /app/server/snake-server .

# 复制前端静态文件
COPY --from=frontend-builder /app/client/dist ./public

# 创建数据目录
RUN mkdir -p /app/data

# 暴露端口
EXPOSE 8080

# 启动服务器
CMD ["./snake-server"]
