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
	PenaltyEnabled any         // 惩罚开关：1开启/0关闭
	RepeatRule     any         // 重复规则：none/day/week/month/year/custom
	RepeatConfig   any         // 重复规则配置，JSON格式
	RepeatEndCount any         // 重复按次数结束：大于0时生成指定数量实例
	TimeLimit      any         // 时间限制：all_day限时按custom配置
	TimeLimitTime  any         // 截止时间点HH:mm，仅time_limit=custom时有效
	DeadlineAt     any         // 任务截止时间点Unix秒(UTC)，0表示无截止
	ReminderConfig any         // 提醒配置，JSON格式
	StartDate      *gtime.Time // 开始日期
	EndDate        *gtime.Time // 结束日期
	RequirePhoto   any         // 是否需要照片凭证：1需要/0不需要
	Status         any         // 状态：1正常/0删除
	CreatedAt      any         // created_at unix秒(UTC)
	UpdatedAt      any         // updated_at unix秒(UTC)
	DeletedAt      any         // deleted_at unix秒(UTC)，0未删除
}
