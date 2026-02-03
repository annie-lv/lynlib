package pagination

import (
	"go.mongodb.org/mongo-driver/bson"
)

// ProcessCursorPagination 处理游标分页结果（通用分页逻辑，不耦合任何业务字段）
// result: 查询结果（应多查一条用于判断是否有下一页）
// pageReq: 游标分页请求（可选，为 nil 时不分页）
// getCursor: 从结果项中获取游标值的函数
// total: 数据总条数（可选，0 表示未设置）
// 返回处理后的结果和分页信息
func ProcessCursorPagination[T any](result []T, pageReq *CursorPageRequest, getCursor func(T) int64, total ...int64) ([]T, *CursorPageInfo) {
	if pageReq == nil {
		return result, nil
	}

	limit := pageReq.GetLimit()
	actualCount := len(result)
	hasMore := actualCount > limit

	if hasMore {
		result = result[:limit]
	}

	lastCursor := int64(0)
	if len(result) > 0 {
		lastCursor = getCursor(result[len(result)-1])
	}

	pageInfo := BuildCursorPageInfo(lastCursor, actualCount, limit, total...)
	return result, pageInfo
}

// AddCursorCondition 添加游标分页查询条件（封装 MongoDB 操作符，避免直接使用 $gt）
// filter: 查询条件
// cursorField: 游标字段名（如 RankIDField）
// cursor: 游标值（> 0 时才会添加条件）
func AddCursorCondition(filter bson.M, cursorField string, cursor int64) {
	if cursor > 0 {
		filter[cursorField] = bson.M{"$gt": cursor}
	}
}

// GetPageOptions 获取传统分页的 MongoDB 查询选项
// pageReq: 分页请求
// 返回 FindOptions，包含 Skip 和 Limit
func GetPageOptions(pageReq *PageRequest) (skip int64, limit int64) {
	if pageReq == nil {
		return 0, 20
	}
	return int64(pageReq.GetOffset()), int64(pageReq.GetPageSize())
}
