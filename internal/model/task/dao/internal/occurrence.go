// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OccurrenceDao is the data access object for the table task_occurrence.
type OccurrenceDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OccurrenceColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OccurrenceColumns defines and stores column names for the table task_occurrence.
type OccurrenceColumns struct {
	Id               string // 任务实例编号
	TaskId           string // 任务编号
	MemberId         string // 成员编号
	DueDate          string // 任务所属日期
	Status           string // 状态：pending待完成/completed已完成/cancelled已取消
	PenaltyApplied   string // 惩罚是否已扣：0未扣/1已扣
	PenaltyAppliedAt string // penalty_applied_at unix秒(UTC)
	Version          string // 乐观锁版本号
	CreatedAt        string // created_at unix秒(UTC)
	UpdatedAt        string // updated_at unix秒(UTC)
}

// occurrenceColumns holds the columns for the table task_occurrence.
var occurrenceColumns = OccurrenceColumns{
	Id:               "id",
	TaskId:           "task_id",
	MemberId:         "member_id",
	DueDate:          "due_date",
	Status:           "status",
	PenaltyApplied:   "penalty_applied",
	PenaltyAppliedAt: "penalty_applied_at",
	Version:          "version",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
}

// NewOccurrenceDao creates and returns a new DAO object for table data access.
func NewOccurrenceDao(handlers ...gdb.ModelHandler) *OccurrenceDao {
	return &OccurrenceDao{
		group:    "task",
		table:    "task_occurrence",
		columns:  occurrenceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OccurrenceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OccurrenceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OccurrenceDao) Columns() OccurrenceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OccurrenceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OccurrenceDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OccurrenceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
