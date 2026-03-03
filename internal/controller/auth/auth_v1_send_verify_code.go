package auth

import (
	"context"

	v1 "learn-hub-api/api/auth/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) SendVerifyCode(ctx context.Context, req *v1.SendVerifyCodeReq) (res *v1.SendVerifyCodeRes, err error) {
	// 根据通道确定目标
	target := req.Email
	if req.Channel == string(enums.VerifyCodeChannelSMS) {
		target = req.Phone
	}

	err = service.VerifyCode().SendCode(
		ctx,
		target,
		enums.VerifyCodeChannel(req.Channel),
		enums.VerifyCodeBizType(req.BizType),
	)
	if err != nil {
		return nil, err
	}

	return &v1.SendVerifyCodeRes{}, nil
}
