package task

import (
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gctx"

	v1 "rslytics-app-api/internal/api/task/v1"
)

func init() {
	adapter, err := gcfg.NewAdapterFile("../../config/task/config.dev.yaml")
	if err != nil {
		panic(err)
	}
	g.Cfg().SetAdapter(adapter)
}

func TestAccountOAuthCallbackCancelled(t *testing.T) {
	s := &sTask{}
	out, err := s.AccountOAuthCallback(gctx.GetInitCtx(), v1.AccountOAuthCallbackReq{
		Error: "access_denied",
		State: "deleteData",
	})
	if err != nil {
		t.Fatalf("cancelled callback should not fail: %v", err)
	}
	if !out.Cancelled {
		t.Fatal("expected cancelled=true")
	}
	if out.ActionType != "deleteData" {
		t.Fatalf("expected actionType=deleteData, got %q", out.ActionType)
	}
	if out.UserId != 0 {
		t.Fatal("cancelled callback should not delete any account")
	}
}

func TestAccountOAuthCallbackStateWhitelist(t *testing.T) {
	s := &sTask{}
	out, err := s.AccountOAuthCallback(gctx.GetInitCtx(), v1.AccountOAuthCallbackReq{
		Error: "access_denied",
		State: "malicious",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ActionType != "deleteAccount" {
		t.Fatalf("invalid state should fall back to deleteAccount, got %q", out.ActionType)
	}
}
