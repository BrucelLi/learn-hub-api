// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure for table users.
type Users struct {
	Id           int64       `json:"id"           orm:"id"            description:"用户唯一标识，自增主键"`            // 用户唯一标识，自增主键
	Username     string      `json:"username"     orm:"username"      description:"用户名"`                    // 用户名
	Nickname     string      `json:"nickname"     orm:"nickname"      description:"昵称（可为空）"`                // 昵称（可为空）
	Img          string      `json:"img"          orm:"img"           description:"用户头像 URL（可为空）"`          // 用户头像 URL（可为空）
	Phone        string      `json:"phone"        orm:"phone"         description:"手机号（可为空）"`               // 手机号（可为空）
	Email        string      `json:"email"        orm:"email"         description:"用户邮箱（可为空）"`              // 用户邮箱（可为空）
	Sex          int         `json:"sex"          orm:"sex"           description:"用户性别，1=男，2=女，3=未指定（默认）"` // 用户性别，1=男，2=女，3=未指定（默认）
	PasswordHash string      `json:"passwordHash" orm:"password_hash" description:"用户密码的哈希值"`               // 用户密码的哈希值
	Status       int         `json:"status"       orm:"status"        description:"用户状态，1：启用；2: 禁用；3: 注销"`  // 用户状态，1：启用；2: 禁用；3: 注销
	OrgId        *int64      `json:"orgId"        orm:"org_id"        description:"所属组织ID"`               // 所属组织ID
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间，默认为当前时间"`           // 创建时间，默认为当前时间
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间，默认为当前时间"`           // 更新时间，默认为当前时间
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    description:"删除时间"`                   // 删除时间
}
