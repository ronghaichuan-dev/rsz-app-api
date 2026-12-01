@echo off
chcp 65001 >nul
setlocal EnableExtensions

REM ============================================================
REM start-task.bat
REM 拉取 Git 仓库最新代码 -> 执行数据库迁移 -> 启动 task 服务
REM 用法: start-task.bat [dev|test|prod]   (默认 dev)
REM ============================================================

set "APP_ENV=%~1"
if "%APP_ENV%"=="" set "APP_ENV=dev"

if /i "%APP_ENV%"=="dev"  goto env_ok
if /i "%APP_ENV%"=="test" goto env_ok
if /i "%APP_ENV%"=="prod" goto env_ok
echo [错误] 环境参数只能是 dev、test 或 prod，当前: %APP_ENV%
exit /b 2
:env_ok

REM 脚本所在目录即仓库根目录
set "REPO_DIR=%~dp0"
cd /d "%REPO_DIR%"
if errorlevel 1 (
    echo [错误] 无法进入仓库目录: %REPO_DIR%
    exit /b 1
)

where git >nul 2>&1
if errorlevel 1 (
    echo [错误] 未找到 git，请先安装 Git 并加入 PATH。
    exit /b 1
)

where go >nul 2>&1
if errorlevel 1 (
    echo [错误] 未找到 go，请先安装 Go 并加入 PATH。
    exit /b 1
)

git rev-parse --is-inside-work-tree >nul 2>&1
if errorlevel 1 (
    echo [错误] 当前目录不是 Git 仓库: %REPO_DIR%
    exit /b 1
)

echo [1/3] 拉取仓库最新代码...
git pull
if errorlevel 1 (
    echo [错误] git pull 失败，请检查网络或本地未提交的修改。
    exit /b 1
)

echo [2/3] 执行数据库迁移（task / %APP_ENV%）...
go run ./cmd/migrate up -a task -e %APP_ENV%
if errorlevel 1 (
    echo [错误] 数据库迁移失败，已停止启动 task 服务。
    exit /b 1
)

echo [3/3] 启动 task 服务（%APP_ENV%，配置: config\task\config.%APP_ENV%.yaml）...
echo       按 Ctrl+C 停止服务。
go run ./cmd/task -e %APP_ENV%
exit /b %errorlevel%
