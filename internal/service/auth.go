package service

import (
	"context"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/model/entity"
)

type (
	IAuth interface {
		// Register 用户注册
		Register(ctx context.Context, in model.AuthRegisterInput) (out *entity.Users, err error)
		// Login 用户登录
		Login(ctx context.Context, in model.AuthLoginInput) (out *model.AuthLoginOutput, err error)
		// RefreshToken 刷新 Token
		RefreshToken(ctx context.Context, token string) (out *model.AuthLoginOutput, err error)
	}
)

var (
	localAuth IAuth
)

func Auth() IAuth {
	if localAuth == nil {
		panic("implement not found for interface IAuth, forgot register?")
	}
	return localAuth
}

func RegisterAuth(i IAuth) {
	localAuth = i
}
