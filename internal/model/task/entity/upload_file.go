// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UploadFile is the golang structure for table upload_file.
type UploadFile struct {
	Id               uint64 `json:"id"               orm:"id"                 description:"文件编号"`                                  // 文件编号
	UploaderUserId   uint64 `json:"uploaderUserId"   orm:"uploader_user_id"   description:"上传者账号编号"`                               // 上传者账号编号
	MemberId         uint64 `json:"memberId"         orm:"member_id"          description:"关联圈内成员编号，0表示不关联"`                       // 关联圈内成员编号，0表示不关联
	UsageType        string `json:"usageType"        orm:"usage_type"         description:"用途：avatar头像/task_photo任务照片/reward奖励照片"` // 用途：avatar头像/task_photo任务照片/reward奖励照片
	FileUrl          string `json:"fileUrl"          orm:"file_url"           description:"对象存储文件地址"`                              // 对象存储文件地址
	FileName         string `json:"fileName"         orm:"file_name"          description:"原始文件名"`                                 // 原始文件名
	ContentType      string `json:"contentType"      orm:"content_type"       description:"文件MIME类型"`                              // 文件MIME类型
	FileSize         uint64 `json:"fileSize"         orm:"file_size"          description:"文件字节数"`                                 // 文件字节数
	CreatedAt        int64  `json:"createdAt"        orm:"created_at"         description:"created_at unix秒(UTC)"`                 // created_at unix秒(UTC)
	StorageProvider  string `json:"storageProvider"  orm:"storage_provider"   description:"受管存储方式：oss对象存储/local本地目录，空表示未核验"`       // 受管存储方式：oss对象存储/local本地目录，空表示未核验
	StorageLocation  string `json:"storageLocation"  orm:"storage_location"   description:"存储位置：对象存储桶及区域或本地绝对目录"`                  // 存储位置：对象存储桶及区域或本地绝对目录
	ObjectKey        string `json:"objectKey"        orm:"object_key"         description:"服务端确认的对象键，未核验时为空"`                      // 服务端确认的对象键，未核验时为空
	CleanupStatus    uint   `json:"cleanupStatus"    orm:"cleanup_status"     description:"清理状态：1可用/2待清理/3清理中/4已清理/5上传中"`          // 清理状态：1可用/2待清理/3清理中/4已清理/5上传中
	CleanupAfter     int64  `json:"cleanupAfter"     orm:"cleanup_after"      description:"下次可领取的时间或领取到期时间，Unix秒，0表示未安排"`          // 下次可领取的时间或领取到期时间，Unix秒，0表示未安排
	CleanupAttempts  uint   `json:"cleanupAttempts"  orm:"cleanup_attempts"   description:"连续清理失败次数"`                              // 连续清理失败次数
	CleanupRefreshId string `json:"cleanupRefreshId" orm:"cleanup_refresh_id" description:"清理时提交的内容分发缓存刷新任务编号"`                    // 清理时提交的内容分发缓存刷新任务编号
}
