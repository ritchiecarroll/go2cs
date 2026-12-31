package lib

import "fmt"

// Part is embedded by value, so the address of a promoted method's receiver needs the outer struct.
type Part struct{ N int }

func (p *Part) M(int) { fmt.Print("ran ") }
func (p *Part) Add()  { p.N++ }

type Outer struct{ Part }

type hidden struct{ Part }

type Closed struct{ hidden }
