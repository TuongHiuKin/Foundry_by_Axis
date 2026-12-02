package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
)

// fakeAI bật một dịch vụ AI giả theo chuẩn chat completions, trả về content cho trước.
// Trả về con trỏ đếm số lần được gọi.
func fakeAI(t *testing.T, status int, content string) *int32 {
	t.Helper()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&calls, 1)
		if req.URL.Path != "/v1/chat/completions" || req.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("gọi sai đường dẫn hoặc thiếu khoá: %s %q", req.URL.Path, req.Header.Get("Authorization"))
		}
		var body struct {
			Model string `json:"model"`
		}
		json.NewDecoder(req.Body).Decode(&body)
		if body.Model != "test-model" {
			t.Errorf("model phải lấy từ cấu hình, nhận %q", body.Model)
		}
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": content}}},
		})
	}))
	t.Cleanup(srv.Close)
	aiBaseURL, aiAPIKey, aiModel = srv.URL+"/v1/", "test-key", "test-model"
	t.Cleanup(func() { aiBaseURL, aiAPIKey, aiModel = "", "", "deepseek-chat" })
	return &calls
}

// productWithFeedbacks tạo sản phẩm có n góp ý (mỗi góp ý của một người khác nhau).
func productWithFeedbacks(t *testing.T, r *gin.Engine, n int) (string, int) {
	t.Helper()
	author := registerUser(t, r, "author@test.com", "Author")
	id := newProduct(t, r, author, "Ứng dụng học từ vựng", "")
	for i := 0; i < n; i++ {
		addFeedback(t, r, id, i)
	}
	return author, id
}

func addFeedback(t *testing.T, r *gin.Engine, id, i int) {
	t.Helper()
	u := registerUser(t, r, fmt.Sprintf("u%d@test.com", i), fmt.Sprintf("U%d", i))
	code, res := doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/feedbacks", id), u,
		map[string]any{"section": "giao diện", "rating": 4, "content": "Giao diện đẹp nhưng tải hơi chậm"})
	if code != 201 {
		t.Fatalf("tạo góp ý thất bại: %d %v", code, res)
	}
}

const goodAIReply = "<think>suy nghĩ...</think>\n```json\n" +
	`{"strengths":["Giao diện đẹp"],"weaknesses":["Tải chậm"],"suggestions":["Nén ảnh","  "]}` + "\n```"

func TestAISummaryDisabledWithoutConfig(t *testing.T) {
	r := newTestServer(t)
	author, id := productWithFeedbacks(t, r, 3)
	path := fmt.Sprintf("/api/products/%d/ai-summary", id)

	code, res := doJSON(t, r, "GET", path, "", nil)
	if code != 200 || res["enabled"] != false || res["summary"] != nil || res["current_feedback_count"] != float64(3) {
		t.Fatalf("chưa cấu hình AI thì enabled=false, summary=null: %d %v", code, res)
	}
	code, _ = doJSON(t, r, "POST", path, author, nil)
	if code != 503 {
		t.Fatalf("chưa cấu hình AI thì POST phải 503, nhận %d", code)
	}
}

func TestAISummaryGenerateAndCache(t *testing.T) {
	r := newTestServer(t)
	calls := fakeAI(t, 200, goodAIReply)
	author, id := productWithFeedbacks(t, r, 3)
	path := fmt.Sprintf("/api/products/%d/ai-summary", id)

	code, res := doJSON(t, r, "POST", path, author, nil)
	if code != 200 {
		t.Fatalf("tóm tắt phải thành công: %d %v", code, res)
	}
	if fmt.Sprint(res["strengths"]) != "[Giao diện đẹp]" || fmt.Sprint(res["suggestions"]) != "[Nén ảnh]" ||
		res["feedback_count"] != float64(3) {
		t.Fatalf("kết quả tóm tắt sai: %v", res)
	}

	// Chưa có góp ý mới: trả bản cũ, không gọi AI lần nữa.
	code, _ = doJSON(t, r, "POST", path, author, nil)
	if code != 200 || atomic.LoadInt32(calls) != 1 {
		t.Fatalf("không có góp ý mới thì không gọi lại AI: %d, gọi %d lần", code, *calls)
	}

	// Ai cũng xem được bản đã lưu.
	code, res = doJSON(t, r, "GET", path, "", nil)
	summary, _ := res["summary"].(map[string]any)
	if code != 200 || res["enabled"] != true || summary == nil || fmt.Sprint(summary["weaknesses"]) != "[Tải chậm]" {
		t.Fatalf("GET phải trả bản tóm tắt đã lưu: %d %v", code, res)
	}

	// Có góp ý mới nhưng vừa tóm tắt chưa tới 5 phút: 429.
	addFeedback(t, r, id, 9)
	code, _ = doJSON(t, r, "POST", path, author, nil)
	if code != 429 || atomic.LoadInt32(calls) != 1 {
		t.Fatalf("tóm tắt lại quá sớm phải 429: %d, gọi %d lần", code, *calls)
	}
}

func TestAISummaryRules(t *testing.T) {
	r := newTestServer(t)
	fakeAI(t, 200, goodAIReply)
	author, id := productWithFeedbacks(t, r, 2)
	path := fmt.Sprintf("/api/products/%d/ai-summary", id)

	code, _ := doJSON(t, r, "POST", path, author, nil)
	if code != 400 {
		t.Fatalf("dưới 3 góp ý phải 400, nhận %d", code)
	}
	stranger := registerUser(t, r, "x@test.com", "X")
	code, _ = doJSON(t, r, "POST", path, stranger, nil)
	if code != 403 {
		t.Fatalf("người lạ không được tóm tắt, phải 403, nhận %d", code)
	}
	code, _ = doJSON(t, r, "POST", path, "", nil)
	if code != 401 {
		t.Fatalf("chưa đăng nhập phải 401, nhận %d", code)
	}
}

func TestAISummaryUpstreamError(t *testing.T) {
	r := newTestServer(t)
	fakeAI(t, 500, "")
	author, id := productWithFeedbacks(t, r, 3)
	code, res := doJSON(t, r, "POST", fmt.Sprintf("/api/products/%d/ai-summary", id), author, nil)
	if code != 502 || !strings.Contains(fmt.Sprint(res["error"]), "AI") {
		t.Fatalf("AI lỗi phải trả 502: %d %v", code, res)
	}
}

func TestParseAISummaryRejectsGarbage(t *testing.T) {
	if _, err := parseAISummary("xin lỗi, tôi không làm được"); err == nil {
		t.Fatal("câu trả lời không có JSON phải báo lỗi")
	}
	if _, err := parseAISummary(`{"strengths":[],"weaknesses":[],"suggestions":[]}`); err == nil {
		t.Fatal("kết quả rỗng phải báo lỗi")
	}
}

func TestAIEndpoint(t *testing.T) {
	defer func() { aiBaseURL = "" }()
	for in, want := range map[string]string{
		"https://ai.example.com/v1":                  "https://ai.example.com/v1/chat/completions",
		"https://ai.example.com/v1/":                 "https://ai.example.com/v1/chat/completions",
		"https://ai.example.com/v1/chat/completions": "https://ai.example.com/v1/chat/completions",
	} {
		aiBaseURL = in
		if got := aiEndpoint(); got != want {
			t.Errorf("aiEndpoint(%q) = %q, muốn %q", in, got, want)
		}
	}
}
