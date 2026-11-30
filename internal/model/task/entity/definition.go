// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Definition is the golang structure for table definition.
type Definition struct {
	Id             uint64      `json:"id"             orm:"id"              description:"任务编号"`                                 // 任务编号
	CircleId       uint64      `json:"circleId"       orm:"circle_id"       description:"圈子编号"`                                 // 圈子编号
	CreatorUserId  uint64      `json:"creatorUserId"  orm:"creator_user_id" description:"创建人账号编号"`                              // 创建人账号编号
	Title          string      `json:"title"          orm:"title"           description:"任务名称"`                                 // 任务名称
	Notes          string      `json:"notes"          orm:"notes"           description:"任务备注"`                                 // 任务备注
	Icon           string      `json:"icon"           orm:"icon"            description:"任务图标"`                                 // 任务图标
	TagId          uint64      `json:"tagId"          orm:"tag_id"          description:"任务标签编号"`                               // 任务标签编号
	RewardStars    int         `json:"rewardStars"    orm:"reward_stars"    description:"每次完成奖励星星数"`                            // 每次完成奖励星星数
	PenaltyStars   int         `json:"penaltyStars"   orm:"penalty_stars"   description:"未完成惩罚星星数"`                             // 未完成惩罚星星数
	RepeatRule     string      `json:"repeatRule"     orm:"repeat_rule"     description:"重复规则：none/day/week/month/year/custom"` // 重复规则：none/day/week/month/year/custom
	RepeatConfig   string      `json:"repeatConfig"   orm:"repeat_config"   description:"重复规则配置，JSON格式"`                        // 重复规则配置，JSON格式
	TimeLimit      string      `json:"timeLimit"      orm:"time_limit"      description:"时间限制：all_day限时按custom配置"`              // 时间限制：all_day限时按custom配置
	ReminderConfig string      `json:"reminderConfig" orm:"reminder_config" description:"提醒配置，JSON格式"`                          // 提醒配置，JSON格式
	StartDate      *gtime.Time `json:"startDate"      orm:"start_date"      description:"开始日期"`                                 // 开始日期
	EndDate        *gtime.Time `json:"endDate"        orm:"end_date"        description:"结束日期"`                                 // 结束日期
	RequirePhoto   int         `json:"requirePhoto"   orm:"require_photo"   description:"是否需要照片凭证：1需要/0不需要"`                    // 是否需要照片凭证：1需要/0不需要
	Status         int         `json:"status"         orm:"status"          description:"状态：1正常/0删除"`                           // 状态：1正常/0删除
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"      description:"创建时间"`                                 // 创建时间
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"      description:"更新时间"`                                 // 更新时间
	DeletedAt      *gtime.Time `json:"deletedAt"      orm:"deleted_at"      description:"删除时间"`                                 // 删除时间
}
