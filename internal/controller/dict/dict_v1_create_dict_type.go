package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) CreateDictType(ctx context.Context, req *v1.CreateDictTypeReq) (res *v1.CreateDictTypeRes, err error) {
	id, err := service.Dict().CreateDictType(ctx, model.DictTypeCreateInput{
		Name:   req.Name,
		Code:   req.Code,
		Status: req.Status,
		Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateDictTypeRes{Id: id}, nil
}
