package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(<-chan Loc, chan<- Key) chan func(Loc) int) int
}

type impl struct{ calls int }

func (*impl) M(fn func(<-chan Loc, chan<- Key) chan func(Loc) int) int { c := make(chan Loc, 1); k := make(chan Key, 1); c <- Loc{6}; f := <-fn(c, k); return f(Loc{len(<-k)}) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(c <-chan Loc, k chan<- Key) chan func(Loc) int { l := <-c; k <- "four"; r := make(chan func(Loc) int, 1); r <- func(x Loc) int { return x.N * l.N }; return r })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
