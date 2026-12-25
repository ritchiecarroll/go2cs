// Package lib holds generic structs that embed another package's types.
package lib

import (
	"fmt"
	"sync"
	"time"
)

type Number interface {
	~int | ~int64 | ~float64
}

type Guarded[K comparable, V Number] struct {
	sync.Mutex
	vals map[K]V
}

func (g *Guarded[K, V]) Add(k K, v V) V {
	g.Lock()
	defer g.Unlock()
	if g.vals == nil {
		g.vals = map[K]V{}
	}
	g.vals[k] += v
	return g.vals[k]
}

func (g Guarded[K, V]) Len() int { return len(g.vals) }

type Stamp[T any] struct {
	time.Time
	Tag T
}

func (s Stamp[T]) Label() string { return fmt.Sprint(s.Tag) }

type Plain struct{ Guarded[string, int] }

type Twice[T any] struct{ Stamp[T] }
