package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	s := newServer()
	defer s.close()

	for _, route := range routes {
		if err := s.registerRoute(route); err != nil {
			t.Fatalf("register %s: %v", route.path, err)
		}
	}

	for _, route := range routes {
		req := httptest.NewRequest(http.MethodGet, "/"+route.path, nil)
		rec := httptest.NewRecorder()

		s.router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("GET /%s: got status %d, want %d", route.path, rec.Code, http.StatusOK)
		}
	}
}

func TestServerPaths(t *testing.T) {
	s := newServer()
	defer s.close()

	tests := []struct {
		path     string
		status   int
		location string
	}{
		// a 200 here makes search engines index the error page as a soft 404.
		{path: "/does-not-exist", status: http.StatusNotFound},
		{path: "/links", status: http.StatusMovedPermanently, location: "/#links"},
		{path: "/robots.txt", status: http.StatusOK},
		{path: "/sitemap.xml", status: http.StatusOK},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, tt.path, nil)
		rec := httptest.NewRecorder()

		s.router.ServeHTTP(rec, req)

		if rec.Code != tt.status {
			t.Errorf("GET %s: got status %d, want %d", tt.path, rec.Code, tt.status)
		}

		if got := rec.Header().Get("Location"); got != tt.location {
			t.Errorf("GET %s: got Location %q, want %q", tt.path, got, tt.location)
		}
	}
}
