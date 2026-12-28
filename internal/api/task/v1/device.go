package v1

import "github.com/gogf/gf/v2/frame/g"

const (
	// DevicePlatformIOS 表示 iOS。
	DevicePlatformIOS = "ios"
	// DevicePlatformAndroid 表示 Android。
	DevicePlatformAndroid = "android"
	// DevicePlatformWeb 表示 Web。
	DevicePlatformWeb = "web"
)

// DeviceNotificationSaveReq 是登记或更新设备令牌请求。
// 重复登记时保留未提交的设置；首次登记时未提交的分类开关默认开启。
type DeviceNotificationSaveReq struct {
	g.Meta        `path:"/devices/notification" method:"put" tags:"任务积分设备" summary:"登记或更新设备推送令牌"`
	DeviceId      string `json:"deviceId" v:"required|max-length:128" dc:"客户端设备编号"`
	Platform      string `json:"platform" v:"in:,ios,android,web" dc:"平台：ios/android/web"`
	DeviceToken   string `json:"deviceToken" v:"max-length:512" dc:"FCM 注册令牌；留空保留已有令牌，解绑请调用 DELETE 接口"`
	Authorized    *bool  `json:"authorized" dc:"是否已授权通知；省略时保留原设置，首次登记默认未授权"`
	TaskEnabled   *bool  `json:"taskEnabled" dc:"任务类通知是否推送；省略时保留原设置，首次登记默认开启"`
	RewardEnabled *bool  `json:"rewardEnabled" dc:"奖励类通知是否推送；省略时保留原设置，首次登记默认开启"`
	MemberEnabled *bool  `json:"memberEnabled" dc:"成员类通知是否推送；省略时保留原设置，首次登记默认开启"`
}

// DeviceNotificationSaveOutput 是登记设备令牌业务输出。
type DeviceNotificationSaveOutput struct {
	DeviceId string `json:"deviceId" dc:"设备编号"`
}

// DeviceNotificationDeleteReq 是解绑设备令牌请求。
type DeviceNotificationDeleteReq struct {
	g.Meta   `path:"/devices/notification/{deviceId}" method:"delete" tags:"任务积分设备" summary:"解绑设备推送令牌"`
	DeviceId string `json:"deviceId" v:"required|max-length:128" dc:"客户端设备编号"`
}

// DeviceNotificationDeleteOutput 是解绑设备令牌业务输出。
type DeviceNotificationDeleteOutput struct {
	DeviceId string `json:"deviceId" dc:"设备编号"`
}
