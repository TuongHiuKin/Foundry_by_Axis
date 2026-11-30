package main

import (
	"fmt"
	"testing"
)

func TestMissionsSaveAnswerAndUpdate(t *testing.T) {
	r, author, tester, productID, _ := setupFeedback(t)
	path := fmt.Sprintf("/api/products/%d/missions", productID)

	code, _ := doRaw(t, r, "PUT", path, author, map[string]any{"missions": []map[string]string{
		{"title": "Đăng ký tài khoản", "question": "Bước nào khó nhất?"},
		{"title": "Tạo một ghi chú"},
	}})
	if code != 200 {
		t.Fatalf("tác giả lưu nhiệm vụ phải 200, nhận %d", code)
	}
	_, list := doList(t, r, "GET", path, tester)
	if len(list) != 2 || list[0]["title"] != "Đăng ký tài khoản" || list[0]["my_answer"] != "" {
		t.Fatalf("phải có 2 nhiệm vụ theo thứ tự: %v", list)
	}
	missionID := int(list[0]["id"].(float64))
	answer := fmt.Sprintf("/api/missions/%d/answers", missionID)

	if code, _ := doJSON(t, r, "POST", answer, tester, map[string]string{"answer": "Bước nhập OTP"}); code != 200 {
		t.Fatalf("trả lời nhiệm vụ phải 200, nhận %d", code)
	}
	doJSON(t, r, "POST", answer, tester, map[string]string{"answer": "Bước chọn ảnh đại diện"})

	_, list = doList(t, r, "GET", path, tester)
	if list[0]["answer_count"] != float64(1) || list[0]["my_answer"] != "Bước chọn ảnh đại diện" {
		t.Fatalf("trả lời lại phải cập nhật chứ không tạo thêm: %v", list[0])
	}
	items, _ := notificationsOf(t, r, author)
	missionNotes := 0
	for _, it := range items {
		if it.(map[string]any)["type"] == "mission" {
			missionNotes++
		}
	}
	if missionNotes != 1 {
		t.Fatalf("tác giả chỉ nhận 1 thông báo cho lần trả lời đầu: %v", items)
	}

	// Sửa tên nhiệm vụ không làm mất câu trả lời.
	doRaw(t, r, "PUT", path, author, map[string]any{"missions": []map[string]string{{"title": "Đăng ký bằng email"}}})
	_, answers := doList(t, r, "GET", path+"/answers", author)
	if len(answers) != 1 || answers[0]["mission_title"] != "Đăng ký bằng email" || answers[0]["user_name"] != "Tester" {
		t.Fatalf("câu trả lời phải còn sau khi sửa nhiệm vụ: %v", answers)
	}
	_, list = doList(t, r, "GET", path, "")
	if len(list) != 1 {
		t.Fatalf("bỏ bớt nhiệm vụ thì danh sách phải ngắn lại: %v", list)
	}
}

func TestMissionLimitsAndPermissions(t *testing.T) {
	r, author, tester, productID, _ := setupFeedback(t)
	path := fmt.Sprintf("/api/products/%d/missions", productID)
	four := []map[string]string{{"title": "1"}, {"title": "2"}, {"title": "3"}, {"title": "4"}}
	if code, _ := doJSON(t, r, "PUT", path, author, map[string]any{"missions": four}); code != 400 {
		t.Errorf("nhiệm vụ thứ 4 phải 400, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "PUT", path, author, map[string]any{"missions": []map[string]string{{"title": " "}}}); code != 400 {
		t.Errorf("nhiệm vụ không tên phải 400, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "PUT", path, tester, map[string]any{"missions": four[:1]}); code != 403 {
		t.Errorf("người khác sửa nhiệm vụ phải 403, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "GET", path+"/answers", tester, nil); code != 403 {
		t.Errorf("người khác xem câu trả lời phải 403, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", "/api/missions/999/answers", tester, map[string]string{"answer": "x"}); code != 404 {
		t.Errorf("nhiệm vụ không tồn tại phải 404, nhận %d", code)
	}
	doRaw(t, r, "PUT", path, author, map[string]any{"missions": four[:1]})
	_, list := doList(t, r, "GET", path, "")
	answer := fmt.Sprintf("/api/missions/%v/answers", list[0]["id"])
	if code, _ := doJSON(t, r, "POST", answer, tester, map[string]string{"answer": ""}); code != 400 {
		t.Errorf("câu trả lời rỗng phải 400, nhận %d", code)
	}
	if code, _ := doJSON(t, r, "POST", answer, "", map[string]string{"answer": "x"}); code != 401 {
		t.Errorf("chưa đăng nhập phải 401, nhận %d", code)
	}
}
