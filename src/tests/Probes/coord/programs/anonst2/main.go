package main

import "fmt"

type Pt struct{ X, Y int }

func show(label string, x Pt) { fmt.Println(label, x) }

func lit() { show("a", struct{ X, Y int }{1, 2}) }

type User interface {
	Use(struct{ X, Y int }) struct{ X, Y int }
}

type H struct{ F struct{ X, Y int } }

func (H) Use(x struct{ X, Y int }) struct{ X, Y int } { return x }

func main() {
	lit()
	var u User = H{}
	fmt.Println(u.Use(Pt{3, 4}))
}
