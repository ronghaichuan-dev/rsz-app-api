// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UploadFileDao is the data access object for the table task_upload_file.
type UploadFileDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UploadFileColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UploadFileColumns defines and stores column names for the table task_upload_file.
type UploadFileColumns struct {
	Id               string // 文件编号
	UploaderUserId   string // 上传者账号编号
	MemberId         string // 关联圈内成员编号，0表示不关联
	UsageType        string // 用途：avatar头像/task_photo任务照片/reward奖励照片
	FileUrl          string // 对象存储文件地址
	FileName         string // 原始文件名
	ContentType      string // 文件MIME类型
	FileSize         string // 文件字节数
	CreatedAt        string // created_at unix秒(UTC)
	StorageProvider  string // 受管存储方式：oss对象存储/local本地目录，空表示未核验
	StorageLocation  string // 存储位置：对象存储桶及区域或本地绝对目录
	ObjectKey        string // 服务端确认的对象键，未核验时为空
	CleanupStatus    string // 清理状态：1可用/2待清理/3清理中/4已清理/5上传中
	CleanupAfter     string // 下次可领取的时间或领取到期时间，Unix秒，0表示未安排
	CleanupAttempts  string // 连续清理失败次数
	CleanupRefreshId string // 清理时提交的内容分发缓存刷新任务编号
}

// uploadFileColumns holds the columns for the table task_upload_file.
var uploadFileColumns = UploadFileColumns{
	Id:               "id",
	UploaderUserId:   "uploader_user_id",
	MemberId:         "member_id",
	UsageType:        "usage_type",
	FileUrl:          "file_url",
	FileName:         "file_name",
	ContentType:      "content_type",
	FileSize:         "file_size",
	CreatedAt:        "created_at",
	StorageProvider:  "storage_provider",
	StorageLocation:  "storage_location",
	ObjectKey:        "object_key",
	CleanupStatus:    "cleanup_status",
	CleanupAfter:     "cleanup_after",
	CleanupAttempts:  "cleanup_attempts",
	CleanupRefreshId: "cleanup_refresh_id",
}

// NewUploadFileDao creates and returns a new DAO object for table data access.
func NewUploadFileDao(handlers ...gdb.ModelHandler) *UploadFileDao {
	return &UploadFileDao{
		group:    "task",
		table:    "task_upload_file",
		columns:  uploadFileColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UploadFileDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UploadFileDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UploadFileDao) Columns() UploadFileColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UploadFileDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UploadFileDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UploadFileDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
