// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Completion is the golang structure for table completion.
type Completion struct {
	Id           uint64 `json:"id"           orm:"id"             description:"完成编号"`                    // 完成编号
	OccurrenceId uint64 `json:"occurrenceId" orm:"occurrence_id"  description:"任务实例编号"`                  // 任务实例编号
	MemberId     uint64 `json:"memberId"     orm:"member_id"      description:"成员编号"`                    // 成员编号
	PhotoAssetId string `json:"photoAssetId" orm:"photo_asset_id" description:"照片凭证资源编号"`                // 照片凭证资源编号
	Note         string `json:"note"         orm:"note"           description:"完成说明"`                    // 完成说明
	CompletedAt  int64  `json:"completedAt"  orm:"completed_at"   description:"completed_at unix秒(UTC)"` // completed_at unix秒(UTC)
	CreatedAt    int64  `json:"createdAt"    orm:"created_at"     description:"created_at unix秒(UTC)"`   // created_at unix秒(UTC)
}
