package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Feedback struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	UserID    int64     `json:"user_id"`
	UserName  string    `json:"user_name"`
	Section   string    `json:"section"`
	Rating    int       `json:"rating"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Replies   []Reply   `json:"replies"`
	// Huy hiệu của người viết góp ý, hiện nhỏ cạnh tên.
	UserBadges []Badge `json:"user_badges"`
}

// Reply là một câu trả lời trong cuộc hội thoại dưới góp ý.
type Reply struct {
	ID         int64     `json:"id"`
	FeedbackID int64     `json:"feedback_id"`
	UserID     int64     `json:"user_id"`
	UserName   string    `json:"user_name"`
	IsAuthor   bool      `json:"is_author"` // người trả lời là tác giả sản phẩm
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}

// Các trạng thái hợp lệ của góp ý.
var feedbackStatuses = map[string]bool{
	"new": true, "acknowledged": true, "in_progress": true, "done": true, "wont_do": true,
}

// GET /api/products/:id/feedbacks?status=done
func listFeedbacks(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	status := c.Query("status")
	if status != "" && !feedbackStatuses[status] {
		c.JSON(400, gin.H{"error": "Trạng thái góp ý không hợp lệ"})
		return
	}
	rows, err := db.Query(c,
		`SELECT f.id, f.product_id, f.user_id, u.name, f.section, f.rating, f.content, f.status, f.created_at
		 FROM feedbacks f JOIN users u ON u.id = f.user_id
		 WHERE f.product_id = $1 AND ($2 = '' OR f.status = $2)
		 ORDER BY f.created_at DESC`, id, status)
	if err != nil {
		serverError(c, err)
		return
	}
	defer rows.Close()

	list := []Feedback{}
	for rows.Next() {
		f := Feedback{Replies: []Reply{}}
		if err := rows.Scan(&f.ID, &f.ProductID, &f.UserID, &f.UserName, &f.Section,
			&f.Rating, &f.Content, &f.Status, &f.CreatedAt); err != nil {
			serverError(c, err)
			return
		}
		list = append(list, f)
	}
	rows.Close()

	if err := attachReplies(c, id, list); err != nil {
		serverError(c, err)
		return
	}
	if err := attachBadges(c, list); err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, list)
}

// attachBadges gắn huy hiệu của người viết vào từng góp ý.
func attachBadges(c *gin.Context, list []Feedback) error {
	ids := []int64{}
	for _, f := range list {
		ids = append(ids, f.UserID)
	}
	stats, err := statsFor(c, ids)
	if err != nil {
		return err
	}
	for i := range list {
		list[i].UserBadges = stats[list[i].UserID].badges()
	}
	return nil
}

// attachReplies lấy mọi câu trả lời của các góp ý thuộc sản phẩm và gắn vào từng góp ý.
func attachReplies(c *gin.Context, productID int64, list []Feedback) error {
	rows, err := db.Query(c,
		`SELECT r.id, r.feedback_id, r.user_id, u.name, r.user_id = p.author_id, r.content, r.created_at
		 FROM feedback_replies r
		 JOIN feedbacks f ON f.id = r.feedback_id
		 JOIN products p ON p.id = f.product_id
		 JOIN users u ON u.id = r.user_id
		 WHERE f.product_id = $1
		 ORDER BY r.created_at, r.id`, productID)
	if err != nil {
		return err
	}
	defer rows.Close()

	index := map[int64]int{} // id góp ý -> vị trí trong list
	for i, f := range list {
		index[f.ID] = i
	}
	for rows.Next() {
		var r Reply
		if err := rows.Scan(&r.ID, &r.FeedbackID, &r.UserID, &r.UserName, &r.IsAuthor,
			&r.Content, &r.CreatedAt); err != nil {
			return err
		}
		if i, ok := index[r.FeedbackID]; ok {
			list[i].Replies = append(list[i].Replies, r)
		}
	}
	return rows.Err()
}

type feedbackInput struct {
	Section string `json:"section"`
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
	Content string `json:"content" binding:"required,min=5"`
}

// POST /api/products/:id/feedbacks
func createFeedback(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in feedbackInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": "Chọn số sao (1-5) và viết góp ý ít nhất 5 ký tự"})
		return
	}
	if in.Section == "" {
		in.Section = "chung"
	}

	// Chống spam đơn giản: mỗi người chỉ góp ý 1 lần mỗi phút cho cùng một sản phẩm.
	var recent int
	db.QueryRow(c,
		`SELECT COUNT(*) FROM feedbacks
		 WHERE user_id = $1 AND product_id = $2 AND created_at > now() - interval '1 minute'`,
		currentUserID(c), id).Scan(&recent)
	if recent > 0 {
		c.JSON(429, gin.H{"error": "Bạn vừa góp ý rồi, đợi 1 phút nhé"})
		return
	}
	if tooMany(c, 20, "Bạn đã góp ý quá nhiều trong 1 giờ, nghỉ một chút nhé",
		`SELECT COUNT(*) FROM feedbacks WHERE user_id = $1 AND created_at > now() - interval '1 hour'`,
		currentUserID(c)) {
		return
	}

	_, err := db.Exec(c,
		`INSERT INTO feedbacks (product_id, user_id, section, rating, content)
		 VALUES ($1, $2, $3, $4, $5)`,
		id, currentUserID(c), in.Section, in.Rating, in.Content)
	if err != nil {
		c.JSON(400, gin.H{"error": "Không gửi được góp ý (sản phẩm có thể không tồn tại)"})
		return
	}

	// Báo cho tác giả biết có góp ý mới.
	var authorID int64
	var title string
	db.QueryRow(c, `SELECT author_id, title FROM products WHERE id = $1`, id).Scan(&authorID, &title)
	notify(c, authorID, "feedback",
		fmt.Sprintf("%s đã góp ý cho sản phẩm %s", userName(c, currentUserID(c)), title), productLink(id))

	c.JSON(201, gin.H{"ok": true})
}

type replyInput struct {
	Content string `json:"content"`
}

// POST /api/feedbacks/:id/replies: tác giả sản phẩm và người viết góp ý trả lời qua lại.
func createReply(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in replyInput
	_ = c.ShouldBindJSON(&in)
	in.Content = strings.TrimSpace(in.Content)
	if in.Content == "" || len([]rune(in.Content)) > 2000 {
		c.JSON(400, gin.H{"error": "Câu trả lời không được để trống và tối đa 2000 ký tự"})
		return
	}

	var feedbackUserID, authorID, productID int64
	var title string
	err := db.QueryRow(c,
		`SELECT f.user_id, p.author_id, p.id, p.title FROM feedbacks f JOIN products p ON p.id = f.product_id
		 WHERE f.id = $1`, id).Scan(&feedbackUserID, &authorID, &productID, &title)
	if err != nil {
		c.JSON(404, gin.H{"error": "Không tìm thấy góp ý"})
		return
	}
	userID := currentUserID(c)
	if userID != feedbackUserID && userID != authorID {
		c.JSON(403, gin.H{"error": "Chỉ tác giả sản phẩm và người viết góp ý mới được trả lời"})
		return
	}
	if tooMany(c, 30, "Bạn trả lời quá nhanh, nghỉ một chút nhé",
		`SELECT COUNT(*) FROM feedback_replies WHERE user_id = $1 AND created_at > now() - interval '1 hour'`,
		userID) {
		return
	}

	var replyID int64
	if err := db.QueryRow(c,
		`INSERT INTO feedback_replies (feedback_id, user_id, content) VALUES ($1, $2, $3) RETURNING id`,
		id, userID, in.Content).Scan(&replyID); err != nil {
		serverError(c, err)
		return
	}

	// Báo cho người còn lại trong cuộc hội thoại.
	other := authorID
	if userID == authorID {
		other = feedbackUserID
	}
	notify(c, other, "reply",
		fmt.Sprintf("%s đã trả lời góp ý trên sản phẩm %s", userName(c, userID), title), productLink(productID))

	c.JSON(201, gin.H{"id": replyID})
}

type statusInput struct {
	Status string `json:"status"`
}

// PUT /api/feedbacks/:id/status: tác giả sản phẩm (hoặc admin) đổi trạng thái xử lý góp ý.
func updateFeedbackStatus(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in statusInput
	_ = c.ShouldBindJSON(&in)
	if !feedbackStatuses[in.Status] {
		c.JSON(400, gin.H{"error": "Trạng thái góp ý không hợp lệ"})
		return
	}

	var authorID, feedbackUserID, productID int64
	var title, oldStatus string
	err := db.QueryRow(c,
		`SELECT p.author_id, f.user_id, p.id, p.title, f.status
		 FROM feedbacks f JOIN products p ON p.id = f.product_id WHERE f.id = $1`,
		id).Scan(&authorID, &feedbackUserID, &productID, &title, &oldStatus)
	if err != nil {
		c.JSON(404, gin.H{"error": "Không tìm thấy góp ý"})
		return
	}
	if authorID != currentUserID(c) && c.GetString("role") != "admin" {
		c.JSON(403, gin.H{"error": "Chỉ tác giả sản phẩm mới được đổi trạng thái góp ý"})
		return
	}

	if _, err := db.Exec(c, `UPDATE feedbacks SET status = $1 WHERE id = $2`, in.Status, id); err != nil {
		serverError(c, err)
		return
	}
	if in.Status != oldStatus {
		notify(c, feedbackUserID, "status",
			fmt.Sprintf("Góp ý của bạn trên sản phẩm %s được chuyển sang: %s", title, statusLabels[in.Status]),
			productLink(productID))
	}
	c.JSON(200, gin.H{"ok": true, "status": in.Status})
}
