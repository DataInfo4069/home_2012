@echo off
echo 启动行李寄存系统
echo.

echo 启动 Go 后端服务...
start "Go Backend" cmd /k "go run main.go"

timeout /t 2 /nobreak >nul

echo 启动前端服务...
cd frontend-simple
start "Frontend" cmd /k "python -m http.server 3000"

echo.
echo 服务启动成功！
echo 后端地址: http://localhost:8080
echo 前端地址: http://localhost:3000
echo.
echo 关闭窗口即可停止服务
pause
