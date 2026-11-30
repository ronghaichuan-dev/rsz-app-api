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
	List []CircleListItem `json:"list" dc:"圈子列表"`
}

// CircleListItem 是圈子列表项。
type CircleListItem struct {
	CircleId uint64 `json:"circleId" dc:"圈子编号"`
	Name     string `json:"name" dc:"圈子名称"`
	Role     string `json:"role" dc:"当前用户角色"`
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
