// The move of the seat, where lib has moved pos's type into its unnamed type itself.
package main

import (
	"fmt"

	"P3AD/lib"
	"P3AD/pos"
)

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	r := pos.Pos{Line: 1, Column: 2}
	s := lib.Span{Name: "r", Start: r, End: pos.Pos{Line: 3, Column: 4}}
	r.Line = 9
	var back pos.Pos = s.End
	s.End.Line = 30
	lib.Last = r
	o := lib.Of(r, back)
	line(1, s.Start.Line, s.End.Line, back, lib.Last.Line, s.Start == r, back == s.End, o.Start.Line)
}
