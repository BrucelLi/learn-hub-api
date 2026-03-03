package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) UpdateDictData(ctx context.Context, req *v1.UpdateDictDataReq) (res *v1.UpdateDictDataRes, err error) {
	err = service.Dict().UpdateDictData(ctx, model.DictDataUpdateInput{
		Id:        req.Id,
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
	return &v1.UpdateDictDataRes{Id: req.Id}, nil
}
