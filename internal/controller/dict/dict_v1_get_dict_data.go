package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) GetDictData(ctx context.Context, req *v1.GetDictDataReq) (res *v1.GetDictDataRes, err error) {
	out, err := service.Dict().GetDictData(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if out != nil {
		res = &v1.GetDictDataRes{
			Id:        out.Id,
			DictCode:  out.DictCode,
			Label:     out.Label,
			Value:     out.Value,
			Sort:      out.Sort,
			IsDefault: enums.DictDefault(out.IsDefault),
			Status:    enums.DictStatus(out.Status),
			Remark:    out.Remark,
			CreatedAt: out.CreatedAt.String(),
			UpdatedAt: out.UpdatedAt.String(),
		}
	}
	return
}
