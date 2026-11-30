package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// VersionFeedback là góp ý được gắn vào một phiên bản (đã sửa trong bản đó).
type VersionFeedback struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"user_id"`
	UserName string `json:"user_name"`
	Content  string `json:"content"`
}

type Version struct {
	ID        int64             `json:"id"`
	Version   string            `json:"version"`
	Notes     string            `json:"notes"`
	CreatedAt time.Time         `json:"created_at"`
	Feedbacks []VersionFeedback `json:"feedbacks"`
	// Điểm trung bình và số góp ý viết sau bản này (đến trước bản kế tiếp).
	AvgRating     float64 `json:"avg_rating"`
	FeedbackCount int     `json:"feedback_count"`
}

// GET /api/products/:id/versions: nhật ký cập nhật, bản mới nhất trước.
func listVersions(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	// LEAD lấy thời điểm của bản kế tiếp để đếm góp ý viết trong khoảng giữa hai bản.
	rows, err := db.Query(c,
		`WITH v AS (
		   SELECT id, version, notes, created_at,
		          LEAD(created_at) OVER (ORDER BY created_at, id) AS next_at
		   FROM product_versions WHERE product_id = $1
		 )
		 SELECT v.id, v.version, v.notes, v.created_at,
		        COALESCE(AVG(f.rating), 0), COUNT(f.id)
		 FROM v LEFT JOIN feedbacks f ON f.product_id = $1 AND f.created_at >= v.created_at
		      AND (v.next_at IS NULL OR f.created_at < v.next_at)
		 GROUP BY v.id, v.version, v.notes, v.created_at
		 ORDER BY v.created_at DESC, v.id DESC`, id)
	if err != nil {
		serverError(c, err)
		return
	}
	defer rows.Close()

	list := []Version{}
	index := map[int64]int{}
	for rows.Next() {
		v := Version{Feedbacks: []VersionFeedback{}}
		if err := rows.Scan(&v.ID, &v.Version, &v.Notes, &v.CreatedAt, &v.AvgRating, &v.FeedbackCount); err != nil {
			serverError(c, err)
			return
		}
		index[v.ID] = len(list)
		list = append(list, v)
	}
	rows.Close()

	// Gắn các góp ý đã sửa vào từng phiên bản.
	frows, err := db.Query(c,
		`SELECT vf.version_id, f.id, f.user_id, u.name, f.content
		 FROM version_feedbacks vf
		 JOIN product_versions pv ON pv.id = vf.version_id
		 JOIN feedbacks f ON f.id = vf.feedback_id
		 JOIN users u ON u.id = f.user_id
		 WHERE pv.product_id = $1 ORDER BY f.created_at`, id)
	if err != nil {
		serverError(c, err)
		return
	}
	defer frows.Close()
	for frows.Next() {
		var versionID int64
		var f VersionFeedback
		if err := frows.Scan(&versionID, &f.ID, &f.UserID, &f.UserName, &f.Content); err != nil {
			serverError(c, err)
			return
		}
		if i, ok := index[versionID]; ok {
			list[i].Feedbacks = append(list[i].Feedbacks, f)
		}
	}
	c.JSON(200, list)
}

type versionInput struct {
	Version     string  `json:"version"`
	Notes       string  `json:"notes"`
	FeedbackIDs []int64 `json:"feedback_ids"`
}

// POST /api/products/:id/versions: tác giả đăng phiên bản mới.
// Các góp ý được gắn sẽ tự chuyển sang "Đã sửa" và người viết nhận thông báo.
func createVersion(c *gin.Context) {
	id, ok := idParam(c)
	if !ok || !canEdit(c, id) {
		return
	}
	var in versionInput
	_ = c.ShouldBindJSON(&in)
	in.Version = strings.TrimSpace(in.Version)
	in.Notes = strings.TrimSpace(in.Notes)
	if in.Version == "" || len([]rune(in.Version)) > 20 || len([]rune(in.Notes)) > 2000 {
		c.JSON(400, gin.H{"error": "Cần tên phiên bản (tối đa 20 ký tự), ghi chú tối đa 2000 ký tự"})
		return
	}
	if in.FeedbackIDs == nil {
		in.FeedbackIDs = []int64{}
	}

	// Mọi góp ý được gắn phải thuộc sản phẩm này.
	var matched int
	if err := db.QueryRow(c,
		`SELECT COUNT(DISTINCT id) FROM feedbacks WHERE product_id = $1 AND id = ANY($2)`,
		id, in.FeedbackIDs).Scan(&matched); err != nil {
		serverError(c, err)
		return
	}
	if matched != countDistinct(in.FeedbackIDs) {
		c.JSON(400, gin.H{"error": "Chỉ gắn được góp ý của chính sản phẩm này"})
		return
	}

	tx, err := db.Begin(c)
	if err != nil {
		serverError(c, err)
		return
	}
	defer tx.Rollback(c) // không làm gì nếu đã Commit

	var versionID int64
	if err := tx.QueryRow(c,
		`INSERT INTO product_versions (product_id, version, notes) VALUES ($1, $2, $3) RETURNING id`,
		id, in.Version, in.Notes).Scan(&versionID); err != nil {
		serverError(c, err)
		return
	}
	if _, err := tx.Exec(c,
		`INSERT INTO version_feedbacks (version_id, feedback_id)
		 SELECT $1, f FROM UNNEST($2::BIGINT[]) AS f ON CONFLICT DO NOTHING`,
		versionID, in.FeedbackIDs); err != nil {
		serverError(c, err)
		return
	}
	// Chuyển góp ý sang "Đã sửa", lấy lại người viết những góp ý vừa đổi để báo tin.
	rows, err := tx.Query(c,
		`UPDATE feedbacks SET status = 'done' WHERE id = ANY($1) AND status <> 'done' RETURNING user_id`,
		in.FeedbackIDs)
	if err != nil {
		serverError(c, err)
		return
	}
	writers := []int64{}
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err != nil {
			rows.Close()
			serverError(c, err)
			return
		}
		writers = append(writers, uid)
	}
	rows.Close()
	if err := tx.Commit(c); err != nil {
		serverError(c, err)
		return
	}

	var title string
	db.QueryRow(c, `SELECT title FROM products WHERE id = $1`, id).Scan(&title)
	for _, uid := range writers {
		notify(c, uid, "status",
			fmt.Sprintf("Góp ý của bạn trên sản phẩm %s đã được sửa trong phiên bản %s", title, in.Version),
			productLink(id))
	}
	c.JSON(201, gin.H{"id": versionID})
}

// countDistinct đếm số phần tử khác nhau trong danh sách id.
func countDistinct(ids []int64) int {
	seen := map[int64]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	return len(seen)
}
