// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RequestDeduplicationDao is the data access object for the table task_request_deduplication.
type RequestDeduplicationDao struct {
	table    string                      // table is the underlying table name of the DAO.
	group    string                      // group is the database configuration group name of the current DAO.
	columns  RequestDeduplicationColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler          // handlers for customized model modification.
}

// RequestDeduplicationColumns defines and stores column names for the table task_request_deduplication.
type RequestDeduplicationColumns struct {
	Id               string // 去重编号
	IdempotencyKey   string // 幂等键
	UserId           string // 账号编号
	Operation        string // 操作标识
	ResponseSnapshot string // 响应快照，JSON格式
	CreatedAt        string // created_at unix秒(UTC)
}

// requestDeduplicationColumns holds the columns for the table task_request_deduplication.
var requestDeduplicationColumns = RequestDeduplicationColumns{
	Id:               "id",
	IdempotencyKey:   "idempotency_key",
	UserId:           "user_id",
	Operation:        "operation",
	ResponseSnapshot: "response_snapshot",
	CreatedAt:        "created_at",
}

// NewRequestDeduplicationDao creates and returns a new DAO object for table data access.
func NewRequestDeduplicationDao(handlers ...gdb.ModelHandler) *RequestDeduplicationDao {
	return &RequestDeduplicationDao{
		group:    "task",
		table:    "task_request_deduplication",
		columns:  requestDeduplicationColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RequestDeduplicationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RequestDeduplicationDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RequestDeduplicationDao) Columns() RequestDeduplicationColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RequestDeduplicationDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RequestDeduplicationDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RequestDeduplicationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
