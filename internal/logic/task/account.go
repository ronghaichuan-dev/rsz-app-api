package task

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// DeleteAccount 注销当前账号并清空全部资料。
// 事务内完成：解散本人 owner 的圈子 -> 移除所有圈子成员关系 -> 撤销会话
// -> 清理授权绑定 -> 软删账号 -> 清当前圈子选择。业务历史保留供审计。
func (s *sTask) DeleteAccount(ctx context.Context, in v1.AccountDeleteReq) (*v1.AccountDeleteOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := utils.NowUnix()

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

		// 5. 清理当前圈子选择与上传文件登记。
		if _, err = tx.Model(consts.TaskCircleSelectionTable).Ctx(ctx).
			Where("user_id", userId).Delete(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskUploadFileTable).Ctx(ctx).
			Where("uploader_user_id", userId).Delete(); err != nil {
			return err
		}

		// 6. 软删账号本体。
		// 释放 device_id/audit_id 唯一键：注销后同设备重新登录应能创建新账号，
		// 否则条件唯一索引 uk_guest_device 会挡住新账号插入。
		account, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", userId).One()
		if err != nil {
			return err
		}
		if !account.IsEmpty() {
			releasedSuffix := ":deleted:" + utils.Uint64String(userId)
			_, err = tx.Model(consts.TaskAccountTable).Ctx(ctx).
				Where("id", userId).Where("status", 1).
				Data(map[string]any{
					"status":     0,
					"deleted_at": now,
					"device_id":  account["device_id"].String() + releasedSuffix,
					"audit_id":   account["audit_id"].String() + releasedSuffix,
				}).Update()
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.AccountDeleteOutput{UserId: userId}, nil
}
