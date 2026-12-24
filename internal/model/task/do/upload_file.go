// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UploadFile is the golang structure of table task_upload_file for DAO operations like Where/Data.
type UploadFile struct {
	g.Meta           `orm:"table:task_upload_file, do:true"`
	Id               any // 文件编号
	UploaderUserId   any // 上传者账号编号
	MemberId         any // 关联圈内成员编号，0表示不关联
	UsageType        any // 用途：avatar头像/task_photo任务照片/reward奖励照片
	FileUrl          any // 对象存储文件地址
	FileName         any // 原始文件名
	ContentType      any // 文件MIME类型
	FileSize         any // 文件字节数
	CreatedAt        any // created_at unix秒(UTC)
	StorageProvider  any // 受管存储方式：oss对象存储/local本地目录，空表示未核验
	StorageLocation  any // 存储位置：对象存储桶及区域或本地绝对目录
	ObjectKey        any // 服务端确认的对象键，未核验时为空
	CleanupStatus    any // 清理状态：1可用/2待清理/3清理中/4已清理/5上传中
	CleanupAfter     any // 下次可领取的时间或领取到期时间，Unix秒，0表示未安排
	CleanupAttempts  any // 连续清理失败次数
	CleanupRefreshId any // 清理时提交的内容分发缓存刷新任务编号
}
