package common

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	commonoss "rslytics-app-api/internal/common/oss"
)

func TestIssueStsTokenMissingConfig(t *testing.T) {
	s := NewCommon()
	_, err := s.IssueStsToken(context.Background(), commonoss.Config{})
	if err == nil {
		t.Fatal("expected error for empty config")
	}
	if gerror.Code(err).Code() != gcode.CodeInvalidOperation.Code() {
		t.Fatalf("expected CodeInvalidOperation, got %v", gerror.Code(err))
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unexpected error: %v", err)
	}
}
