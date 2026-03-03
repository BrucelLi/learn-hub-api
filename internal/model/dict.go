package model

import (
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model/entity"
)

// ==================== DictType ====================

type DictTypeCreateInput struct {
	Name   string
	Code   string
	Status enums.DictStatus
	Remark string
}

type DictTypeUpdateInput struct {
	Id     int64
	Name   string
	Code   string
	Status enums.DictStatus
	Remark string
}

type DictTypeListInput struct {
	PageInput
	Name   string
	Code   string
	Status enums.DictStatus
}

// ==================== DictData ====================

type DictDataCreateInput struct {
	DictCode  string
	Label     string
	Value     string
	Sort      int
	IsDefault enums.DictDefault
	Status    enums.DictStatus
	Remark    string
}

type DictDataUpdateInput struct {
	Id        int64
	DictCode  string
	Label     string
	Value     string
	Sort      int
	IsDefault enums.DictDefault
	Status    enums.DictStatus
	Remark    string
}

type DictDataListInput struct {
	PageInput
	DictCode string
	Label    string
	Status   enums.DictStatus
}

type DictDataListOutput struct {
	entity.DictData
	DictName string `json:"dictName"`
}
