package main

// Đăng nhập bằng Google (Google Identity Services).
// Web hiện nút "Đăng nhập bằng Google"; Google trả về một ID token (JWT do Google ký).
// Server gửi token đó sang Google để kiểm tra, rồi đăng nhập vào tài khoản có cùng email
// (tạo tài khoản mới nếu chưa có). Chỉ cần GOOGLE_CLIENT_ID, không cần client secret.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

var (
	googleClientID string // bỏ trống thì tắt đăng nhập Google
	// Địa chỉ Google dùng để kiểm tra ID token; test đổi sang server giả.
	googleTokenInfoURL = "https://oauth2.googleapis.com/tokeninfo"
	googleClient       = &http.Client{Timeout: 10 * time.Second}
)

// googleConfig cho web biết client ID (rỗng nghĩa là chưa bật đăng nhập Google).
func googleConfig(c *gin.Context) {
	c.JSON(200, gin.H{"client_id": googleClientID})
}

type googleInput struct {
	Credential string `json:"credential" binding:"required"`
}

// Thông tin Google trả về khi kiểm tra token. Các giá trị đều là chuỗi.
type googleTokenInfo struct {
	Aud           string `json:"aud"`
	Iss           string `json:"iss"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
}

func googleLogin(c *gin.Context) {
	if googleClientID == "" {
		c.JSON(400, gin.H{"error": "Đăng nhập bằng Google chưa được bật"})
		return
	}
	var in googleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": "Thiếu thông tin đăng nhập Google"})
		return
	}

	info, err := verifyGoogleToken(in.Credential)
	if err != nil {
		c.JSON(401, gin.H{"error": "Không xác minh được tài khoản Google, vui lòng thử lại"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(info.Email))
	name := strings.TrimSpace(info.Name)
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}

	// Email đã có tài khoản (kể cả đăng ký bằng mật khẩu) thì đăng nhập luôn vào tài khoản đó,
	// vì Google đã xác nhận người này sở hữu email.
	var u User
	err = db.QueryRow(c,
		`SELECT id, email, name, role, created_at FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.CreatedAt)
	if err == nil {
		sendToken(c, u)
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		serverError(c, err)
		return
	}

	role := "user"
	if adminEmail != "" && strings.EqualFold(email, adminEmail) {
		role = "admin"
	}
	// password_hash rỗng: không bao giờ khớp bcrypt, nên tài khoản này chỉ đăng nhập được bằng Google.
	// ON CONFLICT phòng trường hợp hai lần đăng nhập cùng lúc: lấy lại tài khoản vừa tạo.
	err = db.QueryRow(c,
		`INSERT INTO users (email, password_hash, name, role)
		 VALUES ($1, '', $2, $3)
		 ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email
		 RETURNING id, email, name, role, created_at`,
		email, name, role,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.CreatedAt)
	if err != nil {
		serverError(c, err)
		return
	}
	sendToken(c, u)
}

// verifyGoogleToken hỏi Google xem ID token có thật, còn hạn và cấp cho đúng ứng dụng của mình không.
func verifyGoogleToken(token string) (googleTokenInfo, error) {
	var info googleTokenInfo
	resp, err := googleClient.Get(googleTokenInfoURL + "?id_token=" + url.QueryEscape(token))
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return info, errors.New("google từ chối token")
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return info, err
	}
	if info.Aud != googleClientID {
		return info, errors.New("token không dành cho ứng dụng này")
	}
	if info.Iss != "accounts.google.com" && info.Iss != "https://accounts.google.com" {
		return info, errors.New("token không do Google cấp")
	}
	if info.Email == "" || info.EmailVerified != "true" {
		return info, errors.New("email google chưa xác minh")
	}
	return info, nil
}
