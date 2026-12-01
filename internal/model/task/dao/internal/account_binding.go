// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AccountBindingDao is the data access object for the table task_account_binding.
type AccountBindingDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  AccountBindingColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// AccountBindingColumns defines and stores column names for the table task_account_binding.
type AccountBindingColumns struct {
	Id          string // 绑定编号
	UserId      string // 账号编号
	Provider    string // 授权提供方：google/apple
	ProviderSub string // 授权方唯一用户标识
	DeviceId    string // 绑定设备编号
	CreatedAt   string // created_at unix秒(UTC)
	UpdatedAt   string // updated_at unix秒(UTC)
}

// accountBindingColumns holds the columns for the table task_account_binding.
var accountBindingColumns = AccountBindingColumns{
	Id:          "id",
	UserId:      "user_id",
	Provider:    "provider",
	ProviderSub: "provider_sub",
	DeviceId:    "device_id",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewAccountBindingDao creates and returns a new DAO object for table data access.
func NewAccountBindingDao(handlers ...gdb.ModelHandler) *AccountBindingDao {
	return &AccountBindingDao{
		group:    "task",
		table:    "task_account_binding",
		columns:  accountBindingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AccountBindingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AccountBindingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AccountBindingDao) Columns() AccountBindingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AccountBindingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AccountBindingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AccountBindingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
