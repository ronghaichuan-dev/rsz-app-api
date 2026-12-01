// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RewardAssignmentDao is the data access object for the table task_reward_assignment.
type RewardAssignmentDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  RewardAssignmentColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// RewardAssignmentColumns defines and stores column names for the table task_reward_assignment.
type RewardAssignmentColumns struct {
	Id        string // 分配编号
	RewardId  string // 奖励编号
	MemberId  string // 成员编号
	CreatedAt string // created_at unix秒(UTC)
}

// rewardAssignmentColumns holds the columns for the table task_reward_assignment.
var rewardAssignmentColumns = RewardAssignmentColumns{
	Id:        "id",
	RewardId:  "reward_id",
	MemberId:  "member_id",
	CreatedAt: "created_at",
}

// NewRewardAssignmentDao creates and returns a new DAO object for table data access.
func NewRewardAssignmentDao(handlers ...gdb.ModelHandler) *RewardAssignmentDao {
	return &RewardAssignmentDao{
		group:    "task",
		table:    "task_reward_assignment",
		columns:  rewardAssignmentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RewardAssignmentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RewardAssignmentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RewardAssignmentDao) Columns() RewardAssignmentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RewardAssignmentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RewardAssignmentDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RewardAssignmentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
