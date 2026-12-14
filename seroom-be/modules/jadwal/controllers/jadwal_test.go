package jadwal_controllers

import (
	"testing"
	"time"
)

func TestParseJakartaTimeTreatsLocalInputAsJakarta(t *testing.T) {
	got, err := parseJakartaTime("2026-12-11T10:30")
	if err != nil {
		t.Fatal(err)
	}
	if got.Location().String() != "Asia/Jakarta" || got.Hour() != 10 || got.Minute() != 30 {
		t.Fatalf("got %s; want 10:30 Asia/Jakarta", got.Format(time.RFC3339))
	}
}

func TestParseJakartaTimeNormalizesOffsetInput(t *testing.T) {
	got, err := parseJakartaTime("2026-12-11T03:30:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if got.Hour() != 10 || got.Minute() != 30 {
		t.Fatalf("got %s; want 10:30 Asia/Jakarta", got.Format(time.RFC3339))
	}
}

func TestParseJakartaTimeRejectsInvalidInput(t *testing.T) {
	if _, err := parseJakartaTime("not-a-time"); err == nil {
		t.Fatal("expected invalid datetime error")
	}
}
