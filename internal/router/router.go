package router

import (
	"learn-hub-api/internal/controller/auth"
	"learn-hub-api/internal/controller/dict"
	"learn-hub-api/internal/controller/hello"
	"learn-hub-api/internal/controller/org"
	"learn-hub-api/internal/controller/user"
	"learn-hub-api/internal/middleware"

	"github.com/gogf/gf/v2/net/ghttp"
)

func RegisterRoutes(s *ghttp.Server) {
	s.Group("/api", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse, middleware.I18nMiddleware, middleware.CorsMiddleware)
		group.Group("/v1", func(v1Group *ghttp.RouterGroup) {
			v1Group.Group("/public", func(publicGroup *ghttp.RouterGroup) {
				publicGroup.Bind(hello.NewV1())
				publicGroup.Bind(auth.NewV1())
			})
			v1Group.Group("", func(v1Group *ghttp.RouterGroup) {
				v1Group.Middleware(middleware.JwtMiddleware)
				v1Group.Bind(user.NewV1())
				v1Group.Bind(dict.NewV1())
				v1Group.Bind(org.NewV1())
			})
		})
	})
}
