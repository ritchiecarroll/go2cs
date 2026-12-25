package main

import (
	"fmt"

	"m7c/lib"
)

// a field of the struct has the name of the interface that is embedded below: Go hides the field, not its methods
type S13 struct {
	Tri int
	*lib.TApp
}

func (s *S13) A() string { return "S13.A" }

func main() {
	s := S13{7, &lib.TApp{Tri: lib.T3{S: "deep"}}}
	var t lib.Tri = &s
	fmt.Println(t.A(), t.B(), t.C(), s.B(), s.Tri)
	var bc lib.BC = s
	fmt.Println(bc.B(), bc.C())
}
