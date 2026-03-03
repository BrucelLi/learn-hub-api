// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Organizations is the golang structure of table organizations for DAO operations like Where/Data.
type Organizations struct {
	g.Meta    `orm:"table:organizations, do:true"`
	Id        interface{} // 组织ID，自增主键
	Name      interface{} // 组织名称
	Code      interface{} // 组织编码（唯一）
	ParentId  interface{} // 父节点ID，NULL表示根节点
	Path      interface{} // 从根到当前节点的ID路径
	Level     interface{} // 层级深度，根节点为1
	Sort      interface{} // 同级排序
	Status    interface{} // 状态：1启用 2禁用
	Remark    interface{} // 备注
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 软删除时间
}
