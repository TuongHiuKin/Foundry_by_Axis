package main

import (
	"github.com/gin-gonic/gin"
)

// Điểm uy tín được tính thẳng từ dữ liệu mỗi lần xem (không lưu bảng điểm), nên không bao giờ lệch số.
// Góp ý cho sản phẩm của chính mình và vote cho chính mình không được tính điểm.
const (
	pointsPerFeedback     = 2
	pointsPerAcknowledged = 5 // góp ý được "Đã ghi nhận" hoặc "Đang làm"
	pointsPerFixed        = 10
	pointsPerVoteReceived = 1
)

type Badge struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type userStats struct {
	Feedbacks     int // số góp ý viết cho sản phẩm của người khác
	Acknowledged  int
	Fixed         int
	VotesReceived int
	Top3Week      bool // từng có sản phẩm vào top 3 của một tuần đã kết thúc
}

func (s userStats) points() int {
	return s.Feedbacks*pointsPerFeedback + s.Acknowledged*pointsPerAcknowledged +
		s.Fixed*pointsPerFixed + s.VotesReceived*pointsPerVoteReceived
}

func (s userStats) badges() []Badge {
	badges := []Badge{}
	if s.Feedbacks >= 10 {
		badges = append(badges, Badge{"active", "Người góp ý tích cực"})
	}
	if s.Fixed >= 3 {
		badges = append(badges, Badge{"sharp_eye", "Mắt tinh"})
	}
	if s.Top3Week {
		badges = append(badges, Badge{"top3_week", "Top 3 tuần"})
	}
	return badges
}

// statsFor tính số liệu uy tín cho nhiều người cùng lúc (dùng cho hồ sơ và danh sách góp ý).
func statsFor(c *gin.Context, userIDs []int64) (map[int64]userStats, error) {
	out := map[int64]userStats{}
	if len(userIDs) == 0 {
		return out, nil
	}
	// weekly: số vote mỗi sản phẩm theo từng tuần; ranked: thứ hạng trong tuần (hoà thì ai có vote trước đứng trên).
	rows, err := db.Query(c,
		`WITH weekly AS (
		   SELECT p.author_id, v.product_id,
		          date_trunc('week', (v.created_at AT TIME ZONE 'UTC') + INTERVAL '7 hours') AS wk,
		          COUNT(*) AS n, MIN(v.created_at) AS first_at
		   FROM votes v JOIN products p ON p.id = v.product_id
		   WHERE p.hidden = false
		   GROUP BY p.author_id, v.product_id, wk
		 ), ranked AS (
		   SELECT author_id, wk, ROW_NUMBER() OVER (PARTITION BY wk ORDER BY n DESC, first_at, product_id) AS rn
		   FROM weekly
		 )
		 SELECT u.id,
		   (SELECT COUNT(*) FROM feedbacks f JOIN products p ON p.id = f.product_id
		     WHERE f.user_id = u.id AND p.author_id <> u.id),
		   (SELECT COUNT(*) FROM feedbacks f JOIN products p ON p.id = f.product_id
		     WHERE f.user_id = u.id AND p.author_id <> u.id AND f.status IN ('acknowledged', 'in_progress')),
		   (SELECT COUNT(*) FROM feedbacks f JOIN products p ON p.id = f.product_id
		     WHERE f.user_id = u.id AND p.author_id <> u.id AND f.status = 'done'),
		   (SELECT COUNT(*) FROM votes v JOIN products p ON p.id = v.product_id
		     WHERE p.author_id = u.id AND v.user_id <> u.id),
		   EXISTS (SELECT 1 FROM ranked r WHERE r.author_id = u.id AND r.rn <= 3
		     AND r.wk < date_trunc('week', (now() AT TIME ZONE 'UTC') + INTERVAL '7 hours'))
		 FROM users u WHERE u.id = ANY($1)`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var s userStats
		if err := rows.Scan(&id, &s.Feedbacks, &s.Acknowledged, &s.Fixed, &s.VotesReceived, &s.Top3Week); err != nil {
			return nil, err
		}
		out[id] = s
	}
	return out, rows.Err()
}

type Contributor struct {
	UserID        int64   `json:"user_id"`
	Name          string  `json:"name"`
	Points        int     `json:"points"`
	FeedbackCount int     `json:"feedback_count"`
	Badges        []Badge `json:"badges"`
}

// GET /api/leaderboard/contributors: top 10 người góp ý theo điểm từ góp ý viết trong 30 ngày qua.
func contributorLeaderboard(c *gin.Context) {
	rows, err := db.Query(c,
		`SELECT u.id, u.name, COUNT(*),
		        SUM($1 + CASE WHEN f.status IN ('acknowledged', 'in_progress') THEN $2
		                      WHEN f.status = 'done' THEN $3 ELSE 0 END)
		 FROM feedbacks f
		 JOIN products p ON p.id = f.product_id
		 JOIN users u ON u.id = f.user_id
		 WHERE p.author_id <> f.user_id AND f.created_at > now() - INTERVAL '30 days'
		 GROUP BY u.id, u.name
		 ORDER BY 4 DESC, 3 DESC, u.id
		 LIMIT 10`, pointsPerFeedback, pointsPerAcknowledged, pointsPerFixed)
	if err != nil {
		serverError(c, err)
		return
	}
	defer rows.Close()
	list := []Contributor{}
	ids := []int64{}
	for rows.Next() {
		var ct Contributor
		if err := rows.Scan(&ct.UserID, &ct.Name, &ct.FeedbackCount, &ct.Points); err != nil {
			serverError(c, err)
			return
		}
		list = append(list, ct)
		ids = append(ids, ct.UserID)
	}
	rows.Close()

	stats, err := statsFor(c, ids)
	if err != nil {
		serverError(c, err)
		return
	}
	for i := range list {
		list[i].Badges = stats[list[i].UserID].badges()
	}
	c.JSON(200, list)
}
