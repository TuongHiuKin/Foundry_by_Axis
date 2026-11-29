package main

import "testing"

func TestNormalizeImageURL(t *testing.T) {
	thumb := "https://drive.google.com/thumbnail?id=1AbC_d-9&sz=w800"
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"", "", true},
		{"https://drive.google.com/file/d/1AbC_d-9/view?usp=sharing", thumb, true},
		{"https://drive.google.com/open?id=1AbC_d-9", thumb, true},
		{"https://drive.google.com/uc?export=view&id=1AbC_d-9", thumb, true},
		{"  https://i.imgur.com/a.png ", "https://i.imgur.com/a.png", true},
		{"http://example.com/a.png", "", false},
		{"javascript:alert(1)", "", false},
		{"not a url", "", false},
	}
	for _, c := range cases {
		got, err := normalizeImageURL(c.in)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("normalizeImageURL(%q) = %q, %v; muốn %q ok=%v", c.in, got, err, c.want, c.ok)
		}
	}
}
