package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	commonlogin "rslytics-app-api/internal/common/login"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// Login 根据登录方式完成 task 用户登录。
func (s *sTask) Login(ctx context.Context, in v1.UserLoginReq) (*v1.LoginOutput, error) {
	loginType := strings.ToLower(strings.TrimSpace(in.LoginType))
	deviceId := strings.TrimSpace(in.DeviceId)
	if deviceId == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceId is required")
	}

	switch loginType {
	case consts.TaskAccountGuest:
		return s.loginGuest(ctx, deviceId)
	case consts.TaskAccountGoogle, consts.TaskAccountApple:
		return s.loginOAuth(ctx, loginType, deviceId, in.IdentityToken)
	case consts.TaskAccountInvite:
		return s.loginInvite(ctx, deviceId, in.InviteCode)
	default:
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "unsupported login type")
	}
}

// loginGuest 创建或复用同设备游客账号。
// 并发下同设备可能同时创建账号，uk_guest_device 唯一索引保证只有一个成功；
// 冲突方回滚事务后重试读取已有账号，避免返回错误或产生重复账号。
func (s *sTask) loginGuest(ctx context.Context, deviceId string) (*v1.LoginOutput, error) {
	var out *v1.LoginOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		account, err := s.findGuestByDevice(ctx, tx, deviceId)
		if err != nil {
			return err
		}
		if account == nil {
			account, err = s.createAccount(ctx, tx, map[string]any{
				"audit_id":     utils.GenerateAuditId(),
				"account_type": consts.TaskAccountGuest,
				"display_name": "Guest",
				"device_id":    deviceId,
			})
			if err != nil {
				// 唯一键冲突：同一设备已被并发请求创建，重试读取。
				if isDuplicateKeyErr(err) {
					account, err = s.findGuestByDevice(ctx, tx, deviceId)
					if err != nil {
						return err
					}
					if account != nil {
						out, err = s.issueSession(ctx, tx, account)
						return err
					}
				}
				return err
			}
		}
		out, err = s.issueSession(ctx, tx, account)
		return err
	})
	return out, err
}

// isDuplicateKeyErr 判断是否为 MySQL 唯一键冲突（1062）。
func isDuplicateKeyErr(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "1062")
}

// loginOAuth 校验第三方 identityToken 后创建、复用或升级账号。
func (s *sTask) loginOAuth(ctx context.Context, provider, deviceId, identityToken string) (*v1.LoginOutput, error) {
	identity, err := s.verifyIdentity(ctx, provider, identityToken)
	if err != nil {
		return nil, err
	}
	var out *v1.LoginOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		account, err := s.findAccountByBinding(ctx, tx, provider, identity.OpenId)
		if err != nil {
			return err
		}
		if account == nil {
			guest, err := s.findGuestByDevice(ctx, tx, deviceId)
			if err != nil {
				return err
			}
			if guest != nil {
				if _, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", guest["id"]).Data(map[string]any{
					"account_type": provider,
					"display_name": utils.DefaultString(identity.Nickname, guest["display_name"].String()),
					"avatar_url":   identity.Avatar,
					"email":        identity.Email,
				}).Update(); err != nil {
					return err
				}
				account = guest
			} else {
				account, err = s.createAccount(ctx, tx, map[string]any{
					"audit_id":     utils.GenerateAuditId(),
					"account_type": provider,
					"display_name": utils.DefaultString(identity.Nickname, utils.DefaultProviderName(provider)),
					"avatar_url":   identity.Avatar,
					"device_id":    deviceId,
					"email":        identity.Email,
				})
				if err != nil {
					return err
				}
			}
			if _, err = tx.Model(consts.TaskAccountBindingTable).Ctx(ctx).Data(map[string]any{
				"user_id":      account["id"],
				"provider":     provider,
				"provider_sub": identity.OpenId,
				"device_id":    deviceId,
			}).Insert(); err != nil {
				return err
			}
		} else if _, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", account["id"]).Data(map[string]any{
			"device_id": deviceId,
		}).Update(); err != nil {
			return err
		}
		out, err = s.issueSession(ctx, tx, account)
		return err
	})
	return out, err
}

// loginInvite 使用邀请码创建或复用游客账号并加入对应圈子。
func (s *sTask) loginInvite(ctx context.Context, deviceId, inviteCode string) (*v1.LoginOutput, error) {
	inviteCode = strings.TrimSpace(inviteCode)
	if inviteCode == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "inviteCode is required")
	}
	var out *v1.LoginOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		invite, err := tx.Model(consts.TaskInvitationTable).Ctx(ctx).
			Where("invite_code", inviteCode).
			Where("status", 1).
			WhereGT("expires_at", utils.NowUTC()).
			One()
		if err != nil {
			return err
		}
		if invite.IsEmpty() {
			return gerror.NewCode(gcode.CodeInvalidParameter, "invite code is invalid or expired")
		}
		account, err := s.findGuestByDevice(ctx, tx, deviceId)
		if err != nil {
			return err
		}
		if account == nil {
			account, err = s.createAccount(ctx, tx, map[string]any{
				"audit_id":     utils.GenerateAuditId(),
				"account_type": consts.TaskAccountInvite,
				"display_name": "Member",
				"device_id":    deviceId,
			})
			if err != nil {
				return err
			}
		}
		userId := account["id"].Uint64()
		circleId := invite["circle_id"].Uint64()
		memberId := invite["bind_member_id"].Uint64()
		if memberId == 0 {
			memberId, err = s.createCircleMember(ctx, tx, circleId, userId, invite["invite_role"].String(), account["display_name"].String(), "", "")
			if err != nil {
				return err
			}
		} else if _, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", memberId).
			Data(map[string]any{"user_id": userId, "bind_status": 1}).Update(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskInvitationTable).Ctx(ctx).Where("id", invite["id"]).Data(map[string]any{
			"status":  0,
			"used_by": userId,
			"used_at": utils.NowUTC(),
		}).Update(); err != nil {
			return err
		}
		if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
			return err
		}
		out, err = s.issueSession(ctx, tx, account)
		return err
	})
	return out, err
}

// findGuestByDevice 查询同设备游客账号。
func (s *sTask) findGuestByDevice(ctx context.Context, tx gdb.TX, deviceId string) (gdb.Record, error) {
	return tx.Model(consts.TaskAccountTable).Ctx(ctx).
		Where("device_id", deviceId).
		WhereIn("account_type", []string{consts.TaskAccountGuest, consts.TaskAccountInvite}).
		WhereNull("deleted_at").
		OrderAsc("id").One()
}

// findAccountByBinding 根据授权提供方与唯一标识查询账号。
func (s *sTask) findAccountByBinding(ctx context.Context, tx gdb.TX, provider, openId string) (gdb.Record, error) {
	return tx.Model(consts.TaskAccountBindingTable+" b").Ctx(ctx).
		LeftJoin(consts.TaskAccountTable+" a", "a.id = b.user_id").
		Fields("a.*").
		Where("b.provider", provider).
		Where("b.provider_sub", openId).
		One()
}

// createAccount 创建账号并返回完整记录。
func (s *sTask) createAccount(ctx context.Context, tx gdb.TX, data map[string]any) (gdb.Record, error) {
	id, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).Data(data).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", id).One()
}

// verifyIdentity 调用第三方后台公钥校验 identityToken 并返回可信身份。
func (s *sTask) verifyIdentity(ctx context.Context, provider, identityToken string) (*utils.OAuthIdentity, error) {
	clientId := commonlogin.OAuthClientIdFromConfig(ctx, provider)
	switch provider {
	case consts.TaskAccountGoogle:
		return utils.VerifyGoogleIdentityToken(ctx, identityToken, clientId)
	case consts.TaskAccountApple:
		return utils.VerifyAppleIdentityToken(ctx, identityToken, clientId)
	default:
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "unsupported login provider")
	}
}

// issueSession 生成 JWT、写入会话表并组装登录输出。
func (s *sTask) issueSession(ctx context.Context, tx gdb.TX, account gdb.Record) (*v1.LoginOutput, error) {
	if account.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeInternalError, "account not found")
	}
	userId := account["id"].Uint64()
	expiresAt := utils.NowUTC().Add(consts.DefaultAccessTokenTTL)
	token, err := utils.GenerateTaskJWT(userId, expiresAt.Unix(), commonlogin.SecretFromConfig(ctx))
	if err != nil {
		return nil, err
	}
	if _, err = tx.Model(consts.TaskIdentitySessionTable).Ctx(ctx).Data(map[string]any{
		"user_id":    userId,
		"token_hash": utils.Sha256Hex(token),
		"device_id":  account["device_id"].String(),
		"issued_at":  utils.NowUTC(),
		"expires_at": expiresAt,
	}).Insert(); err != nil {
		return nil, err
	}
	return &v1.LoginOutput{
		UserId:      userId,
		AccessToken: token,
		ExpiresIn:   int64(consts.DefaultAccessTokenTTL.Seconds()),
		DisplayName: account["display_name"].String(),
	}, nil
}

// currentUserId 从请求上下文获取当前登录用户编号。
func currentUserId(ctx context.Context) (uint64, error) {
	if value, ok := ctx.Value(consts.CtxUserIdKey).(uint64); ok && value > 0 {
		return value, nil
	}
	return 0, gerror.NewCode(gcode.CodeNotAuthorized, "user identity is required")
}
