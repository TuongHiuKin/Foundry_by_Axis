package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeGoogle bật một server giả thay cho Google tokeninfo.
// Token "good-<email>" hợp lệ; token "other-aud" cấp cho ứng dụng khác; còn lại bị từ chối.
func fakeGoogle(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		tok := req.URL.Query().Get("id_token")
		info := map[string]string{"iss": "https://accounts.google.com", "aud": "test-client", "email_verified": "true", "name": "Người Google"}
		switch {
		case tok == "other-aud":
			info["aud"] = "ung-dung-khac"
			info["email"] = "x@gmail.com"
		case len(tok) > 5 && tok[:5] == "good-":
			info["email"] = tok[5:]
		default:
			w.WriteHeader(400)
			return
		}
		json.NewEncoder(w).Encode(info)
	}))
	t.Cleanup(srv.Close)
	oldURL := googleTokenInfoURL
	googleTokenInfoURL, googleClientID = srv.URL, "test-client"
	t.Cleanup(func() { googleTokenInfoURL, googleClientID = oldURL, "" })
}

func TestGoogleConfig(t *testing.T) {
	r := newTestServer(t)
	code, body := doJSON(t, r, "GET", "/api/auth/google/config", "", nil)
	if code != 200 || body["client_id"] != "" {
		t.Fatalf("chưa cấu hình thì client_id rỗng, nhận %d %v", code, body)
	}
	fakeGoogle(t)
	_, body = doJSON(t, r, "GET", "/api/auth/google/config", "", nil)
	if body["client_id"] != "test-client" {
		t.Fatalf("client_id sai: %v", body)
	}
}

func TestGoogleLoginDisabled(t *testing.T) {
	r := newTestServer(t)
	code, _ := doJSON(t, r, "POST", "/api/auth/google", "", map[string]string{"credential": "good-a@gmail.com"})
	if code != 400 {
		t.Fatalf("chưa bật Google thì phải 400, nhận %d", code)
	}
}

func TestGoogleLoginCreatesUser(t *testing.T) {
	r := newTestServer(t)
	fakeGoogle(t)
	code, body := doJSON(t, r, "POST", "/api/auth/google", "", map[string]string{"credential": "good-New@Gmail.com"})
	if code != 200 || body["token"] == nil {
		t.Fatalf("đăng nhập Google lần đầu phải tạo tài khoản, nhận %d %v", code, body)
	}
	u := body["user"].(map[string]any)
	if u["email"] != "new@gmail.com" || u["name"] != "Người Google" || u["role"] != "user" {
		t.Fatalf("thông tin user sai: %v", u)
	}

	// Lần sau vẫn vào đúng tài khoản cũ.
	_, body2 := doJSON(t, r, "POST", "/api/auth/google", "", map[string]string{"credential": "good-new@gmail.com"})
	if body2["user"].(map[string]any)["id"] != u["id"] {
		t.Fatalf("lần hai phải vào cùng tài khoản: %v", body2)
	}

	// Tài khoản tạo bằng Google không đăng nhập được bằng mật khẩu rỗng.
	code, _ = doJSON(t, r, "POST", "/api/auth/login", "", map[string]string{"email": "new@gmail.com", "password": ""})
	if code == 200 {
		t.Fatal("không được đăng nhập bằng mật khẩu rỗng")
	}
}

func TestGoogleLoginLinksExistingAccount(t *testing.T) {
	r := newTestServer(t)
	_, reg := doJSON(t, r, "POST", "/api/auth/register", "", map[string]string{"email": "kien@gmail.com", "password": "secret1", "name": "Kiên"})
	fakeGoogle(t)
	code, body := doJSON(t, r, "POST", "/api/auth/google", "", map[string]string{"credential": "good-kien@gmail.com"})
	if code != 200 {
		t.Fatalf("nhận %d %v", code, body)
	}
	u := body["user"].(map[string]any)
	if u["id"] != reg["user"].(map[string]any)["id"] || u["name"] != "Kiên" {
		t.Fatalf("phải đăng nhập vào tài khoản đã có: %v", u)
	}
	// Mật khẩu cũ vẫn dùng được.
	code, _ = doJSON(t, r, "POST", "/api/auth/login", "", map[string]string{"email": "kien@gmail.com", "password": "secret1"})
	if code != 200 {
		t.Fatalf("mật khẩu cũ phải vẫn dùng được, nhận %d", code)
	}
}

func TestGoogleLoginAdminEmail(t *testing.T) {
	r := newTestServer(t)
	fakeGoogle(t)
	_, body := doJSON(t, r, "POST", "/api/auth/google", "", map[string]string{"credential": "good-admin@test.com"})
	if body["user"].(map[string]any)["role"] != "admin" {
		t.Fatalf("email admin phải thành admin: %v", body)
	}
}

func TestGoogleLoginRejectsBadToken(t *testing.T) {
	r := newTestServer(t)
	fakeGoogle(t)
	for _, tok := range []string{"rac", "other-aud"} {
		code, body := doJSON(t, r, "POST", "/api/auth/google", "", map[string]string{"credential": tok})
		if code != 401 {
			t.Fatalf("token %q phải bị từ chối 401, nhận %d %v", tok, code, body)
		}
	}
}
