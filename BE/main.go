// Điểm bắt đầu của server Foundry.
// Server làm 2 việc:
//  1. Trả API JSON ở các đường dẫn bắt đầu bằng /api
//  2. Trả trang web React (đã build sẵn) cho mọi đường dẫn còn lại
package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Đọc cấu hình từ biến môi trường (environment variables).
	databaseURL := mustEnv("DATABASE_URL")
	jwtSecret = []byte(mustEnv("JWT_SECRET"))
	adminEmail = os.Getenv("ADMIN_EMAIL") // ai đăng ký bằng email này sẽ là admin
	// Tóm tắt góp ý bằng AI (không bắt buộc, xem aisummary.go).
	aiBaseURL = os.Getenv("AI_BASE_URL")
	aiAPIKey = os.Getenv("AI_API_KEY")
	if m := os.Getenv("AI_MODEL"); m != "" {
		aiModel = m
	}
	googleClientID = os.Getenv("GOOGLE_CLIENT_ID") // bỏ trống thì tắt đăng nhập Google
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Kết nối database và tạo bảng nếu chưa có.
	connectDB(databaseURL)
	defer db.Close()

	r := gin.Default()
	setupRoutes(r)
	serveFrontend(r, "./web") // thư mục chứa web React sau khi build

	log.Printf("Server đang chạy ở http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

// setupRoutes khai báo tất cả API của Foundry.
func setupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Tài khoản
	api.POST("/auth/register", register)
	api.POST("/auth/login", login)
	api.GET("/auth/me", requireLogin, me)
	api.GET("/auth/google/config", googleConfig)
	api.POST("/auth/google", googleLogin)

	// Sản phẩm: ai cũng xem được, phải đăng nhập mới đăng/sửa/xoá
	api.GET("/products", optionalLogin, listProducts)
	api.GET("/products/:id", optionalLogin, getProduct)
	api.POST("/products/:id/vote", requireLogin, toggleVote)
	api.POST("/products", requireLogin, createProduct)
	api.PUT("/products/:id", requireLogin, updateProduct)
	api.DELETE("/products/:id", requireLogin, deleteProduct)

	// Góp ý
	api.GET("/products/:id/feedbacks", listFeedbacks)
	api.POST("/products/:id/feedbacks", requireLogin, createFeedback)
	api.POST("/feedbacks/:id/replies", requireLogin, createReply)
	api.PUT("/feedbacks/:id/status", requireLogin, updateFeedbackStatus)

	// Huy hiệu nhúng "Featured on Foundry" và tóm tắt góp ý bằng AI
	api.GET("/products/:id/badge.svg", productBadge)
	api.GET("/products/:id/ai-summary", getAISummary)
	api.POST("/products/:id/ai-summary", requireLogin, createAISummary)

	// Nhật ký cập nhật (changelog)
	api.GET("/products/:id/versions", listVersions)
	api.POST("/products/:id/versions", requireLogin, createVersion)

	// Nhiệm vụ dùng thử
	api.GET("/products/:id/missions", optionalLogin, listMissions)
	api.PUT("/products/:id/missions", requireLogin, saveMissions)
	api.GET("/products/:id/missions/answers", requireLogin, listMissionAnswers)
	api.POST("/missions/:id/answers", requireLogin, answerMission)

	// Bảng xếp hạng
	api.GET("/leaderboard/products", optionalLogin, productLeaderboard)
	api.GET("/leaderboard/contributors", contributorLeaderboard)

	// Báo cáo vi phạm
	api.POST("/reports", requireLogin, createReport)

	// Thông báo trong app
	api.GET("/notifications", requireLogin, listNotifications)
	api.POST("/notifications/read-all", requireLogin, readAllNotifications)
	api.POST("/notifications/:id/read", requireLogin, readNotification)

	// Hồ sơ công khai
	api.GET("/users/:id", optionalLogin, getProfile)
	api.PUT("/me/profile", requireLogin, updateProfile)

	// Dashboard của tác giả
	api.GET("/me/dashboard", requireLogin, authorDashboard)

	// Trang admin: phải đăng nhập và có role = admin
	admin := api.Group("/admin", requireLogin, requireAdmin)
	admin.GET("/stats", adminStats)
	admin.GET("/users", adminListUsers)
	admin.GET("/products", adminListProducts)
	admin.GET("/reports", adminListReports)
	admin.POST("/reports/:id/resolve", adminResolveReport)
	admin.POST("/products/:id/hide", adminSetHidden(true))
	admin.POST("/products/:id/unhide", adminSetHidden(false))
}

func mustEnv(name string) string {
	v := os.Getenv(name)
	if v == "" {
		log.Fatalf("Thiếu biến môi trường %s", name)
	}
	return v
}
