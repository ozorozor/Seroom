package middleware

import "time"

// Konstanta format biar lebih rapi
const (
	FormatShort = "short"
	FormatLong  = "long"
)

var hariID = map[string]string{
	"Sunday":    "Minggu",
	"Monday":    "Senin",
	"Tuesday":   "Selasa",
	"Wednesday": "Rabu",
	"Thursday":  "Kamis",
	"Friday":    "Jumat",
	"Saturday":  "Sabtu",
}

var bulanID = map[string]string{
	"January":   "Januari",
	"February":  "Februari",
	"March":     "Maret",
	"April":     "April",
	"May":       "Mei",
	"June":      "Juni",
	"July":      "Juli",
	"August":    "Agustus",
	"September": "September",
	"October":   "Oktober",
	"November":  "November",
	"December":  "Desember",
}

// FormatWaktuID mengubah waktu ke format Indonesia
// formatType: middleware.FormatShort / middleware.FormatLong
func FormatWaktuID(waktu string, formatType string) string {
	if waktu == "" {
		return ""
	}

	t, err := time.Parse("2006-01-02 15:04:05", waktu)
	if err != nil {
		return waktu
	}

	// Format dasar
	day := t.Format("Monday")
	date := t.Format("02")
	month := t.Format("January")
	year := t.Format("2006")
	jam := t.Format("15:04")

	// Ubah ke Bahasa Indonesia
	hari := hariID[day]
	bulan := bulanID[month]

	switch formatType {
	case FormatShort:
		// contoh: 25 Agustus 2025
		return date + " " + bulan + " " + year
	case FormatLong:
		// contoh: Senin, 25 Agustus 2025 15:30 WIB
		return hari + ", " + date + " " + bulan + " " + year + " - " + jam + " WIB"
	default:
		// fallback ke long
		return hari + ", " + date + " " + bulan + " " + year + " - " + jam + " WIB"
	}
}
