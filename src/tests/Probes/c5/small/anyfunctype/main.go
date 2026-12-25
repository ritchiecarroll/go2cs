package main

import "fmt"

type H func() int

func f() int { return 1 }
func main() {
	var a any = H(f)
	_, ok := a.(func() int)
	fmt.Printf("%T %v\n", a, ok)
	m := map[string]any{"f": f}
	_, ok = m["f"].(func() int)
	fmt.Println(ok)
}
