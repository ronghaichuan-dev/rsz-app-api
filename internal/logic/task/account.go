package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// GetAccount 按登录账号编号查询账号资料。
func (s *sTask) GetAccount(ctx context.Context) (*v1.AccountGetRes, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	account, err := activeAccountModel(ctx, userId).Fields("id,display_name,avatar_url,avatar_style").One()
	if err != nil {
		return nil, err
	}
	if account.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "account not found")
	}
	return &v1.AccountGetRes{
		UserId:      account["id"].Uint64(),
		DisplayName: account["display_name"].String(),
		AvatarUrl:   account["avatar_url"].String(),
		AvatarStyle: account["avatar_style"].String(),
	}, nil
}

// UpdateAccount 更新当前登录用户的昵称、头像和虚拟形象。
// 只更新显式传入的字段，不传的字段保留原值；传空串可清空头像或虚拟形象。
func (s *sTask) UpdateAccount(ctx context.Context, in v1.AccountUpdateReq) (*v1.AccountUpdateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	data, err := buildAccountUpdateData(in)
	if err != nil {
		return nil, err
	}
	var out *v1.AccountUpdateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		account, err := lockActiveAccount(ctx, tx, userId)
		if err != nil {
			return err
		}
		now := utils.NowUnix()
		if avatar, supplied := data["avatar_url"].(string); supplied {
			previous := account["avatar_url"].String()
			if avatar != previous {
				data["avatar_url"], err = checkImageURL(ctx, tx, avatar)
				if err != nil {
					return err
				}
				if err = schedulePreviousAvatar(ctx, tx, userId, previous, now); err != nil {
					return err
				}
			}
		}
		data["updated_at"] = now
		if _, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", userId).Data(data).Update(); err != nil {
			return err
		}
		account, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", userId).
			Fields("display_name,avatar_url,avatar_style,account_type,updated_at").One()
		if err == nil {
			out = &v1.AccountUpdateOutput{
				UserId:      userId,
				DisplayName: account["display_name"].String(),
				AvatarUrl:   account["avatar_url"].String(),
				AvatarStyle: account["avatar_style"].String(),
				AccountType: account["account_type"].String(),
				UpdatedAt:   account["updated_at"].Int64(),
			}
		}
		return err
	})
	return out, err
}

// activeAccountModel 按主键定位状态正常且未注销的账号。
func activeAccountModel(ctx context.Context, userId uint64) *gdb.Model {
	return utils.TaskDB(ctx).Model(consts.TaskAccountTable).Ctx(ctx).
		Where("id", userId).Where("status", consts.TaskAccountStatusActive).Where("deleted_at", 0)
}

// lockActiveAccount 串行化账号修改、注销与上传登记。
func lockActiveAccount(ctx context.Context, tx gdb.TX, userId uint64) (gdb.Record, error) {
	account, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).
		Where("id", userId).Where("status", consts.TaskAccountStatusActive).Where("deleted_at", 0).
		Fields("id,avatar_url").LockUpdate().One()
	if err == nil && account.IsEmpty() {
		err = gerror.NewCode(gcode.CodeNotFound, "account not found")
	}
	return account, err
}

// buildAccountUpdateData 只收集显式传入的字段，供部分更新使用。
func buildAccountUpdateData(in v1.AccountUpdateReq) (map[string]any, error) {
	data := map[string]any{}
	if in.DisplayName != nil {
		displayName := strings.TrimSpace(*in.DisplayName)
		if displayName == "" {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "displayName is required")
		}
		data["display_name"] = displayName
	}
	if in.AvatarUrl != nil {
		data["avatar_url"] = strings.TrimSpace(*in.AvatarUrl)
	}
	if in.AvatarStyle != nil {
		data["avatar_style"] = strings.TrimSpace(*in.AvatarStyle)
	}
	if len(data) == 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "no account fields to update")
	}
	return data, nil
}

// DeleteAccount 注销当前账号并清空全部资料。
// 事务内完成：解散本人 owner 的圈子 -> 移除所有圈子成员关系 -> 撤销会话
// -> 清理授权绑定 -> 软删账号 -> 清当前圈子选择。业务历史保留供审计。
func (s *sTask) DeleteAccount(ctx context.Context, in v1.AccountDeleteReq) (*v1.AccountDeleteOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if err = s.deleteAccountByUserId(ctx, userId); err != nil {
		return nil, err
	}
	return &v1.AccountDeleteOutput{UserId: userId}, nil
}

// deleteAccountByUserId 执行注销账号的实际事务，供带登录态的 DeleteAccount
// 与无登录态的 OAuth 回调（凭 Google 身份定位账号）共用。
func (s *sTask) deleteAccountByUserId(ctx context.Context, userId uint64) error {
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := utils.NowUnix()
		account, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", userId).
			Fields("status,deleted_at,device_id,audit_id").LockUpdate().One()
		if err != nil || account.IsEmpty() || account["status"].Int() != consts.TaskAccountStatusActive || account["deleted_at"].Int64() != 0 {
			return err
		}
		// 与添加图片引用使用相同的锁顺序，先锁住本人图片，再修改圈子、成员等业务记录。
		if _, err = tx.Model(consts.TaskUploadFileTable).Ctx(ctx).
			Where("uploader_user_id", userId).Where("cleanup_status", consts.TaskUploadAvailable).
			WhereNotNull("object_key").
			Data(gdb.Map{"cleanup_status": consts.TaskUploadCleanupPending, "cleanup_after": now}).Update(); err != nil {
			return err
		}

		// 1. 本人作为 owner 的圈子全部解散（软删 + 成员失效）。
		ownedCircles, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).
			Where("owner_user_id", userId).Where("status", 1).Where("deleted_at", 0).
			Fields("id").All()
		if err != nil {
			return err
		}
		for _, circle := range ownedCircles {
			circleId := circle["id"].Uint64()
			if _, err = tx.Model(consts.TaskCircleTable).Ctx(ctx).Where("id", circleId).
				Data(map[string]any{"status": 0, "deleted_at": now}).Update(); err != nil {
				return err
			}
			if _, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("circle_id", circleId).Where("status", 1).
				Data(map[string]any{"status": 0, "deleted_at": now}).Update(); err != nil {
				return err
			}
		}

		// 2. 移除本人在所有其他圈子的成员关系（含已解散圈子的残留）。
		if _, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("user_id", userId).Where("status", 1).
			Data(map[string]any{"status": 0, "deleted_at": now}).Update(); err != nil {
			return err
		}

		// 3. 撤销全部会话，使所有已签发 token 立即失效。
		if _, err = tx.Model(consts.TaskIdentitySessionTable).Ctx(ctx).
			Where("user_id", userId).Where("revoked_at IS NULL").
			Data(map[string]any{"revoked_at": now}).Update(); err != nil {
			return err
		}

		// 4. 清理授权绑定，避免同一 Google/Apple 身份重新登录产生幽灵账号。
		if _, err = tx.Model(consts.TaskAccountBindingTable).Ctx(ctx).
			Where("user_id", userId).Delete(); err != nil {
			return err
		}

		// 5. 清理当前圈子选择和设备推送令牌。
		if _, err = tx.Model(consts.TaskCircleSelectionTable).Ctx(ctx).
			Where("user_id", userId).Delete(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
			Where("user_id", userId).Delete(); err != nil {
			return err
		}
		// 6. 软删账号本体。
		// 释放 device_id/audit_id 唯一键：注销后同设备重新登录应能创建新账号，
		// 否则条件唯一索引 uk_guest_device 会挡住新账号插入。
		releasedSuffix := ":deleted:" + utils.Uint64String(userId)
		_, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", userId).
			Data(map[string]any{
				"status":       0,
				"deleted_at":   now,
				"avatar_url":   "",
				"avatar_style": "",
				"device_id":    account["device_id"].String() + releasedSuffix,
				"audit_id":     account["audit_id"].String() + releasedSuffix,
			}).Update()
		return err
	})
	return err
}
