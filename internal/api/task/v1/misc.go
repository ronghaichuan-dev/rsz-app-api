package v1

import "github.com/gogf/gf/v2/frame/g"

// NotificationListReq 是通知列表请求。
type NotificationListReq struct {
	g.Meta `path:"/notifications" method:"get" tags:"任务积分通知" summary:"查询通知列表"`
	Limit  int `json:"limit" v:"min:0|max:200" dc:"每页条数"`
}

// NotificationListOutput 是通知列表业务输出。
type NotificationListOutput struct {
	List []NotificationItem `json:"list" dc:"通知列表"`
}

// NotificationItem 是通知项。
type NotificationItem struct {
	Id          uint64 `json:"id" dc:"通知编号"`
	Title       string `json:"title" dc:"通知标题"`
	Content     string `json:"content" dc:"通知内容"`
	NotifyType  string `json:"notifyType" dc:"通知类型"`
	CircleId    uint64 `json:"circleId" dc:"关联圈子编号"`
	ReferenceId string `json:"referenceId" dc:"关联业务编号，用于点击跳转"`
	ReadStatus  int    `json:"readStatus" dc:"是否已读"`
	CreatedAt   int64  `json:"createdAt" dc:"创建时间Unix秒时间戳"`
}

// NotificationReadReq 是标记通知已读请求。
type NotificationReadReq struct {
	g.Meta `path:"/notifications/{id}/read" method:"post" tags:"任务积分通知" summary:"标记通知已读"`
	Id     uint64 `json:"id" v:"required|min:1" dc:"通知编号"`
}

// NotificationReadOutput 是标记已读业务输出。
type NotificationReadOutput struct {
	Id uint64 `json:"id" dc:"通知编号"`
}

// UserSettingOutput 是用户设置业务输出。
type UserSettingOutput struct {
	Theme         string `json:"theme" dc:"主题：light=浅色、dark=深色、system=跟随系统"`
	Language      string `json:"language" dc:"语言：zh-CN=简体中文、zh-TW=繁體中文、en=English、ja=日本語、ko=한국어、fr=Français、de=Deutsch、es=Español、pt=Português、it=Italiano、ru=Русский、ar=العربية、hi=हिन्दी、vi=Tiếng Việt、tr=Türkçe、id=Bahasa Indonesia、th=ไทย、nl=Nederlands、sv=Svenska、pl=Polski、nb=Norsk Bokmål、fil=Filipino、uk=Українська、ms=Bahasa Melayu、bn=বাংলা、te=తెలుగు、ta=தமிழ்、ur=اردو、fa=فارسی、sw=Kiswahili、ha=Hausa、zu=isiZulu、he=עברית、el=Ελληνικά、ka=ქართული、kk=Қазақша、fi=Suomi、da=Dansk、cs=Čeština、hu=Magyar、ro=Română、bg=Български、hr=Hrvatski、sk=Slovenčina、system=跟随系统"`
	WeekStart     string `json:"weekStart" dc:"每周起始日：monday=周一、sunday=周日"`
	NotifyEnabled bool   `json:"notifyEnabled" dc:"通知开关"`
}

// UserSettingUpdateReq 是更新用户设置请求。
type UserSettingUpdateReq struct {
	g.Meta        `path:"/settings" method:"put" tags:"任务积分设置" summary:"更新用户设置"`
	Theme         string `json:"theme" v:"in:,light,dark,system" dc:"主题：light=浅色、dark=深色、system=跟随系统；不传不修改"`
	Language      string `json:"language" v:"in:,zh-CN,zh-TW,en,ja,ko,fr,de,es,pt,it,ru,ar,hi,vi,tr,id,th,nl,sv,pl,nb,fil,uk,ms,bn,te,ta,ur,fa,sw,ha,zu,he,el,ka,kk,fi,da,cs,hu,ro,bg,hr,sk,system" dc:"语言：zh-CN=简体中文、zh-TW=繁體中文、en=English、ja=日本語、ko=한국어、fr=Français、de=Deutsch、es=Español、pt=Português、it=Italiano、ru=Русский、ar=العربية、hi=हिन्दी、vi=Tiếng Việt、tr=Türkçe、id=Bahasa Indonesia、th=ไทย、nl=Nederlands、sv=Svenska、pl=Polski、nb=Norsk Bokmål、fil=Filipino、uk=Українська、ms=Bahasa Melayu、bn=বাংলা、te=తెలుగు、ta=தமிழ்、ur=اردو、fa=فارسی、sw=Kiswahili、ha=Hausa、zu=isiZulu、he=עברית、el=Ελληνικά、ka=ქართული、kk=Қазақша、fi=Suomi、da=Dansk、cs=Čeština、hu=Magyar、ro=Română、bg=Български、hr=Hrvatski、sk=Slovenčina、system=跟随系统；不传不修改"`
	WeekStart     string `json:"weekStart" v:"in:,monday,sunday" dc:"每周起始日：monday=周一、sunday=周日；不传不修改"`
	NotifyEnabled *bool  `json:"notifyEnabled" dc:"通知开关"`
}

// UserSettingUpdateOutput 是更新设置业务输出。
type UserSettingUpdateOutput struct {
	Theme string `json:"theme" dc:"主题：light=浅色、dark=深色、system=跟随系统"`
}
