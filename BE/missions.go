package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const maxMissions = 3

// Mission là một việc cụ thể tác giả nhờ người thử làm, kèm câu hỏi sau khi làm.
type Mission struct {
	ID          int64  `json:"id"`
	Position    int    `json:"position"`
	Title       string `json:"title"`
	Question    string `json:"question"`
	AnswerCount int    `json:"answer_count"` // số người đã làm
	MyAnswer    string `json:"my_answer"`    // câu trả lời của người đang xem (rỗng nếu chưa làm)
}

func loadMissions(c *gin.Context, productID int64) ([]Mission, error) {
	rows, err := db.Query(c,
		`SELECT m.id, m.position, m.title, m.question,
		        (SELECT COUNT(*) FROM mission_answers a WHERE a.mission_id = m.id),
		        COALESCE((SELECT a.answer FROM mission_answers a WHERE a.mission_id = m.id AND a.user_id = $2), '')
		 FROM product_missions m WHERE m.product_id = $1 ORDER BY m.position`,
		productID, currentUserID(c))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Mission{}
	for rows.Next() {
		var m Mission
		if err := rows.Scan(&m.ID, &m.Position, &m.Title, &m.Question, &m.AnswerCount, &m.MyAnswer); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// GET /api/products/:id/missions
func listMissions(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	list, err := loadMissions(c, id)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, list)
}

type missionInput struct {
	Missions []struct {
		Title    string `json:"title"`
		Question string `json:"question"`
	} `json:"missions"`
}

// PUT /api/products/:id/missions: tác giả lưu cả danh sách nhiệm vụ (tối đa 3).
// Nhiệm vụ giữ theo vị trí, nên sửa chữ không làm mất câu trả lời cũ.
func saveMissions(c *gin.Context) {
	id, ok := idParam(c)
	if !ok || !canEdit(c, id) {
		return
	}
	var in missionInput
	_ = c.ShouldBindJSON(&in)
	if len(in.Missions) > maxMissions {
		c.JSON(400, gin.H{"error": "Mỗi sản phẩm tối đa 3 nhiệm vụ"})
		return
	}
	for i := range in.Missions {
		m := &in.Missions[i]
		m.Title = strings.TrimSpace(m.Title)
		m.Question = strings.TrimSpace(m.Question)
		if m.Title == "" || len([]rune(m.Title)) > 100 || len([]rune(m.Question)) > 300 {
			c.JSON(400, gin.H{"error": "Mỗi nhiệm vụ cần tên (tối đa 100 ký tự), câu hỏi tối đa 300 ký tự"})
			return
		}
	}

	tx, err := db.Begin(c)
	if err != nil {
		serverError(c, err)
		return
	}
	defer tx.Rollback(c)
	for i, m := range in.Missions {
		if _, err := tx.Exec(c,
			`INSERT INTO product_missions (product_id, position, title, question) VALUES ($1, $2, $3, $4)
			 ON CONFLICT (product_id, position) DO UPDATE SET title = EXCLUDED.title, question = EXCLUDED.question`,
			id, i+1, m.Title, m.Question); err != nil {
			serverError(c, err)
			return
		}
	}
	if _, err := tx.Exec(c,
		`DELETE FROM product_missions WHERE product_id = $1 AND position > $2`, id, len(in.Missions)); err != nil {
		serverError(c, err)
		return
	}
	if err := tx.Commit(c); err != nil {
		serverError(c, err)
		return
	}

	list, err := loadMissions(c, id)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(200, list)
}

// POST /api/missions/:id/answers: người dùng báo đã làm nhiệm vụ và trả lời (gửi lại thì cập nhật).
func answerMission(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Answer string `json:"answer"`
	}
	_ = c.ShouldBindJSON(&in)
	in.Answer = strings.TrimSpace(in.Answer)
	if in.Answer == "" || len([]rune(in.Answer)) > 1000 {
		c.JSON(400, gin.H{"error": "Câu trả lời không được để trống và tối đa 1000 ký tự"})
		return
	}

	var productID, authorID int64
	var missionTitle, productTitle string
	var hidden bool
	err := db.QueryRow(c,
		`SELECT p.id, p.author_id, p.title, p.hidden, m.title
		 FROM product_missions m JOIN products p ON p.id = m.product_id WHERE m.id = $1`, id,
	).Scan(&productID, &authorID, &productTitle, &hidden, &missionTitle)
	if err != nil || hidden {
		c.JSON(404, gin.H{"error": "Không tìm thấy nhiệm vụ"})
		return
	}

	// xmax = 0 nghĩa là dòng vừa được thêm mới (không phải cập nhật), chỉ lúc đó mới báo tác giả.
	var inserted bool
	if err := db.QueryRow(c,
		`INSERT INTO mission_answers (mission_id, user_id, answer) VALUES ($1, $2, $3)
		 ON CONFLICT (mission_id, user_id) DO UPDATE SET answer = EXCLUDED.answer, created_at = now()
		 RETURNING xmax = 0`, id, currentUserID(c), in.Answer).Scan(&inserted); err != nil {
		serverError(c, err)
		return
	}
	if inserted {
		notify(c, authorID, "mission",
			fmt.Sprintf("%s đã làm nhiệm vụ \"%s\" trên sản phẩm %s", userName(c, currentUserID(c)), missionTitle, productTitle),
			productLink(productID))
	}
	c.JSON(200, gin.H{"answer": in.Answer})
}

type MissionAnswer struct {
	MissionID    int64     `json:"mission_id"`
	MissionTitle string    `json:"mission_title"`
	UserID       int64     `json:"user_id"`
	UserName     string    `json:"user_name"`
	Answer       string    `json:"answer"`
	CreatedAt    time.Time `json:"created_at"`
}

// GET /api/products/:id/missions/answers: chỉ tác giả (hoặc admin) xem câu trả lời.
func listMissionAnswers(c *gin.Context) {
	id, ok := idParam(c)
	if !ok || !canEdit(c, id) {
		return
	}
	rows, err := db.Query(c,
		`SELECT m.id, m.title, a.user_id, u.name, a.answer, a.created_at
		 FROM mission_answers a
		 JOIN product_missions m ON m.id = a.mission_id
		 JOIN users u ON u.id = a.user_id
		 WHERE m.product_id = $1 ORDER BY m.position, a.created_at DESC`, id)
	if err != nil {
		serverError(c, err)
		return
	}
	defer rows.Close()
	list := []MissionAnswer{}
	for rows.Next() {
		var a MissionAnswer
		if err := rows.Scan(&a.MissionID, &a.MissionTitle, &a.UserID, &a.UserName, &a.Answer, &a.CreatedAt); err != nil {
			serverError(c, err)
			return
		}
		list = append(list, a)
	}
	c.JSON(200, list)
}
