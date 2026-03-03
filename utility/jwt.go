// internal/utility/jwt.go
package utility

import (
	"context"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/golang-jwt/jwt/v5"
)

type UserClaims struct {
	UserId int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func BuildClaims(userId int64, role string, expireSeconds int64, issuer string) UserClaims {
	return UserClaims{
		UserId: userId,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireSeconds) * time.Second)),
		},
	}
}

func GenerateToken(secret string, claims UserClaims) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func SetRefreshTokenCookie(ctx context.Context, refreshToken string) {
	refreshExpireSeconds := g.Cfg().MustGet(ctx, "jwt.refreshExpireSeconds", 604800).Int()
	tokenSecure := g.Cfg().MustGet(ctx, "jwt.secure", false).Bool()
	r := g.RequestFromCtx(ctx)
	http.SetCookie(r.Response.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		MaxAge:   refreshExpireSeconds,
		HttpOnly: true,
		Secure:   tokenSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
