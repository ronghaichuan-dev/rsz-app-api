// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// StarBalance is the golang structure for table star_balance.
type StarBalance struct {
	Id        uint64 `json:"id"        orm:"id"         description:"余额编号"`                  // 余额编号
	MemberId  uint64 `json:"memberId"  orm:"member_id"  description:"成员编号"`                  // 成员编号
	Balance   int    `json:"balance"   orm:"balance"    description:"当前星星余额"`                // 当前星星余额
	Version   int    `json:"version"   orm:"version"    description:"乐观锁版本号"`                // 乐观锁版本号
	CreatedAt int64  `json:"createdAt" orm:"created_at" description:"created_at unix秒(UTC)"` // created_at unix秒(UTC)
	UpdatedAt int64  `json:"updatedAt" orm:"updated_at" description:"updated_at unix秒(UTC)"` // updated_at unix秒(UTC)
}
