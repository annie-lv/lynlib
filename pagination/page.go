package pagination

// ProcessPagePagination 处理传统分页结果（基于页码和每页数量）
// result: 查询结果
// pageReq: 分页请求（可选，为 nil 时不分页）
// total: 数据总条数（必须提供，用于计算总页数）
// 返回处理后的结果和分页信息
func ProcessPagePagination[T any](result []T, pageReq *PageRequest, total int64) ([]T, *PageInfo) {
	if pageReq == nil {
		return result, nil
	}

	page := pageReq.GetPage()
	pageSize := pageReq.GetPageSize()

	pageInfo := BuildPageInfo(page, pageSize, total)

	return result, pageInfo
}
