package consts

const (
	// Redis key 前缀
	VerifyCodeRedisPrefix     = "verify_code:"
	VerifyCodeRateLimitPrefix = "verify_code:limit:"

	// 频率限制：每分钟最多发送次数
	VerifyCodeRateLimitMinute = 1
	// 频率限制：每小时最多发送次数
	VerifyCodeRateLimitHour = 10
	// 频率限制：每天最多发送次数
	VerifyCodeRateLimitDay = 20

	// 验证码长度
	VerifyCodeLength = 6

	// 错误码
	CodeVerifyCodeTooFrequent = 4101
	CodeVerifyCodeSendFailed  = 4102
	CodeVerifyCodeInvalid     = 4103
	CodeVerifyCodeExpired     = 4104
)
