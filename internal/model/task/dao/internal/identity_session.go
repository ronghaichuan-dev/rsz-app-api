// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// IdentitySessionDao is the data access object for the table task_identity_session.
type IdentitySessionDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  IdentitySessionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// IdentitySessionColumns defines and stores column names for the table task_identity_session.
type IdentitySessionColumns struct {
	Id        string // 会话编号
	UserId    string // 账号编号
	TokenHash string // 访问令牌哈希
	DeviceId  string // 设备编号
	IssuedAt  string // issued_at unix秒(UTC)
	ExpiresAt string // expires_at unix秒(UTC)
	RevokedAt string // revoked_at unix秒(UTC)
	CreatedAt string // created_at unix秒(UTC)
}

// identitySessionColumns holds the columns for the table task_identity_session.
var identitySessionColumns = IdentitySessionColumns{
	Id:        "id",
	UserId:    "user_id",
	TokenHash: "token_hash",
	DeviceId:  "device_id",
	IssuedAt:  "issued_at",
	ExpiresAt: "expires_at",
	RevokedAt: "revoked_at",
	CreatedAt: "created_at",
}

// NewIdentitySessionDao creates and returns a new DAO object for table data access.
func NewIdentitySessionDao(handlers ...gdb.ModelHandler) *IdentitySessionDao {
	return &IdentitySessionDao{
		group:    "task",
		table:    "task_identity_session",
		columns:  identitySessionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *IdentitySessionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *IdentitySessionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *IdentitySessionDao) Columns() IdentitySessionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *IdentitySessionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *IdentitySessionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *IdentitySessionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
