package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestBadgeShowsVotes(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "author@test.com", "Author")
	fan := registerUser(t, r, "fan@test.com", "Fan")
	id := newProduct(t, r, author, "P", "")
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", id), fan, nil)

	code, raw := doRaw(t, r, "GET", fmt.Sprintf("/api/products/%d/badge.svg", id), "", nil)
	if code != 200 {
		t.Fatalf("huy hiệu phải trả 200: %d %s", code, raw)
	}
	svg := string(raw)
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "Featured on Foundry") || !strings.Contains(svg, "▲ 1") {
		t.Fatalf("SVG phải có chữ Featured on Foundry và số vote: %s", svg)
	}
}

func TestBadgeHiddenOrMissingProduct(t *testing.T) {
	r := newTestServer(t)
	code, _ := doRaw(t, r, "GET", "/api/products/999/badge.svg", "", nil)
	if code != 404 {
		t.Fatalf("sản phẩm không tồn tại phải 404, nhận %d", code)
	}
	admin := registerUser(t, r, "admin@test.com", "Admin")
	id := newProduct(t, r, admin, "P", "")
	doJSON(t, r, "POST", fmt.Sprintf("/api/admin/products/%d/hide", id), admin, nil)
	code, _ = doRaw(t, r, "GET", fmt.Sprintf("/api/products/%d/badge.svg", id), "", nil)
	if code != 404 {
		t.Fatalf("sản phẩm bị ẩn phải 404, nhận %d", code)
	}
}
