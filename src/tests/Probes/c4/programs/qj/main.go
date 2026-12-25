package main

import "fmt"

type (
	Nm string
	Fg bool
)

const (
	cS = "c"
	cB = true
)

var (
	n, m = 3, 4
	vNm  = Nm("v")
	vFg  = Fg(true)
	vs   = "w"
)

func main() {
	f := func() Fg {
		switch n % 2 { case 0: return n > 2 && m < 9; case 1: return cB }; return !(n == 3)
	}
	fmt.Printf("%T %v\n", f(), f())
	
}
