package i18n

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/i18n/gi18n"

	"rslytics-app-api/internal/consts"
)

// TestAllSupportedLanguages 验证每种已注册语言都能读取到完整的翻译文件。
func TestAllSupportedLanguages(t *testing.T) {
	Init()
	const completionDateKey = "only today's tasks can be completed"
	const englishCompletionDateMessage = "Only today's tasks can be completed"
	const requestBodyLimitKey = "request body too large"
	const englishRequestBodyLimitMessage = "Request body is too large"
	completionDateError := gerror.NewCode(gcode.CodeInvalidParameter, completionDateKey)
	requestBodyLimitError := gerror.NewCode(gcode.CodeInvalidRequest, requestBodyLimitKey)
	for lang := range consts.SupportedLanguages {
		ctx := gi18n.WithLanguage(context.Background(), lang)
		ok := T(ctx, "OK")
		if ok == "" || (lang != "en" && ok == "OK") {
			t.Errorf("%s: OK not translated, got %q", lang, ok)
		}
		task := Tf(ctx, "complete task", "TASK-1")
		if !strings.Contains(task, "TASK-1") {
			t.Errorf("%s: complete task placeholder lost, got %q", lang, task)
		}
		completionDateMessage := ErrorMessage(ctx, completionDateError)
		if completionDateMessage == "" || completionDateMessage == completionDateKey ||
			(lang != consts.LanguageEnglish && completionDateMessage == englishCompletionDateMessage) {
			t.Errorf("%s: task completion date error not translated, got %q", lang, completionDateMessage)
		}
		requestBodyLimitMessage := ErrorMessage(ctx, requestBodyLimitError)
		if requestBodyLimitMessage == "" || requestBodyLimitMessage == requestBodyLimitKey ||
			(lang != consts.LanguageEnglish && requestBodyLimitMessage == englishRequestBodyLimitMessage) {
			t.Errorf("%s: 请求体超限文案未翻译，实际为 %q", lang, requestBodyLimitMessage)
		}
		validation := T(ctx, "gf.gvalid.rule.required")
		if validation == "" || !strings.Contains(validation, "{field}") {
			t.Errorf("%s: validation placeholder lost, got %q", lang, validation)
		}
	}
}
