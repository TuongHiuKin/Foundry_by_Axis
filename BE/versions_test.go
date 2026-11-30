package main

import (
	"fmt"
	"testing"
)

func TestCreateVersionMarksFeedbackDoneAndNotifies(t *testing.T) {
	r, author, tester, productID, feedbackID := setupFeedback(t)
	path := fmt.Sprintf("/api/products/%d/versions", productID)

	code, res := doJSON(t, r, "POST", path, author, map[string]any{
		"version": "v1.1", "notes": "Đổi màu nút đăng nhập", "feedback_ids": []int{feedbackID},
	})
	if code != 201 {
		t.Fatalf("tác giả đăng phiên bản phải 201, nhận %d %v", code, res)
	}

	_, list := doList(t, r, "GET", path, "")
	if len(list) != 1 || list[0]["version"] != "v1.1" {
		t.Fatalf("phải có 1 phiên bản v1.1: %v", list)
	}
	linked := list[0]["feedbacks"].([]any)
	if len(linked) != 1 || linked[0].(map[string]any)["user_name"] != "Tester" {
		t.Fatalf("phiên bản phải gắn góp ý của Tester: %v", linked)
	}

	_, fb := doList(t, r, "GET", fmt.Sprintf("/api/products/%d/feedbacks", productID), "")
	if fb[0]["status"] != "done" {
		t.Fatalf("góp ý được gắn phải chuyển sang done: %v", fb[0])
	}
	items, unread := notificationsOf(t, r, tester)
	if unread != 1 || items[0].(map[string]any)["message"] != "Góp ý của bạn trên sản phẩm P đã được sửa trong phiên bản v1.1" {
		t.Fatalf("người góp ý phải nhận thông báo phiên bản: %v", items)
	}
}

func TestVersionRatingCountsFeedbackAfterRelease(t *testing.T) {
	r, author, tester, productID, _ := setupFeedback(t)
	path := fmt.Sprintf("/api/products/%d/versions", productID)
	doJSON(t, r, "POST", path, author, map[string]any{"version": "v1.0"})

	other := registerUser(t, r, "other@test.com", "Other")
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", productID), other,
		map[string]any{"rating": 2, "content": "Vẫn còn chậm"})
	_ = tester

	_, list := doList(t, r, "GET", path, "")
	if list[0]["feedback_count"] != float64(1) || list[0]["avg_rating"] != float64(2) {
		t.Fatalf("chỉ tính góp ý viết sau khi phát hành: %v", list[0])
	}
}

func TestVersionPermissionsAndValidation(t *testing.T) {
	r, author, tester, productID, feedbackID := setupFeedback(t)
	path := fmt.Sprintf("/api/products/%d/versions", productID)

	if code, _ := doJSON(t, r, "POST", path, tester, map[string]any{"version": "v2"}); code != 403 {
		t.Errorf("người khác đăng phiên bản phải 403, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", path, author, map[string]any{"version": " "}); code != 400 {
		t.Errorf("thiếu tên phiên bản phải 400, nhận %d", code)
	}
	otherProduct := newProduct(t, r, author, "Q", "")
	code, _ := doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/versions", otherProduct), author,
		map[string]any{"version": "v1", "feedback_ids": []int{feedbackID}})
	if code != 400 {
		t.Errorf("gắn góp ý của sản phẩm khác phải 400, nhận %d", code)
	}
	_, list := doList(t, r, "GET", fmt.Sprintf("/api/products/%d/versions", otherProduct), "")
	if len(list) != 0 {
		t.Errorf("sản phẩm chưa có phiên bản phải trả []: %v", list)
	}
}
