package store

import (
	"cmp"
	"errors"
	"iter"
	"slices"
	"sync"
)

type Key interface{ ~string | ~int }
type Store[K Key, V any] struct {
	mu   sync.RWMutex
	m    map[K]V
	hook []func(K, V)
	Def  V
}
type Option[K Key, V any] func(*Store[K, V])

var ErrMissing = errors.New("missing")

type KeyErr[K Key] struct{ Key K }

func (e KeyErr[K]) Error() string { return "key error" }
func (e KeyErr[K]) Unwrap() error { return ErrMissing }

func WithHook[K Key, V any](h func(K, V)) Option[K, V] {
	return func(s *Store[K, V]) { s.hook = append(s.hook, h) }
}
func New[K Key, V any](o ...Option[K, V]) *Store[K, V] {
	s := &Store[K, V]{m: map[K]V{}}
	for _, f := range o {
		f(s)
	}
	return s
}
func (s *Store[K, V]) Put(k K, v V) (old V, had bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, had = s.m[k]
	s.m[k] = v
	for _, h := range s.hook {
		h(k, v)
	}
	return
}
func (s *Store[K, V]) Get(k K) (V, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if v, ok := s.m[k]; ok {
		return v, nil
	}
	return s.Def, KeyErr[K]{k}
}
func (s *Store[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		ks := make([]K, 0, len(s.m))
		for k := range s.m {
			ks = append(ks, k)
		}
		slices.Sort(ks)
		for _, k := range ks {
			if !yield(k, s.m[k]) {
				return
			}
		}
	}
}
func SortBy[T any, C cmp.Ordered](in []T, f func(T) C) []T {
	return slices.SortedStableFunc(slices.Values(in), func(a, b T) int { return cmp.Compare(f(a), f(b)) })
}

type Codec interface {
	Enc(any) ([]byte, error)
	Dec([]byte, any) error
}
type Level int8

const (
	Debug Level = iota - 1
	Info
	Warn
	limit = 3
)
const Limit = limit * 2
const Shift uint8 = 2

var Default = map[Level]string{Debug: "D", Info: "I", Warn: "W"}

func (l Level) Enabled(o Level) bool { return o >= l }
