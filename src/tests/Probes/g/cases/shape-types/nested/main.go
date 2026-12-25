package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(func(map[Key]func(Loc) Key) Loc) map[Key]map[Key]Loc) int
}

type impl struct{ calls int }

func (*impl) M(fn func(func(map[Key]func(Loc) Key) Loc) map[Key]map[Key]Loc) int { return fn(func(m map[Key]func(Loc) Key) Loc { return Loc{len(m["a"](Loc{2}))} })["x"]["y"].N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(g func(map[Key]func(Loc) Key) Loc) map[Key]map[Key]Loc { return map[Key]map[Key]Loc{"x": {"y": g(map[Key]func(Loc) Key{"a": func(l Loc) Key { return Key(fmt.Sprint(l.N, "zz")) }})}} })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
