// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Organizations is the golang structure for table organizations.
type Organizations struct {
	Id        int64       `json:"id"        orm:"id"         description:"组织ID，自增主键"`        // 组织ID，自增主键
	Name      string      `json:"name"      orm:"name"       description:"组织名称"`              // 组织名称
	Code      string      `json:"code"      orm:"code"       description:"组织编码（唯一）"`           // 组织编码（唯一）
	ParentId  *int64      `json:"parentId"  orm:"parent_id"  description:"父节点ID，NULL表示根节点"`   // 父节点ID，NULL表示根节点
	Path      string      `json:"path"      orm:"path"       description:"从根到当前节点的ID路径"`      // 从根到当前节点的ID路径
	Level     int         `json:"level"     orm:"level"      description:"层级深度，根节点为1"`        // 层级深度，根节点为1
	Sort      int         `json:"sort"      orm:"sort"       description:"同级排序"`              // 同级排序
	Status    int         `json:"status"    orm:"status"     description:"状态：1启用 2禁用"`        // 状态：1启用 2禁用
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`                // 备注
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`              // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`              // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间"`             // 软删除时间
}
