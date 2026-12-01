// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UploadFile is the golang structure of table task_upload_file for DAO operations like Where/Data.
type UploadFile struct {
	g.Meta         `orm:"table:task_upload_file, do:true"`
	Id             any // 文件编号
	UploaderUserId any // 上传者账号编号
	MemberId       any // 关联圈内成员编号，0表示不关联
	UsageType      any // 用途：avatar头像/task_photo任务照片/reward奖励照片
	FileUrl        any // 对象存储文件地址
	FileName       any // 原始文件名
	ContentType    any // 文件MIME类型
	FileSize       any // 文件字节数
	CreatedAt      any // created_at unix秒(UTC)
}
