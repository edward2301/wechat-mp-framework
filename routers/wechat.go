package routers

import (
	"wechat-beego-framework/api/ai"
	"wechat-beego-framework/api/autoreply"
	"wechat-beego-framework/api/card"
	"wechat-beego-framework/api/comment"
	"wechat-beego-framework/api/conversation"
	"wechat-beego-framework/api/customservice"
	"wechat-beego-framework/api/draft"
	"wechat-beego-framework/api/image"
	"wechat-beego-framework/api/invoice"
	"wechat-beego-framework/api/jssdk"
	"wechat-beego-framework/api/keyword"
	"wechat-beego-framework/api/location"
	"wechat-beego-framework/api/marketcode"
	"wechat-beego-framework/api/mass"
	"wechat-beego-framework/api/media"
	"wechat-beego-framework/api/medical"
	"wechat-beego-framework/api/menu"
	"wechat-beego-framework/api/nontax"
	"wechat-beego-framework/api/oauth"
	"wechat-beego-framework/api/ocr"
	apiPay "wechat-beego-framework/api/pay"
	"wechat-beego-framework/api/productcard"
	"wechat-beego-framework/api/publish"
	"wechat-beego-framework/api/qrcode"
	"wechat-beego-framework/api/qrcodejump"
	"wechat-beego-framework/api/settings"
	"wechat-beego-framework/api/shortlink"
	"wechat-beego-framework/api/statistics"
	"wechat-beego-framework/api/store"
	"wechat-beego-framework/api/subscribe"
	"wechat-beego-framework/api/template"
	"wechat-beego-framework/api/user"
	"wechat-beego-framework/api/wechat"

	"github.com/beego/beego/v2/server/web"
)

// initWechatRoutes 初始化微信相关路由
func initWechatRoutes() {
	// ============================================================
	// 微信消息接收（3 接口）
	// ============================================================
	wechatHandler := wechat.NewHandler()
	web.Router("/wechat", wechatHandler, "get:GetValidate;post:PostMessage")
	web.Router("/wechat/config", wechatHandler, "get:GetWechatConfig")
	web.Router("/wechat/health", wechatHandler, "get:HealthCheck")

	// ============================================================
	// 基础接口 / OpenAPI管理（10 接口）
	// 对应 apis.txt：基础接口(1-5) + openApi管理(6-10)
	// ============================================================
	settingsHandler := settings.NewHandler()
	web.Router("/wechat/settings/token", settingsHandler, "get:GetToken")
	web.Router("/wechat/settings/token/stable", settingsHandler, "get:GetStableToken")
	web.Router("/wechat/settings/callback/check", settingsHandler, "post:CheckCallback")
	web.Router("/wechat/settings/api/ip", settingsHandler, "get:GetAPIDomainIP")
	web.Router("/wechat/settings/callback/ip", settingsHandler, "get:GetCallbackIP")
	web.Router("/wechat/settings/quota/clear", settingsHandler, "post:ClearQuota")
	web.Router("/wechat/settings/quota/get", settingsHandler, "post:GetQuota")
	web.Router("/wechat/settings/rid", settingsHandler, "post:GetRidInfo")
	web.Router("/wechat/settings/quota/clear/v2", settingsHandler, "post:ClearQuotaV2")
	web.Router("/wechat/settings/quota/clear/api", settingsHandler, "post:ClearQuotaByAPI")

	// ============================================================
	// 微信菜单管理 + 个性化菜单（13 接口）
	// 对应 apis.txt：自定义菜单(11-17)
	// ============================================================
	menuHandler := menu.NewHandler()
	web.Router("/wechat/menu/tree", menuHandler, "get:GetMenuTree")
	web.Router("/wechat/menu", menuHandler, "get:GetMenuList;post:CreateMenu")
	web.Router("/wechat/menu/publish", menuHandler, "post:PublishMenu")
	web.Router("/wechat/menu/batch", menuHandler, "post:BatchCreateMenu")
	web.Router("/wechat/menu/wechat", menuHandler, "get:GetWechatMenu")
	web.Router("/wechat/menu/types", menuHandler, "get:GetMenuTypes")
	web.Router("/wechat/menu/all", menuHandler, "delete:DeleteAllMenus")
	// 个性化菜单
	web.Router("/wechat/menu/personalized", menuHandler, "post:CreatePersonalizedMenu")
	web.Router("/wechat/menu/personalized/match", menuHandler, "post:TryMatchPersonalizedMenu")
	web.Router("/wechat/menu/personalized/:id", menuHandler, "delete:DeletePersonalizedMenu")
	// 注意：带参数路径必须在固定路径之后注册，否则固定路径会被 :id 优先匹配
	web.Router("/wechat/menu/:id", menuHandler, "get:GetMenu;put:UpdateMenu;delete:DeleteMenu")
	web.Router("/wechat/menu/:id/type", menuHandler, "put:UpdateMenuType")

	// ============================================================
	// 群发消息管理（8 接口）
	// 对应 apis.txt：群发消息(18-26)
	// ============================================================
	massHandler := mass.NewHandler()
	web.Router("/wechat/mass", massHandler, "get:GetMassSendList;post:CreateMassSend;delete:DeleteMassSend")
	web.Router("/wechat/mass/preview", massHandler, "post:PreviewMassSend")
	web.Router("/wechat/mass/speed", massHandler, "get:GetMassSendSpeed;post:SetMassSendSpeed")
	web.Router("/wechat/mass/speed/options", massHandler, "get:GetSpeedOptions")
	web.Router("/wechat/mass/statistics", massHandler, "get:GetMassSendStatistics")
	web.Router("/wechat/mass/types", massHandler, "get:GetMassSendTypes")
	web.Router("/wechat/mass/statuses", massHandler, "get:GetMassSendStatuses")
	// 注意：带参数路径必须在固定路径之后注册
	web.Router("/wechat/mass/:id", massHandler, "get:GetMassSendByID")

	// ============================================================
	// 模板消息（15 接口）
	// 对应 apis.txt：模板消息(27-33)
	// ============================================================
	templateHandler := template.NewHandler()
	web.Router("/wechat/templates", templateHandler, "get:GetTemplateList")
	web.Router("/wechat/templates/local", templateHandler, "get:GetLocalTemplateList")
	web.Router("/wechat/templates/available", templateHandler, "get:GetAvailableTemplates")
	web.Router("/wechat/templates", templateHandler, "post:AddTemplate")
	web.Router("/wechat/templates/sync", templateHandler, "post:SyncTemplates")
	// 注意：带参数路径必须在固定路径之后注册
	web.Router("/wechat/templates/:id", templateHandler, "delete:DeleteTemplate")
	web.Router("/wechat/templates/:id/fields", templateHandler, "get:GetTemplateFields")
	web.Router("/wechat/template/send", templateHandler, "post:SendTemplateMessage")
	web.Router("/wechat/template/send/notice", templateHandler, "post:SendNoticeTemplate")
	web.Router("/wechat/template/send/order", templateHandler, "post:SendOrderTemplate")
	web.Router("/wechat/template/send/payment", templateHandler, "post:SendPaymentTemplate")
	web.Router("/wechat/template/send/shipping", templateHandler, "post:SendShippingTemplate")
	web.Router("/wechat/template/send/batch", templateHandler, "post:SendTemplateBatch")
	web.Router("/wechat/template/send/batch/:batch_id/progress", templateHandler, "get:GetSendTemplateBatchProgress")
	web.Router("/wechat/template/messages", templateHandler, "get:GetTemplateMessageList")
	web.Router("/wechat/template/blocked", templateHandler, "post:QueryBlockedTemplateMsg")
	web.Router("/wechat/template/industry", templateHandler, "get:GetIndustry;post:SetIndustry")

	// ============================================================
	// 订阅通知 + 一次性订阅消息（8 接口）
	// 对应 apis.txt：订阅通知(34-40) + 一次性订阅消息(41)
	// ============================================================
	subscribeHandler := subscribe.NewHandler()
	web.Router("/wechat/subscribe/template/delete", subscribeHandler, "post:DeleteTemplate")
	web.Router("/wechat/subscribe/category", subscribeHandler, "get:GetCategory")
	web.Router("/wechat/subscribe/template/keywords", subscribeHandler, "post:GetPubTemplateKeywords")
	web.Router("/wechat/subscribe/template/titles", subscribeHandler, "post:GetPubTemplateTitles")
	web.Router("/wechat/subscribe/template/list", subscribeHandler, "get:GetTemplate")
	web.Router("/wechat/subscribe/template/add", subscribeHandler, "post:AddTemplate")
	web.Router("/wechat/subscribe/bizsend", subscribeHandler, "post:BizSend")
	web.Router("/wechat/subscribe/once", subscribeHandler, "post:SubscribeSend")

	// ============================================================
	// 自动回复（1 接口）
	// 对应 apis.txt：自动回复(42)
	// ============================================================
	autoreplyHandler := autoreply.NewHandler()
	web.Router("/wechat/autoreply", autoreplyHandler, "get:GetAutoReplyInfo")

	// ============================================================
	// 客服管理 — 账号 + 会话 + 消息（15 接口）
	// 对应 apis.txt：客服管理(43-49) + 会话控制(50-54) + 客服消息(55-57)
	// ============================================================
	csHandler := customservice.NewHandler()
	// 客服账号管理
	web.Router("/wechat/customservice/kfaccount/add", csHandler, "post:AddKfAccount")
	web.Router("/wechat/customservice/kfaccount/update", csHandler, "post:UpdateKfAccount")
	web.Router("/wechat/customservice/kfaccount/del", csHandler, "post:DeleteKfAccount")
	web.Router("/wechat/customservice/kfaccount/list", csHandler, "get:GetKfList")
	web.Router("/wechat/customservice/kfaccount/online", csHandler, "get:GetOnlineKfList")
	web.Router("/wechat/customservice/kfaccount/invite", csHandler, "post:InviteWorker")
	web.Router("/wechat/customservice/kfaccount/uploadheadimg", csHandler, "post:UploadHeadimg")
	// 会话控制
	web.Router("/wechat/customservice/kfsession/create", csHandler, "post:CreateSession")
	web.Router("/wechat/customservice/kfsession/close", csHandler, "post:CloseSession")
	web.Router("/wechat/customservice/kfsession/get", csHandler, "post:GetSession")
	web.Router("/wechat/customservice/kfsession/sessionlist", csHandler, "post:GetSessionList")
	web.Router("/wechat/customservice/kfsession/waitcase", csHandler, "post:GetWaitCase")
	// 客服消息
	web.Router("/wechat/customservice/message/send", csHandler, "post:SendMessage")
	web.Router("/wechat/customservice/message/typing", csHandler, "post:SetTyping")
	web.Router("/wechat/customservice/msgrecord/list", csHandler, "post:GetMsgList")

	// ============================================================
	// 微信素材管理 — 永久素材 + 临时素材（15 接口）
	// 对应 apis.txt：永久素材(58-63) + 临时素材(64-66)
	// ============================================================
	mediaHandler := media.NewHandler()
	web.Router("/wechat/media", mediaHandler, "get:GetMaterialList")
	web.Router("/wechat/media/upload", mediaHandler, "post:UploadMaterial")
	web.Router("/wechat/media/news", mediaHandler, "post:UploadNews")
	web.Router("/wechat/media/download/:mediaId", mediaHandler, "get:DownloadMaterial")
	web.Router("/wechat/media/count", mediaHandler, "get:GetMaterialCount")
	web.Router("/wechat/media/types", mediaHandler, "get:GetMaterialTypes")
	web.Router("/wechat/media/sync", mediaHandler, "get:SyncMaterialsFromWechat;post:SyncMaterialsFromWechat")
	web.Router("/wechat/media/preview", mediaHandler, "get:PreviewMaterial")
	web.Router("/wechat/media/batch-delete", mediaHandler, "post:BatchDeleteMaterials")
	web.Router("/wechat/media/search", mediaHandler, "get:SearchMaterials")
	web.Router("/wechat/media/image-url", mediaHandler, "get:GetImageURL")
	// local 固定路径必须在带参数的 :id 之前注册
	web.Router("/wechat/media/local/:id", mediaHandler, "delete:DeleteMaterialByLocalID")
	web.Router("/wechat/media/batch-delete-local", mediaHandler, "post:BatchDeleteMaterialsByLocalIDs")
	// 注意：带参数路径必须在固定路径之后注册，否则固定路径会被 :id 优先匹配
	web.Router("/wechat/media/:id", mediaHandler, "get:GetMaterial")
	web.Router("/wechat/media/:id/delete", mediaHandler, "delete:DeleteMaterial")

	// ============================================================
	// 草稿管理（4 接口）
	// 对应 apis.txt：草稿管理(67-73)
	// ============================================================
	draftHandler := draft.NewHandler()
	web.Router("/wechat/draft", draftHandler, "post:AddDraft;get:BatchGet")
	web.Router("/wechat/draft/count", draftHandler, "get:GetCount")
	web.Router("/wechat/draft/switch", draftHandler, "get:GetSwitch;put:UpdateSwitch")
	web.Router("/wechat/draft/:id", draftHandler, "get:GetDraft;put:UpdateDraft;delete:DeleteDraft")

	// ============================================================
	// 商品卡片（1 接口）
	// 对应 apis.txt：商品卡片(74)
	// ============================================================
	productcardHandler := productcard.NewHandler()
	web.Router("/wechat/productcard", productcardHandler, "post:GetCardInfo")

	// ============================================================
	// 留言管理（8 接口）
	// 对应 apis.txt：留言管理(75-82)
	// ============================================================
	commentHandler := comment.NewHandler()
	web.Router("/wechat/comment/open", commentHandler, "post:Open")
	web.Router("/wechat/comment/close", commentHandler, "post:Close")
	web.Router("/wechat/comment/list", commentHandler, "get:List")
	web.Router("/wechat/comment/markelect", commentHandler, "post:MarkElect")
	web.Router("/wechat/comment/unmarkelect", commentHandler, "post:UnmarkElect")
	web.Router("/wechat/comment/delete", commentHandler, "post:Delete")
	web.Router("/wechat/comment/reply/add", commentHandler, "post:ReplyAdd")
	web.Router("/wechat/comment/reply/delete", commentHandler, "post:ReplyDelete")

	// ============================================================
	// 发布能力（4 接口）
	// 对应 apis.txt：发布能力(83-87)
	// ============================================================
	publishHandler := publish.NewHandler()
	web.Router("/wechat/publish/submit", publishHandler, "post:Submit")
	web.Router("/wechat/publish/batchget", publishHandler, "post:BatchGet")
	web.Router("/wechat/publish/:id", publishHandler, "get:Get;delete:Delete")
	web.Router("/wechat/publish/article/:article_id", publishHandler, "post:GetArticle")

	// ============================================================
	// 标签管理（8 接口）
	// 对应 apis.txt：标签管理(88-95)
	// ============================================================
	userHandler := user.NewHandler()
	web.Router("/wechat/tags", userHandler, "get:GetTags;post:CreateTag")
	web.Router("/wechat/tags/local", userHandler, "get:GetLocalTags")
	web.Router("/wechat/tags/sync", userHandler, "post:SyncTags")
	web.Router("/wechat/tags/reconcile", userHandler, "post:ReconcileTags")
	web.Router("/wechat/tags/:id", userHandler, "put:UpdateTag;delete:DeleteTag")
	web.Router("/wechat/tags/:id/users", userHandler, "get:GetTagUsers")
	web.Router("/wechat/tags/:id/users/count", userHandler, "get:GetTagUserCount")
	web.Router("/wechat/tags/batch", userHandler, "post:BatchTagUsers;delete:BatchUntagUsers")

	// ============================================================
	// 用户管理（14 接口）
	// 对应 apis.txt：用户信息(96-102)
	// ============================================================
	web.Router("/wechat/users", userHandler, "get:GetUserList")
	web.Router("/wechat/users/local", userHandler, "get:GetLocalUserList")
	web.Router("/wechat/users/local/:openid", userHandler, "get:GetLocalUser")
	web.Router("/wechat/users/:openid", userHandler, "get:GetUserInfo")
	web.Router("/wechat/users/:openid/sync", userHandler, "post:SyncUserInfo")
	web.Router("/wechat/users/:openid/remark", userHandler, "put:UpdateRemark")
	web.Router("/wechat/users/:openid/tags", userHandler, "get:GetUserTags")
	web.Router("/wechat/users/batch", userHandler, "post:BatchGetUserInfo")
	web.Router("/wechat/users/sync", userHandler, "post:SyncAllUsers")
	web.Router("/wechat/users/sync/incremental", userHandler, "post:SyncIncrementalUsers")
	web.Router("/wechat/users/blacklist", userHandler, "get:GetUserBlacklist")
	web.Router("/wechat/users/blacklist/local", userHandler, "get:GetBlacklistUsers")
	web.Router("/wechat/users/blacklist/sync", userHandler, "post:SyncBlacklist")
	web.Router("/wechat/users/blacklist/batch", userHandler, "post:BatchBlacklist")
	web.Router("/wechat/users/blacklist/batch", userHandler, "delete:BatchUnblacklist")

	// ============================================================
	// 扩展：转换 OpenID（1 接口）
	// 对应 apis.txt：转换openid(103)
	// ============================================================
	web.Router("/wechat/openid/convert", wechatHandler, "post:ConvertOpenID")

	// ============================================================
	// 扫二维码打开小程序（2 接口）
	// 对应 apis.txt：扫二维码打开小程序(104-107)
	// ============================================================
	qrcodejumpHandler := qrcodejump.NewHandler()
	web.Router("/wechat/qrcodejump", qrcodejumpHandler, "get:Get;post:Add;delete:Delete")
	web.Router("/wechat/qrcodejump/publish", qrcodejumpHandler, "post:Publish")

	// ============================================================
	// 带参数二维码管理（10 接口）
	// 对应 apis.txt：带参二维码(108)
	// ============================================================
	qrcodeHandler := qrcode.NewHandler()
	web.Router("/wechat/qrcode/temp", qrcodeHandler, "post:CreateTempQRCode")
	web.Router("/wechat/qrcode/perm", qrcodeHandler, "post:CreatePermQRCode")
	web.Router("/wechat/qrcode/perm/str", qrcodeHandler, "post:CreatePermStrQRCode")
	// GET:列表（仅 GET，创建走专用端点 /temp /perm /perm/str）
	web.Router("/wechat/qrcode", qrcodeHandler, "get:GetQRCodeList")
	// 注意：带参数路径必须在 :id 通配路由之前注册，否则会被 :id 优先匹配
	web.Router("/wechat/qrcode/ticket/:ticket", qrcodeHandler, "get:GetQRCodeByTicket")
	web.Router("/wechat/qrcode/stats", qrcodeHandler, "get:GetQRCodeStats")
	web.Router("/wechat/qrcode/cleanup", qrcodeHandler, "delete:CleanupExpiredQRCodes")
	// 注意：带参数路径必须在 :id 通配路由之前注册，否则会被 :id 优先匹配
	web.Router("/wechat/qrcode/:id/scan-logs", qrcodeHandler, "get:GetQRCodeScanLogs")
	web.Router("/wechat/qrcode/:id/use", qrcodeHandler, "post:MarkQRCodeUsed")
	web.Router("/wechat/qrcode/:id", qrcodeHandler, "get:GetQRCode;delete:DeleteQRCode")

	// ============================================================
	// 长信息与短链（2 接口）
	// 对应 apis.txt：长信息与短链(109-110)
	// ============================================================
	shortlinkHandler := shortlink.NewHandler()
	web.Router("/wechat/shortlink/shorten", shortlinkHandler, "post:Shorten")
	web.Router("/wechat/shortlink/fetch", shortlinkHandler, "post:Fetch")

	// ============================================================
	// 数据统计 — DataCube（21 接口）
	// 对应 apis.txt：用户数据(111-112) + 图文数据(113-122) + 消息数据(123-129) + 接口数据(130-131)
	// ============================================================
	statsHandler := statistics.NewHandler()
	// 用户数据
	web.Router("/wechat/statistics/users/summary", statsHandler, "post:GetUserSummary")
	web.Router("/wechat/statistics/users/cumulate", statsHandler, "post:GetUserCumulate")
	// 图文数据
	web.Router("/wechat/statistics/articles/summary", statsHandler, "post:GetArticleSummary")
	web.Router("/wechat/statistics/articles/total", statsHandler, "post:GetArticleTotal")
	web.Router("/wechat/statistics/articles/read", statsHandler, "post:GetArticleRead")
	web.Router("/wechat/statistics/articles/share", statsHandler, "post:GetArticleShare")
	web.Router("/wechat/statistics/articles/readhour", statsHandler, "post:GetUserReadHour")
	web.Router("/wechat/statistics/articles/sharehour", statsHandler, "post:GetUserShareHour")
	web.Router("/wechat/statistics/articles/userread", statsHandler, "post:GetUserRead")
	web.Router("/wechat/statistics/articles/usershare", statsHandler, "post:GetUserShare")
	web.Router("/wechat/statistics/articles/bizsummary", statsHandler, "post:GetBizSummary")
	web.Router("/wechat/statistics/articles/totaldetail", statsHandler, "post:GetArticleTotalDetail")
	// 消息数据
	web.Router("/wechat/statistics/messages/upstream", statsHandler, "post:GetUpstreamMsg")
	web.Router("/wechat/statistics/messages/upstreammonth", statsHandler, "post:GetUpstreamMsgMonth")
	web.Router("/wechat/statistics/messages/upstreamweek", statsHandler, "post:GetUpstreamMsgWeek")
	web.Router("/wechat/statistics/messages/upstreamhour", statsHandler, "post:GetUpstreamMsgHour")
	web.Router("/wechat/statistics/messages/upstreamdist", statsHandler, "post:GetUpstreamMsgDist")
	web.Router("/wechat/statistics/messages/upstreamdistweek", statsHandler, "post:GetUpstreamMsgDistWeek")
	web.Router("/wechat/statistics/messages/upstreamdistmonth", statsHandler, "post:GetUpstreamMsgDistMonth")
	// 接口数据
	web.Router("/wechat/statistics/interfaces/summary", statsHandler, "post:GetInterfaceSummary")
	web.Router("/wechat/statistics/interfaces/summaryhour", statsHandler, "post:GetInterfaceSummaryHour")

	// ============================================================
	// 网页授权管理（10 接口）
	// 对应 apis.txt：网页授权(132-135)
	// ============================================================
	oauthHandler := oauth.NewHandler()
	web.Router("/wechat/oauth/url", oauthHandler, "get:GenerateAuthURL")
	web.Router("/wechat/oauth/token", oauthHandler, "get:GetAccessToken")
	web.Router("/wechat/oauth/refresh", oauthHandler, "get:RefreshToken")
	web.Router("/wechat/oauth/userinfo", oauthHandler, "get:GetUserInfo")
	web.Router("/wechat/oauth/check", oauthHandler, "get:CheckToken")
	web.Router("/wechat/oauth/flow", oauthHandler, "post:FullFlow")
	web.Router("/wechat/oauth/state/:state", oauthHandler, "get:GetOAuthState")
	web.Router("/wechat/oauth/states", oauthHandler, "get:ListOAuthStates")
	web.Router("/wechat/oauth/cleanup", oauthHandler, "delete:CleanupExpiredStates")
	web.Router("/wechat/oauth/pc/url", oauthHandler, "get:GeneratePCLoginURL")

	// ============================================================
	// JS-SDK（1 接口）
	// 对应 apis.txt：JS-SDK(136)
	// ============================================================
	jssdkHandler := jssdk.NewHandler()
	web.Router("/wechat/jssdk/config", jssdkHandler, "post:GetJSSDKConfig")

	// ============================================================
	// AI开放接口（3 接口）
	// 对应 apis.txt：AI开放接口(137-139)
	// ============================================================
	aiHandler := ai.NewHandler()
	web.Router("/wechat/ai/translate", aiHandler, "post:Translate")
	web.Router("/wechat/ai/voice/reco", aiHandler, "post:AddVoiceToReco")
	web.Router("/wechat/ai/voice/result", aiHandler, "post:QueryRecoResult")

	// ============================================================
	// OCR识别（7 接口）
	// 对应 apis.txt：OCR识别(140-146)
	// ============================================================
	ocrHandler := ocr.NewHandler()
	web.Router("/wechat/ocr/menu", ocrHandler, "post:Menu")
	web.Router("/wechat/ocr/common", ocrHandler, "post:Common")
	web.Router("/wechat/ocr/driving", ocrHandler, "post:Driving")
	web.Router("/wechat/ocr/bankcard", ocrHandler, "post:Bankcard")
	web.Router("/wechat/ocr/bizlicense", ocrHandler, "post:BizLicense")
	web.Router("/wechat/ocr/drivinglicense", ocrHandler, "post:DrivingLicense")
	web.Router("/wechat/ocr/idcard", ocrHandler, "post:IDCard")

	// ============================================================
	// 图像处理（2 接口）
	// 对应 apis.txt：图像处理(147-148)
	// ============================================================
	imageHandler := image.NewHandler()
	web.Router("/wechat/image/aicrop", imageHandler, "post:AICrop")
	web.Router("/wechat/image/qrcode", imageHandler, "post:QRCode")

	// ============================================================
	// 门店小程序（9 接口）
	// 对应 apis.txt：门店小程序(149-160)
	// ============================================================
	storeHandler := store.NewHandler()
	web.Router("/wechat/store/merchant/category", storeHandler, "get:GetMerchantCategory")
	web.Router("/wechat/store/merchant/apply", storeHandler, "post:ApplyMerchant")
	web.Router("/wechat/store/merchant/audit", storeHandler, "get:GetMerchantAuditInfo")
	web.Router("/wechat/store/merchant/modify", storeHandler, "post:ModifyMerchant")
	web.Router("/wechat/store/district", storeHandler, "get:GetDistrict")
	web.Router("/wechat/store/poi/search", storeHandler, "post:SearchMapPOI")
	web.Router("/wechat/store/poi/create", storeHandler, "post:CreateMapPOI")
	web.Router("/wechat/store", storeHandler, "get:GetStoreList;post:AddStore")
	web.Router("/wechat/store/:id", storeHandler, "get:GetStoreInfo;put:UpdateStore;delete:DelStore")

	// ============================================================
	// 发票管理 — 商户开票 + 开票平台 + 发票报销 + 极速开发票（13 接口）
	// 对应 apis.txt：商户开票(161-165) + 开票平台(166-171) + 发票报销(172-175) + 极速开发票(176-178)
	// ============================================================
	invoiceHandler := invoice.NewHandler()
	// 商户开票
	web.Router("/wechat/invoice/bizattr", invoiceHandler, "post:SetBizAttr")
	web.Router("/wechat/invoice/authdata", invoiceHandler, "post:GetAuthData")
	web.Router("/wechat/invoice/authurl", invoiceHandler, "post:GetAuthUrl")
	web.Router("/wechat/invoice/reject", invoiceHandler, "post:RejectInsert")
	// 开票平台
	web.Router("/wechat/invoice/seturl", invoiceHandler, "post:SetUrl")
	web.Router("/wechat/invoice/platform/pdf", invoiceHandler, "get:GetPDF;post:SetPDF")
	web.Router("/wechat/invoice/platform/status", invoiceHandler, "post:UpdateStatus")
	web.Router("/wechat/invoice/platform/card", invoiceHandler, "post:CreateCard")
	web.Router("/wechat/invoice/insert", invoiceHandler, "post:InsertCard")
	// 发票报销
	web.Router("/wechat/invoice/reimburse/info", invoiceHandler, "post:GetInvoiceInfo")
	web.Router("/wechat/invoice/reimburse/status", invoiceHandler, "post:UpdateInvoiceStatus")
	web.Router("/wechat/invoice/reimburse/status/batch", invoiceHandler, "post:UpdateStatusBatch")
	web.Router("/wechat/invoice/reimburse/info/batch", invoiceHandler, "post:GetInvoiceBatch")
	// 极速开发票
	web.Router("/wechat/invoice/biz/usertitle", invoiceHandler, "post:GetUserTitleUrl")
	web.Router("/wechat/invoice/biz/selecttitle", invoiceHandler, "post:GetSelectTitleUrl")
	web.Router("/wechat/invoice/scantitle", invoiceHandler, "post:ScanTitle")

	// ============================================================
	// 非税票据与缴费（18 接口）
	// 对应 apis.txt：非税票据(183-192) + 微信非税缴费(193-202)
	// ============================================================
	nontaxHandler := nontax.NewHandler()
	// 非税票据
	web.Router("/wechat/nontax/bill/authurl", nontaxHandler, "post:GetBillAuthUrl")
	web.Router("/wechat/nontax/bill/card", nontaxHandler, "post:CreateBillCard")
	web.Router("/wechat/nontax/bill/insert", nontaxHandler, "post:InsertBill")
	web.Router("/wechat/nontax/authdata", nontaxHandler, "post:GetAuthData")
	web.Router("/wechat/nontax/reject", nontaxHandler, "post:RejectInsert")
	web.Router("/wechat/nontax/seturl", nontaxHandler, "post:SetUrl")
	web.Router("/wechat/nontax/platform/pdf", nontaxHandler, "get:GetPDF;post:SetPDF")
	web.Router("/wechat/nontax/platform/status", nontaxHandler, "post:UpdateStatus")
	// 非税缴费
	web.Router("/wechat/nontax/queryfee", nontaxHandler, "post:QueryFee")
	web.Router("/wechat/nontax/unifiedorder", nontaxHandler, "post:UnifiedOrder")
	web.Router("/wechat/nontax/downloadbill", nontaxHandler, "post:DownloadBill")
	web.Router("/wechat/nontax/notifyinconsistent", nontaxHandler, "post:NotifyInconsistent")
	web.Router("/wechat/nontax/mocknotification", nontaxHandler, "post:MockNotification")
	web.Router("/wechat/nontax/mockqueryfee", nontaxHandler, "post:MockQueryFee")
	web.Router("/wechat/nontax/micropay", nontaxHandler, "post:MicroPay")
	web.Router("/wechat/nontax/order/list", nontaxHandler, "post:GetOrderList")
	web.Router("/wechat/nontax/refund", nontaxHandler, "post:Refund")
	web.Router("/wechat/nontax/order", nontaxHandler, "post:GetOrder")

	// ============================================================
	// 一物一码（6 接口）
	// 对应 apis.txt：微信"一物一码"(203-208)
	// ============================================================
	marketcodeHandler := marketcode.NewHandler()
	web.Router("/wechat/marketcode/apply", marketcodeHandler, "post:ApplyCode")
	web.Router("/wechat/marketcode/apply/query", marketcodeHandler, "post:ApplyCodeQuery")
	web.Router("/wechat/marketcode/apply/download", marketcodeHandler, "post:ApplyCodeDownload")
	web.Router("/wechat/marketcode/active", marketcodeHandler, "post:CodeActive")
	web.Router("/wechat/marketcode/active/query", marketcodeHandler, "post:CodeActiveQuery")
	web.Router("/wechat/marketcode/tickettocode", marketcodeHandler, "post:TicketToCode")

	// ============================================================
	// 就医助手（1 接口）
	// 对应 apis.txt：微信就医助手(209)
	// ============================================================
	medicalHandler := medical.NewHandler()
	web.Router("/wechat/medical/send", medicalHandler, "post:SendChannelMsg")

	// ============================================================
	// --- 以下模块不在 apis.txt 中，为框架扩展功能 ---
	// ============================================================

	// ============================================================
	// 关键词回复管理（8 接口）
	// 管理后台关键词配置，非微信 API 端点
	// ============================================================
	keywordHandler := keyword.NewHandler()
	web.Router("/wechat/keywords", keywordHandler, "get:GetKeywordList;post:CreateKeyword")
	web.Router("/wechat/keywords/search", keywordHandler, "get:SearchKeyword")
	web.Router("/wechat/keywords/:id", keywordHandler, "get:GetKeyword;put:UpdateKeyword;delete:DeleteKeyword")
	web.Router("/wechat/keywords/:id/toggle", keywordHandler, "post:ToggleKeywordStatus")
	web.Router("/wechat/keywords/batch", keywordHandler, "post:BatchCreateKeywords")
	web.Router("/wechat/keywords/test", keywordHandler, "post:TestKeyword")
	web.Router("/wechat/keywords/types", keywordHandler, "get:GetKeywordTypes")
	web.Router("/wechat/keywords/init", keywordHandler, "post:InitDefaultKeywords")

	// ============================================================
	// 微信服务器管理（6 接口）
	// ============================================================
	web.Router("/wechat/server/ip", wechatHandler, "get:GetCallbackIP")
	web.Router("/wechat/server/ip/local", wechatHandler, "get:GetLocalCallbackIP")
	web.Router("/wechat/server/ip/local/api", wechatHandler, "get:GetLocalAPIIP")
	web.Router("/wechat/server/ip/local/all", wechatHandler, "get:GetAllLocalIP")
	web.Router("/wechat/server/ip/refresh", wechatHandler, "post:RefreshCallbackIP")
	web.Router("/wechat/server/ip/cleanup", wechatHandler, "delete:CleanupOldIPs")

	// ============================================================
	// 地理位置管理（5 接口）
	// ============================================================
	locationHandler := location.NewHandler()
	web.Router("/wechat/location/history", locationHandler, "get:GetLocationHistory")
	web.Router("/wechat/location/nearby", locationHandler, "get:NearbySearch")
	web.Router("/wechat/location/stats", locationHandler, "get:GetLocationStats")
	web.Router("/wechat/location/cleanup", locationHandler, "delete:CleanupLocation")
	web.Router("/wechat/location/:openid", locationHandler, "get:GetLatestLocation")

	// ============================================================
	// 对话会话管理（9 接口）
	// ============================================================
	conversationHandler := conversation.NewHandler()
	web.Router("/wechat/conversation/sessions", conversationHandler, "post:CreateSession")
	web.Router("/wechat/conversation/sessions/active", conversationHandler, "get:GetActiveSessions")
	web.Router("/wechat/conversation/sessions/stats", conversationHandler, "get:GetSessionStats")
	web.Router("/wechat/conversation/sessions/overview", conversationHandler, "get:GetConversationOverview")
	web.Router("/wechat/conversation/session/:id", conversationHandler, "get:GetSession;put:UpdateSession;delete:CloseSession")
	web.Router("/wechat/conversation/session/:id/summary", conversationHandler, "get:GetSessionSummary")
	web.Router("/wechat/conversation/session/:id/assign", conversationHandler, "post:AssignStaff")
	web.Router("/wechat/conversation/session/:id/read", conversationHandler, "post:MarkSessionRead")
	web.Router("/wechat/conversation/session/openid/:openid", conversationHandler, "get:GetSessionByOpenID")

	// ============================================================
	// 对话消息管理（6 接口）
	// ============================================================
	web.Router("/wechat/conversation/message", conversationHandler, "post:SendMessage")
	web.Router("/wechat/conversation/session/:id/messages", conversationHandler, "get:GetMessages")
	web.Router("/wechat/conversation/session/:id/unread", conversationHandler, "get:GetUnreadMessages")
	web.Router("/wechat/conversation/session/:id/search", conversationHandler, "get:SearchMessages")
	web.Router("/wechat/conversation/session/:id/export", conversationHandler, "get:ExportMessages")
	web.Router("/wechat/conversation/message/:msg_id/read", conversationHandler, "post:MarkRead")

	// ============================================================
	// 对话异常管理（8 接口）
	// 注意：参数化路由 :id 必须放在具体路由之后，否则 /stats 等会被 :id 匹配
	// ============================================================
	web.Router("/wechat/conversation/exception", conversationHandler, "post:RecordException")
	web.Router("/wechat/conversation/exceptions", conversationHandler, "get:GetExceptions")
	web.Router("/wechat/conversation/exception/stats", conversationHandler, "get:GetExceptionStats")
	web.Router("/wechat/conversation/exception/send-error", conversationHandler, "post:RecordSendError")
	web.Router("/wechat/conversation/exception/timeout", conversationHandler, "post:RecordTimeout")
	web.Router("/wechat/conversation/exception/system-error", conversationHandler, "post:RecordSystemError")
	web.Router("/wechat/conversation/exception/complaint", conversationHandler, "post:RecordComplaint")
	web.Router("/wechat/conversation/exception/:id", conversationHandler, "get:GetException;put:HandleException")

	// ============================================================
	// 微信卡券管理（4 接口）
	// ============================================================
	cardHandler := card.NewHandler()
	web.Router("/wechat/card/create", cardHandler, "post:CreateCard")
	web.Router("/wechat/card/consume", cardHandler, "post:ConsumeCardCode")
	web.Router("/wechat/card/user/list", cardHandler, "post:GetUserCardList")
	// 注意：带参数路径必须在固定路径之后注册
	web.Router("/wechat/card/:id", cardHandler, "get:GetCard;delete:DeleteCard")

	// ============================================================
	// 微信支付管理（13 接口）
	// ============================================================
	payHandler := apiPay.NewHandler()
	web.Router("/wechat/pay/unifiedorder", payHandler, "post:CreateOrder")
	web.Router("/wechat/pay/order/:out_trade_no", payHandler, "get:QueryOrder")
	web.Router("/wechat/pay/close", payHandler, "post:CloseOrder")
	web.Router("/wechat/pay/notify", payHandler, "post:HandleNotify")
	web.Router("/wechat/pay/refund", payHandler, "post:Refund")
	web.Router("/wechat/pay/refund/query", payHandler, "post:QueryRefund")
	web.Router("/wechat/pay/transfer", payHandler, "post:Transfer")
	web.Router("/wechat/pay/transfer/query", payHandler, "post:QueryTransfer")
	web.Router("/wechat/pay/profitsharing", payHandler, "post:ProfitSharing")
	web.Router("/wechat/pay/profitsharing/query", payHandler, "post:QueryProfitSharing")
	web.Router("/wechat/pay/profitsharing/receiver/add", payHandler, "post:AddProfitSharingReceiver")
	web.Router("/wechat/pay/profitsharing/receiver/remove", payHandler, "post:RemoveProfitSharingReceiver")
	web.Router("/wechat/pay/profitsharing/return", payHandler, "post:ProfitSharingReturn")

	// ============================================================
	// 数据统计报表（21 接口）
	// ============================================================
	web.Router("/wechat/statistics/overview", statsHandler, "get:GetOverview")
	web.Router("/wechat/statistics/sparkline", statsHandler, "get:GetSparkline")
	web.Router("/wechat/statistics/users", statsHandler, "get:GetUserStats")
	web.Router("/wechat/statistics/messages", statsHandler, "get:GetMessageStats")
	web.Router("/wechat/statistics/interfaces", statsHandler, "get:GetInterfaceStats")
	web.Router("/wechat/statistics/articles", statsHandler, "get:GetArticleStats")
	web.Router("/wechat/statistics/trend", statsHandler, "get:GetDailyTrend")
	web.Router("/wechat/statistics/keywords", statsHandler, "get:GetKeywordStats")
	web.Router("/wechat/statistics/config", statsHandler, "get:GetConfig")
	// 高级统计
	web.Router("/wechat/statistics/users/advanced", statsHandler, "get:GetAdvancedUserStats")
	web.Router("/wechat/statistics/users/distribution", statsHandler, "get:GetUserDistribution")
	web.Router("/wechat/statistics/messages/advanced", statsHandler, "get:GetAdvancedMessageStats")
	web.Router("/wechat/statistics/interfaces/advanced", statsHandler, "get:GetAdvancedInterfaceStats")
	// 对比分析与留存
	web.Router("/wechat/statistics/comparison", statsHandler, "get:GetComparisonData")
	web.Router("/wechat/statistics/retention", statsHandler, "get:GetRetentionData")
	// 可视化图表数据
	web.Router("/wechat/statistics/charts", statsHandler, "get:GetChartData")
	web.Router("/wechat/statistics/charts/list", statsHandler, "get:GetChartList")
	web.Router("/wechat/statistics/heatmap", statsHandler, "get:GetHeatmapData")
	web.Router("/wechat/statistics/funnel", statsHandler, "get:GetFunnelData")
	// 实时统计
	web.Router("/wechat/statistics/realtime", statsHandler, "get:GetRealtimeStats")
	// 数据导出
	web.Router("/wechat/statistics/export", statsHandler, "post:ExportStats")
}
