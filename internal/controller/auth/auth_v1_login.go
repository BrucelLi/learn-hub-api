package auth

import (
	"context"

	v1 "learn-hub-api/api/auth/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
	"learn-hub-api/utility"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	out, err := service.Auth().Login(ctx, model.AuthLoginInput{
		Account:  req.Account,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}

	// 将 refresh_token 写入 HttpOnly Cookie
	utility.SetRefreshTokenCookie(ctx, out.RefreshToken)

	return &v1.LoginRes{
		AccessToken: out.AccessToken,
	}, nil
}
