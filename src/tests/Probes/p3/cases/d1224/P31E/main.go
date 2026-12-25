// The same unnamed type moved between lib's two structs, in lib and from another package.
package main

import (
	"fmt"

	"P31E/lib"
)

type reader string

func (r reader) Read() string { return "main:" + string(r) }

func main() {
	p := lib.New()
	q := lib.Other()
	q.Pos = p.Pos
	p.Pos = q.Where()
	lib.Hidden.Pos = q.Pos
	p.Pos.Line = 50
	o, n := lib.Join(p, lib.Other())
	fmt.Println(1, p.Pos, q.Pos, lib.Hidden.Pos, o.Pos, n.Pos, p.Pos == q.Pos, o.Pos == p.Pos)
	lib.Fill(p, "t")
	q.Src = p.Src
	n.Src = reader("r")
	lib.Hidden.Src = n.Src
	o2, _ := lib.Join(n, q)
	fmt.Println(2, q.Src.Read(), lib.Hidden.Src.Read(), o2.Src.Read(), q.Src == p.Src, lib.Pub{}.At == lib.Others[0].Pos)
	at := lib.Pub{}
	at.At = p.Pos
	lib.Others[0].Pos = at.At
	lib.ByName["n"].Pos = lib.Others[0].Where()
	fmt.Println(3, at.At, lib.Others[0].Pos, lib.ByName["n"].Pos)
}
