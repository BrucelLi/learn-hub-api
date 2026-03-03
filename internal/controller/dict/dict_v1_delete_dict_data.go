package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) DeleteDictData(ctx context.Context, req *v1.DeleteDictDataReq) (res *v1.DeleteDictDataRes, err error) {
	err = service.Dict().DeleteDictData(ctx, req.Id)
	return
}
