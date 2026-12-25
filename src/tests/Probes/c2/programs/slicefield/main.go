package main

import "fmt"

type Item struct{ N int }

func field[S ~[]Item](s S) {
	q := &s[1].N
	*q = 7
}

func main() {
	c := []Item{{1}, {2}}
	field(c)
	fmt.Println(c)
}
