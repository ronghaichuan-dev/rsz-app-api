// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AccountDao is the data access object for the table task_account.
type AccountDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AccountColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AccountColumns defines and stores column names for the table task_account.
type AccountColumns struct {
	Id          string // 账号编号
	AuditId     string // 对外展示的账号标识
	AccountType string // 账号类型：guest游客/google谷歌/apple苹果/invite邀请码
	DisplayName string // 展示昵称
	AvatarUrl   string // 头像地址
	AvatarStyle string // 虚拟形象样式
	DeviceId    string // 登录设备编号，游客按此复用账号
	Email       string // 授权登录校验后的邮箱
	Status      string // 状态：1正常/0禁用
	CreatedAt   string // created_at unix秒(UTC)
	UpdatedAt   string // updated_at unix秒(UTC)
	DeletedAt   string // deleted_at unix秒(UTC)，0未删除
}

// accountColumns holds the columns for the table task_account.
var accountColumns = AccountColumns{
	Id:          "id",
	AuditId:     "audit_id",
	AccountType: "account_type",
	DisplayName: "display_name",
	AvatarUrl:   "avatar_url",
	AvatarStyle: "avatar_style",
	DeviceId:    "device_id",
	Email:       "email",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewAccountDao creates and returns a new DAO object for table data access.
func NewAccountDao(handlers ...gdb.ModelHandler) *AccountDao {
	return &AccountDao{
		group:    "task",
		table:    "task_account",
		columns:  accountColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AccountDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AccountDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AccountDao) Columns() AccountColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AccountDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AccountDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AccountDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
