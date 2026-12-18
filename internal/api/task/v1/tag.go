package v1

import "github.com/gogf/gf/v2/frame/g"

// TagItem 是标签业务输出项。
type TagItem struct {
	Id        uint64 `json:"id" dc:"标签编号"`
	CircleId  uint64 `json:"circleId" dc:"所属圈子编号"`
	Name      string `json:"name" dc:"标签名称"`
	Icon      string `json:"icon" dc:"标签图标"`
	Color     string `json:"color" dc:"标签颜色"`
	CreatedAt int64  `json:"createdAt" dc:"创建时间Unix秒时间戳"`
}

// TagListReq 是查询标签列表请求。
type TagListReq struct {
	g.Meta   `path:"/tags" method:"get" tags:"任务积分标签" summary:"查询圈子标签列表"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Limit    int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
	Offset   int    `json:"offset" v:"min:0" dc:"分页偏移量，默认0；翻页时传上一页响应的nextOffset"`
}

// TagListOutput 是查询标签列表业务输出。
type TagListOutput struct {
	List       []TagItem `json:"list" dc:"当前页标签列表"`
	HasMore    bool      `json:"hasMore" dc:"是否还有下一页"`
	NextOffset int       `json:"nextOffset" dc:"下一页偏移量；hasMore=false时为0"`
}

// TagCreateReq 是创建标签请求。
type TagCreateReq struct {
	g.Meta   `path:"/tags" method:"post" tags:"任务积分标签" summary:"创建圈子标签"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Name     string `json:"name" v:"required|length:1,64" dc:"标签名称"`
	Icon     string `json:"icon" v:"length:0,128" dc:"标签图标"`
	Color    string `json:"color" v:"length:0,32" dc:"标签颜色"`
}

// TagCreateOutput 是创建标签业务输出。
type TagCreateOutput struct {
	Tag TagItem `json:"tag" dc:"新建标签"`
}

// TagUpdateReq 是更新标签请求。
type TagUpdateReq struct {
	g.Meta `path:"/tags/{id}" method:"put" tags:"任务积分标签" summary:"更新圈子标签"`
	Id     uint64 `json:"id" v:"required|min:1" dc:"标签编号"`
	Name   string `json:"name" v:"required|length:1,64" dc:"标签名称"`
	Icon   string `json:"icon" v:"length:0,128" dc:"标签图标"`
	Color  string `json:"color" v:"length:0,32" dc:"标签颜色"`
}

// TagUpdateOutput 是更新标签业务输出。
type TagUpdateOutput struct {
	Tag TagItem `json:"tag" dc:"更新后的标签"`
}

// TagDeleteReq 是删除标签请求。
type TagDeleteReq struct {
	g.Meta `path:"/tags/{id}" method:"delete" tags:"任务积分标签" summary:"删除圈子标签"`
	Id     uint64 `json:"id" v:"required|min:1" dc:"标签编号"`
}

// TagDeleteOutput 是删除标签业务输出。
type TagDeleteOutput struct {
	Id uint64 `json:"id" dc:"已删除标签编号"`
}
