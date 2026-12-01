// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DefinitionDao is the data access object for the table task_definition.
type DefinitionDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DefinitionColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DefinitionColumns defines and stores column names for the table task_definition.
type DefinitionColumns struct {
	Id             string // 任务编号
	CircleId       string // 圈子编号
	CreatorUserId  string // 创建人账号编号
	Title          string // 任务名称
	Notes          string // 任务备注
	Icon           string // 任务图标
	TagId          string // 任务标签编号
	RewardStars    string // 每次完成奖励星星数
	PenaltyStars   string // 未完成惩罚星星数
	PenaltyEnabled string // 惩罚开关：1开启/0关闭
	RepeatRule     string // 重复规则：none/day/week/month/year/custom
	RepeatConfig   string // 重复规则配置，JSON格式
	RepeatEndCount string // 重复按次数结束：大于0时生成指定数量实例
	TimeLimit      string // 时间限制：all_day限时按custom配置
	TimeLimitTime  string // 截止时间点HH:mm，仅time_limit=custom时有效
	DeadlineAt     string // 任务截止时间点Unix秒(UTC)，0表示无截止
	ReminderConfig string // 提醒配置，JSON格式
	StartDate      string // 开始日期
	EndDate        string // 结束日期
	RequirePhoto   string // 是否需要照片凭证：1需要/0不需要
	Status         string // 状态：1正常/0删除
	CreatedAt      string // created_at unix秒(UTC)
	UpdatedAt      string // updated_at unix秒(UTC)
	DeletedAt      string // deleted_at unix秒(UTC)，0未删除
}

// definitionColumns holds the columns for the table task_definition.
var definitionColumns = DefinitionColumns{
	Id:             "id",
	CircleId:       "circle_id",
	CreatorUserId:  "creator_user_id",
	Title:          "title",
	Notes:          "notes",
	Icon:           "icon",
	TagId:          "tag_id",
	RewardStars:    "reward_stars",
	PenaltyStars:   "penalty_stars",
	PenaltyEnabled: "penalty_enabled",
	RepeatRule:     "repeat_rule",
	RepeatConfig:   "repeat_config",
	RepeatEndCount: "repeat_end_count",
	TimeLimit:      "time_limit",
	TimeLimitTime:  "time_limit_time",
	DeadlineAt:     "deadline_at",
	ReminderConfig: "reminder_config",
	StartDate:      "start_date",
	EndDate:        "end_date",
	RequirePhoto:   "require_photo",
	Status:         "status",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
	DeletedAt:      "deleted_at",
}

// NewDefinitionDao creates and returns a new DAO object for table data access.
func NewDefinitionDao(handlers ...gdb.ModelHandler) *DefinitionDao {
	return &DefinitionDao{
		group:    "task",
		table:    "task_definition",
		columns:  definitionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DefinitionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DefinitionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DefinitionDao) Columns() DefinitionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DefinitionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DefinitionDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *DefinitionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
