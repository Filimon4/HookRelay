package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReceiverAcceptsAnyPOSTBody(t *testing.T) {
	handler := newHandler()
	for _, tc := range []struct{ name, body string }{
		{"empty", ""},
		{"plain text", "hello"},
		{"binary", "\x00\xff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("POST returned %d, want 200", rec.Code)
			}
		})
	}
}
