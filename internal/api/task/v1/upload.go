package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// FileUploadReq 是后端代理上传图片的请求（multipart/form-data）。
type FileUploadReq struct {
	g.Meta    `path:"/files/upload" method:"post" mime:"multipart/form-data" tags:"任务积分文件" summary:"上传图片（后端代理OSS）"`
	File      *ghttp.UploadFile `json:"file" type:"file" dc:"图片文件，字段名file，仅jpeg/png/webp/heic/heif，上限10MB"`
	UsageType string            `json:"usageType" v:"required|in:avatar,task_photo,reward" dc:"用途：avatar头像/task_photo任务照片/reward奖励照片"`
	MemberId  uint64            `json:"memberId" dc:"关联圈内成员编号，0表示不关联"`
}

// FileUploadOutput 是上传图片的业务输出。
type FileUploadOutput struct {
	FileId  string `json:"fileId" dc:"文件编号，作为photoAssetId使用；字符串类型，前端勿转成number"`
	FileUrl string `json:"fileUrl" dc:"图片可访问地址"`
}

// StsTokenReq 是获取 OSS 上传临时凭证的请求。
type StsTokenReq struct {
	g.Meta `path:"/files/sts-token" method:"post" tags:"任务积分文件" summary:"获取OSS上传临时凭证"`
}

// StsTokenOutput 是 OSS 上传临时凭证业务输出，前端凭此直传阿里云 OSS。
type StsTokenOutput struct {
	AccessKeyId     string `json:"accessKeyId" dc:"STS 临时 AccessKey ID"`
	AccessKeySecret string `json:"accessKeySecret" dc:"STS 临时 AccessKey Secret"`
	SecurityToken   string `json:"securityToken" dc:"STS 安全令牌，上传时必须携带 x-oss-security-token 头"`
	Bucket          string `json:"bucket" dc:"OSS 存储桶名称"`
	Endpoint        string `json:"endpoint" dc:"OSS 访问域名，如 https://bucket.ap-southeast-1.aliyuncs.com"`
	Region          string `json:"region" dc:"OSS 区域，如 ap-southeast-1"`
	ObjectPrefix    string `json:"objectPrefix" dc:"允许上传的对象键前缀，前端需在此基础上追加文件名"`
	Expiration      string `json:"expiration" dc:"凭证过期时间，ISO8601 格式"`
	DurationSeconds int    `json:"durationSeconds" dc:"凭证有效期秒数"`
}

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
