package utils

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"

	"rslytics-app-api/internal/consts"
)

// TaskDB 返回当前 task 微服务配置文件中默认数据库连接。
func TaskDB(ctx context.Context) gdb.DB {
	return g.DB(consts.DefaultDBGroup)
}

// GenerateTaskJWT 生成带随机 jti 的 task 服务 JWT，保证同一秒内重复登录生成不同令牌。
func GenerateTaskJWT(userId uint64, expiresAt int64, secret string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", gerror.Wrap(err, "generate task jwt nonce failed")
	}
	headerBytes, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	claims := struct {
		UserId uint64 `json:"userId"`
		Exp    int64  `json:"exp"`
		Iat    int64  `json:"iat"`
		Jti    string `json:"jti"`
	}{
		UserId: userId,
		Exp:    expiresAt,
		Iat:    time.Now().Unix(),
		Jti:    hex.EncodeToString(buf),
	}
	claimBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	headerPart := base64.RawURLEncoding.EncodeToString(headerBytes)
	claimPart := base64.RawURLEncoding.EncodeToString(claimBytes)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(headerPart + "." + claimPart))
	return headerPart + "." + claimPart + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// TaskQuotaConfig 描述免费版配额限制；Enabled=false 时跳过所有校验。
type TaskQuotaConfig struct {
	Enabled    bool
	MaxCircles int
	MaxMembers int
}

// GetTaskQuotaConfig 从配置读取配额开关与上限；未配置时默认关闭，不阻断任何操作。
func GetTaskQuotaConfig(ctx context.Context) TaskQuotaConfig {
	return TaskQuotaConfig{
		Enabled:    g.Cfg().MustGet(ctx, "features.quotaEnabled", false).Bool(),
		MaxCircles: g.Cfg().MustGet(ctx, "features.maxCirclesPerUser", 1).Int(),
		MaxMembers: g.Cfg().MustGet(ctx, "features.maxMembersPerCircle", 1).Int(),
	}
}

// UploadQuotaConfig 描述用户每日上传次数限制。
type UploadQuotaConfig struct {
	Enabled bool
	Max     int // <=0 表示不限制
}

// GetUploadQuotaConfig 从配置读取每日上传次数限制；默认开启、每用户每天 100 次。
func GetUploadQuotaConfig(ctx context.Context) UploadQuotaConfig {
	return UploadQuotaConfig{
		Enabled: g.Cfg().MustGet(ctx, "features.uploadLimitEnabled", true).Bool(),
		Max:     g.Cfg().MustGet(ctx, "features.maxUploadsPerUserPerDay", 100).Int(),
	}
}

// ValidateClockTime 校验 HH:mm 格式的时间点，空值合法（表示不设截止时间）。
func ValidateClockTime(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if _, err := time.Parse("15:04", value); err != nil {
		return gerror.NewCode(gcode.CodeInvalidParameter, "invalid timeLimitTime")
	}
	return nil
}

// NowUTC 返回当前 UTC 时间点，用于需要 time.Time 运算的场景。
func NowUTC() time.Time {
	return time.Now().UTC()
}

// NowUnix 返回当前 Unix 秒时间戳，task 服务所有时间点字段统一以秒级落库。
func NowUnix() int64 {
	return time.Now().Unix()
}

// ParseDBTimeSec 把数据库中的秒级时间戳字段转换为 int64。
// 数据库已全量改为 BIGINT 秒，兼容历史 DATETIME 字符串与毫秒值。
func ParseDBTimeSec(value any) int64 {
	if value == nil {
		return 0
	}
	switch v := value.(type) {
	case int64:
		return normalizeUnixSeconds(v)
	case int:
		return normalizeUnixSeconds(int64(v))
	case uint64:
		return normalizeUnixSeconds(int64(v))
	case *gtime.Time:
		if v == nil {
			return 0
		}
		return v.Timestamp()
	case gtime.Time:
		return v.Timestamp()
	case time.Time:
		if v.IsZero() {
			return 0
		}
		return v.Unix()
	default:
		text := gconv.String(value)
		if seconds, err := strconv.ParseInt(text, 10, 64); err == nil {
			return normalizeUnixSeconds(seconds)
		}
		return parseDBTimeStringMs(text) / 1000
	}
}

// IsUnixSeconds 判断值是否为合法的 Unix 秒级时间戳：0（未设置）或 10 位秒值。
// 毫秒级时间戳（13 位）、负数、超出 9999999999 的值都被拒绝。
func IsUnixSeconds(value int64) bool {
	return value >= 0 && value <= 9999999999
}

// normalizeUnixSeconds 把可能是毫秒的值归一为秒（大于 1e11 视为毫秒）。
func normalizeUnixSeconds(value int64) int64 {
	if value > 100000000000 {
		return value / 1000
	}
	return value
}

// ParseDBTimeMs 将数据库时间字段转换为 Unix 毫秒时间戳。
// task 数据库 DATETIME 统一以 UTC 存储，连接串 loc=UTC，故 gtime.Time/Time 均为 UTC。
func ParseDBTimeMs(value any) int64 {
	return ParseDBTimeSec(value) * 1000
}

// ParseDBTimeMsToTime 将数据库时间字段解析为 UTC 绝对时间点。
func ParseDBTimeMsToTime(value any) time.Time {
	ms := ParseDBTimeMs(value)
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

// parseDBTimeStringMs 按常见数据库时间格式解析字符串并返回 Unix 毫秒。
func parseDBTimeStringMs(value string) int64 {
	value = strings.TrimSpace(value)
	if value == "" || strings.HasPrefix(value, "0000-00-00") {
		return 0
	}
	for _, layout := range []string{
		"2006-01-02 15:04:05.999",
		consts.MySQLTimeLayout,
		time.RFC3339Nano,
		consts.DateLayout,
	} {
		if t, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return t.UnixMilli()
		}
	}
	return 0
}

// GenerateAuditId 生成对外展示的账号审计标识。
func GenerateAuditId() string {
	return uuid.NewString()
}

// Sha256Hex 返回字符串的 SHA256 十六进制摘要。
func Sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// GenerateTaskAccessToken 生成带用户编号和过期时间的任务服务访问令牌。
func GenerateTaskAccessToken(userId uint64, expiresAt int64) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", gerror.Wrap(err, "generate task access token failed")
	}
	return fmt.Sprintf("task_%d_%d_%s", userId, expiresAt, hex.EncodeToString(buf)), nil
}

// GenerateTaskInviteCode 生成六位数字邀请码。
func GenerateTaskInviteCode() (string, error) {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", gerror.Wrap(err, "generate task invite code failed")
	}
	value := (uint32(buf[0])<<24 | uint32(buf[1])<<16 | uint32(buf[2])<<8 | uint32(buf[3])) % 1000000
	return fmt.Sprintf("%06d", value), nil
}
