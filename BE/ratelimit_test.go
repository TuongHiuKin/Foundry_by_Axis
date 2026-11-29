package main

import (
	"fmt"
	"testing"
)

func TestReportLimitFivePerHour(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "author@test.com", "Author")
	reporter := registerUser(t, r, "rep@test.com", "Rep")
	author2 := registerUser(t, r, "author2@test.com", "Author2")
	// Mỗi ngày một người chỉ đăng được 5 sản phẩm, nên sản phẩm thứ 6 do người khác đăng.
	for i := 0; i < 5; i++ {
		newProduct(t, r, author, fmt.Sprintf("P%d", i), "")
	}
	newProduct(t, r, author2, "P5", "")
	for i := 1; i <= 6; i++ {
		code, _ := doJSON(t, r, "POST", "/api/reports", reporter,
			map[string]any{"product_id": i, "reason": "spam"})
		if i <= 5 && code != 201 {
			t.Fatalf("báo cáo thứ %d phải 201, nhận %d", i, code)
		}
		if i == 6 && code != 429 {
			t.Fatalf("báo cáo thứ 6 trong 1 giờ phải 429, nhận %d", code)
		}
	}
}

func TestDuplicateReportIsRejected(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "author@test.com", "Author")
	reporter := registerUser(t, r, "rep@test.com", "Rep")
	id := newProduct(t, r, author, "P", "")
	body := map[string]any{"product_id": id, "reason": "spam"}

	doJSON(t, r, "POST", "/api/reports", reporter, body)
	if code, _ := doJSON(t, r, "POST", "/api/reports", reporter, body); code != 409 {
		t.Fatalf("báo cáo trùng phải 409, nhận %d", code)
	}
}

func TestProductLimitFivePerDay(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "author@test.com", "Author")
	for i := 0; i < 5; i++ {
		newProduct(t, r, author, fmt.Sprintf("P%d", i), "")
	}
	code, _ := doJSON(t, r, "POST", "/api/products", author, map[string]string{"title": "P6"})
	if code != 429 {
		t.Fatalf("sản phẩm thứ 6 trong ngày phải 429, nhận %d", code)
	}
}
