package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
)

type Event struct {
	ID    string `json:"id"`
	Order string `json:"order"`
	Cents int64  `json:"cents"`
}

func handler() http.Handler {
	var mu sync.Mutex
	seen := make(map[string]Event)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		var e Event
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&e) != nil || d.Decode(new(any)) != io.EOF || e.ID == "" || e.Order == "" || e.Cents <= 0 {
			http.Error(w, "invalid event", 400)
			return
		}
		mu.Lock()
		old, exists := seen[e.ID]
		if !exists {
			seen[e.ID] = e
		}
		mu.Unlock()
		switch {
		case !exists:
			w.WriteHeader(201)
		case old != e:
			http.Error(w, "conflicting event", 409)
		default:
			w.WriteHeader(200)
		}
	})
	return mux
}
func main() { log.Fatal(http.ListenAndServe("127.0.0.1:8091", handler())) }
