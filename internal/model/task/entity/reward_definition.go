// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// RewardDefinition is the golang structure for table reward_definition.
type RewardDefinition struct {
	Id            uint64 `json:"id"            orm:"id"              description:"奖励编号"`                       // 奖励编号
	CircleId      uint64 `json:"circleId"      orm:"circle_id"       description:"圈子编号"`                       // 圈子编号
	CreatorUserId uint64 `json:"creatorUserId" orm:"creator_user_id" description:"创建人账号编号"`                    // 创建人账号编号
	Name          string `json:"name"          orm:"name"            description:"奖励名称"`                       // 奖励名称
	Description   string `json:"description"   orm:"description"     description:"奖励描述"`                       // 奖励描述
	Icon          string `json:"icon"          orm:"icon"            description:"奖励图标"`                       // 奖励图标
	PhotoAssetId  string `json:"photoAssetId"  orm:"photo_asset_id"  description:"奖励照片资源编号"`                   // 奖励照片资源编号
	CostStars     int    `json:"costStars"     orm:"cost_stars"      description:"兑换所需星星数"`                    // 兑换所需星星数
	RepeatRule    string `json:"repeatRule"    orm:"repeat_rule"     description:"重复兑换规则：none/day/week/month"` // 重复兑换规则：none/day/week/month
	CooldownDays  int    `json:"cooldownDays"  orm:"cooldown_days"   description:"兑换冷却天数"`                     // 兑换冷却天数
	Status        int    `json:"status"        orm:"status"          description:"状态：1正常/0删除"`                 // 状态：1正常/0删除
	CreatedAt     int64  `json:"createdAt"     orm:"created_at"      description:"created_at unix秒(UTC)"`      // created_at unix秒(UTC)
	UpdatedAt     int64  `json:"updatedAt"     orm:"updated_at"      description:"updated_at unix秒(UTC)"`      // updated_at unix秒(UTC)
	DeletedAt     int64  `json:"deletedAt"     orm:"deleted_at"      description:"deleted_at unix秒(UTC)，0未删除"` // deleted_at unix秒(UTC)，0未删除
}
