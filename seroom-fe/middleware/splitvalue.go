package middleware

import "strings"

func SplitValue(value string, sep string) []string {
	// Memisahkan nilai berdasarkan separator
	parts := strings.Split(value, sep)
	return parts
}
