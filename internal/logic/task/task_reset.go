package task

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// ResetTask 管理员重置任务：把已完成/已取消的 occurrence 恢复为 pending，
// 退还当初发放的完成奖励星星，清理完成/取消审计记录，并通知被分配成员。
// 仅 owner/administrator 可操作；成员本人撤销完成请走 CancelTask。
func (s *sTask) ResetTask(ctx context.Context, in v1.TaskResetReq) (*v1.TaskResetOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	var out *v1.TaskResetOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		occurrence, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Fields("status,version,task_id,member_id").Where("id", in.OccurrenceId).One()
		if err != nil {
			return err
		}
		if occurrence.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task occurrence not found")
		}
		status := occurrence["status"].String()
		if status != consts.TaskOccurrenceCompleted && status != consts.TaskOccurrenceCancelled {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence is not finished")
		}
		definition, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).
			Where("id", occurrence["task_id"]).Where("status", 1).Where("deleted_at", 0).One()
		if err != nil {
			return err
		}
		if definition.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task definition not found")
		}
		circleId := definition["circle_id"].Uint64()
		role, err := s.circleMemberRole(ctx, circleId, userId)
		if err != nil {
			return err
		}
		if role != consts.TaskRoleOwner && role != consts.TaskRoleAdministrator {
			return gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
		}

		// 校验状态和版本，避免并发重置影响后一次完成。
		version := occurrence["version"].Int()
		result, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", in.OccurrenceId).Where("status", status).Where("version", version).
			Data(map[string]any{"status": consts.TaskOccurrencePending, "version": version + 1, "penalty_applied": 0}).Update()
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence already handled")
		}

		memberId := occurrence["member_id"].Uint64()
		// 只有当任务曾经完成（completion 记录存在）且当初发了星，才需要退还；
		// 已取消（cancelled）的任务在 CancelTask 时已退过，这里不重复退。
		balance := 0
		if status == consts.TaskOccurrenceCompleted {
			completionCount, err := tx.Model(consts.TaskCompletionTable).Ctx(ctx).
				Where("occurrence_id", in.OccurrenceId).Count()
			if err != nil {
				return err
			}
			reward := definition["reward_stars"].Int()
			if completionCount > 0 && reward > 0 {
				balance, err = changeStarBalance(ctx, tx, memberId, -reward, consts.TaskLedgerTaskReset,
					commoni18n.Tf(ctx, "reset task", definition["title"].String()), utils.Uint64String(in.OccurrenceId))
				if err != nil {
					return err
				}
			}
		}

		// 清理完成/取消审计记录，避免重新完成时唯一键冲突。
		if _, err = tx.Model(consts.TaskCompletionTable).Ctx(ctx).Where("occurrence_id", in.OccurrenceId).Delete(); err != nil {
			return err
		}
		if _, err = tx.Model(consts.TaskCancellationTable).Ctx(ctx).Where("occurrence_id", in.OccurrenceId).Delete(); err != nil {
			return err
		}

		// 通知被分配的成员：管理员重置了任务。
		assigned, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", memberId).Fields("user_id").One()
		if err != nil {
			return err
		}
		assignedUserId := assigned["user_id"].Uint64()
		if assignedUserId > 0 && assignedUserId != userId {
			if err = insertNotification(ctx, tx, assignedUserId, circleId,
				commoni18n.T(ctx, "task reset notice"),
				commoni18n.Tf(ctx, "task has been reset", definition["title"].String()),
				consts.TaskNotifyTaskResetByManager, utils.Uint64String(in.OccurrenceId)); err != nil {
				return err
			}
		}
		out = &v1.TaskResetOutput{OccurrenceId: in.OccurrenceId, StarBalance: balance}
		return nil
	})
	return out, err
}
