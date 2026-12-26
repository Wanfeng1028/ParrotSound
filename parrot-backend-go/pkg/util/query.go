package util

import (
	"strings"

	"gorm.io/gorm"
)

// LikeOp 按数据库方言返回模糊匹配操作符
func LikeOp(db *gorm.DB) string {
	if db != nil && db.Dialector != nil && db.Dialector.Name() == "postgres" {
		return "ILIKE"
	}
	return "LIKE"
}

// LikePattern 构造 %keyword% 模式；SQLite 侧配合 LOWER() 使用
func LikePattern(keyword string) string {
	return "%" + strings.ToLower(strings.TrimSpace(keyword)) + "%"
}

// ApplySearch 对若干列做大小写不敏感模糊搜索
func ApplySearch(db *gorm.DB, query *gorm.DB, keyword string, columns ...string) *gorm.DB {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || len(columns) == 0 {
		return query
	}
	op := LikeOp(db)
	pattern := "%" + keyword + "%"
	if op == "LIKE" {
		pattern = LikePattern(keyword)
	}
	parts := make([]string, 0, len(columns))
	args := make([]interface{}, 0, len(columns))
	for _, col := range columns {
		if op == "LIKE" {
			parts = append(parts, "LOWER("+col+") LIKE ?")
		} else {
			parts = append(parts, col+" ILIKE ?")
		}
		args = append(args, pattern)
	}
	return query.Where(strings.Join(parts, " OR "), args...)
}
