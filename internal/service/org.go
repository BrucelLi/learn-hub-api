// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/model/entity"
)

type (
	IOrg interface {
		// CreateOrg 创建组织
		CreateOrg(ctx context.Context, in model.OrgCreateInput) (id int64, err error)
		// UpdateOrg 更新组织
		UpdateOrg(ctx context.Context, in model.OrgUpdateInput) error
		// DeleteOrg 删除组织（有子节点时拒绝删除）
		DeleteOrg(ctx context.Context, id int64) error
		// GetOrg 获取单个组织
		GetOrg(ctx context.Context, id int64) (out *entity.Organizations, err error)
		// GetOrgList 分页查询组织列表
		GetOrgList(ctx context.Context, in model.OrgListInput) (list []*model.OrgListOutput, total int, err error)
		// GetOrgTree 获取完整组织树
		GetOrgTree(ctx context.Context) (tree []*model.OrgTreeNode, err error)
	}
)

var (
	localOrg IOrg
)

func Org() IOrg {
	if localOrg == nil {
		panic("implement not found for interface IOrg, forgot register?")
	}
	return localOrg
}

func RegisterOrg(i IOrg) {
	localOrg = i
}
