// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// CircleSelection is the golang structure of table task_circle_selection for DAO operations like Where/Data.
type CircleSelection struct {
	g.Meta    `orm:"table:task_circle_selection, do:true"`
	Id        any // 选择编号
	UserId    any // 账号编号
	CircleId  any // 圈子编号
	CreatedAt any // created_at unix秒(UTC)
	UpdatedAt any // updated_at unix秒(UTC)
}
