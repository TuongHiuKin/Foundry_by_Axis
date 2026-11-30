package main

import (
	"fmt"
	"testing"
)

func TestNewAuthorHiddenFromHomeUntilThreeFeedbacks(t *testing.T) {
	r := newTestServer(t)
	others := registerUser(t, r, "o@test.com", "Others")
	newbie := registerUser(t, r, "n@test.com", "Newbie")
	targets := []int{}
	for i := 0; i < 3; i++ {
		targets = append(targets, newProduct(t, r, others, fmt.Sprintf("Của người khác %d", i), ""))
	}
	exemptAll(t) // sản phẩm của "Others" coi như bài cũ
	mine := newProduct(t, r, newbie, "Bài của Newbie", "")

	onHome := func() bool {
		_, list := doList(t, r, "GET", "/api/products", "")
		for _, p := range list {
			if p["title"] == "Bài của Newbie" {
				return true
			}
		}
		return false
	}
	if onHome() {
		t.Fatal("tác giả mới chưa góp ý thì chưa lên trang chủ")
	}
	if _, found := doList(t, r, "GET", "/api/products?q=Newbie", ""); len(found) != 1 {
		t.Fatalf("tìm theo tên vẫn phải thấy: %v", found)
	}
	if code, _ := doJSON(t, r, "GET", fmt.Sprintf("/api/products/%d", mine), "", nil); code != 200 {
		t.Fatalf("mở bằng link vẫn phải được, nhận %d", code)
	}

	// Góp ý cho chính sản phẩm của mình không được tính.
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", mine), newbie, map[string]any{"rating": 5, "content": "Tự góp ý"})
	for _, id := range targets[:2] {
		doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", id), newbie, map[string]any{"rating": 4, "content": "Góp ý thật"})
	}
	_, dash := doJSON(t, r, "GET", "/api/me/dashboard", newbie, nil)
	if dash["given_feedbacks"] != float64(2) || dash["unlocked"] != false || len(dash["suggestions"].([]any)) != 1 {
		t.Fatalf("dashboard phải báo 2/3 và gợi ý 1 sản phẩm chưa góp ý: %v", dash)
	}
	if onHome() {
		t.Fatal("mới góp ý 2 sản phẩm khác thì chưa lên trang chủ")
	}

	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", targets[2]), newbie, map[string]any{"rating": 4, "content": "Góp ý thứ ba"})
	if !onHome() {
		t.Fatal("góp ý đủ 3 sản phẩm khác thì phải lên trang chủ")
	}
	_, dash = doJSON(t, r, "GET", "/api/me/dashboard", newbie, nil)
	if dash["unlocked"] != true || len(dash["suggestions"].([]any)) != 0 {
		t.Fatalf("đủ điều kiện thì unlocked=true và không cần gợi ý: %v", dash)
	}
}

func TestAdminProductsSkipFeedbackRule(t *testing.T) {
	r := newTestServer(t)
	admin := registerUser(t, r, "admin@test.com", "Admin")
	newProduct(t, r, admin, "Thông báo của admin", "")
	if _, list := doList(t, r, "GET", "/api/products", ""); len(list) != 1 {
		t.Fatalf("sản phẩm của admin được miễn luật: %v", list)
	}
}
