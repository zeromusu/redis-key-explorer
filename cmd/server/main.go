package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"redis-key-explorer/internal/explorer"
	"time"

	"github.com/redis/go-redis/v9"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	rdb := redis.NewClient(&redis.Options{Addr: getenv("REDIS_ADDR", "localhost:6379")})
	defer rdb.Close()

	mux := http.NewServeMux()
	if dir := os.Getenv("STATIC_DIR"); dir != "" {
		mux.Handle("GET /", http.FileServer(http.Dir(dir)))
	}
	mux.HandleFunc("GET /api/prefixes", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		stats, err := explorer.Collect(ctx, rdb, explorer.Options{
			PrefixDepth: 2,
			SampleLimit: 200,
		})
		if err != nil {
			log.Printf("collect failed: %v", err)
			http.Error(w, "failed to collect stats", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(stats); err != nil {
			log.Printf("encode failed: %v", err)
		}
	})

	addr := getenv("LISTEN_ADDR", "127.0.0.1:8080")
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
