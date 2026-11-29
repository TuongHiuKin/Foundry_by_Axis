package main

import (
	"github.com/gin-gonic/gin"
)

// POST /api/products/:id/vote: bấm lần 1 để vote, bấm lần 2 để bỏ vote.
// Mỗi người (kể cả tác giả) chỉ có 1 vote cho mỗi sản phẩm nhờ khoá chính (user_id, product_id).
func toggleVote(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var hidden bool
	if err := db.QueryRow(c, `SELECT hidden FROM products WHERE id = $1`, id).Scan(&hidden); err != nil || hidden {
		c.JSON(404, gin.H{"error": "Không tìm thấy sản phẩm"})
		return
	}

	userID := currentUserID(c)
	res, err := db.Exec(c, `DELETE FROM votes WHERE user_id = $1 AND product_id = $2`, userID, id)
	if err != nil {
		serverError(c, err)
		return
	}
	voted := false
	if res.RowsAffected() == 0 {
		// Chưa vote thì thêm mới. ON CONFLICT để 2 lần bấm cùng lúc không gây lỗi.
		if _, err := db.Exec(c,
			`INSERT INTO votes (user_id, product_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			userID, id); err != nil {
			serverError(c, err)
			return
		}
		voted = true
	}

	var votes int
	if err := db.QueryRow(c, `SELECT COUNT(*) FROM votes WHERE product_id = $1`, id).Scan(&votes); err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, gin.H{"voted": voted, "votes": votes})
}
