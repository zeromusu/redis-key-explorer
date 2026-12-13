package explorer

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestExtractPrefix(t *testing.T) {
	cases := []struct {
		key   string
		depth int
		want  string
	}{
		{"user:session:123", 2, "user:session"},
		{"a:b:c:d", 2, "a:b"},
		{"user:123", 2, "user"},
		{"single", 2, "(no prefix)"},
		{"a:b:c", 1, "a"},
	}
	for _, c := range cases {
		if got := extractPrefix(c.key, c.depth); got != c.want {
			t.Errorf("extractPrefix(%q, %d) = %q, want %q", c.key, c.depth, got, c.want)
		}
	}
}

func TestCollect(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not set")
	}
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: addr, DB: 15})
	defer rdb.Close()

	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		rdb.Set(ctx, fmt.Sprintf("a:b:%d", i), "x", 0)
	}
	for i := 0; i < 5; i++ {
		rdb.Set(ctx, fmt.Sprintf("c:d:%d", i), "x", time.Hour)
	}

	stats, err := Collect(ctx, rdb, Options{PrefixDepth: 2, SampleLimit: 100})
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]PrefixStat{}
	for _, s := range stats {
		got[s.Prefix] = s
	}

	ab, ok := got["a:b"]
	if !ok || ab.Count != 10 || ab.NoTTLRatio != 1 || ab.AvgTTLSec != nil {
		t.Errorf("unexpected a:b stats: %+v", ab)
	}
	cd, ok := got["c:d"]
	if !ok || cd.Count != 5 || cd.NoTTLRatio != 0 || cd.AvgTTLSec == nil {
		t.Errorf("unexpected c:d stats: %+v", cd)
	}
}
