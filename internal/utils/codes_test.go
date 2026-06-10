package utils

import "testing"

func TestNextProfileCode(t *testing.T) {
	cases := []struct {
		name     string
		existing []string
		want     string
	}{
		{"empty", nil, "TG_001"},
		{"sequential", []string{"TG_001", "TG_002"}, "TG_003"},
		{"gaps are not reused", []string{"TG_001", "TG_005"}, "TG_006"},
		{"ignores foreign codes", []string{"TG_002", "ACC_9", "TG_x", "tg_003"}, "TG_003"},
		{"grows past 999", []string{"TG_999"}, "TG_1000"},
		{"unordered", []string{"TG_010", "TG_002", "TG_007"}, "TG_011"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := NextProfileCode(c.existing); got != c.want {
				t.Errorf("NextProfileCode(%v) = %q, want %q", c.existing, got, c.want)
			}
		})
	}
}

func TestValidProfileCode(t *testing.T) {
	for code, want := range map[string]bool{
		"TG_001":  true,
		"TG_1000": true,
		"TG_":     false,
		"tg_001":  false,
		"X_001":   false,
	} {
		if got := ValidProfileCode(code); got != want {
			t.Errorf("ValidProfileCode(%q) = %v, want %v", code, got, want)
		}
	}
}
