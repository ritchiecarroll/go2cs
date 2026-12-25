package main

import "fmt"

type T struct {
	N int
	C struct{ A string }
}

func main() {
	v := T{N: 1}
	v.C.A = "a"
	w := (struct {
		N int
		C struct{ A string }
	})(v)
	w.C.A += "+"
	fmt.Println(v, w, T(w))
	var x struct {
		N int
		C struct{ A string }
	} = v
	x.N = 9
	fmt.Println(x, v)
	more()
}
