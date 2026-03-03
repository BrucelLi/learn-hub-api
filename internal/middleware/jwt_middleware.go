// internal/middleware/jwt.go
package middleware

import (
	"errors"
	"net/http"
	"strings"

	"learn-hub-api/internal/consts"
	"learn-hub-api/utility"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/golang-jwt/jwt/v5"
)

func JwtMiddleware(r *ghttp.Request) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		r.Response.WriteStatusExit(http.StatusUnauthorized, ghttp.DefaultHandlerResponse{
			Code:    consts.CodeAuthUnauthorized,
			Message: utility.GetLocaleT("authorization.not-found"),
			Data:    nil,
		})
	}

	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		r.Response.WriteStatusExit(http.StatusUnauthorized, ghttp.DefaultHandlerResponse{
			Code:    consts.CodeAuthUnauthorized,
			Message: utility.GetLocaleT("authorization.token-unavailable"),
			Data:    nil,
		})
	}

	tokenStr := parts[1]
	secret := g.Cfg().MustGet(r.Context(), "jwt.secret").String()

	token, err := jwt.ParseWithClaims(
		tokenStr,
		&utility.UserClaims{},
		func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			r.Response.WriteStatusExit(http.StatusUnauthorized, ghttp.DefaultHandlerResponse{
				Code:    consts.CodeAuthExpired,
				Message: utility.GetLocaleT("authorization.token-expired"),
				Data:    nil,
			})
		}

		r.Response.WriteStatusExit(http.StatusUnauthorized, ghttp.DefaultHandlerResponse{
			Code:    consts.CodeAuthTokenInvalid,
			Message: utility.GetLocaleT("authorization.token-invalid"),
			Data:    nil,
		})

	}

	claims, ok := token.Claims.(*utility.UserClaims)
	if !ok || !token.Valid {
		r.Response.WriteStatusExit(http.StatusUnauthorized, ghttp.DefaultHandlerResponse{
			Code:    consts.CodeAuthTokenInvalid,
			Message: utility.GetLocaleT("authorization.token-invalid"),
			Data:    nil,
		})
	}

	// 注入上下文
	r.SetCtxVar("userId", claims.UserId)
	r.SetCtxVar("role", claims.Role)

	r.Middleware.Next()
}
