package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

// GET /api/products/:id/badge.svg
// Huy hiệu "Featured on Foundry" để tác giả nhúng vào README GitHub, CV, portfolio.
// Bên phải huy hiệu là số vote hiện tại. Ảnh chỉ chứa chữ cố định và con số,
// không chứa chữ người dùng nhập nên không cần lo chèn mã vào SVG.
func productBadge(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var hidden bool
	var votes int
	err := db.QueryRow(c,
		`SELECT p.hidden, (SELECT COUNT(*) FROM votes v WHERE v.product_id = p.id)
		 FROM products p WHERE p.id = $1`, id).Scan(&hidden, &votes)
	if err != nil || hidden {
		c.JSON(404, gin.H{"error": "Không tìm thấy sản phẩm"})
		return
	}
	// GitHub lưu đệm ảnh qua proxy camo; để 1 giờ cho số vote không quá cũ.
	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(200, "image/svg+xml; charset=utf-8", []byte(badgeSVG(votes)))
}

// badgeSVG vẽ huy hiệu 2 nửa: trái "Featured on Foundry", phải "▲ <số vote>".
func badgeSVG(votes int) string {
	left := "Featured on Foundry"
	right := fmt.Sprintf("▲ %d", votes)
	// Ước lượng độ rộng chữ: khoảng 6.5px mỗi ký tự cỡ chữ 11px, cộng lề hai bên.
	leftW := len([]rune(left))*13/2 + 16
	rightW := len([]rune(right))*7 + 14
	total := leftW + rightW
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="%s: %s">
<title>%s: %s</title>
<linearGradient id="s" x2="0" y2="100%%"><stop offset="0" stop-color="#bbb" stop-opacity=".1"/><stop offset="1" stop-opacity=".1"/></linearGradient>
<clipPath id="r"><rect width="%d" height="20" rx="3" fill="#fff"/></clipPath>
<g clip-path="url(#r)">
<rect width="%d" height="20" fill="#1f2937"/>
<rect x="%d" width="%d" height="20" fill="#315cf5"/>
<rect width="%d" height="20" fill="url(#s)"/>
</g>
<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" font-size="11">
<text x="%d" y="14">%s</text>
<text x="%d" y="14">%s</text>
</g>
</svg>`,
		total, left, right, left, right,
		total, leftW, leftW, rightW, total,
		leftW/2, left, leftW+rightW/2, right)
}
