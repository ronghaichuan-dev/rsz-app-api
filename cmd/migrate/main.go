package main

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/os/gctx"

	"rslytics-app-api/internal/server/migrate"
)

// main 启动数据库迁移命令行工具。
func main() {
	migrate.Main.Run(gctx.GetInitCtx())
}
