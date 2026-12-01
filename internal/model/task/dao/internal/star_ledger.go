// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StarLedgerDao is the data access object for the table task_star_ledger.
type StarLedgerDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  StarLedgerColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// StarLedgerColumns defines and stores column names for the table task_star_ledger.
type StarLedgerColumns struct {
	Id           string // 流水编号
	MemberId     string // 成员编号
	ChangeType   string // 变动类型：task_completion/task_cancel/reward_exchange/adjustment
	Amount       string // 变动数量，增加为正减少为负
	BalanceAfter string // 变动后余额
	Title        string // 流水标题
	ReferenceId  string // 关联业务编号
	CreatedAt    string // created_at unix秒(UTC)
}

// starLedgerColumns holds the columns for the table task_star_ledger.
var starLedgerColumns = StarLedgerColumns{
	Id:           "id",
	MemberId:     "member_id",
	ChangeType:   "change_type",
	Amount:       "amount",
	BalanceAfter: "balance_after",
	Title:        "title",
	ReferenceId:  "reference_id",
	CreatedAt:    "created_at",
}

// NewStarLedgerDao creates and returns a new DAO object for table data access.
func NewStarLedgerDao(handlers ...gdb.ModelHandler) *StarLedgerDao {
	return &StarLedgerDao{
		group:    "task",
		table:    "task_star_ledger",
		columns:  starLedgerColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *StarLedgerDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *StarLedgerDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *StarLedgerDao) Columns() StarLedgerColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *StarLedgerDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *StarLedgerDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *StarLedgerDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
