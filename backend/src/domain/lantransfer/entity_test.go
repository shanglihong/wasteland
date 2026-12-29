package lantransfer

import "testing"

func TestRoomCodeValidationAndGeneration(t *testing.T) {
	if !IsValidRoomCode(NormalizeRoomCode(" a7k9m2 ")) {
		t.Fatal("expected normalized 6-char room code to be valid")
	}
	for _, invalid := range []string{"", "ABC12", "ABC1234", "AB_123", "中文房间码1"} {
		if IsValidRoomCode(invalid) {
			t.Fatalf("IsValidRoomCode(%q) = true, want false", invalid)
		}
	}
	code, err := GenerateRoomCode()
	if err != nil {
		t.Fatalf("GenerateRoomCode() error: %v", err)
	}
	if !IsValidRoomCode(code) {
		t.Fatalf("generated invalid room code %q", code)
	}
}

func TestNormalizeClientIP(t *testing.T) {
	cases := map[string]string{
		"203.0.113.10":        "203.0.113.10",
		"::ffff:203.0.113.10": "203.0.113.10",
		"::1":                 "127.0.0.1",
		"127.0.0.1":           "127.0.0.1",
		"  ":                  "",
	}
	for raw, want := range cases {
		if got := NormalizeClientIP(raw); got != want {
			t.Fatalf("NormalizeClientIP(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestTruncateRunesAndDeviceType(t *testing.T) {
	if got := TruncateRunes("  局域网互传测试设备名称  ", 5); got != "局域网互传" {
		t.Fatalf("TruncateRunes() = %q, want 局域网互传", got)
	}
	if got := NormalizeDeviceType("MOBILE"); got != DeviceMobile {
		t.Fatalf("NormalizeDeviceType(MOBILE) = %q, want mobile", got)
	}
	if got := NormalizeDeviceType("unknown"); got != DeviceDesktop {
		t.Fatalf("NormalizeDeviceType(unknown) = %q, want desktop", got)
	}
}
