package main

import (
	"fmt"

	"example.com/clh/lib"
)

type N3 struct{}

func (N3) Decode() string { return "n3" }
func (N3) Dec() string    { return "n3" }

type N2 struct{ N3 }
type N1 struct{ N2 }
type N struct{ N1 }
type S struct {
	lib.Held
	N
}

func main() {
	s := S{Held: lib.NewHeld()}
	fmt.Println(s.Dec())
	_, ok := lib.Load().([]struct{ N int })
	fmt.Println(ok)
	var d lib.Decoder = s
	fmt.Println(d.Dec())
}
