package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRetry(t *testing.T) {
	h := handler()
	send := func(s string) int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/events", strings.NewReader(s)))
		return w.Code
	}
	results := make(chan int, 100)
	for i := 0; i < 100; i++ {
		go func() { results <- send(`{"id":"a","order":"o","cents":100}`) }()
	}
	counts := map[int]int{}
	for i := 0; i < 100; i++ {
		counts[<-results]++
	}
	if counts[201] != 1 || counts[200] != 99 {
		t.Fatal(counts)
	}
	if send(`{"id":"a","order":"o","cents":101}`) != 409 || send("{}") != 400 {
		t.Fatal("validation failed")
	}
}
