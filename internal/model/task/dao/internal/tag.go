// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TagDao is the data access object for the table task_tag.
type TagDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TagColumns         // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TagColumns defines and stores column names for the table task_tag.
type TagColumns struct {
	Id        string // 标签编号
	CircleId  string // 圈子编号
	Name      string // 标签名称
	Icon      string // 标签图标
	Color     string // 标签颜色
	Status    string // 状态：1正常/0删除
	CreatedAt string // created_at unix秒(UTC)
	UpdatedAt string // updated_at unix秒(UTC)
	DeletedAt string // deleted_at unix秒(UTC)，0未删除
}

// tagColumns holds the columns for the table task_tag.
var tagColumns = TagColumns{
	Id:        "id",
	CircleId:  "circle_id",
	Name:      "name",
	Icon:      "icon",
	Color:     "color",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewTagDao creates and returns a new DAO object for table data access.
func NewTagDao(handlers ...gdb.ModelHandler) *TagDao {
	return &TagDao{
		group:    "task",
		table:    "task_tag",
		columns:  tagColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TagDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TagDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TagDao) Columns() TagColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TagDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TagDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
