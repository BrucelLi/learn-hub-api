// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure of table users for DAO operations like Where/Data.
type Users struct {
	g.Meta       `orm:"table:users, do:true"`
	Id           interface{} // 用户唯一标识，自增主键
	Username     interface{} // 用户名
	Nickname     interface{} // 昵称（可为空）
	Img          interface{} // 用户头像 URL（可为空）
	Phone        interface{} // 手机号（可为空）
	Email        interface{} // 用户邮箱（可为空）
	Sex          interface{} // 用户性别，1=男，2=女，3=未指定（默认）
	PasswordHash interface{} // 用户密码的哈希值
	Status       interface{} // 用户状态，1：启用；2: 禁用；3: 注销
	OrgId        interface{} // 所属组织ID
	CreatedAt    *gtime.Time // 创建时间，默认为当前时间
	UpdatedAt    *gtime.Time // 更新时间，默认为当前时间
	DeletedAt    *gtime.Time // 删除时间
}
