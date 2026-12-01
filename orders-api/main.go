package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	_ "github.com/lib/pq"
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
	db     *sql.DB
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func initDB() error {
	host := os.Getenv("DB_HOST")
	if host == "" {
		return nil
	}

	user := os.Getenv("POSTGRES_USER")
	pass := os.Getenv("POSTGRES_PASSWORD")
	name := os.Getenv("POSTGRES_DB")
	if user == "" || pass == "" || name == "" {
		return fmt.Errorf("POSTGRES_USER, POSTGRES_PASSWORD, and POSTGRES_DB must be set when DB_HOST is set")
	}

	dsnURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, pass),
		Host:   net.JoinHostPort(host, envOr("DB_PORT", "5432")),
		Path:   "/" + name,
	}
	query := url.Values{}
	query.Set("sslmode", "disable")
	dsnURL.RawQuery = query.Encode()

	conn, err := sql.Open("postgres", dsnURL.String())
	if err != nil {
		return fmt.Errorf("open postgres connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for {
		if err = conn.PingContext(ctx); err == nil {
			break
		}
		if ctx.Err() != nil {
			_ = conn.Close()
			return fmt.Errorf("connect to postgres within 15 seconds: %w", err)
		}
		select {
		case <-ctx.Done():
			_ = conn.Close()
			return fmt.Errorf("connect to postgres within 15 seconds: %w", err)
		case <-time.After(time.Second):
		}
	}

	_, err = conn.Exec(`CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		item TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'new'
	)`)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("create orders table: %w", err)
	}

	tx, err := conn.Begin()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("begin orders seed transaction: %w", err)
	}
	if _, err = tx.Exec(`LOCK TABLE orders IN EXCLUSIVE MODE`); err != nil {
		_ = tx.Rollback()
		_ = conn.Close()
		return fmt.Errorf("lock orders table for seeding: %w", err)
	}
	var hasOrders bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM orders)`).Scan(&hasOrders); err != nil {
		_ = tx.Rollback()
		_ = conn.Close()
		return fmt.Errorf("check for existing orders: %w", err)
	}
	if !hasOrders {
		if _, err = tx.Exec(`INSERT INTO orders (item, status) VALUES ('Chicken Karahi', 'ready')`); err != nil {
			_ = tx.Rollback()
			_ = conn.Close()
			return fmt.Errorf("seed orders table: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		_ = conn.Close()
		return fmt.Errorf("commit orders seed transaction: %w", err)
	}

	db = conn
	log.Println("connected to postgres statefulset")
	return nil
}

func newHandler() http.Handler {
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
		switch r.Method {
		case http.MethodPost:
			var incoming struct {
				Item string `json:"item"`
			}
			if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil || incoming.Item == "" {
				http.Error(w, `{"error":"item required"}`, http.StatusBadRequest)
				return
			}
			if db != nil {
				var o Order
				err := db.QueryRowContext(r.Context(),
					`INSERT INTO orders (item, status) VALUES ($1, 'new') RETURNING id, item, status`,
					incoming.Item,
				).Scan(&o.ID, &o.Item, &o.Status)
				if err != nil {
					log.Printf("insert order: %v", err)
					http.Error(w, `{"error":"db insert failed"}`, http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(o)
				return
			}
			mu.Lock()
			o := Order{ID: len(orders) + 1, Item: incoming.Item, Status: "new"}
			orders = append(orders, o)
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(o)

		case http.MethodGet:
			if db != nil {
				rows, err := db.QueryContext(r.Context(), `SELECT id, item, status FROM orders ORDER BY id ASC`)
				if err != nil {
					log.Printf("query orders: %v", err)
					http.Error(w, `{"error":"db query failed"}`, http.StatusInternalServerError)
					return
				}
				defer rows.Close()
				list := []Order{}
				for rows.Next() {
					var o Order
					if err := rows.Scan(&o.ID, &o.Item, &o.Status); err != nil {
						log.Printf("scan order: %v", err)
						http.Error(w, `{"error":"db query failed"}`, http.StatusInternalServerError)
						return
					}
					list = append(list, o)
				}
				if err := rows.Err(); err != nil {
					log.Printf("iterate orders: %v", err)
					http.Error(w, `{"error":"db query failed"}`, http.StatusInternalServerError)
					return
				}
				_ = json.NewEncoder(w).Encode(list)
				return
			}

			mu.Lock()
			defer mu.Unlock()
			_ = json.NewEncoder(w).Encode(orders)

		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

func main() {
	if err := initDB(); err != nil {
		log.Fatal(err)
	}
	if err := http.ListenAndServe(":8080", newHandler()); err != nil {
		log.Fatal(err)
	}
}
