package main

import (
	"fmt"
	"testing"
)

func TestVoteToggle(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "author@test.com", "Author")
	fan := registerUser(t, r, "fan@test.com", "Fan")
	id := newProduct(t, r, author, "P", "")
	path := fmt.Sprintf("/api/products/%d/vote", id)

	code, res := doJSON(t, r, "POST", path, fan, nil)
	if code != 200 || res["voted"] != true || res["votes"] != float64(1) {
		t.Fatalf("vote lần 1 phải voted=true votes=1: %d %v", code, res)
	}
	_, p := doJSON(t, r, "GET", fmt.Sprintf("/api/products/%d", id), fan, nil)
	if p["votes"] != float64(1) || p["voted"] != true {
		t.Fatalf("sản phẩm phải có votes=1 voted=true: %v", p)
	}
	_, res = doJSON(t, r, "POST", path, fan, nil)
	if res["voted"] != false || res["votes"] != float64(0) {
		t.Fatalf("vote lần 2 phải bỏ vote: %v", res)
	}
}

func TestAuthorCanVoteOwnProductOnce(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "author@test.com", "Author")
	id := newProduct(t, r, author, "P", "")
	path := fmt.Sprintf("/api/products/%d/vote", id)

	code, res := doJSON(t, r, "POST", path, author, nil)
	if code != 200 || res["votes"] != float64(1) {
		t.Fatalf("tác giả phải vote được sản phẩm của mình: %d %v", code, res)
	}
}

func TestVoteNeedsLoginAndProduct(t *testing.T) {
	r := newTestServer(t)
	token := registerUser(t, r, "a@test.com", "A")
	if code, _ := doJSON(t, r, "POST", "/api/products/1/vote", "", nil); code != 401 {
		t.Errorf("chưa đăng nhập phải 401, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", "/api/products/999/vote", token, nil); code != 404 {
		t.Errorf("sản phẩm không tồn tại phải 404, nhận %d", code)
	}
}

func TestListSortTopAndVotedFlag(t *testing.T) {
	r := newTestServer(t)
	author := registerUser(t, r, "author@test.com", "Author")
	fan := registerUser(t, r, "fan@test.com", "Fan")
	newProduct(t, r, author, "Old", "")
	popular := newProduct(t, r, author, "Popular", "")
	newProduct(t, r, author, "New", "")
	exemptAll(t)
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/vote", popular), fan, nil)

	_, list := doList(t, r, "GET", "/api/products?sort=top", fan)
	if list[0]["title"] != "Popular" || list[0]["voted"] != true {
		t.Fatalf("sort=top phải đưa sản phẩm nhiều vote lên đầu và voted=true: %v", list[0])
	}
	_, list = doList(t, r, "GET", "/api/products?sort=top", "")
	if list[0]["voted"] != false {
		t.Fatalf("khách chưa đăng nhập phải voted=false: %v", list[0])
	}
	_, list = doList(t, r, "GET", "/api/products", "")
	if list[0]["title"] != "New" {
		t.Fatalf("mặc định phải sắp mới nhất trước: %v", list[0])
	}
}
