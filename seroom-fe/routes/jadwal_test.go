package routes

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestMasterAdminMiddlewareDoesNotBlockDosenScheduleRoutes(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/auth/me" {
			_, _ = w.Write([]byte(`{"success":true,"message":"ok","data":{"id_user":"00000000-0000-4000-8000-000000000001","username":"dosen","nama_lengkap":"Dosen Uji","role":"Dosen"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"message":"ok","data":null}`))
	}))
	defer api.Close()
	t.Setenv("SERVICE_API_URL", api.URL)

	app := fiber.New()
	MasterRoutes(app)
	JadwalRoutes(app)

	form := url.Values{"alasan_pembatalan": {"Uji akses jadwal"}}
	req := httptest.NewRequest(http.MethodPost,
		"/jadwal/00000000-0000-4000-8000-000000000002/batal",
		strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "seroom_token", Value: "test-token"})

	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != fiber.StatusFound {
		t.Fatalf("Dosen schedule request status = %d; want %d", res.StatusCode, fiber.StatusFound)
	}
}
