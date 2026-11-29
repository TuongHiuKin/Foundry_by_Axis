package main

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// ageProduct đẩy thời điểm đăng sản phẩm về quá khứ để không bị ẩn số vote.
func ageProduct(t *testing.T, productID int) {
	t.Helper()
	if _, err := db.Exec(context.Background(),
		`UPDATE products SET created_at = now() - INTERVAL '30 days' WHERE id = $1`, productID); err != nil {
		t.Fatal(err)
	}
}

func TestParseWeek(t *testing.T) {
	start, ok := parseWeek("2026-W49")
	if !ok || start.Format("2006-01-02 15:04 -07:00") != "2026-11-30 00:00 +07:00" {
		t.Fatalf("2026-W49 phải bắt đầu thứ Hai 30/11 giờ Việt Nam, nhận %v %v", start, ok)
	}
	for _, bad := range []string{"abc", "2026-W60", "2026-W1", "2025-W53"} {
		if _, ok := parseWeek(bad); ok {
			t.Errorf("%q phải bị từ chối", bad)
		}
	}
	// 23:30 Chủ nhật giờ UTC đã là thứ Hai giờ Việt Nam.
	sunday := time.Date(2026, 11, 29, 17, 30, 0, 0, time.UTC)
	if weekName(weekStart(sunday)) != "2026-W49" {
		t.Errorf("tuần phải tính theo giờ Việt Nam, nhận %s", weekName(weekStart(sunday)))
	}
}

func TestLeaderboardCountsOnlyThisWeekVotes(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "a@test.com", "A")
	v1 := registerUser(t, r, "v1@test.com", "V1")
	v2 := registerUser(t, r, "v2@test.com", "V2")
	old := newProduct(t, r, author, "Cũ", "")
	fresh := newProduct(t, r, author, "Mới", "")
	ageProduct(t, old)
	ageProduct(t, fresh)

	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", old), v1, nil)
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", old), v2, nil)
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", fresh), v1, nil)
	// 2 vote của sản phẩm "Cũ" là từ tuần trước.
	db.Exec(context.Background(), `UPDATE votes SET created_at = now() - INTERVAL '7 days' WHERE product_id = $1`, old)

	code, res := doJSON(t, r, "GET", "/api/leaderboard/products", "", nil)
	if code != 200 || res["is_current"] != true {
		t.Fatalf("phải trả tuần hiện tại: %d %v", code, res)
	}
	items := res["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("chỉ sản phẩm có vote tuần này được xếp hạng: %v", items)
	}
	first := items[0].(map[string]any)
	if first["product"].(map[string]any)["title"] != "Mới" || first["week_votes"] != float64(1) || first["rank"] != float64(1) {
		t.Fatalf("hạng 1 phải là Mới với 1 vote: %v", first)
	}

	code, res = doJSON(t, r, "GET", "/api/leaderboard/products?week="+res["prev_week"].(string), "", nil)
	items = res["items"].([]any)
	if code != 200 || len(items) != 1 || items[0].(map[string]any)["week_votes"] != float64(2) {
		t.Fatalf("tuần trước phải có Cũ với 2 vote: %d %v", code, res)
	}
}

func TestLeaderboardSkipsHiddenAndHidesFreshVotes(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "a@test.com", "A")
	admin := registerUser(t, r, "admin@test.com", "Admin")
	hidden := newProduct(t, r, author, "Bị ẩn", "")
	fresh := newProduct(t, r, author, "Vừa đăng", "")
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", hidden), admin, nil)
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", fresh), admin, nil)
	doJSON(t, r, "POST", fmt.Sprintf("/api/admin/products/%d/hide", hidden), admin, nil)

	_, res := doJSON(t, r, "GET", "/api/leaderboard/products", "", nil)
	items := res["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("sản phẩm bị ẩn không được xếp hạng: %v", items)
	}
	first := items[0].(map[string]any)
	if first["votes_hidden"] != true || first["week_votes"] != float64(0) {
		t.Fatalf("sản phẩm chưa đủ 4 giờ phải ẩn số vote: %v", first)
	}
}

func TestLeaderboardRejectsBadWeek(t *testing.T) {
	r := newTestServer(t)
	if code, _ := doJSON(t, r, "GET", "/api/leaderboard/products?week=tuan-nay", "", nil); code != 400 {
		t.Errorf("tuần sai phải 400, nhận %d", code)
	}
}
