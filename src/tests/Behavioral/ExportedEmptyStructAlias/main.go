package main

import (
	"fmt"

	"ExportedEmptyStructAlias/lib"
)

type Own = lib.None

type gate struct {
	done chan lib.None
	seen map[int]lib.None
	last lib.None
}

func (g *gate) close(v lib.None) (out lib.None) {
	g.last = v
	close(g.done)
	return out
}

func each[T any](items ...T) int { return len(items) }

func kind(v any) string {
	switch v.(type) {
	case lib.None:
		return "none"
	case lib.Empty:
		return "empty"
	}
	return "other"
}

func main() {
	s := lib.New("a", "b")
	s["c"] = lib.None{}
	s["d"] = struct{}{}
	s["e"] = Own{}
	_, ok := any(lib.None{}).(struct{})
	fmt.Println(len(s), ok, kind(struct{}{}), kind(Own{}), kind(lib.Empty{}), kind(1))

	g := &gate{done: make(chan lib.None), seen: map[int]lib.None{1: {}}}
	g.close(lib.None{})
	v, open := <-g.done
	fmt.Println(v, open, g.last == lib.None{}, len(g.seen), each(lib.None{}, struct{}{}), each[lib.None]())
	fmt.Printf("%T %T %v\n", s, g.done, []lib.None{{}, {}})

	var p *lib.None
	fmt.Println(p == nil, new(lib.None) != nil)
}
