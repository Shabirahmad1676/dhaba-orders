package main

import (
	"encoding/json"
	"net/http"
	"os"
	"sync"
)

var Version = "dev"

type Order struct {
	ID     int    `json:"id"`
	Item   string `json:"item"`
	Status string `json:"status"`
}

var (
	mu     sync.Mutex
	orders = []Order{{ID: 1, Item: "Chicken Karahi", Status: "ready"}}
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		pod, _ := os.Hostname()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"service": "orders-api",
			"version": Version,
			"pod":     pod,
		})
	})

	mux.HandleFunc("/api/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost {
			var incoming struct {
				Item string `json:"item"`
			}
			if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil || incoming.Item == "" {
				http.Error(w, `{"error":"item required"}`, http.StatusBadRequest)
				return
			}
			o := Order{ID: len(orders) + 1, Item: incoming.Item, Status: "new"}
			orders = append(orders, o)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(o)
			return
		}
		_ = json.NewEncoder(w).Encode(orders)
	})

	_ = http.ListenAndServe(":8080", mux)
}

// build v1 for ecr
