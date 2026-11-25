package service

import (
	"regexp"
	"testing"
)

func TestUvCookiePath(t *testing.T) {
	tests := []struct {
		fullShortURL string
		want         string
	}{
		{fullShortURL: "localhost:8002/abcd1234", want: "/abcd1234"},
		{fullShortURL: "localhost:8002/", want: "/"},
		{fullShortURL: "localhost:8002", want: "/"},
	}
	for _, tt := range tests {
		if got := uvCookiePath(tt.fullShortURL); got != tt.want {
			t.Fatalf("uvCookiePath(%q) = %q, want %q", tt.fullShortURL, got, tt.want)
		}
	}
}

func TestNewUVID(t *testing.T) {
	uuidRe := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first, err := newUVID()
	if err != nil {
		t.Fatal(err)
	}
	if !uuidRe.MatchString(first) {
		t.Fatalf("invalid uuid v4: %s", first)
	}
	second, err := newUVID()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("expected distinct uuids, got %s twice", first)
	}
}
