// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// AccountBinding is the golang structure for table account_binding.
type AccountBinding struct {
	Id          uint64 `json:"id"          orm:"id"           description:"绑定编号"`                  // 绑定编号
	UserId      uint64 `json:"userId"      orm:"user_id"      description:"账号编号"`                  // 账号编号
	Provider    string `json:"provider"    orm:"provider"     description:"授权提供方：google/apple"`    // 授权提供方：google/apple
	ProviderSub string `json:"providerSub" orm:"provider_sub" description:"授权方唯一用户标识"`             // 授权方唯一用户标识
	DeviceId    string `json:"deviceId"    orm:"device_id"    description:"绑定设备编号"`                // 绑定设备编号
	CreatedAt   int64  `json:"createdAt"   orm:"created_at"   description:"created_at unix秒(UTC)"` // created_at unix秒(UTC)
	UpdatedAt   int64  `json:"updatedAt"   orm:"updated_at"   description:"updated_at unix秒(UTC)"` // updated_at unix秒(UTC)
}
