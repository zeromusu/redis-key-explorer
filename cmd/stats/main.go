package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	prefixDepth   = 2
	sampleLimit   = 200
	ttlNoExpire   = -1
	ttlKeyMissing = -2
)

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

type stats struct {
	count      int
	sampled    int
	memSum     int64
	noTTL      int
	ttlSum     float64
	ttlSampled int
}

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()

	all := map[string]*stats{}

	var cursor uint64
	for {
		keys, next, err := rdb.Scan(ctx, cursor, "*", 1000).Result()
		if err != nil {
			log.Fatal(err)
		}
		for _, k := range keys {
			p := extractPrefix(k)
			s, ok := all[p]
			if !ok {
				s = &stats{}
				all[p] = s
			}
			s.count++

			if s.sampled >= sampleLimit {
				continue
			}
			mem, err := rdb.MemoryUsage(ctx, k).Result()
			if err != nil {
				continue
			}
			ttl, err := rdb.TTL(ctx, k).Result()
			if err != nil {
				continue
			}
			s.sampled++
			s.memSum += mem
			switch {
			case ttl == ttlNoExpire*time.Second || ttl == -1:
				s.noTTL++
			case ttl == ttlKeyMissing*time.Second || ttl == -2:
				s.sampled--
				s.memSum -= mem
			default:
				s.ttlSampled++
				s.ttlSum += ttl.Seconds()
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}

	type row struct {
		prefix string
		s      *stats
		estMem int64
	}
	var rows []row
	for p, s := range all {
		var est int64
		if s.sampled > 0 {
			est = s.memSum / int64(s.sampled) * int64(s.count)
		}
		rows = append(rows, row{p, s, est})
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].estMem > rows[j].estMem
	})

	fmt.Printf("%-18s %7s %12s %10s %9s %10s\n",
		"PREFIX", "COUNT", "EST.MEM(KB)", "AVG(B)", "NO-TTL%", "AVG-TTL(s)")
	for _, r := range rows {
		s := r.s
		var avgMem int64
		var noTTLPct, avgTTL float64
		if s.sampled > 0 {
			avgMem = s.memSum / int64(s.sampled)
			noTTLPct = float64(s.noTTL) / float64(s.sampled) * 100
		}
		if s.ttlSampled > 0 {
			avgTTL = s.ttlSum / float64(s.ttlSampled)
		}
		fmt.Printf("%-18s %7d %12d %10d %8.1f%% %10.0f\n",
			r.prefix, s.count, r.estMem/1024, avgMem, noTTLPct, avgTTL)
	}
}
