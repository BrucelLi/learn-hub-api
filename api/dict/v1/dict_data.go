package v1

import (
	"learn-hub-api/internal/enums"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateDictDataReq struct {
	g.Meta    `path:"/dict/data" tags:"Dict" method:"post" summary:"Create dict data"`
	DictCode  string            `json:"dictCode" v:"required|max-length:50" dc:"dict type code"`
	Label     string            `json:"label" v:"required|max-length:100" dc:"label"`
	Value     string            `json:"value" v:"required|max-length:100" dc:"value"`
	Sort      int               `json:"sort" v:"integer" dc:"sort order"`
	IsDefault enums.DictDefault `json:"isDefault" v:"enums" dc:"is default"`
	Status    enums.DictStatus  `json:"status" v:"enums" dc:"status" d:"1"`
	Remark    string            `json:"remark" v:"max-length:500" dc:"remark"`
}

type CreateDictDataRes struct {
	Id int64 `json:"id"`
}

type UpdateDictDataReq struct {
	g.Meta    `path:"/dict/data/{id}" tags:"Dict" method:"put" summary:"Update dict data"`
	Id        int64             `json:"id" v:"required|min:1" dc:"dict data id"`
	DictCode  string            `json:"dictCode" v:"required|max-length:50" dc:"dict type code"`
	Label     string            `json:"label" v:"required|max-length:100" dc:"label"`
	Value     string            `json:"value" v:"required|max-length:100" dc:"value"`
	Sort      int               `json:"sort" v:"integer" dc:"sort order"`
	IsDefault enums.DictDefault `json:"isDefault" v:"enums" dc:"is default"`
	Status    enums.DictStatus  `json:"status" v:"enums" dc:"status"`
	Remark    string            `json:"remark" v:"max-length:500" dc:"remark"`
}

type UpdateDictDataRes struct {
	Id int64 `json:"id"`
}

type DeleteDictDataReq struct {
	g.Meta `path:"/dict/data/{id}" tags:"Dict" method:"delete" summary:"Delete dict data"`
	Id     int64 `json:"id" v:"required|min:1" dc:"dict data id"`
}

type DeleteDictDataRes struct{}

type GetDictDataReq struct {
	g.Meta `path:"/dict/data/{id}" tags:"Dict" method:"get" summary:"Get dict data"`
	Id     int64 `json:"id" v:"required|min:1" dc:"dict data id"`
}

type GetDictDataRes struct {
	Id        int64             `json:"id"`
	DictName  string            `json:"dictName"`
	DictCode  string            `json:"dictCode"`
	Label     string            `json:"label"`
	Value     string            `json:"value"`
	Sort      int               `json:"sort"`
	IsDefault enums.DictDefault `json:"isDefault"`
	Status    enums.DictStatus  `json:"status"`
	Remark    string            `json:"remark"`
	CreatedAt string            `json:"createdAt"`
	UpdatedAt string            `json:"updatedAt"`
}

type ListDictDataReq struct {
	g.Meta   `path:"/dict/data/list" tags:"Dict" method:"get" summary:"List dict data"`
	DictCode string           `json:"dictCode" v:"max-length:50" dc:"dict type code"`
	Label    string           `json:"label" v:"max-length:100" dc:"label"`
	Status   enums.DictStatus `json:"status" v:"enums" dc:"status"`
	Page     int              `json:"page" d:"1" dc:"page number"`
	Size     int              `json:"size" d:"10" dc:"page size"`
}

type ListDictDataRes struct {
	List  []*GetDictDataRes `json:"list"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}
