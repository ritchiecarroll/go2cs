// Two packages. Lines 1 to 3 stay inside one package or go through a type that lib exports by name.
package main

import (
	"fmt"

	"P3OE/lib"
)

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func mine() any       { return &struct{ X int }{9} }
func ask(a any) bool  { _, ok := a.(*struct{ X int }); return ok }
func askR(a any) bool { _, ok := a.(*struct{ R int }); return ok }
func askP(a any) bool { _, ok := a.(*struct{ P int }); return ok }
func askV(a any) bool { _, ok := a.(*struct{ V int }); return ok }
func askH(a any) bool { _, ok := a.(*struct{ H int }); return ok }

func main() {
	line(1, lib.Ask(lib.Ptr()), lib.Own(), ask(mine()), lib.AskRows(lib.Rows()), lib.AskPub(lib.Pub), lib.AskVal(&lib.Val), lib.AskHolder(lib.NewHolder().F))
	line(2, askR(lib.Rows()), askP(lib.Pub), askV(&lib.Val), askH(lib.NewHolder().F))
	line(3, lib.Rows().R, lib.Pub.P, lib.Val.V, lib.NewHolder().F.H)
	line(4, ask(lib.Ptr()), lib.Ask(mine()))
}
