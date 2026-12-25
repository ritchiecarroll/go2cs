package main

import "fmt"

type counter struct{ n int }

func (c *counter) add() { c.n++ }

type adder[E any] interface {
	*E
	add()
}

func cell[S ~[][3]E, E any](s S, v E) {
	r := &s[1][2]
	*r = v
}

func addAt[S ~[]E, E any, P adder[E]](s S) {
	p := P(&s[1])
	p.add()
}

func main() {
	d := [][3]int{{}, {}}
	cell(d, 5)
	fmt.Println(d)
	c := []counter{{1}, {2}}
	addAt(c)
	fmt.Println(c)
}
