// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DictTypes is the golang structure of table dict_types for DAO operations like Where/Data.
type DictTypes struct {
	g.Meta    `orm:"table:dict_types, do:true"`
	Id        interface{} // 字典类型ID，自增主键
	Name      interface{} // 字典名称
	Code      interface{} // 字典类型编码 (e.g. sys_user_sex)
	Status    interface{} // 状态，1：启用；2: 禁用
	Remark    interface{} // 备注
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 删除时间
}
