package org

import (
	"context"

	v1 "learn-hub-api/api/org/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) GetOrgTree(ctx context.Context, req *v1.GetOrgTreeReq) (res *v1.GetOrgTreeRes, err error) {
	treeNodes, err := service.Org().GetOrgTree(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.GetOrgTreeRes{
		Tree: convertToAPITree(treeNodes),
	}, nil
}

// convertToAPITree 将 model.OrgTreeNode 递归转换为 API 层的 v1.OrgTreeNode
func convertToAPITree(nodes []*model.OrgTreeNode) []*v1.OrgTreeNode {
	result := make([]*v1.OrgTreeNode, 0, len(nodes))
	for _, n := range nodes {
		node := &v1.OrgTreeNode{
			GetOrgRes: &v1.GetOrgRes{
				Id:       n.Id,
				Name:     n.Name,
				Code:     n.Code,
				ParentId: n.ParentId,
				Path:     n.Path,
				Level:    n.Level,
				Sort:     n.Sort,
				Status:   enums.OrgStatus(n.Status),
				Remark:   n.Remark,
			},
			Children: convertToAPITree(n.Children),
		}
		result = append(result, node)
	}
	return result
}
