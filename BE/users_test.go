package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestPublicProfile(t *testing.T) {
	r, author, tester, _, feedbackID := setupFeedback(t)
	admin := registerUser(t, r, "admin@test.com", "Admin")
	hidden := newProduct(t, r, author, "An", "")
	doJSON(t, r, "POST", fmt.Sprintf("/api/admin/products/%d/hide", hidden), admin, nil)
	doJSON(t, r, "PUT", fmt.Sprintf("/api/feedbacks/%d/status", feedbackID), author, map[string]string{"status": "done"})

	code, raw := doRaw(t, r, "GET", "/api/users/1", "", nil)
	if code != 200 {
		t.Fatalf("xem hồ sơ phải 200, nhận %d", code)
	}
	if strings.Contains(string(raw), "author@test.com") || strings.Contains(string(raw), "email") {
		t.Fatalf("hồ sơ công khai không được chứa email: %s", raw)
	}
	_, p := doJSON(t, r, "GET", "/api/users/1", "", nil)
	products := p["products"].([]any)
	if p["name"] != "Author" || len(products) != 1 || products[0].(map[string]any)["title"] != "P" {
		t.Fatalf("hồ sơ tác giả phải có 1 sản phẩm không bị ẩn: %v", p)
	}

	_, p = doJSON(t, r, "GET", "/api/users/2", tester, nil)
	if p["feedback_count"] != float64(1) || p["fixed_feedback_count"] != float64(1) {
		t.Fatalf("hồ sơ người góp ý phải đếm 1 góp ý, 1 đã sửa: %v", p)
	}
	if code, _ := doJSON(t, r, "GET", "/api/users/999", "", nil); code != 404 {
		t.Fatalf("người dùng không tồn tại phải 404, nhận %d", code)
	}
}

func TestUpdateProfileWithDriveAvatar(t *testing.T) {
	r := newTestServer(t)
	token := registerUser(t, r, "a@test.com", "A")
	code, res := doJSON(t, r, "PUT", "/api/me/profile", token, map[string]string{
		"name": "Kiên", "bio": "Sinh viên làm app",
		"avatar_url": "https://drive.google.com/file/d/1XyZ/view?usp=sharing",
	})
	if code != 200 {
		t.Fatalf("sửa hồ sơ phải 200, nhận %d %v", code, res)
	}
	_, p := doJSON(t, r, "GET", "/api/users/1", "", nil)
	if p["name"] != "Kiên" || p["bio"] != "Sinh viên làm app" ||
		p["avatar_url"] != "https://drive.google.com/thumbnail?id=1XyZ&sz=w800" {
		t.Fatalf("hồ sơ sau khi sửa sai: %v", p)
	}
}

func TestUpdateProfileValidation(t *testing.T) {
	r := newTestServer(t)
	token := registerUser(t, r, "a@test.com", "A")
	if code, _ := doJSON(t, r, "PUT", "/api/me/profile", token, map[string]string{"name": " "}); code != 400 {
		t.Errorf("tên rỗng phải 400, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "PUT", "/api/me/profile", token,
		map[string]string{"name": "A", "avatar_url": "javascript:alert(1)"}); code != 400 {
		t.Errorf("link ảnh không phải https phải 400, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "PUT", "/api/me/profile", "", map[string]string{"name": "A"}); code != 401 {
		t.Errorf("chưa đăng nhập phải 401, nhận %d", code)
	}
}

func TestProductImageDriveLinkIsConverted(t *testing.T) {
	r := newTestServer(t)
	token := registerUser(t, r, "a@test.com", "A")
	code, res := doJSON(t, r, "POST", "/api/products", token, map[string]string{
		"title": "P", "image_url": "https://drive.google.com/file/d/1Img/view",
	})
	if code != 201 {
		t.Fatalf("tạo sản phẩm phải 201: %d %v", code, res)
	}
	_, p := doJSON(t, r, "GET", "/api/products/1", "", nil)
	if p["image_url"] != "https://drive.google.com/thumbnail?id=1Img&sz=w800" {
		t.Fatalf("link Drive phải được đổi sang thumbnail: %v", p["image_url"])
	}
	if code, _ := doJSON(t, r, "PUT", "/api/products/1", token,
		map[string]string{"title": "P", "image_url": "http://a.vn/x.png"}); code != 400 {
		t.Fatalf("link ảnh http phải 400, nhận %d", code)
	}
}
