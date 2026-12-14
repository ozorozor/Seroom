package helpers

import "testing"

func TestFormatDateTime(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"2026-12-11T14:32:00", "11/12/2026 14:32 WIB"},
		{"2026-12-11T14:32", "11/12/2026 14:32 WIB"},
		{"14:32:00", "14:32"},
		{"14:32", "14:32"},
		{"", ""},
	}
	for _, test := range tests {
		if got := FormatDateTime(test.input); got != test.want {
			t.Errorf("FormatDateTime(%q) = %q; want %q", test.input, got, test.want)
		}
	}
}
