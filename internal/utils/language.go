package utils

import (
	"strings"

	"rslytics-app-api/internal/consts"
)

// NormalizeLanguage 统一语言标识格式并过滤不支持的语言。
func NormalizeLanguage(language string) string {
	language = strings.TrimSpace(language)
	if language == "" {
		return ""
	}
	if index := strings.Index(language, ","); index >= 0 {
		language = language[:index]
	}
	if index := strings.Index(language, ";"); index >= 0 {
		language = language[:index]
	}
	language = strings.ReplaceAll(language, "_", "-")
	lower := strings.ToLower(language)
	switch lower {
	case "zh", "zh-cn", "zh-hans", "cn":
		language = consts.LanguageChineseSimplified
	case "zh-tw", "zh-hk", "zh-hant", "tw", "hk":
		language = consts.LanguageChineseTraditional
	case "en", "en-us", "en-gb", "en-au", "en-ca":
		language = consts.LanguageEnglish
	case "ja", "ja-jp":
		language = consts.LanguageJapanese
	case "ko", "ko-kr":
		language = consts.LanguageKorean
	case "fr", "fr-fr", "fr-ca":
		language = consts.LanguageFrench
	case "de", "de-de", "de-at", "de-ch":
		language = consts.LanguageGerman
	case "es", "es-es", "es-mx", "es-ar":
		language = consts.LanguageSpanish
	case "pt", "pt-pt", "pt-br":
		language = consts.LanguagePortuguese
	case "it", "it-it", "it-ch":
		language = consts.LanguageItalian
	default:
		language = ""
	}
	if _, ok := consts.SupportedLanguages[language]; !ok {
		return ""
	}
	return language
}

// NormalizeSettingLanguage 统一用户设置中的语言标识，额外支持 system 跟随系统。
func NormalizeSettingLanguage(language string) string {
	language = strings.TrimSpace(language)
	if strings.EqualFold(language, consts.LanguageSystem) {
		return consts.LanguageSystem
	}
	return NormalizeLanguage(language)
}
