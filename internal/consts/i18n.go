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

	// LanguageRussian 表示俄语。
	LanguageRussian = "ru"
	// LanguageArabic 表示阿拉伯语。
	LanguageArabic = "ar"
	// LanguageHindi 表示印地语。
	LanguageHindi = "hi"
	// LanguageVietnamese 表示越南语。
	LanguageVietnamese = "vi"
	// LanguageTurkish 表示土耳其语。
	LanguageTurkish = "tr"
	// LanguageIndonesian 表示印度尼西亚语。
	LanguageIndonesian = "id"
	// LanguageThai 表示泰语。
	LanguageThai = "th"
	// LanguageDutch 表示荷兰语。
	LanguageDutch = "nl"
	// LanguageSwedish 表示瑞典语。
	LanguageSwedish = "sv"
	// LanguagePolish 表示波兰语。
	LanguagePolish = "pl"
	// LanguageNorwegianBokmal 表示挪威语（博克马尔）。
	LanguageNorwegianBokmal = "nb"
	// LanguageFilipino 表示菲律宾语。
	LanguageFilipino = "fil"
	// LanguageUkrainian 表示乌克兰语。
	LanguageUkrainian = "uk"
	// LanguageMalay 表示马来语。
	LanguageMalay = "ms"
	// LanguageBengali 表示孟加拉语。
	LanguageBengali = "bn"
	// LanguageTelugu 表示泰卢固语。
	LanguageTelugu = "te"
	// LanguageTamil 表示泰米尔语。
	LanguageTamil = "ta"
	// LanguageUrdu 表示乌尔都语。
	LanguageUrdu = "ur"
	// LanguagePersian 表示波斯语。
	LanguagePersian = "fa"
	// LanguageSwahili 表示斯瓦希里语。
	LanguageSwahili = "sw"
	// LanguageHausa 表示豪萨语。
	LanguageHausa = "ha"
	// LanguageZulu 表示祖鲁语。
	LanguageZulu = "zu"
	// LanguageHebrew 表示希伯来语。
	LanguageHebrew = "he"
	// LanguageGreek 表示希腊语。
	LanguageGreek = "el"
	// LanguageGeorgian 表示格鲁吉亚语。
	LanguageGeorgian = "ka"
	// LanguageKazakh 表示哈萨克语。
	LanguageKazakh = "kk"
	// LanguageFinnish 表示芬兰语。
	LanguageFinnish = "fi"
	// LanguageDanish 表示丹麦语。
	LanguageDanish = "da"
	// LanguageCzech 表示捷克语。
	LanguageCzech = "cs"
	// LanguageHungarian 表示匈牙利语。
	LanguageHungarian = "hu"
	// LanguageRomanian 表示罗马尼亚语。
	LanguageRomanian = "ro"
	// LanguageBulgarian 表示保加利亚语。
	LanguageBulgarian = "bg"
	// LanguageCroatian 表示克罗地亚语。
	LanguageCroatian = "hr"
	// LanguageSlovak 表示斯洛伐克语。
	LanguageSlovak = "sk"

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
	LanguageRussian:            {},
	LanguageArabic:             {},
	LanguageHindi:              {},
	LanguageVietnamese:         {},
	LanguageTurkish:            {},
	LanguageIndonesian:         {},
	LanguageThai:               {},
	LanguageDutch:              {},
	LanguageSwedish:            {},
	LanguagePolish:             {},
	LanguageNorwegianBokmal:    {},
	LanguageFilipino:           {},
	LanguageUkrainian:          {},
	LanguageMalay:              {},
	LanguageBengali:            {},
	LanguageTelugu:             {},
	LanguageTamil:              {},
	LanguageUrdu:               {},
	LanguagePersian:            {},
	LanguageSwahili:            {},
	LanguageHausa:              {},
	LanguageZulu:               {},
	LanguageHebrew:             {},
	LanguageGreek:              {},
	LanguageGeorgian:           {},
	LanguageKazakh:             {},
	LanguageFinnish:            {},
	LanguageDanish:             {},
	LanguageCzech:              {},
	LanguageHungarian:          {},
	LanguageRomanian:           {},
	LanguageBulgarian:          {},
	LanguageCroatian:           {},
	LanguageSlovak:             {},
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
	LanguageRussian:            {},
	LanguageArabic:             {},
	LanguageHindi:              {},
	LanguageVietnamese:         {},
	LanguageTurkish:            {},
	LanguageIndonesian:         {},
	LanguageThai:               {},
	LanguageDutch:              {},
	LanguageSwedish:            {},
	LanguagePolish:             {},
	LanguageNorwegianBokmal:    {},
	LanguageFilipino:           {},
	LanguageUkrainian:          {},
	LanguageMalay:              {},
	LanguageBengali:            {},
	LanguageTelugu:             {},
	LanguageTamil:              {},
	LanguageUrdu:               {},
	LanguagePersian:            {},
	LanguageSwahili:            {},
	LanguageHausa:              {},
	LanguageZulu:               {},
	LanguageHebrew:             {},
	LanguageGreek:              {},
	LanguageGeorgian:           {},
	LanguageKazakh:             {},
	LanguageFinnish:            {},
	LanguageDanish:             {},
	LanguageCzech:              {},
	LanguageHungarian:          {},
	LanguageRomanian:           {},
	LanguageBulgarian:          {},
	LanguageCroatian:           {},
	LanguageSlovak:             {},
	LanguageSystem:             {},
}
