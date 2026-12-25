package store

import (
	"context"
	"io"
	"time"
)

type Item struct {
	ID   int
	Tags []string
}

type Store interface {
	Get(ctx context.Context, id int) (*Item, error)
	Put(ctx context.Context, items ...Item) error
	Each(fn func(Item) bool)
	Close() error
	Now() time.Time
	Copy(w io.Writer, m map[string]struct{ N int }) (n int64, err error)
	Reset()
	Raw(int, string) [2]byte
}

type Cache[K comparable, V any] interface {
	Load(key K) (V, bool)
	Save(key K, v V)
}
