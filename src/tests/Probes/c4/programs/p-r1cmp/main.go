package main

import (
	"fmt"
	"slices"
	"time"
)

type cmpr[T any] interface{ Compare(T) int }

func Max[T cmpr[T]](xs ...T) T { m := xs[0]; for _, x := range xs { if x.Compare(m) > 0 { m = x } }; return m }

type Set[T fmt.Stringer] struct{ xs []T }

func (s *Set[T]) Add(x T)     { s.xs = append(s.xs, x) }
func (s Set[T]) Strs() (r []string) { for _, x := range s.xs { r = append(r, x.String()) }; return }

func main() {
	fmt.Println(Max(time.Unix(1, 0).UTC(), time.Unix(5, 0).UTC()))
	var s Set[time.Duration]
	s.Add(5)
	fmt.Println(s.Strs())
	slices.SortFunc(s.xs, func(a, b time.Duration) int { return int(a - b) })
}
