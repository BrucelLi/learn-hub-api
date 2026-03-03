package enums

import "time"

// VerifyCodeBizType 验证码业务类型
type VerifyCodeBizType string

const (
	VerifyCodeBizRegister      VerifyCodeBizType = "register"
	VerifyCodeBizResetPassword VerifyCodeBizType = "reset_password"
)

// VerifyCodeChannel 验证码发送通道
type VerifyCodeChannel string

const (
	VerifyCodeChannelEmail VerifyCodeChannel = "email"
	VerifyCodeChannelSMS   VerifyCodeChannel = "sms"
)

// VerifyCodeExpireMap 不同业务类型的验证码过期时间
var VerifyCodeExpireMap = map[VerifyCodeBizType]time.Duration{
	VerifyCodeBizRegister:      10 * time.Minute,
	VerifyCodeBizResetPassword: 15 * time.Minute,
}

// VerifyCodeSendStatus 验证码发送状态
type VerifyCodeSendStatus int

const (
	VerifyCodeSendStatusSuccess VerifyCodeSendStatus = 1
	VerifyCodeSendStatusFail    VerifyCodeSendStatus = 2
)
