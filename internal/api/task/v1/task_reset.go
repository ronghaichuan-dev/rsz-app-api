package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskResetReq 是管理员重置任务请求。
type TaskResetReq struct {
	g.Meta       `path:"/tasks/{occurrenceId}/reset" method:"post" tags:"任务积分任务" summary:"重置任务为待完成"`
	OccurrenceId uint64 `json:"occurrenceId" v:"required|min:1" dc:"任务实例编号"`
	Reason       string `json:"reason" v:"length:0,256" dc:"重置原因"`
}

// TaskResetOutput 是重置任务业务输出。
type TaskResetOutput struct {
	OccurrenceId uint64 `json:"occurrenceId" dc:"任务实例编号"`
	StarBalance  int    `json:"starBalance" dc:"退还后的成员星星余额"`
}
