package utils

import "rslytics-app-api/internal/consts"

// NormalizePage 规范列表分页参数；每页条数默认50且最多200，偏移量不能为负。
func NormalizePage(limit, offset int) (int, int) {
	if limit <= 0 || limit > consts.MaxPageSize {
		limit = consts.DefaultPageSize
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// PageSlice 从多取一条的查询结果中截出当前页，并返回是否有下一页及下一页偏移量。
func PageSlice[T any](records []T, limit, offset int) ([]T, bool, int) {
	hasMore := len(records) > limit
	if hasMore {
		records = records[:limit]
		return records, true, offset + len(records)
	}
	return records, false, 0
}
