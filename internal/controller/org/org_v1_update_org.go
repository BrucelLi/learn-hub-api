package org

import (
	"context"

	v1 "learn-hub-api/api/org/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) UpdateOrg(ctx context.Context, req *v1.UpdateOrgReq) (res *v1.UpdateOrgRes, err error) {
	err = service.Org().UpdateOrg(ctx, model.OrgUpdateInput{
		Id:     req.Id,
		Name:   req.Name,
		Code:   req.Code,
		Sort:   req.Sort,
		Status: req.Status,
		Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateOrgRes{Id: req.Id}, nil
}
