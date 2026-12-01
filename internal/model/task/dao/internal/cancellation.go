// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CancellationDao is the data access object for the table task_cancellation.
type CancellationDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  CancellationColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// CancellationColumns defines and stores column names for the table task_cancellation.
type CancellationColumns struct {
	Id           string // 取消编号
	OccurrenceId string // 任务实例编号
	MemberId     string // 成员编号
	Reason       string // 取消原因
	CancelledAt  string // cancelled_at unix秒(UTC)
	CreatedAt    string // created_at unix秒(UTC)
}

// cancellationColumns holds the columns for the table task_cancellation.
var cancellationColumns = CancellationColumns{
	Id:           "id",
	OccurrenceId: "occurrence_id",
	MemberId:     "member_id",
	Reason:       "reason",
	CancelledAt:  "cancelled_at",
	CreatedAt:    "created_at",
}

// NewCancellationDao creates and returns a new DAO object for table data access.
func NewCancellationDao(handlers ...gdb.ModelHandler) *CancellationDao {
	return &CancellationDao{
		group:    "task",
		table:    "task_cancellation",
		columns:  cancellationColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CancellationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CancellationDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CancellationDao) Columns() CancellationColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CancellationDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CancellationDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CancellationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
