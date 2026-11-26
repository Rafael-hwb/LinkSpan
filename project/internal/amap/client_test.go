package amap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLocate(t *testing.T) {
	t.Parallel()

	t.Run("domestic success", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("ip") != "114.247.50.2" || r.URL.Query().Get("key") == "" {
				t.Errorf("unexpected query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","province":"北京市","city":"北京市","adcode":"110000"}`))
		}))
		defer ts.Close()
		loc, err := NewClientWithBaseURL("test-key", ts.URL, time.Second).Locate(context.Background(), "114.247.50.2")
		if err != nil {
			t.Fatal(err)
		}
		if loc.Unknown || loc.Province != "北京市" || loc.City != "北京市" || loc.Adcode != "110000" {
			t.Fatalf("unexpected location: %+v", loc)
		}
	})

	t.Run("empty province array is unknown", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","province":[],"city":[],"adcode":[]}`))
		}))
		defer ts.Close()
		loc, err := NewClientWithBaseURL("test-key", ts.URL, time.Second).Locate(context.Background(), "127.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		if !loc.Unknown {
			t.Fatalf("want unknown, got %+v", loc)
		}
	})

	t.Run("lan province kept literally", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","province":"局域网","city":[],"adcode":[]}`))
		}))
		defer ts.Close()
		loc, err := NewClientWithBaseURL("test-key", ts.URL, time.Second).Locate(context.Background(), "192.168.0.2")
		if err != nil {
			t.Fatal(err)
		}
		if loc.Unknown || loc.Province != "局域网" {
			t.Fatalf("want literal 局域网, got %+v", loc)
		}
	})

	t.Run("non-10000 returns error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"status":"0","info":"INVALID_USER_KEY","infocode":"10001"}`))
		}))
		defer ts.Close()
		_, err := NewClientWithBaseURL("bad-key", ts.URL, time.Second).Locate(context.Background(), "114.247.50.2")
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("timeout", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(200 * time.Millisecond)
			_, _ = w.Write([]byte(`{"status":"1","info":"OK","infocode":"10000","province":"北京市","city":"北京市","adcode":"110000"}`))
		}))
		defer ts.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		_, err := NewClientWithBaseURL("test-key", ts.URL, 50*time.Millisecond).Locate(ctx, "114.247.50.2")
		if err == nil {
			t.Fatal("expected timeout")
		}
	})
}
