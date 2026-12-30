package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeChecker struct {
	err error
}

func (f fakeChecker) Check(context.Context) error {
	return f.err
}

func TestHealthEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		call       func(*Handler, http.ResponseWriter, *http.Request)
		wantStatus int
		want       string
	}{
		{name: "liveness", call: (*Handler).Liveness, wantStatus: http.StatusOK, want: "{\"status\":\"alive\"}\n"},
		{name: "readiness", call: (*Handler).Readiness, wantStatus: http.StatusOK, want: "{\"status\":\"ready\"}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(fakeChecker{})
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			tt.call(handler, recorder, request)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", got)
			}
			if got := recorder.Body.String(); got != tt.want {
				t.Fatalf("body = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadinessReturnsUnavailableWhenDatabaseCheckFails(t *testing.T) {
	handler := NewHandler(fakeChecker{err: errors.New("database unavailable")})
	recorder := httptest.NewRecorder()
	handler.Readiness(recorder, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}
