// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DictData is the golang structure for table dict_data.
type DictData struct {
	Id        int64       `json:"id"        orm:"id"         description:"字典数据ID，自增主键"`   // 字典数据ID，自增主键
	DictCode  string      `json:"dictCode"  orm:"dict_code"  description:"关联的字典类型编码"`     // 关联的字典类型编码
	Sort      int         `json:"sort"      orm:"sort"       description:"排序 (数字越小越靠前)"`  // 排序 (数字越小越靠前)
	Label     string      `json:"label"     orm:"label"      description:"字典标签 (显示名)"`    // 字典标签 (显示名)
	Value     string      `json:"value"     orm:"value"      description:"字典键值 (存储值)"`    // 字典键值 (存储值)
	IsDefault int         `json:"isDefault" orm:"is_default" description:"是否默认，1：是；0: 否"` // 是否默认，1：是；0: 否
	Status    int         `json:"status"    orm:"status"     description:"状态，1：启用；2: 禁用"` // 状态，1：启用；2: 禁用
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`            // 备注
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`          // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`          // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`          // 删除时间
}
