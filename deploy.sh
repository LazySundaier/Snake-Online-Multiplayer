#!/bin/bash

set -e

echo "=== 贪吃蛇游戏部署脚本 ==="

# 构建前端
echo "1. 构建前端..."
cd client
npm run build
cd ..

# 编译服务器
echo "2. 编译服务器..."
cd server
go build -o snake-server cmd/main.go
cd ..

# 创建部署目录
echo "3. 创建部署目录..."
mkdir -p deploy/public
mkdir -p deploy/data

# 复制文件
echo "4. 复制文件..."
cp server/snake-server deploy/
cp -r client/dist/* deploy/public/

# 创建启动脚本
cat > deploy/start.sh << 'EOF'
#!/bin/bash
cd "$(dirname "$0")"
./snake-server
EOF
chmod +x deploy/start.sh

echo "=== 部署完成 ==="
echo "运行方式: cd deploy && ./start.sh"
echo "访问地址: http://localhost:8080"
