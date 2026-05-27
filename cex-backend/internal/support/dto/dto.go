package dto

type PageQuery struct {
	PageNo   int    `form:"pageNo" json:"pageNo"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	Keyword  string `form:"keyword" json:"keyword"`
	SortBy   string `form:"sortBy" json:"sortBy"`
	SortDesc bool   `form:"sortDesc" json:"sortDesc"`
}

type PageResult[T any] struct {
	Records []T `json:"records"`
	Total   int `json:"total"`
	Current int `json:"current"`
	Size    int `json:"size"`
	Pages   int `json:"pages"`
}
