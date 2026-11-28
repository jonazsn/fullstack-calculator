package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculateEndpoint(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"add", `{"operation":"add","a":2,"b":3}`, 200, `"result":5`},
		{"raíz sin b", `{"operation":"sqrt","a":16}`, 200, `"result":4`},
		{"división entre cero", `{"operation":"divide","a":1,"b":0}`, 422, "dividir entre cero"},
		{"negative sqrt", `{"operation":"sqrt","a":-1}`, 422, "negativo"},
		{"operación desconocida", `{"operation":"foo","a":1,"b":1}`, 400, "operación desconocida"},
		{"falta a", `{"operation":"add","b":1}`, 400, "'a' es obligatorio"},
		{"falta b", `{"operation":"add","a":1}`, 400, "'b' es obligatorio"},
		{"texto en lugar de número", `{"operation":"add","a":"x","b":1}`, 400, "JSON válido"},
		{"json mal formado", `{oops`, 400, "JSON válido"},
		{"campo desconocido", `{"operation":"add","a":1,"b":1,"c":2}`, 400, "JSON válido"},
	}
	h := NewRouter("")
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body %q does not contain %q", rec.Body, tc.wantBody)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("content-type = %q", ct)
			}
		})
	}
}

func TestMethodNotAllowedAndHealth(t *testing.T) {
	h := NewRouter("")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/calculate", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET calculate = %d, want 405", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d, want 200", rec.Code)
	}
}
