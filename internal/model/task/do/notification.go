// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Notification is the golang structure of table task_notification for DAO operations like Where/Data.
type Notification struct {
	g.Meta      `orm:"table:task_notification, do:true"`
	Id          any         // 通知编号
	UserId      any         // 接收人账号编号
	CircleId    any         // 关联圈子编号
	Title       any         // 通知标题
	Content     any         // 通知内容
	NotifyType  any         // 通知类型：system系统/reward_exchange兑换提醒
	ReadStatus  any         // 是否已读：1已读/0未读
	ReferenceId any         // 关联业务编号
	CreatedAt   *gtime.Time // 创建时间
}
