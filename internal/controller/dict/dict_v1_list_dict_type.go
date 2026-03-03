package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) ListDictType(ctx context.Context, req *v1.ListDictTypeReq) (res *v1.ListDictTypeRes, err error) {
	list, total, err := service.Dict().GetDictTypeList(ctx, model.DictTypeListInput{
		PageInput: model.PageInput{Page: req.Page, Size: req.Size},
		Name:      req.Name,
		Code:      req.Code,
		Status:    req.Status,
	})
	if err != nil {
		return nil, err
	}
	res = &v1.ListDictTypeRes{
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
		List:  make([]*v1.GetDictTypeRes, len(list)),
	}
	for i, v := range list {
		res.List[i] = &v1.GetDictTypeRes{
			Id:        v.Id,
			Name:      v.Name,
			Code:      v.Code,
			Status:    enums.DictStatus(v.Status),
			Remark:    v.Remark,
			CreatedAt: v.CreatedAt.String(),
			UpdatedAt: v.UpdatedAt.String(),
		}
	}
	return
}
