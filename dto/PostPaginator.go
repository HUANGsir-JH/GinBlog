package dto

type PaginatorQuery struct {
	CurrentPage int64  `json:"current_page"` // 当前页码
	PageSize    int64  `json:"page_size"`    // 每页条数
	Title       string `json:"title"`        // 文章标题
}

type PaginatorResponse struct {
	TotalCount  int64       `json:"total_count"`  // 总记录数
	TotalPages  int64       `json:"total_pages"`  // 总页数
	CurrentPage int64       `json:"current_page"` // 当前页码
	PageSize    int64       `json:"page_size"`    // 每页条数
	Posts       interface{} `json:"posts"`        // 文章列表
}
