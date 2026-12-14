package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ServiceResponse — balasan dari service (backend): {success, message, data}.
type ServiceResponse struct {
	Success    bool            `json:"success"`
	Message    string          `json:"message"`
	Data       json.RawMessage `json:"data"`
	StatusCode int             `json:"-"`
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

// CallServiceAPI memanggil service (URL dari env SERVICE_API_URL).
// body dikirim sebagai JSON; query ditambahkan ke URL.
func CallServiceAPI(c *fiber.Ctx, method, path string, query url.Values, body interface{}) (*ServiceResponse, error) {
	baseURL := strings.TrimRight(os.Getenv("SERVICE_API_URL"), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("SERVICE_API_URL belum diisi di app/.env")
	}

	fullURL := baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, fullURL, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if token := c.Cookies("seroom_token"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("service tidak bisa dihubungi: %w", err)
	}
	defer res.Body.Close()

	var out ServiceResponse
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("balasan service tidak valid (HTTP %d): %w", res.StatusCode, err)
	}
	out.StatusCode = res.StatusCode
	return &out, nil
}
