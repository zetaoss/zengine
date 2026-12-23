// Package label makes short display texts for social accounts.
package label

import (
	"strings"
	"unicode"
)

const maxLen = 80

// First returns the first candidate that is not empty, without control or format characters
// (which could reorder the text around it) and cut to a length that fits a confirmation.
func First(candidates ...string) string {
	for _, c := range candidates {
		c = strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.In(r, unicode.Cc, unicode.Cf) {
				return -1
			}
			return r
		}, c))
		if r := []rune(c); len(r) > maxLen {
			c = string(r[:maxLen])
		}
		if c != "" {
			return c
		}
	}
	return ""
}

// MaskEmail keeps at most the first two characters of the local part, and never all of it.
func MaskEmail(email string) string {
	email = strings.TrimSpace(email)
	at := strings.LastIndex(email, "@")
	if at < 1 || at == len(email)-1 {
		return ""
	}
	local := []rune(email[:at])
	return string(local[:min(2, len(local)-1)]) + "***" + email[at:]
}
