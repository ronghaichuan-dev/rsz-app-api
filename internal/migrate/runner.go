package migrate

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"rslytics-app-api/internal/utils"
)

const defaultTable = "schema_migrations"

var (
	versionRE = regexp.MustCompile(`^\d{6}$`)
	tableRE   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)
)

// State 表示迁移文件相对于数据库记录的状态。
type State string

const (
	StateApplied     State = "applied"
	StatePending     State = "pending"
	StateModified    State = "modified"
	StateMissingFile State = "missing_file"
)

// Label 返回状态的中文展示文案。
func (s State) Label() string {
	switch s {
	case StateApplied:
		return "已执行"
	case StatePending:
		return "待执行"
	case StateModified:
		return "校验值不一致"
	case StateMissingFile:
		return "本地文件缺失"
	default:
		return string(s)
	}
}

// Applied 是数据库中一条迁移执行记录。
type Applied struct {
	Version     string
	Name        string
	Checksum    string
	AppliedAt   int64
	ExecutionMs int64
}

// Status 是迁移文件与执行记录的对比结果。
type Status struct {
	Version         string
	Name            string
	Checksum        string
	AppliedChecksum string
	State           State
	AppliedAt       int64
	ExecutionMs     int64
}

// UpOptions 控制本次执行的范围。
type UpOptions struct {
	To     string // 仅执行版本号不大于该值的迁移，空表示不限制
	Steps  int    // 最多执行多少个待执行迁移，0 表示不限制
	DryRun bool   // 仅打印将要执行的 SQL，不写库
}

// Runner 负责读取迁移文件并在目标数据库上执行。
type Runner struct {
	DB    gdb.DB
	Dirs  []string
	Table string
	Out   io.Writer
}

// New 创建迁移执行器，默认记录表为 schema_migrations。
// 可传入多个迁移目录，用于兼容历史平铺目录与服务专属子目录。
func New(db gdb.DB, dirs ...string) *Runner {
	return &Runner{DB: db, Dirs: dirs, Table: defaultTable}
}

func (r *Runner) output() io.Writer {
	if r.Out != nil {
		return r.Out
	}
	return os.Stdout
}

func (r *Runner) quotedTable() string {
	return "`" + r.Table + "`"
}

// Status 对比迁移目录与数据库中的执行记录。
func (r *Runner) Status(ctx context.Context) ([]Status, error) {
	migrations, err := Load(r.Dirs...)
	if err != nil {
		return nil, err
	}
	applied, err := r.fetchApplied(ctx, true)
	if err != nil {
		return nil, err
	}
	appliedByVersion := make(map[string]Applied, len(applied))
	for _, record := range applied {
		appliedByVersion[record.Version] = record
	}

	statuses := make([]Status, 0, len(migrations)+len(applied))
	localVersions := make(map[string]struct{}, len(migrations))
	for _, migration := range migrations {
		localVersions[migration.Version] = struct{}{}
		status := Status{
			Version:  migration.Version,
			Name:     migration.Name,
			Checksum: migration.Checksum,
			State:    StatePending,
		}
		if record, ok := appliedByVersion[migration.Version]; ok {
			status.State = StateApplied
			status.AppliedChecksum = record.Checksum
			status.AppliedAt = record.AppliedAt
			status.ExecutionMs = record.ExecutionMs
			if record.Checksum != migration.Checksum {
				status.State = StateModified
			}
		}
		statuses = append(statuses, status)
	}
	for version, record := range appliedByVersion {
		if _, ok := localVersions[version]; ok {
			continue
		}
		statuses = append(statuses, Status{
			Version:         version,
			Name:            record.Name,
			Checksum:        record.Checksum,
			AppliedChecksum: record.Checksum,
			State:           StateMissingFile,
			AppliedAt:       record.AppliedAt,
			ExecutionMs:     record.ExecutionMs,
		})
	}
	sort.Slice(statuses, func(i, j int) bool { return statuses[i].Version < statuses[j].Version })
	return statuses, nil
}

// PrintStatus 以表格形式输出迁移状态。
func (r *Runner) PrintStatus(ctx context.Context) error {
	statuses, err := r.Status(ctx)
	if err != nil {
		return err
	}
	out := r.output()
	fmt.Fprintf(out, "%-8s %-14s %-44s %-16s %s\n", "版本", "状态", "文件", "校验值(前12位)", "执行时间")
	for _, status := range statuses {
		appliedAt := "-"
		if status.State == StateApplied || status.State == StateModified || status.State == StateMissingFile {
			appliedAt = time.Unix(status.AppliedAt, 0).Format("2006-01-02 15:04:05")
		}
		checksum := status.Checksum
		if len(checksum) > 12 {
			checksum = checksum[:12]
		}
		fmt.Fprintf(out, "%-8s %-14s %-44s %-16s %s\n", status.Version, status.State.Label(), status.Name, checksum, appliedAt)
		if status.State == StateModified {
			fmt.Fprintf(out, "         ! 记录校验值 %s，当前文件校验值 %s；已执行迁移禁止修改\n", status.AppliedChecksum, status.Checksum)
		}
	}
	return nil
}

// Up 按顺序执行待执行迁移，成功后写入执行记录。
// MySQL 的 DDL 会隐式提交，因此单个文件内的多条语句不具备事务原子性；失败后应新增迁移修复，而不是回改旧文件。
func (r *Runner) Up(ctx context.Context, opts UpOptions) error {
	if opts.Steps < 0 {
		return fmt.Errorf("steps 不能为负数")
	}
	if opts.To != "" && !versionRE.MatchString(opts.To) {
		return fmt.Errorf("to 必须是六位迁移版本号，例如 000019")
	}
	if err := r.validateTable(); err != nil {
		return err
	}

	migrations, err := Load(r.Dirs...)
	if err != nil {
		return err
	}
	statuses, err := r.Status(ctx)
	if err != nil {
		return err
	}
	applied := make(map[string]struct{})
	for _, status := range statuses {
		switch status.State {
		case StateApplied:
			applied[status.Version] = struct{}{}
		case StateModified:
			return fmt.Errorf("迁移 %s 已被修改（记录 %s，当前 %s）；已执行迁移不可变更，请新建下一个编号的迁移文件", status.Name, status.AppliedChecksum, status.Checksum)
		case StateMissingFile:
			fmt.Fprintf(r.output(), "[警告] 数据库记录 %s 对应的本地文件缺失，已跳过校验\n", status.Version)
		}
	}

	pending := make([]Migration, 0, len(migrations))
	for _, migration := range migrations {
		if _, ok := applied[migration.Version]; ok {
			continue
		}
		if opts.To != "" && migration.Version > opts.To {
			continue
		}
		pending = append(pending, migration)
	}
	if opts.Steps > 0 && len(pending) > opts.Steps {
		pending = pending[:opts.Steps]
	}

	out := r.output()
	if len(pending) == 0 {
		fmt.Fprintln(out, "没有待执行的迁移。")
		return nil
	}
	if opts.DryRun {
		fmt.Fprintf(out, "[演练] 共 %d 个待执行迁移，以下内容不会写入数据库：\n", len(pending))
		for _, migration := range pending {
			fmt.Fprintf(out, "[演练] %s（%d 条语句）\n", migration.Name, len(migration.Statements))
			for i, statement := range migration.Statements {
				fmt.Fprintf(out, "  %2d. %s\n", i+1, shorten(statement, 160))
			}
		}
		return nil
	}

	if err := r.ensureTable(ctx); err != nil {
		return err
	}
	for _, migration := range pending {
		fmt.Fprintf(out, "[执行] %s（%d 条语句）\n", migration.Name, len(migration.Statements))
		started := time.Now()
		for i, statement := range migration.Statements {
			if _, err := r.DB.Exec(ctx, statement); err != nil {
				return fmt.Errorf("迁移 %s 第 %d 条语句执行失败: %w\nSQL: %s", migration.Name, i+1, err, shorten(statement, 240))
			}
		}
		elapsed := time.Since(started).Milliseconds()
		if _, err := r.DB.Exec(ctx,
			fmt.Sprintf("INSERT INTO %s (`version`, `name`, `checksum`, `applied_at`, `execution_ms`) VALUES (?, ?, ?, ?, ?)", r.quotedTable()),
			migration.Version, migration.Name, migration.Checksum, utils.NowUnix(), elapsed,
		); err != nil {
			return fmt.Errorf("迁移 %s 执行成功但写入执行记录失败: %w（请勿重复执行，可用 status 核对）", migration.Name, err)
		}
		fmt.Fprintf(out, "[完成] %s（耗时 %dms）\n", migration.Name, elapsed)
	}
	fmt.Fprintf(out, "迁移完成：执行 %d 个，跳过 %d 个。\n", len(pending), len(migrations)-len(pending))
	return nil
}

// Baseline 将当前迁移文件标记为已执行但不执行 SQL，用于已有手工迁移历史的数据库。
func (r *Runner) Baseline(ctx context.Context, to string) error {
	if to != "" && !versionRE.MatchString(to) {
		return fmt.Errorf("to 必须是六位迁移版本号，例如 000019")
	}
	if err := r.validateTable(); err != nil {
		return err
	}
	statuses, err := r.Status(ctx)
	if err != nil {
		return err
	}
	applied := make(map[string]Applied)
	for _, status := range statuses {
		if status.State == StateModified {
			return fmt.Errorf("迁移 %s 已被修改（记录 %s，当前 %s）；请先核对历史", status.Name, status.AppliedChecksum, status.Checksum)
		}
		if status.State == StateApplied || status.State == StateMissingFile {
			applied[status.Version] = Applied{Checksum: status.AppliedChecksum}
		}
	}

	if err := r.ensureTable(ctx); err != nil {
		return err
	}
	count := 0
	for _, status := range statuses {
		if status.State != StatePending {
			continue
		}
		if to != "" && status.Version > to {
			continue
		}
		if _, err := r.DB.Exec(ctx,
			fmt.Sprintf("INSERT INTO %s (`version`, `name`, `checksum`, `applied_at`, `execution_ms`) VALUES (?, ?, ?, ?, 0)", r.quotedTable()),
			status.Version, status.Name, status.Checksum, utils.NowUnix(),
		); err != nil {
			return fmt.Errorf("标记迁移 %s 为已执行失败: %w", status.Name, err)
		}
		fmt.Fprintf(r.output(), "[基线] 标记 %s 为已执行（未执行 SQL）\n", status.Name)
		count++
	}
	fmt.Fprintf(r.output(), "基线完成：新标记 %d 个，原有记录 %d 个。\n", count, len(applied))
	return nil
}

func (r *Runner) validateTable() error {
	if !tableRE.MatchString(r.Table) {
		return fmt.Errorf("迁移记录表名不合法：%s", r.Table)
	}
	return nil
}

func (r *Runner) tableExists(ctx context.Context) (bool, error) {
	value, err := r.DB.GetValue(ctx,
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?",
		r.Table,
	)
	if err != nil {
		return false, fmt.Errorf("检查迁移记录表失败: %w", err)
	}
	return value.Int64() > 0, nil
}

func (r *Runner) ensureTable(ctx context.Context) error {
	_, err := r.DB.Exec(ctx, fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		version VARCHAR(32) NOT NULL COMMENT '迁移版本号',
		name VARCHAR(191) NOT NULL COMMENT '迁移文件名称',
		checksum CHAR(64) NOT NULL COMMENT '迁移文件内容SHA256',
		applied_at BIGINT NOT NULL COMMENT '执行时间Unix秒',
		execution_ms BIGINT NOT NULL DEFAULT 0 COMMENT '执行耗时毫秒',
		PRIMARY KEY (version)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据库迁移执行记录'`, r.quotedTable()))
	if err != nil {
		return fmt.Errorf("创建迁移记录表 %s 失败: %w", r.Table, err)
	}
	return nil
}

func (r *Runner) fetchApplied(ctx context.Context, allowMissingTable bool) ([]Applied, error) {
	exists, err := r.tableExists(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		if allowMissingTable {
			return nil, nil
		}
		return nil, fmt.Errorf("迁移记录表 %s 不存在，请先执行 up 或 baseline", r.Table)
	}
	rows, err := r.DB.GetAll(ctx, fmt.Sprintf(
		"SELECT version, name, checksum, applied_at, execution_ms FROM %s ORDER BY version", r.quotedTable(),
	))
	if err != nil {
		return nil, fmt.Errorf("读取迁移记录失败: %w", err)
	}
	records := make([]Applied, 0, len(rows))
	for _, row := range rows {
		if row["version"] == nil {
			continue
		}
		records = append(records, Applied{
			Version:     row["version"].String(),
			Name:        row["name"].String(),
			Checksum:    row["checksum"].String(),
			AppliedAt:   row["applied_at"].Int64(),
			ExecutionMs: row["execution_ms"].Int64(),
		})
	}
	return records, nil
}

func shorten(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "..."
}
