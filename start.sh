#!/bin/bash

echo "启动行李寄存系统"
echo ""

# 启动后端
echo "启动 Go 后端服务..."
go run main.go &
BACKEND_PID=$!

# 等待后端启动
sleep 2

# 启动前端
echo "启动前端服务..."
cd frontend-simple
python3 -m http.server 3000 &
FRONTEND_PID=$!

echo ""
echo "服务启动成功！"
echo "后端地址: http://localhost:8080"
echo "前端地址: http://localhost:3000"
echo ""
echo "按 Ctrl+C 停止所有服务"

# 等待用户中断
trap "kill $BACKEND_PID $FRONTEND_PID; exit" INT
wait
