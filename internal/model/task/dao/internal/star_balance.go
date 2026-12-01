// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StarBalanceDao is the data access object for the table task_star_balance.
type StarBalanceDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  StarBalanceColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// StarBalanceColumns defines and stores column names for the table task_star_balance.
type StarBalanceColumns struct {
	Id        string // 余额编号
	MemberId  string // 成员编号
	Balance   string // 当前星星余额
	Version   string // 乐观锁版本号
	CreatedAt string // created_at unix秒(UTC)
	UpdatedAt string // updated_at unix秒(UTC)
}

// starBalanceColumns holds the columns for the table task_star_balance.
var starBalanceColumns = StarBalanceColumns{
	Id:        "id",
	MemberId:  "member_id",
	Balance:   "balance",
	Version:   "version",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewStarBalanceDao creates and returns a new DAO object for table data access.
func NewStarBalanceDao(handlers ...gdb.ModelHandler) *StarBalanceDao {
	return &StarBalanceDao{
		group:    "task",
		table:    "task_star_balance",
		columns:  starBalanceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *StarBalanceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *StarBalanceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *StarBalanceDao) Columns() StarBalanceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *StarBalanceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *StarBalanceDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *StarBalanceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
