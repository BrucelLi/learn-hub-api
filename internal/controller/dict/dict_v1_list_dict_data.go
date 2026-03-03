package dict

import (
	"context"

	v1 "learn-hub-api/api/dict/v1"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/service"
)

func (c *ControllerV1) ListDictData(ctx context.Context, req *v1.ListDictDataReq) (res *v1.ListDictDataRes, err error) {
	list, total, err := service.Dict().GetDictDataList(ctx, model.DictDataListInput{
		PageInput: model.PageInput{Page: req.Page, Size: req.Size},
		DictCode:  req.DictCode,
		Label:     req.Label,
		Status:    req.Status,
	})
	if err != nil {
		return nil, err
	}
	res = &v1.ListDictDataRes{
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
		List:  make([]*v1.GetDictDataRes, len(list)),
	}
	for i, v := range list {
		res.List[i] = &v1.GetDictDataRes{
			Id:        v.Id,
			DictName:  v.DictName,
			DictCode:  v.DictCode,
			Label:     v.Label,
			Value:     v.Value,
			Sort:      v.Sort,
			IsDefault: enums.DictDefault(v.IsDefault),
			Status:    enums.DictStatus(v.Status),
			Remark:    v.Remark,
			CreatedAt: v.CreatedAt.String(),
			UpdatedAt: v.UpdatedAt.String(),
		}
	}
	return
}
