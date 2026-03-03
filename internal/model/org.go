package model

import (
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model/entity"
)

type OrgListOutput struct {
	entity.Organizations
	ParentName string
}

// OrgCreateInput 创建组织输入
type OrgCreateInput struct {
	Name     string
	Code     string
	ParentId *int64
	Sort     int
	Status   enums.OrgStatus
	Remark   string
}

// OrgUpdateInput 更新组织输入
type OrgUpdateInput struct {
	Id     int64
	Name   string
	Code   string
	Sort   int
	Status enums.OrgStatus
	Remark string
}

// OrgListInput 查询组织列表输入
type OrgListInput struct {
	PageInput
	Name   string
	Code   string
	Status enums.OrgStatus
}

// OrgTreeNode 组织树节点（支持嵌套）
type OrgTreeNode struct {
	Id       int64           `json:"id"`
	Name     string          `json:"name"`
	Code     string          `json:"code"`
	ParentId *int64          `json:"parentId"`
	Path     string          `json:"path"`
	Level    int             `json:"level"`
	Sort     int             `json:"sort"`
	Status   enums.OrgStatus `json:"status"`
	Remark   string          `json:"remark"`
	Children []*OrgTreeNode  `json:"children"`
}
