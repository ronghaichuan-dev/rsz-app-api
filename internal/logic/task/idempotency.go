package task

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gutil"
	"github.com/google/uuid"

	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// taskWriteSnapshot 记录首次成功的入参摘要和业务结果。
type taskWriteSnapshot[T any] struct {
	RequestHash string `json:"requestHash"`
	Response    *T     `json:"response"`
}

// runTaskWrite 在同一事务内提交业务写入与幂等快照，重试时返回首次成功结果。
func runTaskWrite[T any](ctx context.Context, operation, key string, payload any,
	write func(context.Context, gdb.TX) (*T, error),
) (*T, error) {
	if key == "" {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, consts.TaskMissingIdempotencyKey)
	}
	parsedKey, err := uuid.Parse(key)
	if err != nil || !strings.EqualFold(key, parsedKey.String()) {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, consts.TaskInvalidIdempotencyKey)
	}
	userID, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	requestHash := utils.Sha256Hex(string(body))
	scope := gdb.Map{
		"user_id":         userID,
		"operation":       operation,
		"idempotency_key": parsedKey.String(),
	}
	var out *T
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		model := tx.Model(consts.TaskRequestDedupTable).Ctx(ctx).Safe()
		data := gutil.MapCopy(scope)
		data["created_at"] = utils.NowUnix()
		// 无改动的 upsert 按唯一键串行化同一操作，等待已有事务提交或回滚。
		if _, err := model.Data(data).OnDuplicate(gdb.Raw("id=id")).Save(); err != nil {
			return err
		}
		record, err := model.Where(scope).Fields("response_snapshot").LockUpdate().One()
		if err != nil {
			return err
		}
		if record.IsEmpty() {
			return gerror.NewCode(gcode.CodeInternalError, "idempotency record is missing")
		}
		if raw := record["response_snapshot"].String(); raw != "" {
			var snapshot taskWriteSnapshot[T]
			if err = json.Unmarshal([]byte(raw), &snapshot); err != nil {
				return gerror.WrapCode(gcode.CodeInternalError, err, "invalid idempotency snapshot")
			}
			if snapshot.Response == nil || snapshot.RequestHash == "" {
				return gerror.NewCode(gcode.CodeInternalError, "invalid idempotency snapshot")
			}
			if snapshot.RequestHash != requestHash {
				return gerror.NewCode(gcode.New(http.StatusConflict, "idempotency key conflicts with an earlier request", nil))
			}
			out = snapshot.Response
			return nil
		}

		result, err := write(ctx, tx)
		if err != nil {
			return err
		}
		snapshot, err := json.Marshal(taskWriteSnapshot[T]{RequestHash: requestHash, Response: result})
		if err != nil {
			return err
		}
		if _, err = model.Where(scope).Data("response_snapshot", string(snapshot)).Update(); err != nil {
			return err
		}
		out = result
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
