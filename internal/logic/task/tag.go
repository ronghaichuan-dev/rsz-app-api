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

// requireCircleMemberTag 校验当前用户是指定圈子的所有者或有效成员，返回用户编号。
func (s *sTask) requireCircleMemberTag(ctx context.Context, circleId uint64) (uint64, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return 0, err
	}
	if ok, err := s.isCircleMember(ctx, circleId, userId); err != nil || !ok {
		if err != nil {
			return 0, err
		}
		return 0, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	return userId, nil
}

// ListTags 查询圈子的标签列表（不含已删除）。
func (s *sTask) ListTags(ctx context.Context, in v1.TagListReq) (*v1.TagListOutput, error) {
	if _, err := s.requireCircleMemberTag(ctx, in.CircleId); err != nil {
		return nil, err
	}
	limit, offset := utils.NormalizePage(in.Limit, in.Offset)
	records, err := utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).
		Fields("id,circle_id,name,icon,color,created_at").
		Where("circle_id", in.CircleId).
		Where("status", 1).
		Where("deleted_at", 0).
		OrderAsc("id").Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	records, hasMore, nextOffset := utils.PageSlice(records, limit, offset)
	out := &v1.TagListOutput{List: make([]v1.TagItem, 0, len(records)), HasMore: hasMore, NextOffset: nextOffset}
	for _, record := range records {
		out.List = append(out.List, tagItemFromDB(record))
	}
	return out, nil
}

// CreateTag 在圈子内创建标签。
func (s *sTask) CreateTag(ctx context.Context, in v1.TagCreateReq) (*v1.TagCreateOutput, error) {
	if _, err := s.requireCircleMemberTag(ctx, in.CircleId); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "tag name is required")
	}
	id, err := utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).Data(map[string]any{
		"circle_id": in.CircleId,
		"name":      name,
		"icon":      strings.TrimSpace(in.Icon),
		"color":     strings.TrimSpace(in.Color),
		"status":    1,
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).Where("id", id).One()
	if err != nil {
		return nil, err
	}
	return &v1.TagCreateOutput{Tag: tagItemFromDB(record)}, nil
}

// UpdateTag 更新圈子内的标签。
func (s *sTask) UpdateTag(ctx context.Context, in v1.TagUpdateReq) (*v1.TagUpdateOutput, error) {
	tag, err := s.findActiveTag(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if _, err = s.requireCircleMemberTag(ctx, tag["circle_id"].Uint64()); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "tag name is required")
	}
	if _, err = utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).
		Where("id", in.Id).Where("deleted_at", 0).
		Data(map[string]any{
			"name":  name,
			"icon":  strings.TrimSpace(in.Icon),
			"color": strings.TrimSpace(in.Color),
		}).Update(); err != nil {
		return nil, err
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).Where("id", in.Id).One()
	if err != nil {
		return nil, err
	}
	return &v1.TagUpdateOutput{Tag: tagItemFromDB(record)}, nil
}

// DeleteTag 软删除圈子内的标签；若仍有任务引用则拒绝删除。
func (s *sTask) DeleteTag(ctx context.Context, in v1.TagDeleteReq) (*v1.TagDeleteOutput, error) {
	tag, err := s.findActiveTag(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if _, err = s.requireCircleMemberTag(ctx, tag["circle_id"].Uint64()); err != nil {
		return nil, err
	}
	count, err := utils.TaskDB(ctx).Model(consts.TaskDefinitionTable).Ctx(ctx).
		Where("tag_id", in.Id).Where("status", 1).Where("deleted_at", 0).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "tag is in use")
	}
	if _, err = utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).
		Where("id", in.Id).Where("deleted_at", 0).
		Data(map[string]any{"status": 0, "deleted_at": utils.NowUnix()}).Update(); err != nil {
		return nil, err
	}
	return &v1.TagDeleteOutput{Id: in.Id}, nil
}

// findActiveTag 查询未删除的标签。
func (s *sTask) findActiveTag(ctx context.Context, id uint64) (gdb.Record, error) {
	record, err := utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).
		Where("id", id).Where("status", 1).Where("deleted_at", 0).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "tag not found")
	}
	return record, nil
}

// validateTaskTagForCircle 校验任务标签有效且属于当前圈子，标签编号为0时表示不使用标签。
func validateTaskTagForCircle(ctx context.Context, circleId, tagId uint64) error {
	if tagId == 0 {
		return nil
	}
	count, err := utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).
		Where("id", tagId).
		Where("circle_id", circleId).
		Where("status", 1).
		Where("deleted_at", 0).
		Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return gerror.NewCode(gcode.CodeNotFound, "tag not found")
	}
	return nil
}

// tagItemFromDB 把标签数据库记录转换为对外输出项。
func tagItemFromDB(record gdb.Record) v1.TagItem {
	return v1.TagItem{
		Id:        record["id"].Uint64(),
		CircleId:  record["circle_id"].Uint64(),
		Name:      record["name"].String(),
		Icon:      record["icon"].String(),
		Color:     record["color"].String(),
		CreatedAt: utils.ParseDBTimeSec(record["created_at"]),
	}
}
