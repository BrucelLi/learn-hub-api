// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrganizationsDao is the data access object for the table organizations.
type OrganizationsDao struct {
	table    string            // table is the underlying table name of the DAO.
	group    string            // group is the database configuration group name of the current DAO.
	columns  OrganizationsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrganizationsColumns defines and stores column names for the table organizations.
type OrganizationsColumns struct {
	Id        string // 组织ID，自增主键
	Name      string // 组织名称
	Code      string // 组织编码（唯一）
	ParentId  string // 父节点ID，NULL表示根节点
	Path      string // 从根到当前节点的ID路径
	Level     string // 层级深度，根节点为1
	Sort      string // 同级排序
	Status    string // 状态：1启用 2禁用
	Remark    string // 备注
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	DeletedAt string // 软删除时间
}

// organizationsColumns holds the columns for the table organizations.
var organizationsColumns = OrganizationsColumns{
	Id:        "id",
	Name:      "name",
	Code:      "code",
	ParentId:  "parent_id",
	Path:      "path",
	Level:     "level",
	Sort:      "sort",
	Status:    "status",
	Remark:    "remark",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewOrganizationsDao creates and returns a new DAO object for table data access.
func NewOrganizationsDao(handlers ...gdb.ModelHandler) *OrganizationsDao {
	return &OrganizationsDao{
		group:    "default",
		table:    "organizations",
		columns:  organizationsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrganizationsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrganizationsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrganizationsDao) Columns() OrganizationsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrganizationsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrganizationsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrganizationsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
