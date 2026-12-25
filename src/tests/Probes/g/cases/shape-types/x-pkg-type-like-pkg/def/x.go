package def

import (
	"example.test/xpkgtypelikepkg/store"
)

type Store struct{ N int }

type I interface {
	M(fn func(store.Store) map[Store]store.Store) int
}
