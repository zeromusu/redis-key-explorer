package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type spec struct {
	prefix   string
	count    int
	valueLen int
	ttl      time.Duration
}

func main() {
	ctx := context.Background()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal(err)
	}

	specs := []spec{
		{"user:session:", 5000, 200, 30 * time.Minute},
		{"user:profile:", 2000, 1000, 0},
		{"cache:product:", 8000, 500, 10 * time.Minute},
		{"cache:search:", 3000, 5000, 1 * time.Minute},
		{"queue:job:", 1000, 300, 24 * time.Hour},
	}

	for _, s := range specs {
		pipe := rdb.Pipeline()
		for i := 0; i < s.count; i++ {
			ttl := s.ttl
			if ttl > 0 {
				ttl = time.Duration(float64(ttl) * (0.5 + rand.Float64()))
			}
			pipe.Set(ctx, fmt.Sprintf("%s%d", s.prefix, i),
				strings.Repeat("x", s.valueLen), ttl)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("seeded %s: %d keys\n", s.prefix, s.count)
	}
}
