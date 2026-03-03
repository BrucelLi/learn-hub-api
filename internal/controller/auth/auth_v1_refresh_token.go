package auth

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "learn-hub-api/api/auth/v1"
	"learn-hub-api/internal/service"
	"learn-hub-api/utility"
)

func (c *ControllerV1) RefreshToken(ctx context.Context, req *v1.RefreshTokenReq) (res *v1.RefreshTokenRes, err error) {
	r := g.RequestFromCtx(ctx)

	// 从 Cookie 中获取 refresh_token
	tokenCookie := r.Cookie.Get("refresh_token")
	if tokenCookie.String() == "" {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.refresh.token-missing"))
	}

	out, err := service.Auth().RefreshToken(ctx, tokenCookie.String())
	if err != nil {
		return nil, err
	}

	// 重新写入包含新 refresh_token 的 HttpOnly Cookie
	utility.SetRefreshTokenCookie(ctx, out.RefreshToken)

	return &v1.RefreshTokenRes{
		AccessToken: out.AccessToken,
	}, nil
}
