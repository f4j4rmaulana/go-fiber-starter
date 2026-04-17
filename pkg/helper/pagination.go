package helper

import "math"

// Paginate returns safe page and limit values.
func Paginate(page, limit, maxLimit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return page, limit
}

// Offset calculates SQL offset from page and limit.
func Offset(page, limit int) int {
	return int(math.Max(0, float64((page-1)*limit)))
}
