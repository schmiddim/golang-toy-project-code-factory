package shortener

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	store := NewStore()
	code, err := store.Add("https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)

	tests := []struct {
		name, method, path, body string
		status                   int
		location                 string
	}{
		{"health", "GET", "/healthz", "", http.StatusNoContent, ""},
		{"create", "POST", "/links", `{"url":"https://example.com"}`, http.StatusCreated, ""},
		{"create with bad JSON", "POST", "/links", `{`, http.StatusBadRequest, ""},
		{"create with bad URL", "POST", "/links", `{"url":"nope"}`, http.StatusBadRequest, ""},
		{"redirect", "GET", "/" + code, "", http.StatusFound, "https://example.com"},
		{"unknown code", "GET", "/unknown", "", http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, tt.status, rec.Body)
			}
			if got := rec.Header().Get("Location"); got != tt.location {
				t.Errorf("Location = %q, want %q", got, tt.location)
			}
		})
	}
}

func TestHandlerSameURLSameCode(t *testing.T) {
	h := NewHandler(NewStore())
	post := func(url string) string {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/links", strings.NewReader(`{"url":"`+url+`"}`)))
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body)
		}
		var resp struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatal(err)
		}
		return resp.Code
	}

	first := post("https://example.com/a")
	if again := post("https://example.com/a"); again != first {
		t.Errorf("repeated POST code = %q, want %q", again, first)
	}
	if other := post("https://example.com/b"); other == first {
		t.Errorf("different URL got same code %q", other)
	}
}
