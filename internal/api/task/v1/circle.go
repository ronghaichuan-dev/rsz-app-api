package v1

import "github.com/gogf/gf/v2/frame/g"

// CircleCreateReq 是创建圈子请求。
type CircleCreateReq struct {
	g.Meta `path:"/circles" method:"post" tags:"任务积分圈子" summary:"创建圈子"`
	Name   string `json:"name" v:"required|length:1,64" dc:"圈子名称"`
}

// CircleCreateOutput 是创建圈子业务输出。
type CircleCreateOutput struct {
	CircleId uint64 `json:"circleId" dc:"圈子编号"`
}

// CircleListOutput 是圈子列表业务输出。
type CircleListOutput struct {
	List       []CircleListItem `json:"list" dc:"当前页圈子列表（兼容旧前端）"`
	Managed    []CircleListItem `json:"managed" dc:"当前页我管理的圈子（owner/administrator）"`
	Joined     []CircleListItem `json:"joined" dc:"当前页我加入的普通成员圈子（member）"`
	HasMore    bool             `json:"hasMore" dc:"是否还有下一页"`
	NextOffset int              `json:"nextOffset" dc:"下一页偏移量；hasMore=false时为0"`
}

// CircleListItem 是圈子列表项。
type CircleListItem struct {
	CircleId  uint64 `json:"circleId" dc:"圈子编号"`
	Name      string `json:"name" dc:"圈子名称"`
	AvatarUrl string `json:"avatarUrl" dc:"圈子头像地址，未设置时为空字符串"`
	Role      string `json:"role" dc:"当前用户角色"`
}

// CircleSelectReq 是选择当前圈子请求。
type CircleSelectReq struct {
	g.Meta   `path:"/circles/{circleId}/selection" method:"put" tags:"任务积分圈子" summary:"选择当前圈子"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
}

// CircleSelectOutput 是选择圈子业务输出。
type CircleSelectOutput struct {
	CircleId uint64 `json:"circleId" dc:"圈子编号"`
}

// CircleSelectionReq 是查询当前选中圈子请求。
type CircleSelectionReq struct {
	g.Meta `path:"/circles/selection" method:"get" tags:"任务积分圈子" summary:"查询当前选中的圈子"`
}

// CircleSelectionOutput 是当前选中圈子业务输出。
// circleId 为 0 表示用户尚未选择过圈子或所选圈子已失效，前端应回退到 /circles 列表。
type CircleSelectionOutput struct {
	CircleId  uint64 `json:"circleId" dc:"圈子编号，0表示未选择或已失效"`
	Name      string `json:"name" dc:"圈子名称"`
	AvatarUrl string `json:"avatarUrl" dc:"圈子头像地址，未设置时为空字符串"`
	Role      string `json:"role" dc:"当前用户在该圈子的角色"`
	MemberId  uint64 `json:"memberId" dc:"当前用户在该圈子的成员编号；所有者无成员记录时为0"`
}
