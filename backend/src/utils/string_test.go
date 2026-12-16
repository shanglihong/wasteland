package utils

import "testing"

func TestStringValidators(t *testing.T) {
	t.Parallel()

	if HasWhitespace("abc") || !HasWhitespace("a b") || !HasWhitespace("a\tb") {
		t.Fatal("HasWhitespace behavior mismatch")
	}
	if HasControlRune("abc") || !HasControlRune("a\nb") || !HasControlRune("a\x00b") {
		t.Fatal("HasControlRune behavior mismatch")
	}
	if HasWhitespaceOrControl("abc_123") || !HasWhitespaceOrControl("abc def") || !HasWhitespaceOrControl("abc\r\n") {
		t.Fatal("HasWhitespaceOrControl behavior mismatch")
	}

	if !IsStrictToken("user_123", 64) {
		t.Fatal("expected valid token")
	}
	if !IsStrictToken("wasteland:reading:progress:", 0) {
		t.Fatal("expected valid unlimited token")
	}
	if IsStrictToken("", 64) || IsStrictToken("has space", 64) || IsStrictToken("has\nctrl", 64) || IsStrictToken("toolong", 4) {
		t.Fatal("expected invalid tokens to be rejected")
	}
}
