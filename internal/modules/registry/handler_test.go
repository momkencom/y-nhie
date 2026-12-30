package registry

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/organizations", strings.NewReader(`{"name":"Clinic","type":"hospital","admin":true}`))
	rec := httptest.NewRecorder()
	var got Organization
	if err := decodeJSON(rec, req, &got); err == nil { t.Fatal("decodeJSON() error = nil, want unknown-field error") }
}

func TestDecodeJSONRejectsMultipleValues(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/organizations", strings.NewReader(`{"name":"Clinic","type":"hospital"} {}`))
	rec := httptest.NewRecorder()
	var got Organization
	if err := decodeJSON(rec, req, &got); err == nil { t.Fatal("decodeJSON() error = nil, want trailing-value error") }
}
