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
	if loginType == consts.TaskAccountInvite {
		return s.loginInvite(ctx, deviceId, in.InviteCode)
	}

	// 设备优先复用已有账号。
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
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "unsupported login type")
	}
}

// loginByDevice 在设备已绑定账号时复用登录；设备无账号时返回 (nil, nil)。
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
		account, err := s.createAccount(ctx, tx, map[string]any{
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
		account, err := s.createAccount(ctx, tx, map[string]any{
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

		if _, err = tx.Model(consts.TaskAccountBindingTable).Ctx(ctx).Data(map[string]any{
			"user_id":      account["id"],
			"provider":     provider,
			"provider_sub": identity.OpenId,
			"device_id":    deviceId,
		}).Insert(); err != nil {
			return err
		}

		out, err = s.issueSession(ctx, tx, account)
		return err
	})
	return out, err
}

// loginInvite 使用邀请码加入圈子；指定成员已有账号时迁移其设备绑定并复用原账号。
func (s *sTask) loginInvite(ctx context.Context, deviceId, inviteCode string) (*v1.LoginOutput, error) {
	inviteCode = strings.TrimSpace(inviteCode)
	if inviteCode == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "inviteCode is required")
	}
	var out *v1.LoginOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		invite, err := tx.Model(consts.TaskInvitationTable+" i").Ctx(ctx).
			LeftJoin(consts.TaskCircleTable+" c", "c.id = i.circle_id").
			Fields("i.id,i.circle_id,i.bind_member_id,i.invite_role,c.status AS circle_status").
			Where("i.invite_code", inviteCode).
			Where("i.status", 1).
			WhereGT("i.expires_at", utils.NowUnix()).One()
		if err != nil {
			return err
		}
		if invite.IsEmpty() || invite["circle_status"].Int() != 1 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "invite code is invalid or expired")
		}

		bindMemberId := invite["bind_member_id"].Uint64()
		if bindMemberId > 0 {
			member, queryErr := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", bindMemberId).
				Where("circle_id", invite["circle_id"]).
				Where("status", 1).
				Where("deleted_at", 0).One()
			if queryErr != nil {
				return queryErr
			}
			if member.IsEmpty() {
				return gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
			}

			boundUserId := member["user_id"].Uint64()
			if boundUserId > 0 {
				account, queryErr := tx.Model(consts.TaskAccountTable).Ctx(ctx).
					Where("id", boundUserId).
					Where("status", consts.TaskAccountStatusActive).
					Where("deleted_at", 0).LockUpdate().One()
				if queryErr != nil {
					return queryErr
				}
				if account.IsEmpty() {
					return gerror.NewCode(gcode.CodeInvalidParameter, "member is already bound")
				}

				lockedMember, queryErr := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
					Where("id", bindMemberId).
					Where("circle_id", invite["circle_id"]).
					Where("status", 1).
					Where("deleted_at", 0).LockUpdate().One()
				if queryErr != nil {
					return queryErr
				}
				if lockedMember.IsEmpty() || lockedMember["user_id"].Uint64() != boundUserId {
					return gerror.NewCode(gcode.CodeInvalidParameter, "member is already bound")
				}
				if err = transferAccountDeviceTx(ctx, tx, account, deviceId, ""); err != nil {
					return err
				}

				if _, err = s.resolveInvitationJoin(ctx, tx, inviteCode, boundUserId, account["display_name"].String()); err != nil {
					return err
				}
				account, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", boundUserId).One()
				if err != nil {
					return err
				}
				out, err = s.issueSession(ctx, tx, account)
				return err
			}
		}

		account, err := s.findAccountByDevice(ctx, tx, deviceId)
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
		if _, err = s.resolveInvitationJoin(ctx, tx, inviteCode, account["id"].Uint64(), account["display_name"].String()); err != nil {
			return err
		}
		out, err = s.issueSession(ctx, tx, account)
		return err
	})
	return out, err
}

// currentSessionDeviceId 从当前有效会话读取设备编号和令牌摘要，供已登录用户重新绑定成员时同步账号设备。
func currentSessionDeviceId(ctx context.Context, tx gdb.TX, userId uint64) (string, string, error) {
	token, ok := ctx.Value(consts.CtxTokenKey).(string)
	if !ok || strings.TrimSpace(token) == "" {
		return "", "", gerror.NewCode(gcode.CodeNotAuthorized, "authorization token is required")
	}
	tokenHash := utils.Sha256Hex(strings.TrimSpace(token))
	session, err := tx.Model(consts.TaskIdentitySessionTable).Ctx(ctx).
		Fields("device_id").
		Where("user_id", userId).
		Where("token_hash", tokenHash).
		Where("revoked_at IS NULL").
		WhereGT("expires_at", utils.NowUnix()).One()
	if err != nil {
		return "", "", err
	}
	if session.IsEmpty() {
		return "", "", gerror.NewCode(gcode.CodeNotAuthorized, "authorization session is invalid or expired")
	}
	deviceId := strings.TrimSpace(session["device_id"].String())
	if deviceId == "" {
		return "", "", gerror.NewCode(gcode.CodeInvalidParameter, "deviceId is required")
	}
	return deviceId, tokenHash, nil
}

// transferAccountDeviceTx 将既有账号迁移到新设备；保留指定会话时只撤销其他旧会话。
func transferAccountDeviceTx(ctx context.Context, tx gdb.TX, account gdb.Record, deviceId, keepTokenHash string) error {
	userId := account["id"].Uint64()
	oldDeviceId := account["device_id"].String()

	// 先释放新设备上其他账号占用的设备号，避免游客账号的条件唯一索引冲突。
	deviceAccounts, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).
		Where("device_id", deviceId).
		Where("status", consts.TaskAccountStatusActive).
		Where("deleted_at", 0).
		WhereNot("id", userId).
		OrderAsc("id").LockUpdate().All()
	if err != nil {
		return err
	}
	for _, other := range deviceAccounts {
		otherUserId := other["id"].Uint64()
		detachedDeviceId := consts.TaskDetachedDeviceIdPrefix + utils.Uint64String(otherUserId) + ":" + utils.GenerateAuditId()
		if _, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", otherUserId).
			Data(map[string]any{"device_id": detachedDeviceId}).Update(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskAccountBindingTable).Ctx(ctx).
			Where("user_id", otherUserId).Where("device_id", deviceId).
			Data(map[string]any{"device_id": detachedDeviceId}).Update(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskIdentitySessionTable).Ctx(ctx).
			Where("user_id", otherUserId).Where("device_id", deviceId).Where("revoked_at IS NULL").
			Data(map[string]any{"revoked_at": utils.NowUnix()}).Update(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
			Where("user_id", otherUserId).Where("device_id", deviceId).Delete(); err != nil {
			return err
		}
	}

	if oldDeviceId != deviceId {
		if _, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", userId).
			Data(map[string]any{"device_id": deviceId}).Update(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskAccountBindingTable).Ctx(ctx).
			Where("user_id", userId).Data(map[string]any{"device_id": deviceId}).Update(); err != nil {
			return err
		}
		sessions := tx.Model(consts.TaskIdentitySessionTable).Ctx(ctx).
			Where("user_id", userId).Where("revoked_at IS NULL")
		if keepTokenHash != "" {
			sessions = sessions.WhereNot("token_hash", keepTokenHash)
		}
		if _, err = sessions.Data(map[string]any{"revoked_at": utils.NowUnix()}).Update(); err != nil {
			return err
		}
		if keepTokenHash != "" {
			if _, err = tx.Model(consts.TaskIdentitySessionTable).Ctx(ctx).
				Where("user_id", userId).Where("token_hash", keepTokenHash).Where("revoked_at IS NULL").
				Data(map[string]any{"device_id": deviceId}).Update(); err != nil {
				return err
			}
		}
	}
	if oldDeviceId != "" && oldDeviceId != deviceId {
		if _, err = tx.Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
			Where("user_id", userId).Where("device_id", oldDeviceId).Delete(); err != nil {
			return err
		}
	}
	return nil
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
		AvatarUrl:   account["avatar_url"].String(),
	}, nil
}

// currentUserId 从请求上下文获取当前登录用户编号。
func currentUserId(ctx context.Context) (uint64, error) {
	if value, ok := ctx.Value(consts.CtxUserIdKey).(uint64); ok && value > 0 {
		return value, nil
	}
	return 0, gerror.NewCode(gcode.CodeNotAuthorized, "user identity is required")
}
