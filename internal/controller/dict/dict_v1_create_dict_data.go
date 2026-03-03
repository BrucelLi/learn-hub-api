package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) CreateDictData(ctx context.Context, req *v1.CreateDictDataReq) (res *v1.CreateDictDataRes, err error) {
	id, err := service.Dict().CreateDictData(ctx, model.DictDataCreateInput{
		DictCode:  req.DictCode,
		Label:     req.Label,
		Value:     req.Value,
		Sort:      req.Sort,
		IsDefault: req.IsDefault,
		Status:    req.Status,
		Remark:    req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateDictDataRes{Id: id}, nil
}
