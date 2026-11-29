package main

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Product struct {
	ID          int64     `json:"id"`
	AuthorID    int64     `json:"author_id"`
	AuthorName  string    `json:"author_name"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Link        string    `json:"link"`
	ImageURL    string    `json:"image_url"`
	Tags        string    `json:"tags"`
	Views       int       `json:"views"`
	Hidden      bool      `json:"hidden"`
	AvgRating   float64   `json:"avg_rating"`
	Feedbacks   int       `json:"feedback_count"`
	Votes       int       `json:"votes"`
	Voted       bool      `json:"voted"` // người đang xem đã vote chưa
	CreatedAt   time.Time `json:"created_at"`
}

// Câu SELECT dùng chung: lấy sản phẩm kèm tên tác giả, điểm trung bình và số góp ý.
const productSelect = `
SELECT p.id, p.author_id, u.name, p.title, p.description, p.link, p.image_url,
       p.tags, p.views, p.hidden,
       COALESCE((SELECT AVG(rating) FROM feedbacks f WHERE f.product_id = p.id), 0),
       (SELECT COUNT(*) FROM feedbacks f WHERE f.product_id = p.id),
       (SELECT COUNT(*) FROM votes v WHERE v.product_id = p.id) AS votes,
       p.created_at
FROM products p
JOIN users u ON u.id = p.author_id
`

func scanProduct(row pgx.Row) (Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.AuthorID, &p.AuthorName, &p.Title, &p.Description, &p.Link,
		&p.ImageURL, &p.Tags, &p.Views, &p.Hidden, &p.AvgRating, &p.Feedbacks, &p.Votes, &p.CreatedAt)
	return p, err
}

func queryProducts(c *gin.Context, sql string, args ...any) ([]Product, error) {
	rows, err := db.Query(c, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []Product{} // để JSON trả [] thay vì null khi rỗng
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, markVoted(c, products)
}

// markVoted đánh dấu những sản phẩm mà người đang xem đã vote (chưa đăng nhập thì bỏ qua).
func markVoted(c *gin.Context, products []Product) error {
	userID := currentUserID(c)
	if userID == 0 || len(products) == 0 {
		return nil
	}
	rows, err := db.Query(c, `SELECT product_id FROM votes WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}
	defer rows.Close()
	voted := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		voted[id] = true
	}
	for i := range products {
		products[i].Voted = voted[products[i].ID]
	}
	return rows.Err()
}

// Số sản phẩm của người khác tác giả cần góp ý để sản phẩm của mình lên trang chủ.
const feedbackRuleNeeded = 3

// Số sản phẩm khác nhau (của người khác) mà tác giả p.author_id đã góp ý.
const givenFeedbacksSQL = `(SELECT COUNT(DISTINCT f.product_id) FROM feedbacks f
  JOIN products op ON op.id = f.product_id
  WHERE f.user_id = p.author_id AND op.author_id <> p.author_id)`

// GET /api/products?q=tên&tag=game&sort=top
func listProducts(c *gin.Context) {
	q := "%" + c.Query("q") + "%"
	tag := "%" + c.Query("tag") + "%"
	order := ` ORDER BY p.created_at DESC`
	if c.Query("sort") == "top" {
		order = ` ORDER BY votes DESC, p.created_at DESC`
	}
	// Trang chủ (không tìm theo tên) chỉ hiện sản phẩm của tác giả đã "trả" đủ góp ý, admin và bài cũ được miễn.
	searching := c.Query("q") != ""
	products, err := queryProducts(c,
		productSelect+` WHERE p.hidden = false AND p.title ILIKE $1 AND p.tags ILIKE $2
		  AND ($3 OR p.feedback_rule_exempt OR u.role = 'admin' OR `+givenFeedbacksSQL+` >= $4)`+order+` LIMIT 100`,
		q, tag, searching, feedbackRuleNeeded)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, products)
}

// GET /api/products/:id (mỗi lần xem thì tăng lượt xem lên 1)
func getProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	db.Exec(c, `UPDATE products SET views = views + 1 WHERE id = $1`, id)

	p, err := scanProduct(db.QueryRow(c, productSelect+` WHERE p.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && p.Hidden) {
		c.JSON(404, gin.H{"error": "Không tìm thấy sản phẩm"})
		return
	}
	if err != nil {
		serverError(c, err)
		return
	}
	list := []Product{p}
	if err := markVoted(c, list); err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, list[0])
}

type productInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Link        string `json:"link"`
	ImageURL    string `json:"image_url"`
	Tags        string `json:"tags"`
}

// cleanImageURL kiểm tra và chuẩn hoá link ảnh sản phẩm (đổi link Google Drive sang link ảnh).
func cleanImageURL(c *gin.Context, in *productInput) bool {
	img, err := normalizeImageURL(in.ImageURL)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return false
	}
	in.ImageURL = img
	return true
}

// POST /api/products
func createProduct(c *gin.Context) {
	var in productInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": "Tên sản phẩm là bắt buộc"})
		return
	}
	if !cleanImageURL(c, &in) {
		return
	}
	if tooMany(c, 5, "Mỗi ngày chỉ được đăng tối đa 5 sản phẩm",
		`SELECT COUNT(*) FROM products WHERE author_id = $1 AND created_at > now() - interval '1 day'`,
		currentUserID(c)) {
		return
	}
	var id int64
	err := db.QueryRow(c,
		`INSERT INTO products (author_id, title, description, link, image_url, tags)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		currentUserID(c), in.Title, in.Description, in.Link, in.ImageURL, in.Tags,
	).Scan(&id)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(201, gin.H{"id": id})
}

// canEdit: chỉ tác giả của sản phẩm hoặc admin mới được sửa/xoá.
func canEdit(c *gin.Context, productID int64) bool {
	var authorID int64
	err := db.QueryRow(c, `SELECT author_id FROM products WHERE id = $1`, productID).Scan(&authorID)
	if err != nil {
		c.JSON(404, gin.H{"error": "Không tìm thấy sản phẩm"})
		return false
	}
	if authorID != currentUserID(c) && c.GetString("role") != "admin" {
		c.JSON(403, gin.H{"error": "Bạn không phải tác giả của sản phẩm này"})
		return false
	}
	return true
}

// PUT /api/products/:id
func updateProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok || !canEdit(c, id) {
		return
	}
	var in productInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": "Tên sản phẩm là bắt buộc"})
		return
	}
	if !cleanImageURL(c, &in) {
		return
	}
	_, err := db.Exec(c,
		`UPDATE products SET title=$1, description=$2, link=$3, image_url=$4, tags=$5 WHERE id=$6`,
		in.Title, in.Description, in.Link, in.ImageURL, in.Tags, id)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

// DELETE /api/products/:id
func deleteProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok || !canEdit(c, id) {
		return
	}
	if _, err := db.Exec(c, `DELETE FROM products WHERE id = $1`, id); err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

// GET /api/me/dashboard: sản phẩm của tôi kèm lượt xem, điểm và số góp ý.
func authorDashboard(c *gin.Context) {
	products, err := queryProducts(c,
		productSelect+` WHERE p.author_id = $1 ORDER BY p.created_at DESC`, currentUserID(c))
	if err != nil {
		serverError(c, err)
		return
	}
	totalViews, totalFeedbacks := 0, 0
	for _, p := range products {
		totalViews += p.Views
		totalFeedbacks += p.Feedbacks
	}

	// Đếm góp ý theo trạng thái trên tất cả sản phẩm của tôi.
	statusCounts := map[string]int{"new": 0, "acknowledged": 0, "in_progress": 0, "done": 0, "wont_do": 0}
	rows, err := db.Query(c,
		`SELECT f.status, COUNT(*) FROM feedbacks f JOIN products p ON p.id = f.product_id
		 WHERE p.author_id = $1 GROUP BY f.status`, currentUserID(c))
	if err != nil {
		serverError(c, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			serverError(c, err)
			return
		}
		statusCounts[status] = n
	}

	// Tiến độ "góp ý đổi góp ý" và gợi ý 3 sản phẩm ít góp ý nhất mà tôi chưa góp ý.
	var given int
	if err := db.QueryRow(c,
		`SELECT COUNT(DISTINCT f.product_id) FROM feedbacks f JOIN products op ON op.id = f.product_id
		 WHERE f.user_id = $1 AND op.author_id <> $1`, currentUserID(c)).Scan(&given); err != nil {
		serverError(c, err)
		return
	}
	unlocked := c.GetString("role") == "admin" || given >= feedbackRuleNeeded
	suggestions := []Product{}
	if !unlocked {
		suggestions, err = queryProducts(c, productSelect+`
			WHERE p.hidden = false AND p.author_id <> $1
			  AND NOT EXISTS (SELECT 1 FROM feedbacks f WHERE f.product_id = p.id AND f.user_id = $1)
			ORDER BY (SELECT COUNT(*) FROM feedbacks f WHERE f.product_id = p.id), p.created_at DESC LIMIT 3`, currentUserID(c))
		if err != nil {
			serverError(c, err)
			return
		}
	}

	c.JSON(200, gin.H{
		"given_feedbacks":  given,
		"needed_feedbacks": feedbackRuleNeeded,
		"unlocked":         unlocked,
		"suggestions":      suggestions,
		"products":         products,
		"total_products":   len(products),
		"total_views":      totalViews,
		"total_feedbacks":  totalFeedbacks,
		"status_counts":    statusCounts,
	})
}
