// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CircleSelectionDao is the data access object for the table task_circle_selection.
type CircleSelectionDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  CircleSelectionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// CircleSelectionColumns defines and stores column names for the table task_circle_selection.
type CircleSelectionColumns struct {
	Id        string // 选择编号
	UserId    string // 账号编号
	CircleId  string // 圈子编号
	CreatedAt string // created_at unix秒(UTC)
	UpdatedAt string // updated_at unix秒(UTC)
}

// circleSelectionColumns holds the columns for the table task_circle_selection.
var circleSelectionColumns = CircleSelectionColumns{
	Id:        "id",
	UserId:    "user_id",
	CircleId:  "circle_id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewCircleSelectionDao creates and returns a new DAO object for table data access.
func NewCircleSelectionDao(handlers ...gdb.ModelHandler) *CircleSelectionDao {
	return &CircleSelectionDao{
		group:    "task",
		table:    "task_circle_selection",
		columns:  circleSelectionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CircleSelectionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CircleSelectionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CircleSelectionDao) Columns() CircleSelectionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CircleSelectionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CircleSelectionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CircleSelectionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
