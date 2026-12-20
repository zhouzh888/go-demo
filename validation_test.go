package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectedInputDoesNotReserveID(t *testing.T) {
	h := handler()
	valid := `{"id":"e","order":"o","cents":1}`
	for _, body := range []string{valid + valid, strings.Repeat(" ", 4096) + valid, `{"id":"e","order":"o","cents":0}`, `{"id":"e","order":"o","cents":1,"extra":true}`} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/events", strings.NewReader(body)))
		if w.Code != 400 {
			t.Errorf("expected 400, got %d", w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/events", strings.NewReader(valid)))
	if w.Code != 201 {
		t.Errorf("expected new event, got %d", w.Code)
	}
}
