package task

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/glog"

	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

const (
	uploadCleanupBatch       = 20
	uploadCleanupLease       = 2 * time.Minute
	uploadCleanupTimeout     = 25 * time.Second
	uploadCleanupSharedDelay = time.Hour
)

// ProcessImageCleanup 在多个实例间领取到期的图片清理任务，并在数据库事务外操作存储。
func (s *sTask) ProcessImageCleanup(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	db := utils.TaskDB(ctx)
	due, err := db.Model(consts.TaskUploadFileTable).Ctx(ctx).Fields("id").
		WhereGT("cleanup_after", 0).WhereLTE("cleanup_after", utils.NowUnix()).
		Order("cleanup_after ASC,id ASC").Limit(uploadCleanupBatch).All()
	if err != nil {
		return err
	}
	for _, row := range due {
		if ctx.Err() != nil {
			break
		}
		id := row["id"].Uint64()
		asset, leaseUntil, err := claimImageCleanup(ctx, id)
		if err == nil && !asset.IsEmpty() {
			err = processClaimedImage(ctx, asset, leaseUntil)
		}
		if err != nil {
			glog.Warningf(ctx, "图片清理待重试，文件编号 %d，错误 %v", id, err)
		}
	}
	return nil
}

// claimImageCleanup 在同一事务中检查有效引用并领取任务，阻止待删除图片再次被引用。
func claimImageCleanup(ctx context.Context, id uint64) (gdb.Record, int64, error) {
	var claimed gdb.Record
	now := utils.NowUnix()
	leaseUntil := now + int64(uploadCleanupLease/time.Second)
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		row := tx.Model(consts.TaskUploadFileTable).Ctx(ctx).Where("id", id)
		asset, err := row.Clone().WhereGT("cleanup_after", 0).WhereLTE("cleanup_after", now).
			Fields("id,file_url,storage_provider,storage_location,object_key,cleanup_status,cleanup_attempts,cleanup_refresh_id").
			LockUpdate().One()
		if err != nil || asset.IsEmpty() {
			return err
		}
		switch asset["cleanup_status"].Int() {
		case consts.TaskUploadCleanupPending:
			referenced, err := hasLiveImageReferences(ctx, tx, asset)
			if err != nil {
				return err
			}
			if referenced {
				_, err = row.Data(gdb.Map{"cleanup_after": now + int64(uploadCleanupSharedDelay/time.Second)}).Update()
				return err
			}
		case consts.TaskUploadDeleting, consts.TaskUploadStaging:
			// 续领过期任务或清理未完成的上传。
		default:
			return errors.New("图片清理状态无效")
		}
		if _, err = row.Data(gdb.Map{"cleanup_status": consts.TaskUploadDeleting, "cleanup_after": leaseUntil}).Update(); err != nil {
			return err
		}
		claimed = asset
		return nil
	})
	return claimed, leaseUntil, err
}

// hasLiveImageReferences 查询账号、圈子、成员及仍在使用的任务和奖励照片。
func hasLiveImageReferences(ctx context.Context, tx gdb.TX, asset gdb.Record) (bool, error) {
	urls := uploadReferenceURLs(ctx, asset)
	avatars := []struct {
		query  *gdb.Model
		column string
	}{
		{tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("status", consts.TaskAccountStatusActive).Where("deleted_at", 0), "avatar_url"},
		{tx.Model(consts.TaskCircleTable).Ctx(ctx).Where("status", 1).Where("deleted_at", 0), "avatar_url"},
		{tx.Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
			InnerJoin(consts.TaskCircleTable+" c", "c.id = m.circle_id").
			Where("m.status", 1).Where("m.deleted_at", 0).Where("c.status", 1).Where("c.deleted_at", 0), "m.avatar_url"},
	}
	for _, item := range avatars {
		found, err := imageReferenceQuery(item.query, item.column, nil, urls).Exist()
		if found || err != nil {
			return found, err
		}
	}

	fileIDs := []string{asset["id"].String()}
	completions := tx.Model(consts.TaskCompletionTable+" p").Ctx(ctx).
		InnerJoin(consts.TaskOccurrenceTable+" o", "o.id = p.occurrence_id").
		InnerJoin(consts.TaskDefinitionTable+" t", "t.id = o.task_id").
		InnerJoin(consts.TaskCircleTable+" c", "c.id = t.circle_id").
		Where("c.status", 1).Where("c.deleted_at", 0)
	found, err := imageReferenceQuery(completions.Clone(), "p.photo_asset_id", fileIDs, urls).Exist()
	if found || err != nil {
		return found, err
	}
	rewards := tx.Model(consts.TaskRewardDefinitionTable+" r").Ctx(ctx).
		InnerJoin(consts.TaskCircleTable+" c", "c.id = r.circle_id").
		Where("r.status", 1).Where("r.deleted_at", 0).Where("c.status", 1).Where("c.deleted_at", 0)
	found, err = imageReferenceQuery(rewards.Clone(), "r.photo_asset_id", fileIDs, urls).Exist()
	if found || err != nil {
		return found, err
	}
	// 同一旧链接可能由客户端登记为另一个文件编号，使用连接避免加载所有别名。
	legacy := consts.TaskUploadFileTable + " u"
	completionAliases := completions.InnerJoin(legacy, "p.photo_asset_id = CAST(u.id AS CHAR)").WhereNull("u.object_key")
	found, err = imageReferenceQuery(completionAliases, "u.file_url", nil, urls).Exist()
	if found || err != nil {
		return found, err
	}
	rewardAliases := rewards.InnerJoin(legacy, "r.photo_asset_id = CAST(u.id AS CHAR)").WhereNull("u.object_key")
	return imageReferenceQuery(rewardAliases, "u.file_url", nil, urls).Exist()
}

// imageReferenceQuery 按文件编号或严格的 URL 前缀查找引用，包含带缩略参数的地址。
func imageReferenceQuery(model *gdb.Model, column string, fileIDs, urls []string) *gdb.Model {
	exact := append(append([]string(nil), fileIDs...), urls...)
	if len(exact) == 0 {
		return model.Where("1 = 0")
	}
	where := model.Builder().WhereIn(column, exact)
	escape := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	for _, address := range urls {
		prefix := escape.Replace(address)
		where = where.WhereOr(column+" LIKE ? ESCAPE '!'", prefix+"?%").
			WhereOr(column+" LIKE ? ESCAPE '!'", prefix+"#%")
	}
	return model.Where(where)
}

// processClaimedImage 删除源文件，等待 CDN 清理完成，并按结果提交状态或重试时间。
func processClaimedImage(ctx context.Context, asset gdb.Record, leaseUntil int64) error {
	actionCtx, cancel := context.WithTimeout(ctx, uploadCleanupTimeout)
	defer cancel()
	refreshID := asset["cleanup_refresh_id"].String()
	var err error
	if refreshID == "" {
		err = deleteImageSource(actionCtx, uploadConfig(actionCtx), asset)
	}
	var finished bool
	if err == nil {
		refreshID, finished, err = purgeImageCDN(actionCtx, asset["object_key"].String(), refreshID)
	}

	data := gdb.Map{"cleanup_refresh_id": refreshID}
	now := utils.NowUnix()
	switch {
	case err != nil:
		attempts := asset["cleanup_attempts"].Uint64()
		delay := time.Minute << min(attempts, 6)
		data["cleanup_after"] = now + int64(delay/time.Second)
		data["cleanup_attempts"] = attempts + 1
	case finished:
		data["cleanup_status"] = consts.TaskUploadDeleted
		data["cleanup_after"] = 0
		data["cleanup_attempts"] = 0
		data["file_name"] = ""
	default:
		data["cleanup_after"] = now + int64(time.Minute/time.Second)
	}
	// 即使当前批次超时，也要尽量持久化已经提交的 CDN 刷新编号。
	saveCtx, saveCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer saveCancel()
	_, dbErr := utils.TaskDB(saveCtx).Model(consts.TaskUploadFileTable).Ctx(saveCtx).
		Where("id", asset["id"]).Where("cleanup_status", consts.TaskUploadDeleting).
		Where("cleanup_after", leaseUntil).Data(data).Update()
	return errors.Join(err, dbErr)
}
