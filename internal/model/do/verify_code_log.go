package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VerifyCodeLog is the golang structure for table verify_code_log for DAO operations.
type VerifyCodeLog struct {
	g.Meta    `orm:"table:verify_code_log, do:true"`
	Id        interface{} //
	Target    interface{} //
	Channel   interface{} //
	Code      interface{} //
	BizType   interface{} //
	Ip        interface{} //
	Status    interface{} //
	CreatedAt *gtime.Time //
}
