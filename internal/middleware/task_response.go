package middleware

import (
	"errors"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/consts"
)

// TaskResponse 为 task 微服务输出统一 code/message/data 响应信封。
func TaskResponse(r *ghttp.Request) {
	r.Middleware.Next()
	if r.Response.BytesWritten() > 0 {
		return
	}
	err := r.GetError()
	var bodyLimitError *http.MaxBytesError
	if errors.As(err, &bodyLimitError) {
		// 用统一响应替换 GoFrame 缓冲的解析异常，图片上传沿用文件超限的业务错误。
		r.Response.ClearBuffer()
		status, message := http.StatusRequestEntityTooLarge, "request body too large"
		if r.Method == http.MethodPost && r.Router != nil && r.Router.Uri == consts.TaskFileUploadRoute {
			status, message = http.StatusOK, consts.TaskUploadSizeExceeded
		}
		r.Response.WriteHeader(status)
		err = gerror.NewCode(gcode.CodeInvalidRequest, message)
	}
	if r.Response.BufferLength() > 0 {
		return
	}
	mediaType := r.Response.Header().Get("Content-Type")
	if mediaType == "text/event-stream" || mediaType == "application/octet-stream" {
		return
	}

	var (
		res  = r.GetHandlerResponse()
		code = gerror.Code(err)
		msg  string
	)
	if err != nil {
		if code == gcode.CodeNil {
			code = gcode.CodeInternalError
		}
		if code.Code() == http.StatusConflict {
			r.Response.WriteHeader(http.StatusConflict)
		}
		msg = commoni18n.ErrorMessage(r.Context(), err)
	} else {
		if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
			switch r.Response.Status {
			case http.StatusNotFound:
				code = gcode.CodeNotFound
			case http.StatusForbidden:
				code = gcode.CodeNotAuthorized
			default:
				code = gcode.CodeUnknown
			}
			r.SetError(gerror.NewCode(code))
		} else {
			code = gcode.CodeOK
		}
		msg = commoni18n.T(r.Context(), code.Message())
	}
	r.Response.WriteJson(map[string]any{
		"code":    code.Code(),
		"message": msg,
		"data":    res,
	})
}
