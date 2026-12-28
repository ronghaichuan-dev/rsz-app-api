package task

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/os/gcfg"
)

// TestTaskFirebaseClientCredentials 验证 FCM 客户端能从配置目录读取凭据，并优先使用部署环境变量。
func TestTaskFirebaseClientCredentials(t *testing.T) {
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")
	dir := t.TempDir()
	configFile := filepath.Join(dir, "config.dev.yaml")
	const config = "push:\n  firebase:\n    projectId: test-project\n    credentialsFile: firebase-service-account.json\n"
	if err := os.WriteFile(configFile, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	adapter, err := gcfg.NewAdapterFile(configFile)
	if err != nil {
		t.Fatal(err)
	}
	cfg := gcfg.NewWithAdapter(adapter)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privateKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	credentials, err := json.Marshal(map[string]string{
		"type":         "service_account",
		"project_id":   "test-project",
		"private_key":  string(privateKey),
		"client_email": "test@test-project.iam.gserviceaccount.com",
		"token_uri":    "https://oauth2.googleapis.com/token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "firebase-service-account.json"), credentials, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = newTaskFirebaseClient(t.Context(), cfg); err != nil {
		t.Fatalf("读取配置目录内的 Firebase 服务账号失败：%v", err)
	}

	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", filepath.Join(dir, "missing-override.json"))
	if _, err = newTaskFirebaseClient(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "missing-override.json") {
		t.Fatalf("Firebase SDK 应优先读取环境变量指定的文件，实际错误：%v", err)
	}
}
