package lib

import "fmt"

type HandlerFunc func(int) int

func (h HandlerFunc) Serve(v int) int { return h(v) }

type Server interface{ Serve(int) int }

func Run[S Server](s S, v int) int { return s.Serve(v) }

func All[S Server](v int, ss ...S) (n int) {
	for _, s := range ss {
		n += s.Serve(v)
	}
	return n
}

type IDs []int

func (i IDs) String() string { return fmt.Sprint("ids", []int(i)) }

type Table map[string]int

func (t Table) String() string { return fmt.Sprint("table", len(t)) }

type Gen[T any] func(T) T

func (g Gen[T]) Serve(v int) int { return v + 1 }

func Show[S fmt.Stringer](s S) string { return fmt.Sprintf("%T ", s) + s.String() }
