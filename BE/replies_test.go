package main

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
)

// setupFeedback tạo tác giả, người góp ý, sản phẩm và 1 góp ý; trả về token và id góp ý.
func setupFeedback(t *testing.T) (r *gin.Engine, author, tester string, productID, feedbackID int) {
	t.Helper()
	r = newTestServer(t)
	author = registerUser(t, r, "author@test.com", "Author")
	tester = registerUser(t, r, "tester@test.com", "Tester")
	productID = newProduct(t, r, author, "P", "")
	doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", productID), tester,
		map[string]any{"rating": 4, "content": "Nút đăng nhập hơi khó thấy"})
	_, list := doList(t, r, "GET", fmt.Sprintf("/api/products/%d/feedbacks", productID), "")
	return r, author, tester, productID, int(list[0]["id"].(float64))
}

func TestAuthorAndTesterReplyBackAndForth(t *testing.T) {
	r, author, tester, productID, feedbackID := setupFeedback(t)
	path := fmt.Sprintf("/api/feedbacks/%d/replies", feedbackID)

	if code, _ := doJSON(t, r, "POST", path, author, map[string]string{"content": "Cảm ơn, mình sẽ đổi màu nút"}); code != 201 {
		t.Fatalf("tác giả trả lời phải 201, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", path, tester, map[string]string{"content": "Đổi sang màu cam là ổn"}); code != 201 {
		t.Fatalf("người góp ý trả lời lại phải 201, nhận %d", code)
	}

	_, list := doList(t, r, "GET", fmt.Sprintf("/api/products/%d/feedbacks", productID), "")
	replies := list[0]["replies"].([]any)
	if len(replies) != 2 {
		t.Fatalf("phải có 2 câu trả lời: %v", replies)
	}
	first, second := replies[0].(map[string]any), replies[1].(map[string]any)
	if first["user_name"] != "Author" || first["is_author"] != true {
		t.Fatalf("câu đầu phải của tác giả: %v", first)
	}
	if second["user_name"] != "Tester" || second["is_author"] != false {
		t.Fatalf("câu sau phải của người góp ý: %v", second)
	}
}

func TestThirdPersonCannotReply(t *testing.T) {
	r, _, _, _, feedbackID := setupFeedback(t)
	other := registerUser(t, r, "other@test.com", "Other")
	code, _ := doJSON(t, r, "POST", fmt.Sprintf("/api/feedbacks/%d/replies", feedbackID), other,
		map[string]string{"content": "Mình chen vào"})
	if code != 403 {
		t.Fatalf("người thứ ba trả lời phải 403, nhận %d", code)
	}
}

func TestReplyValidation(t *testing.T) {
	r, author, _, _, feedbackID := setupFeedback(t)
	path := fmt.Sprintf("/api/feedbacks/%d/replies", feedbackID)
	if code, _ := doJSON(t, r, "POST", path, author, map[string]string{"content": "   "}); code != 400 {
		t.Errorf("nội dung rỗng phải 400, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", "/api/feedbacks/999/replies", author, map[string]string{"content": "Hi"}); code != 404 {
		t.Errorf("góp ý không tồn tại phải 404, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", path, "", map[string]string{"content": "Hi"}); code != 401 {
		t.Errorf("chưa đăng nhập phải 401, nhận %d", code)
	}
}

func TestFeedbackWithoutRepliesHasEmptyList(t *testing.T) {
	r, _, _, productID, _ := setupFeedback(t)
	_, list := doList(t, r, "GET", fmt.Sprintf("/api/products/%d/feedbacks", productID), "")
	if replies, ok := list[0]["replies"].([]any); !ok || len(replies) != 0 {
		t.Fatalf("replies phải là mảng rỗng: %v", list[0]["replies"])
	}
}
