package v1

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gvalid"
)

// dateYMDRule 是严格的 yyyy-MM-dd 日期校验规则。
// 空值通过（可选字段），非空必须是恰好 10 位的合法日历日期。
// GoFrame 内置 date 规则过于宽松（2026/13/01、时间戳都会通过），故自定义。
const dateYMDRule = "date-ymd"

func init() {
	gvalid.RegisterRule(dateYMDRule, func(ctx context.Context, in gvalid.RuleFuncInput) error {
		text := gconv.String(in.Value)
		if text == "" {
			return nil
		}
		if len(text) != len("2006-01-02") {
			return gerrorNew(in.Message, "date must be yyyy-MM-dd")
		}
		if _, err := time.ParseInLocation("2006-01-02", text, time.UTC); err != nil {
			return gerrorNew(in.Message, "date must be yyyy-MM-dd")
		}
		return nil
	})
}

// gerrorNew 用自定义消息（若有）构造校验错误，否则用默认消息。
func gerrorNew(message, defaultMessage string) error {
	if message != "" {
		return gerror.New(message)
	}
	return gerror.New(defaultMessage)
}
