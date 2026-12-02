package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeProduct(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantOK     bool
		wantStatus int // only checked when wantOK is false
	}{
		{"valid JSON", `{"name":"Pen","priceMinor":150,"quantity":10}`, true, 0},
		{"invalid JSON", `{"name":`, false, http.StatusBadRequest},
		{"body too large", `{"name":"` + strings.Repeat("a", maxRequestBodyBytes+1) + `"}`, false, http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// httptest builds a fake request and records the response,
			// so the handler code runs without a real server.
			req := httptest.NewRequest(http.MethodPost, "/api/products", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			product, ok := decodeProduct(rec, req)

			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v (status %d)", ok, tt.wantOK, rec.Code)
			}

			if !tt.wantOK && rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantOK && product.Name != "Pen" {
				t.Errorf("name = %q, want %q", product.Name, "Pen")
			}
		})
	}
}
