// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package dict

import (
	"context"

	"learn-hub-api/api/dict/v1"
)

type IDictV1 interface {
	CreateDictData(ctx context.Context, req *v1.CreateDictDataReq) (res *v1.CreateDictDataRes, err error)
	UpdateDictData(ctx context.Context, req *v1.UpdateDictDataReq) (res *v1.UpdateDictDataRes, err error)
	DeleteDictData(ctx context.Context, req *v1.DeleteDictDataReq) (res *v1.DeleteDictDataRes, err error)
	GetDictData(ctx context.Context, req *v1.GetDictDataReq) (res *v1.GetDictDataRes, err error)
	ListDictData(ctx context.Context, req *v1.ListDictDataReq) (res *v1.ListDictDataRes, err error)
	CreateDictType(ctx context.Context, req *v1.CreateDictTypeReq) (res *v1.CreateDictTypeRes, err error)
	UpdateDictType(ctx context.Context, req *v1.UpdateDictTypeReq) (res *v1.UpdateDictTypeRes, err error)
	DeleteDictType(ctx context.Context, req *v1.DeleteDictTypeReq) (res *v1.DeleteDictTypeRes, err error)
	GetDictType(ctx context.Context, req *v1.GetDictTypeReq) (res *v1.GetDictTypeRes, err error)
	ListDictType(ctx context.Context, req *v1.ListDictTypeReq) (res *v1.ListDictTypeRes, err error)
}
