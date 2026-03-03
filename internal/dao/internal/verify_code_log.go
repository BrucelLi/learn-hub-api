package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VerifyCodeLogDao is the data access object for the table verify_code_log.
type VerifyCodeLogDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  VerifyCodeLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// VerifyCodeLogColumns defines and stores column names for the table verify_code_log.
type VerifyCodeLogColumns struct {
	Id        string // 主键
	Target    string // 接收方（邮箱地址或手机号）
	Channel   string // 发送通道：email / sms
	Code      string // 验证码
	BizType   string // 业务类型
	Ip        string // 发送方IP地址
	Status    string // 发送状态，1=成功 2=失败
	CreatedAt string // 发送时间
}

// verifyCodeLogColumns holds the columns for the table verify_code_log.
var verifyCodeLogColumns = VerifyCodeLogColumns{
	Id:        "id",
	Target:    "target",
	Channel:   "channel",
	Code:      "code",
	BizType:   "biz_type",
	Ip:        "ip",
	Status:    "status",
	CreatedAt: "created_at",
}

// NewVerifyCodeLogDao creates and returns a new DAO object for table data access.
func NewVerifyCodeLogDao(handlers ...gdb.ModelHandler) *VerifyCodeLogDao {
	return &VerifyCodeLogDao{
		group:    "default",
		table:    "verify_code_log",
		columns:  verifyCodeLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VerifyCodeLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VerifyCodeLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VerifyCodeLogDao) Columns() VerifyCodeLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VerifyCodeLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *VerifyCodeLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *VerifyCodeLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
