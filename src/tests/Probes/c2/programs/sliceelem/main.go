package main

import "fmt"

type counter struct{ n int }

func (c *counter) add() { c.n++ }

func set[S ~[]E, E any](s S, v E) {
	p := &s[1]
	*p = v
}

func plain[E any](s []E, v E) {
	p := &s[1]
	*p = v
}

func addAll[S ~[]E, E any, P interface {
	*E
	add()
}](s S) {
	for i := range s {
		P(&s[i]).add()
	}
}

func cell[S ~[][3]E, E any](s S, v E) {
	r := &s[1][2]
	*r = v
}

func main() {
	a := []int{1, 2, 3}
	set(a, 9)
	fmt.Println(a)
	b := []int{1, 2, 3}
	plain(b, 9)
	fmt.Println(b)
	c := []counter{{1}, {2}}
	addAll(c)
	fmt.Println(c)
	d := [][3]int{{}, {}}
	cell(d, 5)
	fmt.Println(d)
}
