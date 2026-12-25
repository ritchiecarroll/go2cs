// F2: a pointer-receiver method on a named func type does not compile (CS8337: a ref extension method needs a value
// type, and the func type is a delegate).
package main

import "fmt"

type NF func() int

func (f *NF) Wrap() {
	old := *f
	*f = func() int { return old() + 100 }
}

func main() {
	var f NF = func() int { return 1 }
	f.Wrap()
	fmt.Println(f()) // Go: 101
}
