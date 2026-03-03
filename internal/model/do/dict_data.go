// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DictData is the golang structure of table dict_data for DAO operations like Where/Data.
type DictData struct {
	g.Meta    `orm:"table:dict_data, do:true"`
	Id        interface{} // 字典数据ID，自增主键
	DictCode  interface{} // 关联的字典类型编码
	Sort      interface{} // 排序 (数字越小越靠前)
	Label     interface{} // 字典标签 (显示名)
	Value     interface{} // 字典键值 (存储值)
	IsDefault interface{} // 是否默认，1：是；0: 否
	Status    interface{} // 状态，1：启用；2: 禁用
	Remark    interface{} // 备注
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 删除时间
}
