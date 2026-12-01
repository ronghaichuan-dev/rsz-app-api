// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CircleMemberDao is the data access object for the table task_circle_member.
type CircleMemberDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  CircleMemberColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// CircleMemberColumns defines and stores column names for the table task_circle_member.
type CircleMemberColumns struct {
	Id          string // 成员编号
	CircleId    string // 圈子编号
	UserId      string // 账号编号
	Role        string // 角色：owner所有者/administrator管理员/member成员
	DisplayName string // 圈内展示名称
	Gender      string // 性别：male男/female女/空未设置
	AvatarUrl   string // 圈内头像地址
	AvatarStyle string // 虚拟形象样式
	BindStatus  string // 绑定状态：0未绑定/1已绑定
	Status      string // 状态：1正常/0移除
	CreatedAt   string // created_at unix秒(UTC)
	UpdatedAt   string // updated_at unix秒(UTC)
	DeletedAt   string // deleted_at unix秒(UTC)，0未删除
}

// circleMemberColumns holds the columns for the table task_circle_member.
var circleMemberColumns = CircleMemberColumns{
	Id:          "id",
	CircleId:    "circle_id",
	UserId:      "user_id",
	Role:        "role",
	DisplayName: "display_name",
	Gender:      "gender",
	AvatarUrl:   "avatar_url",
	AvatarStyle: "avatar_style",
	BindStatus:  "bind_status",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewCircleMemberDao creates and returns a new DAO object for table data access.
func NewCircleMemberDao(handlers ...gdb.ModelHandler) *CircleMemberDao {
	return &CircleMemberDao{
		group:    "task",
		table:    "task_circle_member",
		columns:  circleMemberColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CircleMemberDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CircleMemberDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CircleMemberDao) Columns() CircleMemberColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CircleMemberDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CircleMemberDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CircleMemberDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
