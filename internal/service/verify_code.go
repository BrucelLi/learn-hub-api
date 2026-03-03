package service

import (
	"context"
	"learn-hub-api/internal/enums"
)

type (
	IVerifyCode interface {
		// SendCode 发送验证码：频率检查、生成验证码、存Redis、记录历史
		SendCode(ctx context.Context, target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType) error
		// VerifyCode 校验验证码是否正确，校验成功后自动删除
		VerifyCode(ctx context.Context, target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType, code string) (bool, error)
	}
)

var (
	localVerifyCode IVerifyCode
)

func VerifyCode() IVerifyCode {
	if localVerifyCode == nil {
		panic("implement not found for interface IVerifyCode, forgot register?")
	}
	return localVerifyCode
}

func RegisterVerifyCode(i IVerifyCode) {
	localVerifyCode = i
}
