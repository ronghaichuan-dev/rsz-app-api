// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// RequestDeduplication is the golang structure for table request_deduplication.
type RequestDeduplication struct {
	Id               uint64 `json:"id"               orm:"id"                description:"去重编号"`                  // 去重编号
	IdempotencyKey   string `json:"idempotencyKey"   orm:"idempotency_key"   description:"幂等键"`                   // 幂等键
	UserId           uint64 `json:"userId"           orm:"user_id"           description:"账号编号"`                  // 账号编号
	Operation        string `json:"operation"        orm:"operation"         description:"操作标识"`                  // 操作标识
	ResponseSnapshot string `json:"responseSnapshot" orm:"response_snapshot" description:"响应快照，JSON格式"`           // 响应快照，JSON格式
	CreatedAt        int64  `json:"createdAt"        orm:"created_at"        description:"created_at unix秒(UTC)"` // created_at unix秒(UTC)
}
