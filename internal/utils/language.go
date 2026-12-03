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
	case "fr", "fr-fr", "fr-ca", "fr-be", "fr-ch":
		language = consts.LanguageFrench
	case "de", "de-de", "de-at", "de-ch":
		language = consts.LanguageGerman
	case "es", "es-es", "es-mx", "es-ar":
		language = consts.LanguageSpanish
	case "pt", "pt-pt", "pt-br":
		language = consts.LanguagePortuguese
	case "it", "it-it", "it-ch":
		language = consts.LanguageItalian
	case "ru", "ru-ru", "ru-ua", "ru-by", "ru-kz":
		language = consts.LanguageRussian
	case "ar", "ar-sa", "ar-eg", "ar-ae", "ar-ma":
		language = consts.LanguageArabic
	case "hi", "hi-in":
		language = consts.LanguageHindi
	case "vi", "vi-vn":
		language = consts.LanguageVietnamese
	case "tr", "tr-tr":
		language = consts.LanguageTurkish
	case "id", "id-id":
		language = consts.LanguageIndonesian
	case "th", "th-th":
		language = consts.LanguageThai
	case "nl", "nl-nl", "nl-be":
		language = consts.LanguageDutch
	case "sv", "sv-se":
		language = consts.LanguageSwedish
	case "pl", "pl-pl":
		language = consts.LanguagePolish
	case "nb", "no", "no-no", "nb-no":
		language = consts.LanguageNorwegianBokmal
	case "fil", "tl", "fil-ph":
		language = consts.LanguageFilipino
	case "uk", "ua", "uk-ua":
		language = consts.LanguageUkrainian
	case "ms", "ms-my", "ms-sg":
		language = consts.LanguageMalay
	case "bn", "bn-bd", "bn-in":
		language = consts.LanguageBengali
	case "te", "te-in":
		language = consts.LanguageTelugu
	case "ta", "ta-in", "ta-lk":
		language = consts.LanguageTamil
	case "ur", "ur-pk", "ur-in":
		language = consts.LanguageUrdu
	case "fa", "fa-ir", "fa-af":
		language = consts.LanguagePersian
	case "sw", "sw-ke", "sw-tz":
		language = consts.LanguageSwahili
	case "ha", "ha-ng":
		language = consts.LanguageHausa
	case "zu", "zu-za":
		language = consts.LanguageZulu
	case "he", "he-il", "iw":
		language = consts.LanguageHebrew
	case "el", "el-gr":
		language = consts.LanguageGreek
	case "ka", "ka-ge":
		language = consts.LanguageGeorgian
	case "kk", "kk-kz":
		language = consts.LanguageKazakh
	case "fi", "fi-fi":
		language = consts.LanguageFinnish
	case "da", "da-dk":
		language = consts.LanguageDanish
	case "cs", "cs-cz":
		language = consts.LanguageCzech
	case "hu", "hu-hu":
		language = consts.LanguageHungarian
	case "ro", "ro-ro", "ro-md":
		language = consts.LanguageRomanian
	case "bg", "bg-bg":
		language = consts.LanguageBulgarian
	case "hr", "hr-hr":
		language = consts.LanguageCroatian
	case "sk", "sk-sk":
		language = consts.LanguageSlovak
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
