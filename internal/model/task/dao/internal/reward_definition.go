// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RewardDefinitionDao is the data access object for the table task_reward_definition.
type RewardDefinitionDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  RewardDefinitionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// RewardDefinitionColumns defines and stores column names for the table task_reward_definition.
type RewardDefinitionColumns struct {
	Id            string // 奖励编号
	CircleId      string // 圈子编号
	CreatorUserId string // 创建人账号编号
	Name          string // 奖励名称
	Description   string // 奖励描述
	Icon          string // 奖励图标
	PhotoAssetId  string // 奖励照片资源编号
	CostStars     string // 兑换所需星星数
	RepeatRule    string // 重复兑换规则：none/day/week/month
	CooldownDays  string // 兑换冷却天数
	Status        string // 状态：1正常/0删除
	CreatedAt     string // created_at unix秒(UTC)
	UpdatedAt     string // updated_at unix秒(UTC)
	DeletedAt     string // deleted_at unix秒(UTC)，0未删除
}

// rewardDefinitionColumns holds the columns for the table task_reward_definition.
var rewardDefinitionColumns = RewardDefinitionColumns{
	Id:            "id",
	CircleId:      "circle_id",
	CreatorUserId: "creator_user_id",
	Name:          "name",
	Description:   "description",
	Icon:          "icon",
	PhotoAssetId:  "photo_asset_id",
	CostStars:     "cost_stars",
	RepeatRule:    "repeat_rule",
	CooldownDays:  "cooldown_days",
	Status:        "status",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
}

// NewRewardDefinitionDao creates and returns a new DAO object for table data access.
func NewRewardDefinitionDao(handlers ...gdb.ModelHandler) *RewardDefinitionDao {
	return &RewardDefinitionDao{
		group:    "task",
		table:    "task_reward_definition",
		columns:  rewardDefinitionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RewardDefinitionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RewardDefinitionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RewardDefinitionDao) Columns() RewardDefinitionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RewardDefinitionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RewardDefinitionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RewardDefinitionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
