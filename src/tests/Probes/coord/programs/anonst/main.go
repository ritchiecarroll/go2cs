package main

import "fmt"

type Pt struct{ X, Y int }

func show(label string, x Pt) { fmt.Println(label, x) }

func lit() { show("a", struct{ X, Y int }{1, 2}) }

type user interface {
	use(struct{ X, Y int }) struct{ X, Y int }
}

type h struct{ f struct{ X, Y int } }

func (h) use(x struct{ X, Y int }) struct{ X, Y int } { return x }

func main() {
	lit()
	var u user = h{}
	fmt.Println(u.use(Pt{3, 4}))
}
