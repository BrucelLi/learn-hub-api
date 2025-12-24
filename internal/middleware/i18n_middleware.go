package middleware

import (
	"learn-hub-api/utility"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func I18nMiddleware(r *ghttp.Request) {
	langHeader := r.Header.Get("Accept-Language")
	ctx := r.Context()
	g.Log().Info(ctx, "I18nMiddleware", langHeader)
	if langHeader == "" {
		langHeader = "zh-CN"
	}

	if lang, ok := utility.SupportedLang[langHeader]; ok {
		g.Log().Info(ctx, "I18nMiddleware1", langHeader)
		utility.SetLocaleLang(lang)
	} else {
		g.Log().Info(ctx, "I18nMiddleware2", langHeader)
		utility.SetLocaleLang(utility.LangCn)
	}

	r.Middleware.Next()
}
