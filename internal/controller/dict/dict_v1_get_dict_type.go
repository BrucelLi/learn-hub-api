package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) GetDictType(ctx context.Context, req *v1.GetDictTypeReq) (res *v1.GetDictTypeRes, err error) {
	out, err := service.Dict().GetDictType(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if out != nil {
		res = &v1.GetDictTypeRes{
			Id:        out.Id,
			Name:      out.Name,
			Code:      out.Code,
			Status:    enums.DictStatus(out.Status),
			Remark:    out.Remark,
			CreatedAt: out.CreatedAt.String(),
			UpdatedAt: out.UpdatedAt.String(),
		}
	}
	return
}
