package utils

import "testing"

func TestIsValidCookieName(t *testing.T) {
	for _, valid := range []string{"wasteland_session", "sid-1", "a.b_c"} {
		if !IsValidCookieName(valid) {
			t.Errorf("IsValidCookieName(%q) = false, want true", valid)
		}
	}
	for _, invalid := range []string{"", " ", "bad name", "bad;name", "bad=name", "bad\tname", "中文"} {
		if IsValidCookieName(invalid) {
			t.Errorf("IsValidCookieName(%q) = true, want false", invalid)
		}
	}
}
