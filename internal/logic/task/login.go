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
	case consts.TaskAccountGuest, consts.TaskAccountGoogle, consts.TaskAccountApple, consts.TaskAccountInvite:
	default:
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "unsupported login type")
	}

	// 设备优先：同一设备已有账号时，无论本次使用哪种登录方式都直接复用该账号。
	// 这样首次邀请码登录的用户后续用 guest/google/apple/invite 都能回到同一账号，
	// 且不受邀请码已失效、identityToken 已过期等因素影响。
	out, err := s.loginByDevice(ctx, deviceId)
	if err != nil {
		return nil, err
	}
	if out != nil {
		return out, nil
	}

	// 设备首次登录：按所选方式创建账号。
	switch loginType {
	case consts.TaskAccountGuest:
		return s.loginGuest(ctx, deviceId)
	case consts.TaskAccountGoogle, consts.TaskAccountApple:
		return s.loginOAuth(ctx, loginType, deviceId, in.IdentityToken)
	default:
		return s.loginInvite(ctx, deviceId, in.InviteCode)
	}
}

// loginByDevice 在设备已绑定账号时直接复用登录；设备无账号时返回 (nil, nil)，
// 由调用方按登录方式走首次创建流程。
func (s *sTask) loginByDevice(ctx context.Context, deviceId string) (*v1.LoginOutput, error) {
	var out *v1.LoginOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		account, err := s.findAccountByDevice(ctx, tx, deviceId)
		if err != nil {
			return err
		}
		if account == nil {
			return nil
		}
		out, err = s.issueSession(ctx, tx, account)
		return err
	})
	return out, err
}

// findAccountByDevice 按设备编号查询任一类型的有效账号（含 guest/invite/google/apple）。
// 账号是设备的身份锚点，因此不限制 account_type。
func (s *sTask) findAccountByDevice(ctx context.Context, tx gdb.TX, deviceId string) (gdb.Record, error) {
	record, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).
		Where("device_id", deviceId).
		Where("status", 1).
		Where("deleted_at", 0).
		OrderAsc("id").One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	return record, nil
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
// 校验逻辑与已登录 join 路径共用 resolveInvitationJoin，保持同一套最严标准。
func (s *sTask) loginInvite(ctx context.Context, deviceId, inviteCode string) (*v1.LoginOutput, error) {
	inviteCode = strings.TrimSpace(inviteCode)
	if inviteCode == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "inviteCode is required")
	}
	var out *v1.LoginOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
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
		if _, err = s.resolveInvitationJoin(ctx, tx, inviteCode, userId, account["display_name"].String()); err != nil {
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
		Where("deleted_at", 0).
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
	// 登录即确保有一个可用的当前圈子：未选择或已失效时自动取用户所在的一个有效圈子。
	if err := s.ensureCurrentCircleTx(ctx, tx, userId); err != nil {
		return nil, err
	}
	expiresAt := utils.NowUTC().Add(consts.DefaultAccessTokenTTL)
	token, err := utils.GenerateTaskJWT(userId, expiresAt.Unix(), commonlogin.SecretFromConfig(ctx))
	if err != nil {
		return nil, err
	}
	if _, err = tx.Model(consts.TaskIdentitySessionTable).Ctx(ctx).Data(map[string]any{
		"user_id":    userId,
		"token_hash": utils.Sha256Hex(token),
		"device_id":  account["device_id"].String(),
		"issued_at":  utils.NowUnix(),
		"expires_at": expiresAt.Unix(),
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
