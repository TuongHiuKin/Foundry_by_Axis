package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Giờ Việt Nam (UTC+7, không đổi giờ theo mùa) để tính tuần xếp hạng.
var vnZone = time.FixedZone("ICT", 7*3600)

// Sản phẩm mới đăng chưa đủ 4 giờ thì ẩn số vote, để sản phẩm đăng sớm không bị theo đuôi.
const freshProductWindow = 4 * time.Hour

// weekStart trả về 00:00 thứ Hai (giờ Việt Nam) của tuần chứa t.
func weekStart(t time.Time) time.Time {
	t = t.In(vnZone)
	daysSinceMonday := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-daysSinceMonday, 0, 0, 0, 0, vnZone)
}

// weekName đặt tên tuần theo chuẩn ISO, ví dụ "2026-W49".
func weekName(start time.Time) string {
	year, week := start.ISOWeek()
	return fmt.Sprintf("%d-W%02d", year, week)
}

// parseWeek đọc "2026-W49"; rỗng thì lấy tuần hiện tại.
func parseWeek(s string) (time.Time, bool) {
	if s == "" {
		return weekStart(time.Now()), true
	}
	var year, week int
	if n, _ := fmt.Sscanf(s, "%d-W%d", &year, &week); n != 2 || week < 1 || week > 53 {
		return time.Time{}, false
	}
	// Tuần 1 theo ISO là tuần chứa ngày 4/1.
	start := weekStart(time.Date(year, 1, 4, 12, 0, 0, 0, vnZone)).AddDate(0, 0, (week-1)*7)
	if weekName(start) != s { // ví dụ 2026-W53 không tồn tại, hoặc viết "2026-W1"
		return time.Time{}, false
	}
	return start, true
}

type LeaderboardItem struct {
	Rank        int     `json:"rank"`
	WeekVotes   int     `json:"week_votes"`
	VotesHidden bool    `json:"votes_hidden"`
	Product     Product `json:"product"`
}

// GET /api/leaderboard/products?week=2026-W49: top 10 sản phẩm theo số vote nhận trong tuần.
func productLeaderboard(c *gin.Context) {
	start, ok := parseWeek(c.Query("week"))
	if !ok {
		c.JSON(400, gin.H{"error": "Tuần không hợp lệ, ví dụ đúng: 2026-W49"})
		return
	}
	end := start.AddDate(0, 0, 7)

	// Hoà số vote thì sản phẩm có vote đầu tiên sớm hơn đứng trước.
	rows, err := db.Query(c,
		`SELECT v.product_id, COUNT(*) FROM votes v
		 JOIN products p ON p.id = v.product_id
		 WHERE p.hidden = false AND v.created_at >= $1 AND v.created_at < $2
		 GROUP BY v.product_id
		 ORDER BY COUNT(*) DESC, MIN(v.created_at), v.product_id
		 LIMIT 10`, start, end)
	if err != nil {
		serverError(c, err)
		return
	}
	defer rows.Close()
	ids := []int64{}
	weekVotes := map[int64]int{}
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			serverError(c, err)
			return
		}
		ids = append(ids, id)
		weekVotes[id] = n
	}
	rows.Close()

	products, err := queryProducts(c, productSelect+` WHERE p.id = ANY($1)`, ids)
	if err != nil {
		serverError(c, err)
		return
	}
	byID := map[int64]Product{}
	for _, p := range products {
		byID[p.ID] = p
	}

	items := []LeaderboardItem{}
	for i, id := range ids {
		p := byID[id]
		item := LeaderboardItem{Rank: i + 1, WeekVotes: weekVotes[id], Product: p}
		if time.Since(p.CreatedAt) < freshProductWindow {
			item.VotesHidden = true
			item.WeekVotes = 0
			item.Product.Votes = 0
		}
		items = append(items, item)
	}

	current := weekStart(time.Now())
	c.JSON(200, gin.H{
		"week":       weekName(start),
		"starts_at":  start,
		"ends_at":    end,
		"prev_week":  weekName(start.AddDate(0, 0, -7)),
		"next_week":  weekName(end),
		"is_current": start.Equal(current),
		"items":      items,
	})
}
