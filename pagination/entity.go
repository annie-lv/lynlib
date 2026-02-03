package pagination

// CursorPageRequest 游标分页请求参数
type CursorPageRequest struct {
	Cursor int64 `json:"cursor" form:"cursor"` // 游标值, 首次查询传 0
	Limit  int   `json:"limit" form:"limit"`   // 每页数量，默认 20
}

// GetLimit 获取分页大小，如果未设置则返回默认值
func (r *CursorPageRequest) GetLimit() int {
	if r.Limit <= 0 {
		return 20
	}
	if r.Limit > 100 {
		return 100
	}
	return r.Limit
}

// PageRequest 传统分页请求参数（基于页码和每页数量）
type PageRequest struct {
	Page     int `json:"page" form:"page"`           // 页码，从1开始
	PageSize int `json:"page_size" form:"page_size"` // 每页数量，默认 20
}

// GetPage 获取页码，如果未设置或小于1则返回1
func (r *PageRequest) GetPage() int {
	if r.Page < 1 {
		return 1
	}
	return r.Page
}

// GetPageSize 获取每页数量，如果未设置则返回默认值
func (r *PageRequest) GetPageSize() int {
	if r.PageSize <= 0 {
		return 20
	}
	if r.PageSize > 100 {
		return 100
	}
	return r.PageSize
}

// GetOffset 计算偏移量（用于数据库查询）
func (r *PageRequest) GetOffset() int {
	return (r.GetPage() - 1) * r.GetPageSize()
}

// CursorPageInfo 游标分页信息（通用分页结构，不包含业务数据）
type CursorPageInfo struct {
	NextCursor int64 `json:"next_cursor"` // 下一页游标值, 0 表示没有下一页
	HasMore    bool  `json:"has_more"`    // 是否有下一页
	Total      int64 `json:"total"`       // 数据总条数，0 表示未设置（游标分页通常不知道总数）
}

// PageInfo 传统分页信息（基于页码的分页）
type PageInfo struct {
	Page       int   `json:"page"`        // 当前页码
	PageSize   int   `json:"page_size"`   // 每页数量
	Total      int64 `json:"total"`       // 数据总条数
	TotalPages int   `json:"total_pages"` // 总页数
	HasMore    bool  `json:"has_more"`    // 是否有下一页
}

// BuildCursorPageInfo 构建游标分页信息
// lastRankID: 最后一条记录的游标值
// count: 查询到的实际数量（可能多查了一条用于判断是否有下一页）
// limit: 分页大小
// total: 数据总条数（可选，0 表示未设置）
func BuildCursorPageInfo(lastRankID int64, count int, limit int, total ...int64) *CursorPageInfo {
	hasMore := count > limit
	nextCursor := int64(0)

	if hasMore && lastRankID > 0 {
		nextCursor = lastRankID
	}

	totalCount := int64(0)
	if len(total) > 0 {
		totalCount = total[0]
	}

	return &CursorPageInfo{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Total:      totalCount,
	}
}

// BuildPageInfo 构建传统分页信息
// page: 当前页码
// pageSize: 每页数量
// total: 数据总条数
func BuildPageInfo(page int, pageSize int, total int64) *PageInfo {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize)) // 向上取整
	if totalPages < 1 {
		totalPages = 1
	}

	hasMore := page < totalPages

	return &PageInfo{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		HasMore:    hasMore,
	}
}
