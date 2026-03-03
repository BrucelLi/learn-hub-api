package model

// ==================== Auth ====================

// AuthLoginInput 登录输入参数
type AuthLoginInput struct {
	Account  string // 用户名或手机号
	Password string
}

// AuthLoginOutput 登录输出参数
type AuthLoginOutput struct {
	AccessToken  string
	RefreshToken string
}

// AuthRegisterInput 注册输入参数
type AuthRegisterInput struct {
	Username   string
	Nickname   string
	Phone      string
	Email      string
	VerifyCode string
	Password   string
}
