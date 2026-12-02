package v1

import "github.com/gogf/gf/v2/frame/g"

// FileRegisterReq 是登记客户端直传文件的请求。
type FileRegisterReq struct {
	g.Meta      `path:"/files/register" method:"post" tags:"任务积分文件" summary:"登记上传文件"`
	UsageType   string `json:"usageType" v:"required|in:avatar,task_photo,reward" dc:"用途：avatar头像/task_photo任务照片/reward奖励照片"`
	FileUrl     string `json:"fileUrl" v:"required|length:1,1024" dc:"对象存储文件地址"`
	FileName    string `json:"fileName" v:"length:0,256" dc:"原始文件名"`
	ContentType string `json:"contentType" v:"required|length:1,64" dc:"文件MIME类型，仅图片"`
	FileSize    uint64 `json:"fileSize" v:"required|min:1" dc:"文件字节数，上限10MB"`
	MemberId    uint64 `json:"memberId" dc:"关联圈内成员编号，0表示不关联"`
}

// FileRegisterOutput 是登记上传文件的业务输出。
type FileRegisterOutput struct {
	FileId string `json:"fileId" dc:"文件编号，作为photoAssetId使用；字符串类型，值可能是纯数字字符串，前端勿转成number"`
}
