package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

type Notification struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Link      string    `json:"link"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// Tên tiếng Việt của trạng thái góp ý, dùng trong câu thông báo.
var statusLabels = map[string]string{
	"new": "Mới", "acknowledged": "Đã ghi nhận", "in_progress": "Đang làm",
	"done": "Đã sửa", "wont_do": "Không làm",
}

// notify tạo một thông báo cho userID. Không báo cho chính người vừa làm hành động.
// Lỗi chỉ ghi log, không làm hỏng thao tác chính (gửi góp ý, trả lời...).
func notify(c *gin.Context, userID int64, typ, message, link string) {
	if userID == 0 || userID == currentUserID(c) {
		return
	}
	_, err := db.Exec(c,
		`INSERT INTO notifications (user_id, type, message, link) VALUES ($1, $2, $3, $4)`,
		userID, typ, message, link)
	if err != nil {
		log.Printf("không tạo được thông báo: %v", err)
	}
}

// productLink trả về đường dẫn trang sản phẩm trên web.
func productLink(productID int64) string {
	return fmt.Sprintf("/products/%d", productID)
}

// userName lấy tên hiển thị của một người dùng (dùng để ghép câu thông báo).
func userName(c *gin.Context, id int64) string {
	var name string
	db.QueryRow(c, `SELECT name FROM users WHERE id = $1`, id).Scan(&name)
	return name
}

// GET /api/notifications: 30 thông báo mới nhất và số chưa đọc.
func listNotifications(c *gin.Context) {
	userID := currentUserID(c)
	rows, err := db.Query(c,
		`SELECT id, type, message, link, is_read, created_at FROM notifications
		 WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT 30`, userID)
	if err != nil {
		serverError(c, err)
		return
	}
	defer rows.Close()

	items := []Notification{}
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.Type, &n.Message, &n.Link, &n.IsRead, &n.CreatedAt); err != nil {
			serverError(c, err)
			return
		}
		items = append(items, n)
	}
	rows.Close()

	var unread int
	if err := db.QueryRow(c,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false`, userID,
	).Scan(&unread); err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, gin.H{"items": items, "unread": unread})
}

// POST /api/notifications/:id/read: đánh dấu một thông báo của tôi là đã đọc.
func readNotification(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	res, err := db.Exec(c,
		`UPDATE notifications SET is_read = true WHERE id = $1 AND user_id = $2`, id, currentUserID(c))
	if err != nil {
		serverError(c, err)
		return
	}
	if res.RowsAffected() == 0 {
		c.JSON(404, gin.H{"error": "Không tìm thấy thông báo"})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

// POST /api/notifications/read-all
func readAllNotifications(c *gin.Context) {
	if _, err := db.Exec(c,
		`UPDATE notifications SET is_read = true WHERE user_id = $1 AND is_read = false`, currentUserID(c),
	); err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, gin.H{"ok": true})
}
