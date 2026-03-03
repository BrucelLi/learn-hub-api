package dict

import (
	"context"
	"learn-hub-api/internal/dao"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/model/do"
	"learn-hub-api/internal/model/entity"
	"learn-hub-api/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

type sDict struct{}

func init() {
	service.RegisterDict(New())
}

func New() *sDict {
	return &sDict{}
}

// ==================== DictType ====================

func (s *sDict) CreateDictType(ctx context.Context, in model.DictTypeCreateInput) (id int64, err error) {
	count, err := dao.DictTypes.Ctx(ctx).Where(dao.DictTypes.Columns().Code, in.Code).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(gcode.CodeValidationFailed, "字典类型编码已存在")
	}

	id, err = dao.DictTypes.Ctx(ctx).Data(do.DictTypes{
		Name:   in.Name,
		Code:   in.Code,
		Status: in.Status,
		Remark: in.Remark,
	}).InsertAndGetId()
	return
}

func (s *sDict) UpdateDictType(ctx context.Context, in model.DictTypeUpdateInput) error {
	count, err := dao.DictTypes.Ctx(ctx).
		Where(dao.DictTypes.Columns().Code, in.Code).
		WhereNot(dao.DictTypes.Columns().Id, in.Id).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCode(gcode.CodeValidationFailed, "字典类型编码已存在")
	}

	_, err = dao.DictTypes.Ctx(ctx).Data(do.DictTypes{
		Name:   in.Name,
		Code:   in.Code,
		Status: in.Status,
		Remark: in.Remark,
	}).Where(dao.DictTypes.Columns().Id, in.Id).Update()
	return err
}

func (s *sDict) DeleteDictType(ctx context.Context, id int64) error {
	_, err := dao.DictTypes.Ctx(ctx).Where(dao.DictTypes.Columns().Id, id).Delete()
	return err
}

func (s *sDict) GetDictType(ctx context.Context, id int64) (out *entity.DictTypes, err error) {
	err = dao.DictTypes.Ctx(ctx).Where(dao.DictTypes.Columns().Id, id).Scan(&out)
	return
}

func (s *sDict) GetDictTypeList(ctx context.Context, in model.DictTypeListInput) (list []*entity.DictTypes, total int, err error) {
	m := dao.DictTypes.Ctx(ctx)
	if in.Name != "" {
		m = m.WhereLike(dao.DictTypes.Columns().Name, "%"+in.Name+"%")
	}
	if in.Code != "" {
		m = m.WhereLike(dao.DictTypes.Columns().Code, "%"+in.Code+"%")
	}
	if in.Status > 0 {
		m = m.Where(dao.DictTypes.Columns().Status, in.Status)
	}
	total, err = m.Count()
	if err != nil {
		return
	}
	err = m.Page(in.Page, in.Size).OrderDesc(dao.DictTypes.Columns().CreatedAt).Scan(&list)
	return
}

// ==================== DictData ====================

func (s *sDict) CreateDictData(ctx context.Context, in model.DictDataCreateInput) (id int64, err error) {
	count, err := dao.DictData.Ctx(ctx).
		Where(dao.DictData.Columns().DictCode, in.DictCode).
		Where(dao.DictData.Columns().Value, in.Value).
		Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(gcode.CodeValidationFailed, "该字典类型下已存在此字典键值")
	}

	id, err = dao.DictData.Ctx(ctx).Data(do.DictData{
		DictCode:  in.DictCode,
		Label:     in.Label,
		Value:     in.Value,
		Sort:      in.Sort,
		IsDefault: in.IsDefault,
		Status:    in.Status,
		Remark:    in.Remark,
	}).InsertAndGetId()
	return
}

func (s *sDict) UpdateDictData(ctx context.Context, in model.DictDataUpdateInput) error {
	count, err := dao.DictData.Ctx(ctx).
		Where(dao.DictData.Columns().DictCode, in.DictCode).
		Where(dao.DictData.Columns().Value, in.Value).
		WhereNot(dao.DictData.Columns().Id, in.Id).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCode(gcode.CodeValidationFailed, "该字典类型下已存在此字典键值")
	}

	_, err = dao.DictData.Ctx(ctx).Data(do.DictData{
		DictCode:  in.DictCode,
		Label:     in.Label,
		Value:     in.Value,
		Sort:      in.Sort,
		IsDefault: in.IsDefault,
		Status:    in.Status,
		Remark:    in.Remark,
	}).Where(dao.DictData.Columns().Id, in.Id).Update()
	return err
}

func (s *sDict) DeleteDictData(ctx context.Context, id int64) error {
	_, err := dao.DictData.Ctx(ctx).Where(dao.DictData.Columns().Id, id).Delete()
	return err
}

func (s *sDict) GetDictData(ctx context.Context, id int64) (out *entity.DictData, err error) {
	err = dao.DictData.Ctx(ctx).Where(dao.DictData.Columns().Id, id).Scan(&out)
	return
}

func (s *sDict) GetDictDataList(ctx context.Context, in model.DictDataListInput) (list []*model.DictDataListOutput, total int, err error) {
	const (
		tAlias  = "t"
		ptAlias = "pt"
	)

	cols := dao.DictData.Columns()
	ptCols := dao.DictTypes.Columns()

	// 先定义数据源（表 + join），逻辑比过滤条件更靠前
	m := dao.DictData.Ctx(ctx).
		As(tAlias).
		LeftJoin(
			dao.DictTypes.Table()+" AS "+ptAlias,
			tAlias+"."+cols.DictCode+" = "+ptAlias+"."+ptCols.Code,
		)

	// 动态过滤条件
	if in.DictCode != "" {
		m = m.Where(tAlias+"."+cols.DictCode, in.DictCode)
	}
	if in.Label != "" {
		m = m.WhereLike(tAlias+"."+cols.Label, "%"+in.Label+"%")
	}
	if in.Status > 0 {
		m = m.Where(tAlias+"."+cols.Status, in.Status)
	}

	// Count 为 0 时提前返回，避免无意义的列表查询
	total, err = m.Count()
	if err != nil || total == 0 {
		return
	}

	err = m.
		Fields(tAlias+".*, "+ptAlias+"."+ptCols.Name+" AS dict_name").
		Page(in.Page, in.Size).
		OrderAsc(tAlias + "." + cols.Sort).
		Scan(&list)
	return
}
