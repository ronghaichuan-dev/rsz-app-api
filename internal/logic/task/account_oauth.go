package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "rslytics-app-api/internal/api/task/v1"
	commonlogin "rslytics-app-api/internal/common/login"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// AccountOAuthCallback 处理 Google 授权码回调。
// 流程：code 换 Google 身份 -> 按 provider_sub 找绑定账号 -> 复用注销事务 -> 返回前端结果页地址。
// 该接口无需登录态，身份完全由 Google 授权码保证。
func (s *sTask) AccountOAuthCallback(ctx context.Context, in v1.AccountOAuthCallbackReq) (*v1.AccountOAuthCallbackOutput, error) {
	actionType := strings.TrimSpace(in.State)
	if actionType != "deleteData" {
		actionType = "deleteAccount"
	}
	out := &v1.AccountOAuthCallbackOutput{
		ActionType:  actionType,
		RedirectUrl: oauthCallbackRedirectUrl(ctx),
	}

	// 用户取消授权：Google 回传 error=access_denied，无 code。
	if in.Error != "" {
		out.Cancelled = true
		return out, nil
	}

	clientId := commonlogin.OAuthClientIdFromConfig(ctx, consts.TaskAccountGoogle)
	clientSecretVar, _ := g.Cfg().Get(ctx, "auth.google.clientSecret", "")
	redirectUriVar, _ := g.Cfg().Get(ctx, "auth.google.callbackUrl", "")
	clientSecret := clientSecretVar.String()
	redirectUri := redirectUriVar.String()
	identity, err := utils.ExchangeGoogleAuthCode(ctx, in.Code, clientId, clientSecret, redirectUri)
	if err != nil {
		return nil, err
	}

	account, err := utils.TaskDB(ctx).Model(consts.TaskAccountBindingTable+" b").Ctx(ctx).
		LeftJoin(consts.TaskAccountTable+" a", "a.id = b.user_id").
		Fields("a.id,a.status,a.deleted_at").
		Where("b.provider", consts.TaskAccountGoogle).
		Where("b.provider_sub", identity.OpenId).
		Where("a.status", 1).
		Where("a.deleted_at", 0).
		One()
	if err != nil {
		return nil, err
	}
	if account.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "no account bound to this google identity")
	}
	userId := account["id"].Uint64()
	if err = s.deleteAccountByUserId(ctx, userId); err != nil {
		return nil, err
	}
	out.UserId = userId
	return out, nil
}

// oauthCallbackRedirectUrl 返回注销完成后浏览器跳转的前端结果页地址。
func oauthCallbackRedirectUrl(ctx context.Context) string {
	value, _ := g.Cfg().Get(ctx, "auth.google.callbackRedirect", "")
	return strings.TrimRight(value.String(), "/")
}
