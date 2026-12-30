package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoints(t *testing.T) {
	tests := []struct {
		name string
		call func(*Handler, http.ResponseWriter, *http.Request)
		want string
	}{
		{name: "liveness", call: (*Handler).Liveness, want: "`status`"},
		{name: "readiness", call: (*Handler).Readiness, want: "`status`"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)

			tt.call(handler, recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", got)
			}
			if recorder.Body.Len() == 0 {
				t.Fatal("response body is empty")
			}
		})
	}
}
