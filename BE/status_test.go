package main

import (
	"fmt"
	"testing"
)

func TestAuthorChangesFeedbackStatus(t *testing.T) {
	r, author, _, productID, feedbackID := setupFeedback(t)
	listPath := fmt.Sprintf("/api/products/%d/feedbacks", productID)

	_, list := doList(t, r, "GET", listPath, "")
	if list[0]["status"] != "new" {
		t.Fatalf("góp ý mới phải có status new: %v", list[0])
	}

	code, _ := doJSON(t, r, "PUT", fmt.Sprintf("/api/feedbacks/%d/status", feedbackID), author,
		map[string]string{"status": "done"})
	if code != 200 {
		t.Fatalf("tác giả đổi trạng thái phải 200, nhận %d", code)
	}
	_, list = doList(t, r, "GET", listPath+"?status=done", "")
	if len(list) != 1 || list[0]["status"] != "done" {
		t.Fatalf("lọc status=done phải ra 1 góp ý đã sửa: %v", list)
	}
	_, list = doList(t, r, "GET", listPath+"?status=new", "")
	if len(list) != 0 {
		t.Fatalf("lọc status=new phải rỗng: %v", list)
	}

	_, dash := doJSON(t, r, "GET", "/api/me/dashboard", author, nil)
	counts := dash["status_counts"].(map[string]any)
	if counts["done"] != float64(1) || counts["new"] != float64(0) {
		t.Fatalf("dashboard đếm theo trạng thái sai: %v", counts)
	}
}

func TestFeedbackStatusPermissionsAndValidation(t *testing.T) {
	r, author, tester, productID, feedbackID := setupFeedback(t)
	path := fmt.Sprintf("/api/feedbacks/%d/status", feedbackID)

	if code, _ := doJSON(t, r, "PUT", path, tester, map[string]string{"status": "done"}); code != 403 {
		t.Errorf("người góp ý đổi trạng thái phải 403, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "PUT", path, author, map[string]string{"status": "xong"}); code != 400 {
		t.Errorf("trạng thái sai phải 400, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "PUT", "/api/feedbacks/999/status", author, map[string]string{"status": "done"}); code != 404 {
		t.Errorf("góp ý không tồn tại phải 404, nhận %d", code)
	}
	if code, _ := doRaw(t, r, "GET", fmt.Sprintf("/api/products/%d/feedbacks?status=xong", productID), "", nil); code != 400 {
		t.Errorf("lọc trạng thái sai phải 400, nhận %d", code)
	}
}
