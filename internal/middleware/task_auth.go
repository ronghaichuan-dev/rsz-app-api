package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"

	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// TaskJWT 校验 task 微服务除公开接口以外的 JWT，并把用户编号写入请求上下文。
func TaskJWT(r *ghttp.Request) {
	if isPublicTaskPath(r.URL.Path) {
		r.Middleware.Next()
		return
	}
	token := utils.ExtractBearerToken(r.Header.Get("Authorization"))
	if token == "" {
		r.SetError(gerror.NewCode(gcode.CodeNotAuthorized, "authorization token is required"))
		return
	}
	glog.Infof(r.Context(), "token:%s", token)
	secret := g.Cfg().MustGet(r.Context(), "auth.jwt.secret", consts.DefaultJWTSecret).String()
	claims, err := utils.ParseJWT(token, secret)
	if err != nil {
		r.SetError(err)
		return
	}
	count, err := utils.TaskDB(r.Context()).Model(consts.TaskIdentitySessionTable).
		Where("token_hash", hashToken(token)).
		Where("revoked_at IS NULL").
		Count()
	if err != nil || count == 0 {
		r.SetError(gerror.NewCode(gcode.CodeNotAuthorized, "token is invalid or expired"))
		return
	}
	r.SetCtxVar(consts.CtxUserIdKey, claims.UserId)
	r.SetCtxVar(consts.CtxTokenKey, token)
	r.Middleware.Next()
}

// isPublicTaskPath 判断请求路径是否无需 JWT 鉴权。
// 只有 /v1/ 下的业务接口才需要鉴权；其余路径（如浏览器探测 /.well-known/、
// favicon、swagger、api.json 等）直接放行，交由路由层决定 404 或静态响应，
// 避免把非 API 请求误判为未授权并污染日志。
func isPublicTaskPath(path string) bool {
	if !strings.HasPrefix(path, "/v1/") {
		return true
	}
	switch path {
	case "/v1/health", "/v1/task/users/login", "/v1/account/oauth2callback":
		return true
	}
	return false
}

// hashToken 计算访问令牌的摘要，用于会话表校验。
func hashToken(token string) string {
	return utils.Sha256Hex(token)
}
