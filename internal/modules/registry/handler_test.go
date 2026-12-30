package registry

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeRepository struct{}
func (fakeRepository) CreateOrganization(_ interfaceContext, _ Organization) (Organization, error) { panic("not implemented") }

type interfaceContext = interface{ Done() <-chan struct{} }

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/organizations", strings.NewReader(`{"name":"Clinic","type":"hospital","admin":true}`))
	var got Organization
	if err := decodeJSON(req, &got); err == nil { t.Fatal("decodeJSON() error = nil, want unknown-field error") }
}
