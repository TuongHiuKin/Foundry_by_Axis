package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReputationPointsFollowFeedbackStatus(t *testing.T) {
	r, author, tester, productID, feedbackID := setupFeedback(t)
	testerID := userIDOf(t, r, tester)
	profile := func() map[string]any {
		_, p := doJSON(t, r, "GET", fmt.Sprintf("/api/users/%d", testerID), "", nil)
		return p
	}
	if p := profile(); p["points"] != float64(2) {
		t.Fatalf("1 góp ý mới phải được 2 điểm: %v", p["points"])
	}
	status := fmt.Sprintf("/api/feedbacks/%d/status", feedbackID)
	doJSON(t, r, "PUT", status, author, map[string]string{"status": "acknowledged"})
	if p := profile(); p["points"] != float64(7) {
		t.Fatalf("góp ý được ghi nhận phải được 2+5 điểm: %v", p["points"])
	}
	doJSON(t, r, "PUT", status, author, map[string]string{"status": "done"})
	if p := profile(); p["points"] != float64(12) {
		t.Fatalf("góp ý đã sửa phải được 2+10 điểm: %v", p["points"])
	}

	// Vote của người khác cho sản phẩm của tác giả được +1, tự vote không tính.
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", productID), tester, nil)
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", productID), author, nil)
	_, p := doJSON(t, r, "GET", fmt.Sprintf("/api/users/%d", userIDOf(t, r, author)), "", nil)
	if p["points"] != float64(1) {
		t.Fatalf("tác giả nhận 1 vote của người khác phải được 1 điểm: %v", p["points"])
	}
}

func TestBadgesNeedThresholds(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "a@test.com", "A")
	tester := registerUser(t, r, "t@test.com", "T")
	testerID := userIDOf(t, r, tester)
	codes := func() []string {
		_, p := doJSON(t, r, "GET", fmt.Sprintf("/api/users/%d", testerID), "", nil)
		out := []string{}
		for _, b := range p["badges"].([]any) {
			out = append(out, b.(map[string]any)["code"].(string))
		}
		return out
	}
	// Mỗi người chỉ góp ý 1 lần cho mỗi sản phẩm, nên cần 10 sản phẩm (mỗi tác giả tối đa 5 bài/ngày).
	author2 := registerUser(t, r, "a2@test.com", "A2")
	products := []int{}
	for i := 0; i < 10; i++ {
		owner := author
		if i >= 5 {
			owner = author2
		}
		products = append(products, newProduct(t, r, owner, fmt.Sprintf("P%d", i), ""))
	}
	feedback := func(productID int) {
		doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", productID), tester,
			map[string]any{"rating": 4, "content": "Góp ý thử nghiệm"})
	}
	for _, id := range products[:9] {
		feedback(id)
	}
	if got := codes(); len(got) != 0 {
		t.Fatalf("9 góp ý chưa có huy hiệu nào: %v", got)
	}
	for _, id := range products[:3] {
		_, fb := doList(t, r, "GET", fmt.Sprintf("/api/products/%d/feedbacks", id), "")
		doJSON(t, r, "PUT", fmt.Sprintf("/api/feedbacks/%v/status", fb[0]["id"]), author, map[string]string{"status": "done"})
	}
	feedback(products[9])
	if got := fmt.Sprint(codes()); got != "[active sharp_eye]" {
		t.Fatalf("10 góp ý, 3 đã sửa phải có 2 huy hiệu: %v", got)
	}

	productID := products[0]
	_, list := doList(t, r, "GET", fmt.Sprintf("/api/products/%d/feedbacks", productID), "")
	if len(list[0]["user_badges"].([]any)) != 2 {
		t.Fatalf("danh sách góp ý phải kèm huy hiệu người viết: %v", list[0]["user_badges"])
	}
}

func TestTop3WeekBadgeOnlyForEndedWeeks(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "a@test.com", "A")
	voter := registerUser(t, r, "v@test.com", "V")
	authorID := userIDOf(t, r, author)
	productID := newProduct(t, r, author, "P", "")
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", productID), voter, nil)
	hasTop3 := func() bool {
		_, p := doJSON(t, r, "GET", fmt.Sprintf("/api/users/%d", authorID), "", nil)
		for _, b := range p["badges"].([]any) {
			if b.(map[string]any)["code"] == "top3_week" {
				return true
			}
		}
		return false
	}
	if hasTop3() {
		t.Fatal("tuần này chưa kết thúc, chưa được huy hiệu Top 3 tuần")
	}
	db.Exec(context.Background(), `UPDATE votes SET created_at = now() - INTERVAL '7 days'`)
	if !hasTop3() {
		t.Fatal("vào top 3 tuần trước phải có huy hiệu Top 3 tuần")
	}
}

func TestContributorLeaderboard(t *testing.T) {
	r, author, _, productID, feedbackID := setupFeedback(t)
	doJSON(t, r, "PUT", fmt.Sprintf("/api/feedbacks/%d/status", feedbackID), author, map[string]string{"status": "done"})
	// Tác giả tự góp ý cho sản phẩm của mình thì không lên bảng.
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", productID), author,
		map[string]any{"rating": 5, "content": "Tự khen sản phẩm"})

	code, list := doList(t, r, "GET", "/api/leaderboard/contributors", "")
	if code != 200 || len(list) != 1 || list[0]["name"] != "Tester" || list[0]["points"] != float64(12) {
		t.Fatalf("chỉ Tester với 12 điểm: %d %v", code, list)
	}
}

// userIDOf đọc id người dùng từ token.
func userIDOf(t *testing.T, r *gin.Engine, token string) int {
	t.Helper()
	_, me := doJSON(t, r, "GET", "/api/auth/me", token, nil)
	return int(me["id"].(float64))
}
