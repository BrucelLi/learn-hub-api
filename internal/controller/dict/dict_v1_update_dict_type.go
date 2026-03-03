package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) UpdateDictType(ctx context.Context, req *v1.UpdateDictTypeReq) (res *v1.UpdateDictTypeRes, err error) {
	err = service.Dict().UpdateDictType(ctx, model.DictTypeUpdateInput{
		Id:     req.Id,
		Name:   req.Name,
		Code:   req.Code,
		Status: req.Status,
		Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateDictTypeRes{Id: req.Id}, nil
}
