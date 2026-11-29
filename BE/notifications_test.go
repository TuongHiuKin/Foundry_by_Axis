package main

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
)

// notificationsOf trả về danh sách thông báo và số chưa đọc của một người.
func notificationsOf(t *testing.T, r *gin.Engine, token string) ([]any, float64) {
	t.Helper()
	code, res := doJSON(t, r, "GET", "/api/notifications", token, nil)
	if code != 200 {
		t.Fatalf("lấy thông báo phải 200, nhận %d", code)
	}
	return res["items"].([]any), res["unread"].(float64)
}

func TestNotificationsForFeedbackReplyAndStatus(t *testing.T) {
	r, author, tester, productID, feedbackID := setupFeedback(t)

	// Góp ý mới -> tác giả có 1 thông báo, người góp ý không có gì.
	items, unread := notificationsOf(t, r, author)
	if unread != 1 || len(items) != 1 {
		t.Fatalf("tác giả phải có 1 thông báo góp ý mới: %v", items)
	}
	first := items[0].(map[string]any)
	if first["type"] != "feedback" || first["link"] != fmt.Sprintf("/products/%d", productID) {
		t.Fatalf("thông báo góp ý sai: %v", first)
	}
	if _, n := notificationsOf(t, r, tester); n != 0 {
		t.Fatalf("người góp ý chưa có thông báo, nhận %v", n)
	}

	// Tác giả trả lời -> người góp ý được báo.
	doJSON(t, r, "POST", fmt.Sprintf("/api/feedbacks/%d/replies", feedbackID), author,
		map[string]string{"content": "Cảm ơn bạn"})
	// Tác giả đánh dấu đã sửa -> người góp ý được báo thêm.
	doJSON(t, r, "PUT", fmt.Sprintf("/api/feedbacks/%d/status", feedbackID), author,
		map[string]string{"status": "done"})

	items, unread = notificationsOf(t, r, tester)
	if unread != 2 {
		t.Fatalf("người góp ý phải có 2 thông báo chưa đọc: %v", items)
	}
	latest := items[0].(map[string]any)
	if latest["type"] != "status" || latest["message"] != "Góp ý của bạn trên sản phẩm P được chuyển sang: Đã sửa" {
		t.Fatalf("thông báo trạng thái sai: %v", latest)
	}

	// Người góp ý trả lời lại -> tác giả được báo (tác giả không tự nhận thông báo của mình).
	doJSON(t, r, "POST", fmt.Sprintf("/api/feedbacks/%d/replies", feedbackID), tester,
		map[string]string{"content": "Ổn rồi"})
	if _, n := notificationsOf(t, r, author); n != 2 {
		t.Fatalf("tác giả phải có 2 thông báo chưa đọc, nhận %v", n)
	}
}

func TestReadNotifications(t *testing.T) {
	r, author, tester, _, _ := setupFeedback(t)
	items, _ := notificationsOf(t, r, author)
	id := int(items[0].(map[string]any)["id"].(float64))

	if code, _ := doJSON(t, r, "POST", fmt.Sprintf("/api/notifications/%d/read", id), tester, nil); code != 404 {
		t.Fatalf("đọc thông báo của người khác phải 404, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", fmt.Sprintf("/api/notifications/%d/read", id), author, nil); code != 200 {
		t.Fatalf("đọc thông báo của mình phải 200, nhận %d", code)
	}
	if _, n := notificationsOf(t, r, author); n != 0 {
		t.Fatalf("sau khi đọc phải còn 0 chưa đọc, nhận %v", n)
	}

	// Thêm 1 thông báo rồi đọc tất cả.
	doJSON(t, r, "POST", "/api/feedbacks/1/replies", tester, map[string]string{"content": "Thêm ý"})
	if _, n := notificationsOf(t, r, author); n != 1 {
		t.Fatalf("phải có 1 thông báo mới, nhận %v", n)
	}
	doJSON(t, r, "POST", "/api/notifications/read-all", author, nil)
	if _, n := notificationsOf(t, r, author); n != 0 {
		t.Fatalf("read-all xong phải còn 0, nhận %v", n)
	}
}

func TestNotificationsNeedLogin(t *testing.T) {
	r := newTestServer(t)
	if code, _ := doJSON(t, r, "GET", "/api/notifications", "", nil); code != 401 {
		t.Fatalf("chưa đăng nhập phải 401, nhận %d", code)
	}
}

func TestAuthorNotifiedWhenProductHidden(t *testing.T) {
	r := newTestServer(t)
	admin := registerUser(t, r, "admin@test.com", "Admin")
	author := registerUser(t, r, "author@test.com", "Author")
	id := newProduct(t, r, author, "Spam", "")
	doJSON(t, r, "POST", fmt.Sprintf("/api/admin/products/%d/hide", id), admin, nil)

	items, unread := notificationsOf(t, r, author)
	if unread != 1 || items[0].(map[string]any)["type"] != "hidden" {
		t.Fatalf("tác giả phải được báo sản phẩm bị ẩn: %v", items)
	}
}
