package main

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// Link chia sẻ Google Drive có dạng .../file/d/<ID>/view hoặc ...?id=<ID>.
var driveFilePath = regexp.MustCompile(`^/file/d/([A-Za-z0-9_-]+)`)
var driveID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var errImageURL = errors.New("Link ảnh phải là link https:// (ví dụ link chia sẻ Google Drive)")

// normalizeImageURL kiểm tra link ảnh và đổi link chia sẻ Google Drive sang link ảnh xem được trong thẻ <img>.
// Link rỗng nghĩa là không có ảnh. Chỉ nhận https để tránh link javascript: hay http không an toàn.
func normalizeImageURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", errImageURL
	}
	if u.Host == "drive.google.com" {
		id := ""
		if m := driveFilePath.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		} else if q := u.Query().Get("id"); driveID.MatchString(q) {
			id = q
		}
		if id != "" {
			return "https://drive.google.com/thumbnail?id=" + id + "&sz=w800", nil
		}
	}
	return raw, nil
}
