package migrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"

	migratelib "rslytics-app-api/internal/migrate"
	serverconfig "rslytics-app-api/internal/server/config"
)

// Main 是数据库迁移 CLI 的 GoFrame 启动命令。
var Main = gcmd.Command{
	Name:  "migrate",
	Usage: "migrate <up|status|baseline> [-e dev] [-a task] [options]",
	Brief: "apply SQL migrations from manifest/sql",
	Arguments: []gcmd.Argument{
		{Name: "env", Short: "e", Default: serverconfig.DefaultEnv, Brief: "runtime environment: dev, test, prod"},
		{Name: "app", Short: "a", Default: "task", Brief: "service name: selects config/<app>/config.<env>.yaml and manifest/sql/<app>"},
		{Name: "dir", Short: "d", Brief: "migration directories (comma separated); default resolved from --app"},
		{Name: "dsn", Short: "c", Brief: "override database link, e.g. mysql:root:pwd@tcp(127.0.0.1:3306)/db?loc=UTC&parseTime=true"},
		{Name: "table", Short: "t", Default: "schema_migrations", Brief: "table storing applied migration records"},
		{Name: "to", Short: "o", Brief: "only apply/mark migrations up to this six-digit version"},
		{Name: "steps", Short: "n", Brief: "limit how many pending migrations up applies"},
		{Name: "dry-run", Short: "r", Orphan: true, Brief: "print pending SQL without executing it"},
	},
	Func: run,
}

func run(ctx context.Context, parser *gcmd.Parser) error {
	action := strings.ToLower(strings.TrimSpace(parser.GetArg(1, "status").String()))
	app := strings.TrimSpace(parser.GetOpt("app", "task").String())
	if !serviceNameRE.MatchString(app) {
		return fmt.Errorf("服务名不合法：%s，仅允许字母、数字、下划线和连字符", app)
	}
	dir := strings.TrimSpace(parser.GetOpt("dir").String())
	dirs, err := resolveDirs(app, dir)
	if err != nil {
		return err
	}
	table := strings.TrimSpace(parser.GetOpt("table", "schema_migrations").String())
	dsn := strings.TrimSpace(parser.GetOpt("dsn").String())
	to := strings.TrimSpace(parser.GetOpt("to").String())
	dryRun := parser.GetOpt("dry-run") != nil
	steps := 0
	if raw := strings.TrimSpace(parser.GetOpt("steps").String()); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("steps 必须是整数: %s", raw)
		}
		steps = parsed
	}

	switch action {
	case "up", "status", "baseline":
	default:
		return fmt.Errorf("未知的迁移命令 %q，支持 up、status、baseline", action)
	}

	db, err := openDB(ctx, parser, app, serverconfig.ResolveEnv(parser), dsn)
	if err != nil {
		return err
	}
	runner := migratelib.New(db, dirs...)
	runner.Table = table
	fmt.Printf("服务 %s，迁移目录：%s\n", app, strings.Join(dirs, ", "))

	switch action {
	case "status":
		return runner.PrintStatus(ctx)
	case "baseline":
		return runner.Baseline(ctx, to)
	case "up":
		if dryRun && to != "" && steps > 0 {
			return fmt.Errorf("dry-run 时 to 与 steps 只能指定一个")
		}
		return runner.Up(ctx, migratelib.UpOptions{To: to, Steps: steps, DryRun: dryRun})
	}
	return nil
}

var serviceNameRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// resolveDirs 按服务解析迁移目录：
// 显式 --dir 优先（支持逗号分隔多个目录）；否则使用 manifest/sql/<app>。
// task 服务额外兼容历史平铺目录 manifest/sql，以便继续执行 000010 起的既有迁移。
func resolveDirs(app, dir string) ([]string, error) {
	if dir != "" {
		dirs := make([]string, 0)
		for _, part := range strings.Split(dir, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				dirs = append(dirs, trimmed)
			}
		}
		if len(dirs) == 0 {
			return nil, fmt.Errorf("--dir 未指定有效目录")
		}
		return dirs, nil
	}

	legacyDir := filepath.Join("manifest", "sql")
	serviceDir := filepath.Join(legacyDir, app)
	if app == "task" {
		dirs := make([]string, 0, 2)
		if isDir(legacyDir) {
			dirs = append(dirs, legacyDir)
		}
		if isDir(serviceDir) {
			dirs = append(dirs, serviceDir)
		}
		if len(dirs) == 0 {
			return nil, fmt.Errorf("迁移目录 %s 不存在，请用 --dir 指定", legacyDir)
		}
		return dirs, nil
	}
	if !isDir(serviceDir) {
		return nil, fmt.Errorf("服务 %s 的迁移目录 %s 不存在，请用 --dir 指定", app, serviceDir)
	}
	return []string{serviceDir}, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// openDB 优先使用 --dsn，否则按服务和环境加载 config/<app>/config.<env>.yaml。
func openDB(ctx context.Context, parser *gcmd.Parser, app, env, dsn string) (gdb.DB, error) {
	if dsn != "" {
		if err := gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: dsn}}); err != nil {
			return nil, fmt.Errorf("解析 --dsn 失败: %w", err)
		}
	} else {
		serverconfig.SetFile(app, env)
	}
	return g.DB(), nil
}
