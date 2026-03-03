package org

import (
	"context"

	v1 "learn-hub-api/api/org/v1"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) DeleteOrg(ctx context.Context, req *v1.DeleteOrgReq) (res *v1.DeleteOrgRes, err error) {
	err = service.Org().DeleteOrg(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.DeleteOrgRes{}, nil
}
