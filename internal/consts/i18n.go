package consts

const (
	// HeaderLanguage 是客户端传递语言标识的请求头名称。
	HeaderLanguage = "Language"
	// HeaderAcceptLanguage 是 HTTP 标准语言请求头名称。
	HeaderAcceptLanguage = "Accept-Language"
	// DefaultLanguage 是未传语言或语言不支持时使用的默认语言。
	DefaultLanguage = "zh-CN"
	// FallbackLanguage 是默认语言缺少翻译时的兜底语言。
	FallbackLanguage = "en"
	// I18nPath 是多语言文件目录。
	I18nPath = "manifest/i18n"
)

// 各语言标识常量，供请求头解析、用户设置和语言文件目录统一使用。
const (
	// LanguageChineseSimplified 表示简体中文。
	LanguageChineseSimplified = "zh-CN"
	// LanguageChineseTraditional 表示繁體中文。
	LanguageChineseTraditional = "zh-TW"
	// LanguageEnglish 表示英语。
	LanguageEnglish = "en"
	// LanguageJapanese 表示日语。
	LanguageJapanese = "ja"
	// LanguageKorean 表示韩语。
	LanguageKorean = "ko"
	// LanguageFrench 表示法语。
	LanguageFrench = "fr"
	// LanguageGerman 表示德语。
	LanguageGerman = "de"
	// LanguageSpanish 表示西班牙语。
	LanguageSpanish = "es"
	// LanguagePortuguese 表示葡萄牙语。
	LanguagePortuguese = "pt"
	// LanguageItalian 表示意大利语。
	LanguageItalian = "it"
	// LanguageSystem 表示跟随系统语言。
	LanguageSystem = "system"
)

// SupportedLanguages 是 task 接口当前支持的语言列表。
var SupportedLanguages = map[string]struct{}{
	LanguageChineseSimplified:  {},
	LanguageChineseTraditional: {},
	LanguageEnglish:            {},
	LanguageJapanese:           {},
	LanguageKorean:             {},
	LanguageFrench:             {},
	LanguageGerman:             {},
	LanguageSpanish:            {},
	LanguagePortuguese:         {},
	LanguageItalian:            {},
}

// SettingLanguages 是用户设置中允许保存的语言值，包含跟随系统选项。
var SettingLanguages = map[string]struct{}{
	LanguageChineseSimplified:  {},
	LanguageChineseTraditional: {},
	LanguageEnglish:            {},
	LanguageJapanese:           {},
	LanguageKorean:             {},
	LanguageFrench:             {},
	LanguageGerman:             {},
	LanguageSpanish:            {},
	LanguagePortuguese:         {},
	LanguageItalian:            {},
	LanguageSystem:             {},
}
