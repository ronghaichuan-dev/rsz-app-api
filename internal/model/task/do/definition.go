// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Definition is the golang structure of table task_definition for DAO operations like Where/Data.
type Definition struct {
	g.Meta         `orm:"table:task_definition, do:true"`
	Id             any         // 任务编号
	CircleId       any         // 圈子编号
	CreatorUserId  any         // 创建人账号编号
	Title          any         // 任务名称
	Notes          any         // 任务备注
	Icon           any         // 任务图标
	TagId          any         // 任务标签编号
	RewardStars    any         // 每次完成奖励星星数
	PenaltyStars   any         // 未完成惩罚星星数
	RepeatRule     any         // 重复规则：none/day/week/month/year/custom
	RepeatConfig   any         // 重复规则配置，JSON格式
	TimeLimit      any         // 时间限制：all_day限时按custom配置
	ReminderConfig any         // 提醒配置，JSON格式
	StartDate      *gtime.Time // 开始日期
	EndDate        *gtime.Time // 结束日期
	RequirePhoto   any         // 是否需要照片凭证：1需要/0不需要
	Status         any         // 状态：1正常/0删除
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
	DeletedAt      *gtime.Time // 删除时间
}
