// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Notification is the golang structure for table notification.
type Notification struct {
	Id          uint64      `json:"id"          orm:"id"           description:"通知编号"`                              // 通知编号
	UserId      uint64      `json:"userId"      orm:"user_id"      description:"接收人账号编号"`                           // 接收人账号编号
	CircleId    uint64      `json:"circleId"    orm:"circle_id"    description:"关联圈子编号"`                            // 关联圈子编号
	Title       string      `json:"title"       orm:"title"        description:"通知标题"`                              // 通知标题
	Content     string      `json:"content"     orm:"content"      description:"通知内容"`                              // 通知内容
	NotifyType  string      `json:"notifyType"  orm:"notify_type"  description:"通知类型：system系统/reward_exchange兑换提醒"` // 通知类型：system系统/reward_exchange兑换提醒
	ReadStatus  int         `json:"readStatus"  orm:"read_status"  description:"是否已读：1已读/0未读"`                      // 是否已读：1已读/0未读
	ReferenceId string      `json:"referenceId" orm:"reference_id" description:"关联业务编号"`                            // 关联业务编号
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                              // 创建时间
}
