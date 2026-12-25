package main

import "fmt"

type T struct{ X, Y int }

func main() {
	t := T{1, 2}
	u := struct{ X, Y int }{1, 2}
	fmt.Println(t == u, u != t, t == struct{ X, Y int }{1, 3})
}
