package auth

import "testing"

func TestNormalizePhone(t *testing.T) {
	ok := map[string]string{
		"09123456789":      "09123456789",
		"۰۹۱۲۳۴۵۶۷۸۹":      "09123456789",
		"+98 912 345 6789": "09123456789",
		"989123456789":     "09123456789",
		"00989123456789":   "09123456789",
		"9123456789":       "09123456789",
		"0912-345-6789":    "09123456789",
	}
	for in, want := range ok {
		got, err := NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "12345", "02112345678", "091234567890"} {
		if _, err := NormalizePhone(in); err == nil {
			t.Errorf("NormalizePhone(%q) should fail", in)
		}
	}
}

func TestPassword(t *testing.T) {
	h, err := HashPassword("گذرواژه-امن-۱۲۳")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "گذرواژه-امن-۱۲۳") {
		t.Error("correct password rejected")
	}
	if CheckPassword(h, "wrong") || CheckPassword("garbage", "x") {
		t.Error("wrong password accepted")
	}
}
