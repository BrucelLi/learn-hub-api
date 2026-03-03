package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) DeleteDictType(ctx context.Context, req *v1.DeleteDictTypeReq) (res *v1.DeleteDictTypeRes, err error) {
	err = service.Dict().DeleteDictType(ctx, req.Id)
	return
}
