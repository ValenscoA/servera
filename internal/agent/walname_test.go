package agent

import "testing"

func TestWALNames(t *testing.T) {
	for name, want := range map[string]bool{
		"000000010000000D000000C1":                 true,
		"000000010000000D000000C1.gz":              true,
		"000000010000000D000000C1.00000028.backup": true,
		"00000002.history":                         true,
		"000000010000000D000000C1.partial":         true,
		"000000010000000D000000C1.gz.tmp":          false,
		"postgresql.conf":                          false,
	} {
		if walNameRe.MatchString(name) != want {
			t.Errorf("%s: matched %v", name, !want)
		}
	}
	if walBase("000000010000000D000000C1.gz") != "000000010000000D000000C1" {
		t.Error("walBase")
	}
}
