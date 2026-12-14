package task

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

const (
	pushStatusPending  = "pending"
	pushStatusSent     = "sent"
	pushStatusFailed   = "failed"
	pushStatusSkipped  = "skipped"
	pushMaxAttempts    = 5
	pushDispatchLimit  = 100
	apnsProductionHost = "https://api.push.apple.com"
	apnsSandboxHost    = "https://api.sandbox.push.apple.com"
)

// apnsConfig 是 APNs 服务商凭据。密钥为 Apple .p8 PKCS#8 EC 私钥原文。
type apnsConfig struct {
	Enabled    bool
	Topic      string
	KeyID      string
	TeamID     string
	PrivateKey string
	Sandbox    bool
}

// DispatchPushDeliveries 扫描待发推送并派发。
// 未配置 APNs、非 iOS 平台或空令牌直接标记跳过，避免无限重试；
// 网络/服务端错误保留 pending 并按 attempts 限制重试次数。
func (s *sTask) DispatchPushDeliveries(ctx context.Context) error {
	cfg := loadAPNsConfig(ctx)
	records, err := utils.TaskDB(ctx).Model(consts.TaskPushDeliveryTable).Ctx(ctx).
		Where("status", pushStatusPending).
		WhereLT("attempts", pushMaxAttempts).
		Order("id ASC").Limit(pushDispatchLimit).All()
	if err != nil {
		return err
	}
	for _, record := range records {
		id := record["id"].Uint64()
		status, lastError := pushStatusSkipped, ""
		switch {
		case !cfg.Enabled:
			lastError = "apns is not configured"
		case strings.ToLower(record["platform"].String()) != v1.DevicePlatformIOS:
			lastError = "platform does not support apns"
		case strings.TrimSpace(record["device_token"].String()) == "":
			lastError = "device token is empty"
		default:
			status, lastError = dispatchOneAPNs(ctx, cfg,
				record["device_token"].String(), []byte(record["payload"].String()))
		}
		data := map[string]any{
			"last_error": lastError,
			"attempts":   record["attempts"].Int() + 1,
		}
		if status == pushStatusSent {
			data["status"] = pushStatusSent
			data["sent_at"] = utils.NowUnix()
		} else if status == pushStatusSkipped ||
			(status == pushStatusFailed && record["attempts"].Int()+1 >= pushMaxAttempts) {
			data["status"] = status
		}
		if _, err = utils.TaskDB(ctx).Model(consts.TaskPushDeliveryTable).Ctx(ctx).
			Where("id", id).Data(data).Update(); err != nil {
			return err
		}
	}
	return nil
}

// dispatchOneAPNs 发送一条 APNs 请求，返回派发状态与错误描述。
func dispatchOneAPNs(ctx context.Context, cfg apnsConfig, deviceToken string, payload []byte) (string, string) {
	jwt, err := apnsProviderToken(cfg)
	if err != nil {
		return pushStatusFailed, err.Error()
	}
	host := apnsProductionHost
	if cfg.Sandbox {
		host = apnsSandboxHost
	}
	endpoint := host + "/3/device/" + url.PathEscape(deviceToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return pushStatusFailed, err.Error()
	}
	req.Header.Set("authorization", "bearer "+jwt)
	req.Header.Set("apns-topic", cfg.Topic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")
	req.Header.Set("content-type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		return pushStatusFailed, err.Error()
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
	if response.StatusCode == http.StatusOK {
		return pushStatusSent, ""
	}
	return pushStatusFailed, fmt.Sprintf("apns status %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
}

// loadAPNsConfig 从配置读取 APNs 参数；enabled 为 false 时不尝试发送。
func loadAPNsConfig(ctx context.Context) apnsConfig {
	return apnsConfig{
		Enabled:    g.Cfg().MustGet(ctx, "push.apns.enabled", false).Bool(),
		Topic:      g.Cfg().MustGet(ctx, "push.apns.topic", "").String(),
		KeyID:      g.Cfg().MustGet(ctx, "push.apns.keyId", "").String(),
		TeamID:     g.Cfg().MustGet(ctx, "push.apns.teamId", "").String(),
		PrivateKey: g.Cfg().MustGet(ctx, "push.apns.privateKey", "").String(),
		Sandbox:    g.Cfg().MustGet(ctx, "push.apns.sandbox", false).Bool(),
	}
}

// apnsProviderToken 生成 APNs 所需的 ES256 provider authentication JWT。
func apnsProviderToken(cfg apnsConfig) (string, error) {
	if cfg.Topic == "" || cfg.KeyID == "" || cfg.TeamID == "" || cfg.PrivateKey == "" {
		return "", fmt.Errorf("apns credentials are incomplete")
	}
	key, err := parseAPNsPrivateKey(cfg.PrivateKey)
	if err != nil {
		return "", err
	}
	headerBytes, err := json.Marshal(map[string]string{"alg": "ES256", "kid": cfg.KeyID})
	if err != nil {
		return "", err
	}
	claimsBytes, err := json.Marshal(map[string]any{"iss": cfg.TeamID, "iat": time.Now().Unix()})
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerBytes) + "." +
		base64.RawURLEncoding.EncodeToString(claimsBytes)
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// parseAPNsPrivateKey 兼容 PKCS#8（.p8）与 SEC1 EC 私钥 PEM。
func parseAPNsPrivateKey(raw string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(raw)))
	if block == nil {
		return nil, fmt.Errorf("apns private key is not valid PEM")
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if key, ok := parsed.(*ecdsa.PrivateKey); ok && key.Curve == elliptic.P256() {
			return key, nil
		}
		return nil, fmt.Errorf("apns private key must be P-256 ECDSA")
	}
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil && key.Curve == elliptic.P256() {
		return key, nil
	}
	return nil, fmt.Errorf("apns private key must be P-256 ECDSA")
}
