package org

import (
	"context"

	v1 "learn-hub-api/api/org/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) ListOrg(ctx context.Context, req *v1.ListOrgReq) (res *v1.ListOrgRes, err error) {
	list, total, err := service.Org().GetOrgList(ctx, model.OrgListInput{
		PageInput: model.PageInput{Page: req.Page, Size: req.Size},
		Name:      req.Name,
		Code:      req.Code,
		Status:    req.Status,
	})
	if err != nil {
		return nil, err
	}

	res = &v1.ListOrgRes{
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
		List:  make([]*v1.GetOrgRes, len(list)),
	}
	for i, o := range list {
		res.List[i] = &v1.GetOrgRes{
			Id:         o.Id,
			Name:       o.Name,
			Code:       o.Code,
			ParentId:   o.ParentId,
			ParentName: o.ParentName,
			Path:       o.Path,
			Level:      o.Level,
			Sort:       o.Sort,
			Status:     enums.OrgStatus(o.Status),
			Remark:     o.Remark,
			CreatedAt:  o.CreatedAt.String(),
			UpdatedAt:  o.UpdatedAt.String(),
		}
	}
	return
}
