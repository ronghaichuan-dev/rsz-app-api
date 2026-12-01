// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CircleDao is the data access object for the table task_circle.
type CircleDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  CircleColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// CircleColumns defines and stores column names for the table task_circle.
type CircleColumns struct {
	Id          string // 圈子编号
	OwnerUserId string // 创建者账号编号
	Name        string // 圈子名称
	Timezone    string // 圈子时区IANA标识，如Asia/Shanghai
	AvatarUrl   string // 圈子头像地址
	Description string // 圈子描述
	Status      string // 状态：1正常/0解散
	CreatedAt   string // created_at unix秒(UTC)
	UpdatedAt   string // updated_at unix秒(UTC)
	DeletedAt   string // deleted_at unix秒(UTC)，0未删除
}

// circleColumns holds the columns for the table task_circle.
var circleColumns = CircleColumns{
	Id:          "id",
	OwnerUserId: "owner_user_id",
	Name:        "name",
	Timezone:    "timezone",
	AvatarUrl:   "avatar_url",
	Description: "description",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewCircleDao creates and returns a new DAO object for table data access.
func NewCircleDao(handlers ...gdb.ModelHandler) *CircleDao {
	return &CircleDao{
		group:    "task",
		table:    "task_circle",
		columns:  circleColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CircleDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CircleDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CircleDao) Columns() CircleColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CircleDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CircleDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CircleDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
