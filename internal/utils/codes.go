package utils

import (
	"fmt"
	"regexp"
	"strconv"
)

var codePattern = regexp.MustCompile(`^TG_(\d+)$`)

// NextProfileCode returns the next sequential profile code (TG_001, TG_002…)
// given the list of codes already in use. Gaps are not reused: the next code
// is always max+1 so that backups/history never get ambiguous.
func NextProfileCode(existing []string) string {
	max := 0
	for _, c := range existing {
		m := codePattern.FindStringSubmatch(c)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err == nil && n > max {
			max = n
		}
	}
	return fmt.Sprintf("TG_%03d", max+1)
}

// ValidProfileCode reports whether a string is a well-formed profile code.
func ValidProfileCode(code string) bool {
	return codePattern.MatchString(code)
}
