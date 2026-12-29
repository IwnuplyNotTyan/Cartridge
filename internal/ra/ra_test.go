package ra

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGetUsesCurrentAPIParameters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("g") != "123" || q.Get("u") != "player" || q.Get("y") != "secret" {
			t.Errorf("unexpected query: %v", q)
		}
		_, _ = w.Write([]byte(`{"ID":123,"Title":"Example","Achievements":{}}`))
	}))
	defer server.Close()
	c := Client{Username: "player", APIKey: "secret", CacheDir: filepath.Join(t.TempDir(), "ra"), TTL: time.Hour, HTTP: server.Client()}
	// The production endpoint is fixed; point the test request at httptest by
	// using a custom transport that redirects only the API host.
	c.HTTP = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		target, _ := url.Parse(server.URL + req.URL.Path + "?" + req.URL.RawQuery)
		req.URL = target
		return server.Client().Transport.RoundTrip(req)
	})}
	if _, err := c.Get(context.Background(), 123, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(c.CacheDir, "123.json")); err != nil {
		t.Fatal(err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetReturnsServerErrorBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid web api key", http.StatusForbidden)
	}))
	defer server.Close()
	c := Client{Username: "player", APIKey: "secret", CacheDir: t.TempDir(), TTL: time.Hour,
		HTTP: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			req.URL, _ = url.Parse(server.URL + "?" + req.URL.RawQuery)
			return server.Client().Transport.RoundTrip(req)
		})}}
	_, err := c.Get(context.Background(), 1, true)
	if err == nil || !strings.Contains(err.Error(), "invalid web api key") {
		t.Fatalf("expected server body in error, got %v", err)
	}
}
