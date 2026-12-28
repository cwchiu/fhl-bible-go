package mcp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Issue #55: browser requests from non-loopback origins are rejected
// (DNS-rebinding defense); non-browser clients send no Origin.
func TestOriginAllowed(t *testing.T) {
	cases := []struct {
		origin string
		want   bool
	}{
		{"", true},
		{"http://localhost:3000", true},
		{"http://127.0.0.1:8080", true},
		{"http://[::1]:8080", true},
		{"https://evil.example.com", false},
		{"http://192.168.1.10", false},
		{"null", false},
		{"javascript://localhost", false},
	}
	for _, tc := range cases {
		r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		if got := originAllowed(r); got != tc.want {
			t.Errorf("origin %q: got %v, want %v", tc.origin, got, tc.want)
		}
	}
}

func TestSessionMapCap(t *testing.T) {
	sm := &sessionMap{}
	for i := 0; i < maxSSESessions; i++ {
		if _, ok := sm.create(); !ok {
			t.Fatalf("session %d: want ok", i)
		}
	}
	if _, ok := sm.create(); ok {
		t.Error("session beyond cap: want rejected")
	}
}

func TestSessionLogIDHidesRawID(t *testing.T) {
	id := "0123456789abcdef0123456789abcdef"
	logged := sessionLogID(id)
	if strings.Contains(id, logged) || len(logged) != 8 {
		t.Errorf("log ID %q must be a short hash, not a slice of the raw ID", logged)
	}
}
