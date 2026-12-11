package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/securitybunker/databunker/src/storage"
)

func TestBadParamsAreRejectedBeforeAudit(t *testing.T) {
	identityRoutes := []struct{ method, path string }{
		{"GET", "/v1/user/MODE/ID"},
		{"PUT", "/v1/user/MODE/ID"},
		{"DELETE", "/v1/user/MODE/ID"},
		{"GET", "/v1/prelogin/MODE/ID/code/captcha"},
		{"GET", "/v1/login/MODE/ID/123456"},
		{"GET", "/v1/exp/status/MODE/ID"},
		{"POST", "/v1/exp/start/MODE/ID"},
		{"DELETE", "/v1/exp/cancel/MODE/ID"},
		{"POST", "/v1/sharedrecord/MODE/ID"},
		{"GET", "/v1/requests/MODE/ID"},
		{"GET", "/v1/agreement/brief/MODE/ID"},
		{"POST", "/v1/agreement/brief/MODE/ID"},
		{"DELETE", "/v1/agreement/brief/MODE/ID"},
		{"GET", "/v1/agreements/MODE/ID"},
		{"POST", "/v1/userapp/MODE/ID/app"},
		{"GET", "/v1/userapp/MODE/ID/app"},
		{"PUT", "/v1/userapp/MODE/ID/app"},
		{"DELETE", "/v1/userapp/MODE/ID/app"},
		{"GET", "/v1/userapp/MODE/ID"},
		{"GET", "/v1/sessions/MODE/ID"},
	}
	badIdentities := []struct{ mode, identity string }{
		{"badmode", "user1"},
		{"token", "not-a-uuid"},
		{"email", "not-an-email"},
		{"phone", "not-a-phone"},
		{"login", "a<b>c"},
		{"custom", "a<b>c"},
	}
	type request struct{ method, path, want string }
	var requests []request
	for _, rt := range identityRoutes {
		for _, b := range badIdentities {
			want := "Bad identity format"
			if b.mode == "badmode" {
				want = "Bad mode"
			}
			path := strings.NewReplacer("MODE", b.mode, "ID", url.PathEscape(b.identity)).Replace(rt.path)
			requests = append(requests, request{rt.method, path, want})
		}
	}
	for _, method := range []string{"GET", "POST", "DELETE"} {
		requests = append(requests,
			request{method, "/v1/agreement/br$ief/email/a@b.com", "Bad brief format"},
			request{method, "/v1/session/bad", "Bad UUID"},
			request{method, "/v1/request/bad", "Bad UUID"})
	}
	for _, path := range []string{"/v1/get/bad", "/v1/audit/list/bad", "/v1/audit/get/bad", "/v1/exp/retain/bad", "/v1/exp/delete/bad"} {
		requests = append(requests, request{"GET", path, "Bad UUID"})
	}
	auditCount := func() int64 {
		count, err := e.db.store.CountRecords0(storage.TblName.Audit)
		if err != nil {
			t.Fatal(err)
		}
		return count
	}
	before := auditCount()
	for _, rq := range requests {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, httptest.NewRequest(rq.method, rq.path, nil))
		if rr.Code != http.StatusMethodNotAllowed || !strings.Contains(rr.Body.String(), rq.want) {
			t.Errorf("%s %s: got %d %s, want 405 %q", rq.method, rq.path, rr.Code, rr.Body.String(), rq.want)
		}
	}
	if after := auditCount(); after != before {
		t.Errorf("bad parameters wrote %d audit records", after-before)
	}
}

func TestCheckIdentity(t *testing.T) {
	uuid := "123e4567-e89b-12d3-a456-426614174000"
	tests := []struct {
		mode, identity string
		want           bool
	}{
		{"token", uuid, true},
		{"TOKEN", "bad", false},
		{"email", "user@example.com", true},
		{"email", "user+tag@example.com", true},
		{"email", "o'brien@example.com", true},
		{"email", "user%40example.com", true},
		{"email", " user@example.com ", true},
		{"email", "user", false},
		{"email", "@example.com", false},
		{"email", "a@b@c", false},
		{"email", "<b>@example.com", false},
		{"email", "%3Cb%3E@example.com", false},
		{"email", "user%zz@example.com", false},
		{"phone", "4444", true},
		{"phone", "+1 (415) 555-0123", true},
		{"phone", "abc", false},
		{"phone", "", false},
		{"login", "user1", true},
		{"login", "José Smith", true},
		{"login", "", false},
		{"login", "<b>", false},
		{"custom", "any/value:1", true},
		{"custom", "a\"b", false},
	}
	for _, tt := range tests {
		if got := checkValidIdentity(tt.mode, tt.identity); got != tt.want {
			t.Errorf("checkValidIdentity(%q, %q) = %v, want %v", tt.mode, tt.identity, got, tt.want)
		}
	}
}
