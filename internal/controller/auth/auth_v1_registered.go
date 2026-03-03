package auth

import (
	"context"

	v1 "learn-hub-api/api/auth/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) Registered(ctx context.Context, req *v1.RegisteredReq) (res *v1.RegisteredRes, err error) {
	user, err := service.Auth().Register(ctx, model.AuthRegisterInput{
		Username:   req.Username,
		Nickname:   req.Nickname,
		Phone:      req.Phone,
		Email:      req.Email,
		VerifyCode: req.VerifyCode,
		Password:   req.Password,
	})
	if err != nil {
		return nil, err
	}

	return &v1.RegisteredRes{
		Id: user.Id,
	}, nil
}
