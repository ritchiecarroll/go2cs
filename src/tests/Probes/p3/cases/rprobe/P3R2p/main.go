package main

import (
	"fmt"

	"go2cs/P3R2p/lib"
)

type P int

func (p P) Inc() P { return p + 1 }

func show(label string, v any) { fmt.Printf("%s %T %v\n", label, v, v) }

func takeP(p P) P { return p * 2 }

func takeID(id lib.ID[int]) lib.ID[int] { return id.Next() }

func main() {
	show("f1", P(lib.ID[int](14)))
	show("f2", lib.ID[int](P(15)))
	var id lib.ID[int] = 3
	p := P(id)
	id2 := lib.ID[int](p) + lib.ID[int](P(1))
	show("f3", takeP(P(id2)).Inc())
	show("f4", takeID(lib.ID[int](p.Inc())))
	ps := []P{P(id), P(id2)}
	ids := map[lib.ID[int]]P{lib.ID[int](ps[0]): P(id2)}
	show("f5", ps)
	show("f6", ids)
	show("f7", P(id) == p && lib.ID[int](p) == id)
}
