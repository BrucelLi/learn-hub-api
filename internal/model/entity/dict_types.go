// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DictTypes is the golang structure for table dict_types.
type DictTypes struct {
	Id        int64       `json:"id"        orm:"id"         description:"字典类型ID，自增主键"`                // 字典类型ID，自增主键
	Name      string      `json:"name"      orm:"name"       description:"字典名称"`                       // 字典名称
	Code      string      `json:"code"      orm:"code"       description:"字典类型编码 (e.g. sys_user_sex)"` // 字典类型编码 (e.g. sys_user_sex)
	Status    int         `json:"status"    orm:"status"     description:"状态，1：启用；2: 禁用"`              // 状态，1：启用；2: 禁用
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`                         // 备注
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                       // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                       // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`                       // 删除时间
}
