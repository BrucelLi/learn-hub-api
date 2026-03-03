package v1

import (
	"learn-hub-api/internal/enums"

	"github.com/gogf/gf/v2/frame/g"
)

// ===== Create =====

type CreateOrgReq struct {
	g.Meta   `path:"/org" tags:"Organization" method:"post" summary:"Create organization"`
	Name     string          `json:"name"     v:"required|max-length:100" dc:"组织名称"`
	Code     string          `json:"code"     v:"required|max-length:50"  dc:"组织编码（唯一）"`
	ParentId *int64          `json:"parentId"                              dc:"父节点ID，空为根节点"`
	Sort     int             `json:"sort"     d:"0"                        dc:"排序，数字越小越靠前"`
	Status   enums.OrgStatus `json:"status"   v:"enums" d:"1"             dc:"状态：1启用 2禁用"`
	Remark   string          `json:"remark"   v:"max-length:500"           dc:"备注"`
}

type CreateOrgRes struct {
	Id int64 `json:"id"`
}

// ===== Update =====

type UpdateOrgReq struct {
	g.Meta `path:"/org/{id}" tags:"Organization" method:"put" summary:"Update organization"`
	Id     int64           `json:"id"     v:"required|min:1"            dc:"组织ID"`
	Name   string          `json:"name"   v:"required|max-length:100"   dc:"组织名称"`
	Code   string          `json:"code"   v:"required|max-length:50"    dc:"组织编码"`
	Sort   int             `json:"sort"                                  dc:"排序"`
	Status enums.OrgStatus `json:"status" v:"enums"                     dc:"状态：1启用 2禁用"`
	Remark string          `json:"remark" v:"max-length:500"            dc:"备注"`
}

type UpdateOrgRes struct {
	Id int64 `json:"id"`
}

// ===== Delete =====

type DeleteOrgReq struct {
	g.Meta `path:"/org/{id}" tags:"Organization" method:"delete" summary:"Delete organization"`
	Id     int64 `json:"id" v:"required|min:1" dc:"组织ID"`
}

type DeleteOrgRes struct{}

// ===== Get =====

type GetOrgReq struct {
	g.Meta `path:"/org/{id}" tags:"Organization" method:"get" summary:"Get organization"`
	Id     int64 `json:"id" v:"required|min:1" dc:"组织ID"`
}

type GetOrgRes struct {
	Id         int64           `json:"id"`
	Name       string          `json:"name"`
	Code       string          `json:"code"`
	ParentId   *int64          `json:"parentId"`
	ParentName string          `json:"parentName" dc:"父组织名称"`
	Path       string          `json:"path"`
	Level      int             `json:"level"`
	Sort       int             `json:"sort"`
	Status     enums.OrgStatus `json:"status"`
	Remark     string          `json:"remark"`
	CreatedAt  string          `json:"createdAt"`
	UpdatedAt  string          `json:"updatedAt"`
}

// ===== List =====

type ListOrgReq struct {
	g.Meta `path:"/org/list" tags:"Organization" method:"get" summary:"List organizations"`
	Name   string          `json:"name"   v:"max-length:100" dc:"组织名称（模糊）"`
	Code   string          `json:"code"   v:"max-length:50"  dc:"组织编码（模糊）"`
	Status enums.OrgStatus `json:"status" v:"enums"          dc:"状态筛选"`
	Page   int             `json:"page"   d:"1"              dc:"页码"`
	Size   int             `json:"size"   d:"10"             dc:"每页数量"`
}

type ListOrgRes struct {
	List  []*GetOrgRes `json:"list" dc:"组织列表"`
	Total int          `json:"total" dc:"总记录数"`
	Page  int          `json:"page"  dc:"当前页码"`
	Size  int          `json:"size"  dc:"每页数量"`
}

// ===== Tree =====

type GetOrgTreeReq struct {
	g.Meta `path:"/org/tree" tags:"Organization" method:"get" summary:"Get organization tree"`
}

type GetOrgTreeRes struct {
	Tree []*OrgTreeNode `json:"tree" dc:"组织树"`
}

type OrgTreeNode struct {
	*GetOrgRes
	Children []*OrgTreeNode `json:"children" dc:"子节点"`
}
