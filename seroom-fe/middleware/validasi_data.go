package middleware

import (
	"fmt"
	"net"
	"regexp"
	"strings"

	"starter-frontend/helpers"
)

// Validasi email lengkap (regex + domain + typo + MX)
func ValidateEmail(email string) error {
	if email == "" {
		return nil // boleh kosong
	}

	// Format dasar email
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("format email tidak valid")
	}

	// Pisahkan domain
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return fmt.Errorf("email tidak valid (tidak ada domain)")
	}

	domain := strings.ToLower(parts[1])

	// Domain populer + kampus
	commonDomains := []string{
		"gmail.com", "yahoo.com", "hotmail.com", "outlook.com",
		"icloud.com", "aol.com", "live.com", "msn.com",
		// TODO (magang): tambahkan domain kampus/instansi di sini
	}

	// Cek typo domain (Levenshtein)
	for _, validDomain := range commonDomains {
		dist := helpers.LevenshteinDistance(domain, validDomain)
		if dist > 0 && dist <= 2 && domain != validDomain {
			return fmt.Errorf("domain email '%s' tampaknya salah ketik, apakah maksud Anda '%s'?", domain, validDomain)
		}
	}

	// Cek domain punya MX record (server email)
	mxRecords, err := net.LookupMX(domain)
	if err != nil || len(mxRecords) == 0 {
		return fmt.Errorf("domain email '%s' tidak valid atau tidak memiliki MX record", domain)
	}

	return nil
}

// Validasi dan normalisasi nomor HP
func ValidateAndNormalizePhone(noHP string) (string, error) {
	noHP = strings.TrimSpace(noHP)
	noHP = strings.TrimPrefix(noHP, "+") // hilangkan tanda +

	if noHP == "" {
		return "", nil
	}

	if strings.HasPrefix(noHP, "0") {
		noHP = "62" + noHP[1:]
	} else if strings.HasPrefix(noHP, "8") {
		noHP = "62" + noHP
	} else if strings.HasPrefix(noHP, "62") {
		// sudah benar
	} else {
		return "", fmt.Errorf("nomor HP tidak valid. Harus diawali 08, 8, atau 62")
	}

	return noHP, nil
}
