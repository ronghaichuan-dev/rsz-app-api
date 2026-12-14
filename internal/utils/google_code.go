package utils

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	// googleTokenURL 是 Google OAuth 授权码兑换 access token 的地址。
	googleTokenURL = "https://oauth2.googleapis.com/token"
	// googleUserInfoURL 是 Google 读取授权用户资料的 OpenID Connect 地址。
	googleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

// GoogleTokenResponse 是 Google 授权码兑换响应。
type GoogleTokenResponse struct {
	AccessToken string `json:"access_token"`
	IdToken     string `json:"id_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

// googleUserInfo 是 Google userinfo 返回的最小字段集合。
type googleUserInfo struct {
	Sub     string `json:"sub"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

// ExchangeGoogleAuthCode 用授权码换取 Google 用户身份。
// 先 exchange code 得到 access_token/id_token，再读 userinfo 得到可信 sub/email。
func ExchangeGoogleAuthCode(ctx context.Context, code, clientId, clientSecret, redirectUri string) (*OAuthIdentity, error) {
	code = strings.TrimSpace(code)
	clientId = strings.TrimSpace(clientId)
	clientSecret = strings.TrimSpace(clientSecret)
	redirectUri = strings.TrimSpace(redirectUri)
	if code == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "authorization code is required")
	}
	if clientId == "" || clientSecret == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidConfiguration, "google oauth client is not configured")
	}
	if redirectUri == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidConfiguration, "google oauth redirect uri is not configured")
	}

	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", clientId)
	form.Set("client_secret", clientSecret)
	form.Set("redirect_uri", redirectUri)
	form.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var token GoogleTokenResponse
	if err = json.Unmarshal(body, &token); err != nil {
		return nil, err
	}
	if token.Error != "" {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "google token exchange failed: "+token.Error+": "+token.ErrorDesc)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "google token exchange failed with status")
	}
	if token.AccessToken == "" {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "google access token is empty")
	}

	// userinfo 使用 access_token 读取，sub 由 Google 按该 token 的授权方返回。
	userReq, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		return nil, err
	}
	userReq.Header.Set("Authorization", "Bearer "+token.AccessToken)
	userResp, err := client.Do(userReq)
	if err != nil {
		return nil, err
	}
	defer userResp.Body.Close()
	userBody, err := io.ReadAll(userResp.Body)
	if err != nil {
		return nil, err
	}
	if userResp.StatusCode < http.StatusOK || userResp.StatusCode >= http.StatusMultipleChoices {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "google userinfo failed")
	}
	var info googleUserInfo
	if err = json.Unmarshal(userBody, &info); err != nil {
		return nil, err
	}
	if info.Sub == "" {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "google userinfo sub is empty")
	}
	return &OAuthIdentity{
		OpenId:   info.Sub,
		Email:    info.Email,
		Nickname: info.Name,
		Avatar:   info.Picture,
	}, nil
}
