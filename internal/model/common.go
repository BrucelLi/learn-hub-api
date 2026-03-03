package model

// PageInput 通用分页输入（嵌入到各 ListInput 中使用）
type PageInput struct {
	Page int `json:"page" v:"omitempty"`
	Size int `json:"size" v:"omitempty"`
}

// PageOutput 通用分页输出（嵌入到各 ListOutput/Res 中使用）
type PageOutput struct {
	Total int
	Page  int
	Size  int
}
