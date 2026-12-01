// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// CircleSelection is the golang structure for table circle_selection.
type CircleSelection struct {
	Id        uint64 `json:"id"        orm:"id"         description:"选择编号"`                  // 选择编号
	UserId    uint64 `json:"userId"    orm:"user_id"    description:"账号编号"`                  // 账号编号
	CircleId  uint64 `json:"circleId"  orm:"circle_id"  description:"圈子编号"`                  // 圈子编号
	CreatedAt int64  `json:"createdAt" orm:"created_at" description:"created_at unix秒(UTC)"` // created_at unix秒(UTC)
	UpdatedAt int64  `json:"updatedAt" orm:"updated_at" description:"updated_at unix秒(UTC)"` // updated_at unix秒(UTC)
}
