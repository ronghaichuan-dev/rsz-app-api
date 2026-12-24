package task

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// GetTaskDetail 查询任务定义详情及仍在圈子内的分配成员。
func (s *sTask) GetTaskDetail(ctx context.Context, in v1.TaskDetailReq) (*v1.TaskDetailOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	task, err := utils.TaskDB(ctx).Model(consts.TaskDefinitionTable).Ctx(ctx).
		Where("id", in.TaskId).Where("status", 1).Where("deleted_at", 0).One()
	if err != nil {
		return nil, err
	}
	if task.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "task not found")
	}
	circleId := task["circle_id"].Uint64()
	if ok, err := s.isCircleMember(ctx, circleId, userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	assignments, err := utils.TaskDB(ctx).Model(consts.TaskAssignmentTable+" a").Ctx(ctx).
		InnerJoin(consts.TaskCircleMemberTable+" m", "m.id = a.member_id").
		Fields("a.member_id").
		Where("a.task_id", in.TaskId).
		Where("m.circle_id", circleId).
		Where("m.status", 1).
		Where("m.deleted_at", 0).
		All()
	if err != nil {
		return nil, err
	}
	memberIds := make([]uint64, 0, len(assignments))
	for _, assignment := range assignments {
		memberIds = append(memberIds, assignment["member_id"].Uint64())
	}
	dateText := func(key string) string {
		value := task[key].String()
		if len(value) >= 10 {
			return value[:10]
		}
		return value
	}
	return &v1.TaskDetailOutput{
		TaskId:         in.TaskId,
		CircleId:       circleId,
		Title:          task["title"].String(),
		Notes:          task["notes"].String(),
		Icon:           task["icon"].String(),
		TagId:          task["tag_id"].Uint64(),
		RewardStars:    task["reward_stars"].Int(),
		PenaltyStars:   task["penalty_stars"].Int(),
		PenaltyEnabled: task["penalty_enabled"].Int() == 1,
		RepeatRule:     task["repeat_rule"].String(),
		RepeatConfig:   task["repeat_config"].String(),
		RepeatEndCount: task["repeat_end_count"].Int(),
		TimeLimit:      task["time_limit"].String(),
		TimeLimitTime:  task["time_limit_time"].String(),
		DeadlineAt:     task["deadline_at"].Int64(),
		ReminderConfig: task["reminder_config"].String(),
		StartDate:      dateText("start_date"),
		EndDate:        dateText("end_date"),
		RequirePhoto:   task["require_photo"].Int() == 1,
		MemberIds:      memberIds,
	}, nil
}
