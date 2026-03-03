package org

import (
	"context"

	v1 "learn-hub-api/api/org/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) GetOrg(ctx context.Context, req *v1.GetOrgReq) (res *v1.GetOrgRes, err error) {
	org, err := service.Org().GetOrg(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetOrgRes{
		Id:        org.Id,
		Name:      org.Name,
		Code:      org.Code,
		ParentId:  org.ParentId,
		Path:      org.Path,
		Level:     org.Level,
		Sort:      org.Sort,
		Status:    enums.OrgStatus(org.Status),
		Remark:    org.Remark,
		CreatedAt: org.CreatedAt.String(),
		UpdatedAt: org.UpdatedAt.String(),
	}, nil
}
