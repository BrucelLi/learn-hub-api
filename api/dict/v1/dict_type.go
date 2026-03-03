package v1

import (
	"learn-hub-api/internal/enums"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateDictTypeReq struct {
	g.Meta `path:"/dict/type" tags:"Dict" method:"post" summary:"Create dict type"`
	Name   string           `json:"name" v:"required|max-length:100" dc:"dict name"`
	Code   string           `json:"code" v:"required|max-length:50" dc:"dict type code"`
	Status enums.DictStatus `json:"status" v:"enums" dc:"status" d:"1"`
	Remark string           `json:"remark" v:"max-length:500" dc:"remark"`
}

type CreateDictTypeRes struct {
	Id int64 `json:"id"`
}

type UpdateDictTypeReq struct {
	g.Meta `path:"/dict/type/{id}" tags:"Dict" method:"put" summary:"Update dict type"`
	Id     int64            `json:"id" v:"required|min:1" dc:"dict type id"`
	Name   string           `json:"name" v:"required|max-length:100" dc:"dict name"`
	Code   string           `json:"code" v:"required|max-length:50" dc:"dict type code"`
	Status enums.DictStatus `json:"status" v:"enums" dc:"status"`
	Remark string           `json:"remark" v:"max-length:500" dc:"remark"`
}

type UpdateDictTypeRes struct {
	Id int64 `json:"id"`
}

type DeleteDictTypeReq struct {
	g.Meta `path:"/dict/type/{id}" tags:"Dict" method:"delete" summary:"Delete dict type"`
	Id     int64 `json:"id" v:"required|min:1" dc:"dict type id"`
}

type DeleteDictTypeRes struct{}

type GetDictTypeReq struct {
	g.Meta `path:"/dict/type/{id}" tags:"Dict" method:"get" summary:"Get dict type"`
	Id     int64 `json:"id" v:"required|min:1" dc:"dict type id"`
}

type GetDictTypeRes struct {
	Id        int64            `json:"id"`
	Name      string           `json:"name"`
	Code      string           `json:"code"`
	Status    enums.DictStatus `json:"status"`
	Remark    string           `json:"remark"`
	CreatedAt string           `json:"createdAt"`
	UpdatedAt string           `json:"updatedAt"`
}

type ListDictTypeReq struct {
	g.Meta `path:"/dict/type/list" tags:"Dict" method:"get" summary:"List dict types"`
	Name   string           `json:"name" v:"max-length:100" dc:"dict name"`
	Code   string           `json:"code" v:"max-length:50" dc:"dict type code"`
	Status enums.DictStatus `json:"status" v:"enums" dc:"status"`
	Page   int              `json:"page" d:"1" dc:"page number"`
	Size   int              `json:"size" d:"10" dc:"page size"`
}

type ListDictTypeRes struct {
	List  []*GetDictTypeRes `json:"list"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}
