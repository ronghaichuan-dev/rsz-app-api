// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserSettingDao is the data access object for the table task_user_setting.
type UserSettingDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserSettingColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserSettingColumns defines and stores column names for the table task_user_setting.
type UserSettingColumns struct {
	Id            string // 设置编号
	UserId        string // 账号编号
	Theme         string // 主题：light浅色/dark深色/system跟随系统
	Language      string // 语言标识
	WeekStart     string // 每周起始日：monday周一/sunday周日
	NotifyEnabled string // 通知开关：1开启/0关闭
	CreatedAt     string // created_at unix秒(UTC)
	UpdatedAt     string // updated_at unix秒(UTC)
}

// userSettingColumns holds the columns for the table task_user_setting.
var userSettingColumns = UserSettingColumns{
	Id:            "id",
	UserId:        "user_id",
	Theme:         "theme",
	Language:      "language",
	WeekStart:     "week_start",
	NotifyEnabled: "notify_enabled",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewUserSettingDao creates and returns a new DAO object for table data access.
func NewUserSettingDao(handlers ...gdb.ModelHandler) *UserSettingDao {
	return &UserSettingDao{
		group:    "task",
		table:    "task_user_setting",
		columns:  userSettingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserSettingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserSettingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserSettingDao) Columns() UserSettingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserSettingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserSettingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserSettingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
