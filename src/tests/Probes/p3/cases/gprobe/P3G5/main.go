// Review probe: a generic function constrained by an interface, called with a pointer to a generic struct.
package main

import (
	"fmt"
	"sync"
)

type cache[K comparable, V any] struct {
	sync.RWMutex
	m map[K]V
}

type box[T any] struct{ v T }

func (b *box[T]) Lock()   {}
func (b *box[T]) Unlock() {}

func with[L sync.Locker](l L) bool { l.Lock(); defer l.Unlock(); return true }

func main() {
	var b box[int]
	fmt.Println("01", with(&b))
	var c cache[string, int]
	fmt.Println("02", with(&c), c.TryLock())
}
