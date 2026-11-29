package main

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// idParam đọc tham số :id trên URL và đổi sang số.
func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "id không hợp lệ"})
		return 0, false
	}
	return id, true
}

// serverError trả lỗi 500 và ghi lỗi thật vào log.
func serverError(c *gin.Context, err error) {
	c.Error(err)
	c.JSON(500, gin.H{"error": "lỗi máy chủ"})
}

// tooMany đếm số dòng thoả câu SQL (thường là "trong khoảng thời gian gần đây").
// Nếu đạt giới hạn thì trả 429 kèm câu báo lỗi và trả về true để handler dừng lại.
func tooMany(c *gin.Context, limit int, msg, sql string, args ...any) bool {
	var n int
	if err := db.QueryRow(c, sql, args...).Scan(&n); err != nil {
		serverError(c, err)
		return true
	}
	if n >= limit {
		c.JSON(429, gin.H{"error": msg})
		return true
	}
	return false
}
