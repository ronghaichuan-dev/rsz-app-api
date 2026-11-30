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
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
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

// NowUTC 返回当前 UTC 时间，task 服务所有时间写入与比较统一使用它。
func NowUTC() time.Time {
	return time.Now().UTC()
}

// ParseDBTimeMs 将数据库时间字段转换为 Unix 毫秒时间戳。
// task 数据库 DATETIME 统一以 UTC 存储，连接串 loc=UTC，故 gtime.Time/Time 均为 UTC。
func ParseDBTimeMs(value any) int64 {
	if value == nil {
		return 0
	}
	switch v := value.(type) {
	case *gtime.Time:
		if v == nil {
			return 0
		}
		return v.TimestampMilli()
	case gtime.Time:
		return v.TimestampMilli()
	case time.Time:
		if v.IsZero() {
			return 0
		}
		return v.UnixMilli()
	default:
		text := gconv.String(value)
		return parseDBTimeStringMs(text)
	}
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
