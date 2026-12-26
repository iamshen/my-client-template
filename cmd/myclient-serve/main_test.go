package main

import (
	"net/http/httptest"
	"testing"

	"example.com/myclient/internal/core"
)

func TestHealth(t *testing.T) {
	e := core.New()
	h := handler(e)
	for _, code := range []int{200, 503} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
		if w.Code != code {
			t.Fatal(w.Code)
		}
		e.Close()
	}
}
