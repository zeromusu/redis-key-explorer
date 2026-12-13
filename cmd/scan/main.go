package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/redis/go-redis/v9"
)

const prefixDepth = 2

func extractPrefix(key string) string {
	parts := strings.Split(key, ":")
	if len(parts) <= prefixDepth {
		if len(parts) > 1 {
			return strings.Join(parts[:len(parts)-1], ":")
		}
		return "(no prefix)"
	}
	return strings.Join(parts[:prefixDepth], ":")
}

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()

	counts := map[string]int{}
	total := 0

	var cursor uint64
	for {
		keys, next, err := rdb.Scan(ctx, cursor, "*", 1000).Result()
		if err != nil {
			log.Fatal(err)
		}
		for _, k := range keys {
			counts[extractPrefix(k)]++
			total++
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}

	type kv struct {
		prefix string
		count  int
	}

	var list []kv
	for p, c := range counts {
		list = append(list, kv{p, c})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].count > list[j].count
	})

	fmt.Printf("%-25s %8s %7s\n", "PREFIX", "COUNT", "RATIO")
	for _, e := range list {
		fmt.Printf("%-25s %8d %6.1f%%\n", e.prefix, e.count, float64(e.count)/float64(total)*100)
	}
	fmt.Printf("\nTOTAL: %d keys\n", total)
}
