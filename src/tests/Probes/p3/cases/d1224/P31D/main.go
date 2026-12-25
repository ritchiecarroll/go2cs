// Another package reaches the fields of lib's unexported structs through what lib exports.
package main

import (
	"fmt"

	"P31D/lib"
)

func main() {
	p := lib.New()
	p.Pos.Line = 5
	q := lib.Other()
	q.Pos.Col++
	w := q.Where()
	lib.Hidden.Pos.Col = 9
	v := lib.Wrap{F: p}
	v.F.Pos.Col++
	var mine struct{ Line, Col int } = p.Pos
	mine.Line++
	fmt.Println(1, p.Pos, q.Pos, w, lib.Hidden.Pos, v.F.Pos, mine, lib.Pub{}.At, p.Src == nil)
	g := lib.G.Get()
	g.Pos.Line += 10
	o := lib.Others[0]
	o.Pos = struct{ Line, Col int }{7, 7}
	fmt.Println(2, g.Pos, o.Pos, lib.Others[0].Pos, lib.ByName["n"].Pos, o.Where().Col, q.Src == nil)
}
