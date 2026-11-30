package v1

import "github.com/gogf/gf/v2/frame/g"

// EnumItem 是单个枚举取值，供前端联调时展示值与含义。
type EnumItem struct {
	Value       string `json:"value" dc:"枚举取值"`
	Meaning     string `json:"meaning" dc:"中文含义"`
	Description string `json:"description" dc:"补充说明"`
}

// EnumGroup 是一组相关的枚举取值。
type EnumGroup struct {
	Name        string     `json:"name" dc:"枚举分组标识"`
	Title       string     `json:"title" dc:"分组中文标题"`
	Description string     `json:"description" dc:"分组用途说明"`
	Items       []EnumItem `json:"items" dc:"枚举取值列表"`
}

// EnumsReq 是查询全部业务枚举的请求。
type EnumsReq struct {
	g.Meta `path:"/enums" method:"get" tags:"任务积分数据" summary:"查询全部业务枚举取值（供前端联调）"`
}

// EnumsOutput 是全部业务枚举的业务输出。
type EnumsOutput struct {
	Groups []EnumGroup `json:"groups" dc:"枚举分组列表"`
}

// EnumsRes 是查询全部业务枚举的 HTTP 响应。
type EnumsRes struct {
	Code    int         `json:"code" dc:"业务状态码"`
	Message string      `json:"message" dc:"响应文案"`
	Data    EnumsOutput `json:"data" dc:"枚举数据"`
}
