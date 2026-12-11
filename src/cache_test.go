package main

import (
	"net/http/httptest"
	"testing"
)

func TestSiteCacheControl(t *testing.T) {
	tests := map[string]string{
		"/site/":                 "no-cache",
		"/site/admin-audit.html": "no-cache",
		"/site/site.js":          "no-cache",
		"/site/style.css":        "public, max-age=7776000",
	}
	for path, want := range tests {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, httptest.NewRequest("GET", path, nil))
		if got := rr.Header().Get("Cache-Control"); got != want {
			t.Errorf("%s: Cache-Control is %q, want %q", path, got, want)
		}
	}
}
