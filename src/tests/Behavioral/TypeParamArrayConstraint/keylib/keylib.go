package keylib

import "fmt"

// Exported generic types over the constraint `[4]byte`, for another package.

type Key interface{ [4]byte }

type Any16 interface{ [2]byte | Two }

type Two [2]byte

type Entry[K Key, V any] struct {
	Val  V
	Key  K
	seen K
	n    int
}

func (e *Entry[K, V]) Seen() K { return e.seen }

func (e Entry[K, V]) String() string { return fmt.Sprint("entry ", e.Val, e.Key, e.seen, e.n) }

type Set[K Key] struct {
	m    map[K]int
	last K
	hist []Entry[K, int]
	item struct {
		def K
		n   int
	}
	base K
}

func New[K Key]() *Set[K] { return &Set[K]{m: map[K]int{}} }

func (s *Set[K]) Add(k K) (old K) {
	old, s.last = s.last, k
	s.m[k]++
	s.item.def[0]++
	s.base[1]++
	s.hist = append(s.hist, Entry[K, int]{Val: s.m[k]})
	return
}

func (s *Set[K]) Last() (K, K, K, int) { return s.last, s.item.def, s.base, len(s.hist) }

func (s *Set[K]) Find(f func(K) bool) (K, bool) {
	for k := range s.m {
		if f(k) {
			return k, true
		}
	}
	var none K
	return none, false
}

func Zero[K Key]() (k K) { return }

func ZeroOf[K Any16]() (k K) { return }

func Mixed[K Any16](k K) string {
	var z K
	z[1] = 5
	return fmt.Sprint(z, k, z == k, len(z))
}

type Embeds[K Key] struct {
	Entry[K, string]
	More [2]Entry[K, bool]
}
