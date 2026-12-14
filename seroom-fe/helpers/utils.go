package helpers

import "time"

// Inc dipakai di template untuk nomor urut: {{ inc $i }}
func Inc(i int) int { return i + 1 }

func FormatDateTime(value string) string {
	for _, layout := range []string{
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"15:04:05",
		"15:04",
	} {
		parsed, err := time.Parse(layout, value)
		if err != nil {
			continue
		}
		if layout[:2] == "15" {
			return parsed.Format("15:04")
		}
		return parsed.Format("02/01/2006 15:04") + " WIB"
	}
	return value
}

// LevenshteinDistance menghitung jarak antara dua string
func LevenshteinDistance(a, b string) int {
	la := len(a)
	lb := len(b)

	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	matrix := make([][]int, la+1)
	for i := range matrix {
		matrix[i] = make([]int, lb+1)
		matrix[i][0] = i
	}
	for j := 1; j <= lb; j++ {
		matrix[0][j] = j
	}

	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}

			matrix[i][j] = min(
				matrix[i-1][j]+1,      // penghapusan
				matrix[i][j-1]+1,      // penyisipan
				matrix[i-1][j-1]+cost, // substitusi
			)
		}
	}

	return matrix[la][lb]
}

func min(a, b, c int) int {
	if a < b && a < c {
		return a
	}
	if b < c {
		return b
	}
	return c
}
