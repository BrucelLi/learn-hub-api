package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta   `path:"/login" tags:"Auth" method:"post" summary:"User login"`
	Account  string `json:"account" v:"required|max-length:50" dc:"user account, can be username or phone"`
	Password string `json:"password" v:"required|password3" dc:"user password"`
}

type LoginRes struct {
	AccessToken string `json:"access_token"`
}

type LogoutReq struct {
	g.Meta `path:"/logout" tags:"Auth" method:"post" summary:"User logout"`
}

type LogoutRes struct {
}

type RefreshTokenReq struct {
	g.Meta `path:"/refresh-token" tags:"Auth" method:"post" summary:"Refresh JWT token"`
}

type RefreshTokenRes struct {
	AccessToken string `json:"access_token"`
}

type RegisteredReq struct {
	g.Meta         `path:"/registered" tags:"Auth" method:"post" summary:"User registered"`
	Username       string `json:"username" v:"required#ReuiredUserName|max-length:50" dc:"user name"`
	Nickname       string `json:"nickname" v:"required#ReuiredUserName|max-length:50" dc:"user nickname"`
	Phone          string `json:"phone" v:"required|phone|max-length:20" dc:"user phone"`
	Email          string `json:"email" v:"required|email|max-length:100" dc:"user email"`
	VerifyCode     string `json:"verifyCode" v:"required|length:6,6" dc:"email verify code"`
	Password       string `json:"password" v:"required|password3|ci|same:RepeatPassword" dc:"user password"`
	RepeatPassword string `json:"repeatPassword" v:"required|password3" dc:"user RepeatPassword"`
}

type RegisteredRes struct {
	Id int64 `json:"id"`
}

type SendVerifyCodeReq struct {
	g.Meta  `path:"/send-verify-code" tags:"Auth" method:"post" summary:"Send verify code"`
	Email   string `json:"email" v:"required-without:Phone|email|max-length:100" dc:"email address (required when channel=email)"`
	Phone   string `json:"phone" v:"required-without:Email|phone|max-length:20" dc:"phone number (required when channel=sms)"`
	Channel string `json:"channel" v:"required|in:email,sms" dc:"send channel: email or sms"`
	BizType string `json:"bizType" v:"required|in:register,reset_password" dc:"business type"`
}

type SendVerifyCodeRes struct {
}
