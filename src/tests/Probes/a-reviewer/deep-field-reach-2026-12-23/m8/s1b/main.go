// Another package's struct embeds an exported interface under an unexported alias.
package main

import (
	"fmt"
	"m8/lib"
)

type S struct{ lib.Bn }
type SP struct{ *lib.Bn }

func main() {
	s := S{lib.NewBn("x")}
	fmt.Println("01", s.Name())
	var n lib.Namer = s
	fmt.Println("02", n.Name())
	_, ok := any(s).(lib.Namer)
	fmt.Println("03", ok)
	bn := lib.NewBn("y")
	sp := SP{&bn}
	n = sp
	fmt.Println("04", sp.Name(), n.Name())
}
