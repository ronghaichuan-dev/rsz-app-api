// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AssignmentDao is the data access object for the table task_assignment.
type AssignmentDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AssignmentColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AssignmentColumns defines and stores column names for the table task_assignment.
type AssignmentColumns struct {
	Id        string // 分配编号
	TaskId    string // 任务编号
	MemberId  string // 成员编号
	CreatedAt string // created_at unix秒(UTC)
}

// assignmentColumns holds the columns for the table task_assignment.
var assignmentColumns = AssignmentColumns{
	Id:        "id",
	TaskId:    "task_id",
	MemberId:  "member_id",
	CreatedAt: "created_at",
}

// NewAssignmentDao creates and returns a new DAO object for table data access.
func NewAssignmentDao(handlers ...gdb.ModelHandler) *AssignmentDao {
	return &AssignmentDao{
		group:    "task",
		table:    "task_assignment",
		columns:  assignmentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AssignmentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AssignmentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AssignmentDao) Columns() AssignmentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AssignmentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AssignmentDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AssignmentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
