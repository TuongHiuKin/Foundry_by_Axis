package main

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Profile là hồ sơ công khai: không bao giờ chứa email.
type Profile struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Bio                string    `json:"bio"`
	AvatarURL          string    `json:"avatar_url"`
	CreatedAt          time.Time `json:"created_at"`
	Products           []Product `json:"products"`
	FeedbackCount      int       `json:"feedback_count"`       // số góp ý đã viết
	FixedFeedbackCount int       `json:"fixed_feedback_count"` // số góp ý được tác giả đánh dấu "Đã sửa"
	Points             int       `json:"points"`               // điểm uy tín
	Badges             []Badge   `json:"badges"`
}

// GET /api/users/:id
func getProfile(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var p Profile
	err := db.QueryRow(c,
		`SELECT id, name, bio, avatar_url, created_at,
		        (SELECT COUNT(*) FROM feedbacks WHERE user_id = u.id),
		        (SELECT COUNT(*) FROM feedbacks WHERE user_id = u.id AND status = 'done')
		 FROM users u WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.Bio, &p.AvatarURL, &p.CreatedAt, &p.FeedbackCount, &p.FixedFeedbackCount)
	if err != nil {
		c.JSON(404, gin.H{"error": "Không tìm thấy người dùng"})
		return
	}
	stats, err := statsFor(c, []int64{p.ID})
	if err != nil {
		serverError(c, err)
		return
	}
	p.Points = stats[p.ID].points()
	p.Badges = stats[p.ID].badges()
	p.Products, err = queryProducts(c,
		productSelect+` WHERE p.author_id = $1 AND p.hidden = false ORDER BY p.created_at DESC`, id)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, p)
}

type profileInput struct {
	Name      string `json:"name"`
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
}

// PUT /api/me/profile: sửa tên, giới thiệu và ảnh đại diện của tôi.
func updateProfile(c *gin.Context) {
	var in profileInput
	_ = c.ShouldBindJSON(&in)
	in.Name = strings.TrimSpace(in.Name)
	in.Bio = strings.TrimSpace(in.Bio)
	if in.Name == "" || len([]rune(in.Name)) > 50 {
		c.JSON(400, gin.H{"error": "Tên hiển thị không được để trống và tối đa 50 ký tự"})
		return
	}
	if len([]rune(in.Bio)) > 500 {
		c.JSON(400, gin.H{"error": "Phần giới thiệu tối đa 500 ký tự"})
		return
	}
	avatar, err := normalizeImageURL(in.AvatarURL)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if _, err := db.Exec(c,
		`UPDATE users SET name = $1, bio = $2, avatar_url = $3 WHERE id = $4`,
		in.Name, in.Bio, avatar, currentUserID(c)); err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, gin.H{"name": in.Name, "bio": in.Bio, "avatar_url": avatar})
}
