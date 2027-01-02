package lib

import (
	"iter"
	"sort"
	"strings"
)

type Node[T any] struct {
	Val  T
	Next *Node[T]
}
type List[T any] struct {
	head *Node[T]
	n    int
}

func (l *List[T]) Push(v T) { l.head = &Node[T]{v, l.head}; l.n++ }
func (l *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.head; n != nil; n = n.Next {
			if !yield(n.Val) {
				return
			}
		}
	}
}
func (l *List[T]) Nodes() iter.Seq2[int, *Node[T]] {
	return func(yield func(int, *Node[T]) bool) {
		i := 0
		for n := l.head; n != nil; n = n.Next {
			if !yield(i, n) {
				return
			}
			i++
		}
	}
}

type Matrix [2][3]int

func (m Matrix) Rows() iter.Seq2[int, [3]int] {
	return func(yield func(int, [3]int) bool) {
		for i, r := range m {
			if !yield(i, r) {
				return
			}
			m[1][0]++
		}
	}
}
func (m *Matrix) Cells() iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, r := range m {
			for _, c := range r {
				if !yield(c) {
					return
				}
			}
		}
	}
}

type Set map[string]struct{}

func (s Set) Sorted() iter.Seq[string] {
	return func(yield func(string) bool) {
		keys := make([]string, 0, len(s))
		for k := range s {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !yield(k) {
				return
			}
		}
	}
}
func Windows(s string, n int) iter.Seq[string] {
	return func(yield func(string) bool) {
		for i := 0; i+n <= len(s); i++ {
			if !yield(s[i : i+n]) {
				return
			}
		}
	}
}
func Lines(b []byte) iter.Seq2[int, []byte] {
	return func(yield func(int, []byte) bool) {
		for i := 0; len(b) > 0; i++ {
			j := strings.IndexByte(string(b), '\n')
			if j < 0 {
				j = len(b)
			}
			if !yield(i, b[:j:j]) {
				return
			}
			b = b[min(j+1, len(b)):]
		}
	}
}
func Errs(es ...error) iter.Seq[error] {
	return func(yield func(error) bool) {
		for _, e := range es {
			if !yield(e) {
				return
			}
		}
	}
}
func Pairs[K comparable, V any](ks []K, vs []V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for i, k := range ks {
			if i >= len(vs) {
				var z V
				if !yield(k, z) {
					return
				}
				continue
			}
			if !yield(k, vs[i]) {
				return
			}
		}
	}
}
func Empty() iter.Seq[int] {
	return func(yield func(int) bool) {
		if false {
			yield(1)
		}
		return
	}
}
func Once(v struct{ A, B int }) iter.Seq[struct{ A, B int }] {
	return func(yield func(struct{ A, B int }) bool) { yield(v) }
}
func Unsigned(n uint8) iter.Seq[uint8] {
	return func(yield func(uint8) bool) {
		for i := n; ; i++ {
			if !yield(i) {
				return
			}
			if i == 255 {
				return
			}
		}
	}
}
