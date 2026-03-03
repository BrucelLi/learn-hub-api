package org

import (
	"context"
	"fmt"
	"learn-hub-api/internal/dao"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/model/do"
	"learn-hub-api/internal/model/entity"
	"learn-hub-api/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

type sOrg struct{}

func init() {
	service.RegisterOrg(New())
}

func New() *sOrg {
	return &sOrg{}
}

// CreateOrg 创建组织
func (s *sOrg) CreateOrg(ctx context.Context, in model.OrgCreateInput) (id int64, err error) {
	// 1. 检查编码唯一性
	count, err := dao.Organizations.Ctx(ctx).
		Where(dao.Organizations.Columns().Code, in.Code).
		Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(gcode.CodeValidationFailed, "组织编码已存在")
	}

	var (
		path  string
		level int
	)

	// 2. 校验父组织并计算级别
	if in.ParentId == nil || *in.ParentId == 0 {
		in.ParentId = nil
		level = 1
	} else {
		var parent *entity.Organizations
		err = dao.Organizations.Ctx(ctx).
			Where(dao.Organizations.Columns().Id, *in.ParentId).
			Scan(&parent)
		if err != nil {
			return 0, err
		}
		if parent == nil {
			return 0, gerror.NewCode(gcode.CodeValidationFailed, "父组织不存在")
		}
		path = parent.Path
		level = parent.Level + 1
	}

	// 3. 开启事务进行插入和回填
	err = dao.Organizations.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入基础数据
		id, err = dao.Organizations.Ctx(ctx).Data(do.Organizations{
			Name:     in.Name,
			Code:     in.Code,
			ParentId: in.ParentId,
			Path:     path, // 此处先存入父级 path
			Level:    level,
			Sort:     in.Sort,
			Status:   in.Status,
			Remark:   in.Remark,
		}).InsertAndGetId()
		if err != nil {
			return err
		}

		// 计算自包含 Path 并回填
		var fullPath string
		if in.ParentId == nil {
			fullPath = fmt.Sprintf("%d", id)
		} else {
			fullPath = fmt.Sprintf("%s.%d", path, id)
		}

		_, err = dao.Organizations.Ctx(ctx).
			Data(do.Organizations{Path: fullPath}).
			Where(dao.Organizations.Columns().Id, id).
			Update()
		return err
	})

	return id, err
}

// UpdateOrg 更新组织（不允许修改父节点，避免树结构混乱）
func (s *sOrg) UpdateOrg(ctx context.Context, in model.OrgUpdateInput) error {
	// 检查编码唯一性（排除自身）
	count, err := dao.Organizations.Ctx(ctx).
		Where(dao.Organizations.Columns().Code, in.Code).
		WhereNot(dao.Organizations.Columns().Id, in.Id).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCode(gcode.CodeValidationFailed, "组织编码已存在")
	}

	_, err = dao.Organizations.Ctx(ctx).Data(do.Organizations{
		Name:   in.Name,
		Code:   in.Code,
		Sort:   in.Sort,
		Status: in.Status,
		Remark: in.Remark,
	}).Where(dao.Organizations.Columns().Id, in.Id).Update()
	return err
}

// DeleteOrg 删除组织（有子节点时拒绝删除）
func (s *sOrg) DeleteOrg(ctx context.Context, id int64) error {
	// 先查当前组织的 path
	var org *entity.Organizations
	err := dao.Organizations.Ctx(ctx).
		Where(dao.Organizations.Columns().Id, id).
		Scan(&org)
	if err != nil {
		return err
	}
	if org == nil {
		return gerror.NewCode(gcode.CodeValidationFailed, "组织不存在")
	}

	// 检查是否有子节点（path 以 "org.path." 开头的记录）
	childPrefix := org.Path + "."
	childCount, err := dao.Organizations.Ctx(ctx).
		WhereLike(dao.Organizations.Columns().Path, childPrefix+"%").
		Count()
	if err != nil {
		return err
	}
	if childCount > 0 {
		return gerror.NewCode(gcode.CodeValidationFailed, "该组织下存在子组织，无法删除")
	}

	_, err = dao.Organizations.Ctx(ctx).
		Where(dao.Organizations.Columns().Id, id).
		Delete()
	return err
}

// GetOrg 获取单个组织
func (s *sOrg) GetOrg(ctx context.Context, id int64) (out *entity.Organizations, err error) {
	err = dao.Organizations.Ctx(ctx).
		Where(dao.Organizations.Columns().Id, id).
		Scan(&out)
	return
}

// GetOrgList 分页查询组织列表
func (s *sOrg) GetOrgList(ctx context.Context, in model.OrgListInput) (list []*model.OrgListOutput, total int, err error) {
	const (
		tAlias  = "t"
		ptAlias = "pt"
	)

	cols := dao.Organizations.Columns()

	// 构建基础查询源
	m := dao.Organizations.Ctx(ctx).As(tAlias).
		LeftJoin(dao.Organizations.Table()+" AS "+ptAlias, tAlias+"."+cols.ParentId+" = "+ptAlias+"."+cols.Id)

	// 动态搜索条件
	if in.Name != "" {
		m = m.WhereLike(tAlias+"."+cols.Name, "%"+in.Name+"%")
	}
	if in.Code != "" {
		m = m.WhereLike(tAlias+"."+cols.Code, "%"+in.Code+"%")
	}
	if in.Status > 0 {
		m = m.Where(tAlias+"."+cols.Status, in.Status)
	}

	// 获取总数
	total, err = m.Count()
	if err != nil || total == 0 {
		return
	}

	// 查询数据并映射到 Output 模型
	err = m.Page(in.Page, in.Size).
		Fields(tAlias + ".*, " + ptAlias + "." + cols.Name + " AS parent_name").
		OrderAsc(tAlias + "." + cols.Level).
		OrderAsc(tAlias + "." + cols.Sort).
		Scan(&list)
	return
}

// GetOrgTree 获取完整组织树（内存中组装）
func (s *sOrg) GetOrgTree(ctx context.Context) (tree []*model.OrgTreeNode, err error) {
	var list []*entity.Organizations
	err = dao.Organizations.Ctx(ctx).
		Where(dao.Organizations.Columns().Status, 1).
		OrderAsc(dao.Organizations.Columns().Level).
		OrderAsc(dao.Organizations.Columns().Sort).
		Scan(&list)
	if err != nil {
		return
	}

	// 构建 id -> node 映射
	nodeMap := make(map[int64]*model.OrgTreeNode, len(list))
	for _, org := range list {
		node := &model.OrgTreeNode{
			Id:       org.Id,
			Name:     org.Name,
			Code:     org.Code,
			ParentId: org.ParentId,
			Path:     org.Path,
			Level:    org.Level,
			Sort:     org.Sort,
			Status:   enums.OrgStatus(org.Status),
			Remark:   org.Remark,
			Children: make([]*model.OrgTreeNode, 0),
		}
		nodeMap[org.Id] = node
	}

	// 递归组装树
	tree = make([]*model.OrgTreeNode, 0)
	for _, org := range list {
		node := nodeMap[org.Id]
		if org.ParentId == nil {
			tree = append(tree, node)
		} else {
			if parent, ok := nodeMap[*org.ParentId]; ok {
				parent.Children = append(parent.Children, node)
			}
		}
	}
	return
}
