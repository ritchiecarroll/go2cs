package lib

import (
	"errors"
	"iter"
	"sync"
	"time"
)

var ErrBad = errors.New("bad")

// Load waits, then gives an iterator over what it has loaded.
func Load(n int, d time.Duration) iter.Seq[int] {
	time.Sleep(d)
	base := n * 10
	return func(yield func(int) bool) {
		for i := range 3 {
			if !yield(base + i) {
				return
			}
		}
	}
}

// Gate waits for the channel and captures what it got.
func Gate(c <-chan int) iter.Seq2[int, string] {
	v, ok := <-c
	if !ok {
		return nil
	}
	v++
	name := "v"
	return func(yield func(int, string) bool) {
		v += 100
		for i := 0; i < 2; i++ {
			if !yield(v+i, name) {
				return
			}
		}
	}
}

type Store struct {
	mu   sync.Mutex
	rows []string
	uses int
}

func NewStore(rows ...string) *Store { return &Store{rows: rows} }

// Rows takes the lock while it copies.
func (s *Store) Rows() iter.Seq[string] {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.uses++
	rows := append([]string(nil), s.rows...)
	return func(yield func(string) bool) {
		for _, r := range rows {
			if !yield(r) {
				return
			}
		}
	}
}

// Held takes it without a defer.
func (s *Store) Held(d time.Duration) iter.Seq[string] {
	s.mu.Lock()
	rows := s.rows
	s.uses++
	s.mu.Unlock()
	time.Sleep(d)
	return func(yield func(string) bool) {
		for _, r := range rows {
			if !yield(r) {
				return
			}
		}
	}
}
func (s *Store) Uses() int { s.mu.Lock(); defer s.mu.Unlock(); return s.uses }

// Early gives up before or after the wait.
func Early(n int, c <-chan int) iter.Seq[int] {
	if n < 0 {
		return nil
	}
	if n == 0 {
		return func(yield func(int) bool) { yield(-1) }
	}
	got := <-c
	if got < 0 {
		return Load(-got, time.Millisecond)
	}
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(got * i) {
				return
			}
		}
	}
}

// Bad panics before or after the wait, or in the iterator.
func Bad(when int) iter.Seq[int] {
	if when == 0 {
		panic(ErrBad)
	}
	time.Sleep(time.Millisecond)
	if when == 1 {
		panic("after the wait")
	}
	k := when
	return func(yield func(int) bool) {
		for i := range 3 {
			if i == k-1 {
				panic("in the iterator")
			}
			if !yield(i) {
				return
			}
		}
	}
}
