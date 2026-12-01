// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RewardExchangeDao is the data access object for the table task_reward_exchange.
type RewardExchangeDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  RewardExchangeColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// RewardExchangeColumns defines and stores column names for the table task_reward_exchange.
type RewardExchangeColumns struct {
	Id          string // 兑换编号
	RewardId    string // 奖励编号
	MemberId    string // 成员编号
	CostStars   string // 兑换耗费星星数
	Status      string // 状态：pending待兑现/redeemed已兑现/cancelled已撤销
	Note        string // 兑换备注
	ExchangedAt string // exchanged_at unix秒(UTC)
	HandledAt   string // handled_at unix秒(UTC)
	CreatedAt   string // created_at unix秒(UTC)
	UpdatedAt   string // updated_at unix秒(UTC)
}

// rewardExchangeColumns holds the columns for the table task_reward_exchange.
var rewardExchangeColumns = RewardExchangeColumns{
	Id:          "id",
	RewardId:    "reward_id",
	MemberId:    "member_id",
	CostStars:   "cost_stars",
	Status:      "status",
	Note:        "note",
	ExchangedAt: "exchanged_at",
	HandledAt:   "handled_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewRewardExchangeDao creates and returns a new DAO object for table data access.
func NewRewardExchangeDao(handlers ...gdb.ModelHandler) *RewardExchangeDao {
	return &RewardExchangeDao{
		group:    "task",
		table:    "task_reward_exchange",
		columns:  rewardExchangeColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RewardExchangeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RewardExchangeDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RewardExchangeDao) Columns() RewardExchangeColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RewardExchangeDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RewardExchangeDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RewardExchangeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
