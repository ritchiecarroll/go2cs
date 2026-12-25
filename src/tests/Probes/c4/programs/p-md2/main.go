package main

import "fmt"

type Mer interface{ M() }
type My int

func (My) M()      { fmt.Println("M") }
func F[T Mer](t T) { t.M() }

func main() {
	s := struct{ Mer }{My(1)}
	F(s)
	F(&s)
}
