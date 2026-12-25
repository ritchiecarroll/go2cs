package main

import "fmt"

type Pt struct{ X, Y int }

func show(label string, x Pt) { fmt.Println(label, x) }

func lit() { show("a", struct{ X, Y int }{1, 2}) }

var pkgv Pt = struct{ X, Y int }{5, 6}

type User interface {
	use(struct{ X, Y int }) struct{ X, Y int }
}

type H struct{ f struct{ X, Y int } }

func (H) use(x struct{ X, Y int }) struct{ X, Y int } { return x }

func main() {
	lit()
	var u User = H{}
	fmt.Println(u.use(Pt{3, 4}), pkgv)
}
