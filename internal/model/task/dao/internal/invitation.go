// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// InvitationDao is the data access object for the table task_invitation.
type InvitationDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  InvitationColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// InvitationColumns defines and stores column names for the table task_invitation.
type InvitationColumns struct {
	Id            string // 邀请编号
	CircleId      string // 圈子编号
	InviterUserId string // 邀请人账号编号
	InviteCode    string // 邀请码
	InviteRole    string // 邀请角色：administrator管理员/member成员
	BindMemberId  string // 绑定的成员编号，0表示不限定
	ExpiresAt     string // expires_at unix秒(UTC)
	UsedBy        string // 使用人账号编号
	UsedAt        string // used_at unix秒(UTC)
	Status        string // 状态：1有效/0已使用或失效
	CreatedAt     string // created_at unix秒(UTC)
	UpdatedAt     string // updated_at unix秒(UTC)
}

// invitationColumns holds the columns for the table task_invitation.
var invitationColumns = InvitationColumns{
	Id:            "id",
	CircleId:      "circle_id",
	InviterUserId: "inviter_user_id",
	InviteCode:    "invite_code",
	InviteRole:    "invite_role",
	BindMemberId:  "bind_member_id",
	ExpiresAt:     "expires_at",
	UsedBy:        "used_by",
	UsedAt:        "used_at",
	Status:        "status",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewInvitationDao creates and returns a new DAO object for table data access.
func NewInvitationDao(handlers ...gdb.ModelHandler) *InvitationDao {
	return &InvitationDao{
		group:    "task",
		table:    "task_invitation",
		columns:  invitationColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *InvitationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *InvitationDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *InvitationDao) Columns() InvitationColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *InvitationDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *InvitationDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *InvitationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
