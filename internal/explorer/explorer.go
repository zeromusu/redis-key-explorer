package explorer

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	ttlNoExpire = time.Duration(-1)
	ttlMissing  = time.Duration(-2)
)

type Options struct {
	PrefixDepth int
	SampleLimit int
}

type PrefixStat struct {
	Prefix      string   `json:"prefix"`
	Count       int      `json:"count"`
	Sampled     int      `json:"sampled"`
	EstMemBytes int64    `json:"estMemBytes"`
	AvgMemBytes int64    `json:"avgMemBytes"`
	NoTTLRatio  float64  `json:"noTtlRatio"`
	AvgTTLSec   *float64 `json:"avgTtlSec"`
}

type acc struct {
	count, sampled, noTTL, ttlSampled int
	memSum                            int64
	ttlSum                            float64
}

func extractPrefix(key string, depth int) string {
	parts := strings.Split(key, ":")
	if len(parts) <= depth {
		if len(parts) > 1 {
			return strings.Join(parts[:len(parts)-1], ":")
		}
		return "(no prefix)"
	}
	return strings.Join(parts[:depth], ":")
}

func Collect(ctx context.Context, rdb *redis.Client, opt Options) ([]PrefixStat, error) {
	all := map[string]*acc{}

	var cursor uint64
	for {
		keys, next, err := rdb.Scan(ctx, cursor, "*", 1000).Result()
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			p := extractPrefix(k, opt.PrefixDepth)
			a, ok := all[p]
			if !ok {
				a = &acc{}
				all[p] = a
			}
			a.count++

			if a.sampled >= opt.SampleLimit {
				continue
			}
			mem, err := rdb.MemoryUsage(ctx, k).Result()
			if err != nil {
				continue
			}
			ttl, err := rdb.TTL(ctx, k).Result()
			if err != nil || ttl == ttlMissing {
				continue
			}
			a.sampled++
			a.memSum += mem
			if ttl == ttlNoExpire {
				a.noTTL++
			} else {
				a.ttlSampled++
				a.ttlSum += ttl.Seconds()
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}

	result := make([]PrefixStat, 0, len(all))
	for p, a := range all {
		s := PrefixStat{Prefix: p, Count: a.count, Sampled: a.sampled}
		if a.sampled > 0 {
			s.AvgMemBytes = a.memSum / int64(a.sampled)
			s.EstMemBytes = s.AvgMemBytes * int64(a.count)
			s.NoTTLRatio = float64(a.noTTL) / float64(a.sampled)
		}
		if a.ttlSampled > 0 {
			avg := a.ttlSum / float64(a.ttlSampled)
			s.AvgTTLSec = &avg
		}
		result = append(result, s)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].EstMemBytes > result[j].EstMemBytes
	})
	return result, nil
}
