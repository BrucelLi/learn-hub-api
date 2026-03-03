package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VerifyCodeLog is the golang structure for table verify_code_log.
type VerifyCodeLog struct {
	Id        int64       `json:"id"        orm:"id"         description:"主键"`
	Target    string      `json:"target"    orm:"target"     description:"接收方（邮箱地址或手机号）"`
	Channel   string      `json:"channel"   orm:"channel"    description:"发送通道：email / sms"`
	Code      string      `json:"code"      orm:"code"       description:"验证码"`
	BizType   string      `json:"bizType"   orm:"biz_type"   description:"业务类型"`
	Ip        string      `json:"ip"        orm:"ip"         description:"发送方IP地址"`
	Status    int         `json:"status"    orm:"status"     description:"发送状态，1=成功 2=失败"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"发送时间"`
}
