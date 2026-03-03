// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/model/entity"
)

type (
	IDict interface {
		CreateDictType(ctx context.Context, in model.DictTypeCreateInput) (id int64, err error)
		UpdateDictType(ctx context.Context, in model.DictTypeUpdateInput) error
		DeleteDictType(ctx context.Context, id int64) error
		GetDictType(ctx context.Context, id int64) (out *entity.DictTypes, err error)
		GetDictTypeList(ctx context.Context, in model.DictTypeListInput) (list []*entity.DictTypes, total int, err error)
		CreateDictData(ctx context.Context, in model.DictDataCreateInput) (id int64, err error)
		UpdateDictData(ctx context.Context, in model.DictDataUpdateInput) error
		DeleteDictData(ctx context.Context, id int64) error
		GetDictData(ctx context.Context, id int64) (out *entity.DictData, err error)
		GetDictDataList(ctx context.Context, in model.DictDataListInput) (list []*model.DictDataListOutput, total int, err error)
	}
)

var (
	localDict IDict
)

func Dict() IDict {
	if localDict == nil {
		panic("implement not found for interface IDict, forgot register?")
	}
	return localDict
}

func RegisterDict(i IDict) {
	localDict = i
}
