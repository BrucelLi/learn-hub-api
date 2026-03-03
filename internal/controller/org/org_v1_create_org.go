package org

import (
	"context"

	v1 "learn-hub-api/api/org/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) CreateOrg(ctx context.Context, req *v1.CreateOrgReq) (res *v1.CreateOrgRes, err error) {
	id, err := service.Org().CreateOrg(ctx, model.OrgCreateInput{
		Name:     req.Name,
		Code:     req.Code,
		ParentId: req.ParentId,
		Sort:     req.Sort,
		Status:   req.Status,
		Remark:   req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateOrgRes{Id: id}, nil
}
