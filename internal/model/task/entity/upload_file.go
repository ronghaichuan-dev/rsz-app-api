// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UploadFile is the golang structure for table upload_file.
type UploadFile struct {
	Id             uint64 `json:"id"             orm:"id"               description:"文件编号"`                                  // 文件编号
	UploaderUserId uint64 `json:"uploaderUserId" orm:"uploader_user_id" description:"上传者账号编号"`                               // 上传者账号编号
	MemberId       uint64 `json:"memberId"       orm:"member_id"        description:"关联圈内成员编号，0表示不关联"`                       // 关联圈内成员编号，0表示不关联
	UsageType      string `json:"usageType"      orm:"usage_type"       description:"用途：avatar头像/task_photo任务照片/reward奖励照片"` // 用途：avatar头像/task_photo任务照片/reward奖励照片
	FileUrl        string `json:"fileUrl"        orm:"file_url"         description:"对象存储文件地址"`                              // 对象存储文件地址
	FileName       string `json:"fileName"       orm:"file_name"        description:"原始文件名"`                                 // 原始文件名
	ContentType    string `json:"contentType"    orm:"content_type"     description:"文件MIME类型"`                              // 文件MIME类型
	FileSize       uint64 `json:"fileSize"       orm:"file_size"        description:"文件字节数"`                                 // 文件字节数
	CreatedAt      int64  `json:"createdAt"      orm:"created_at"       description:"created_at unix秒(UTC)"`                 // created_at unix秒(UTC)
}
