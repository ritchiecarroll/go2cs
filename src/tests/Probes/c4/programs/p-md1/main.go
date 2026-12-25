package main

import "fmt"

type Mer interface{ M() }
type Mer2 interface {
	M()
	String() string
}
type My int

func (My) M()             { fmt.Println("M") }
func (My) String() string { return "my" }
func F[T Mer](t T)        { t.M() }

func main() {
	F[Mer2](My(1))
}
