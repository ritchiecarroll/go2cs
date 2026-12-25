package main

import "fmt"

type holder[B ~[3]int] struct {
	n   int
	row B
}

type crow [3]int

type cholder struct {
	n   int
	row crow
}

func generic(v int) string {
	h := holder[[3]int]{n: 1, row: [3]int{3}}
	k := holder[[3]int]{n: 5, row: [3]int{3}}
	s := h.row[:]
	h = k
	s[2] = v
	return fmt.Sprint(h)
}

func inBody[B ~[3]int](h, k holder[B], v int) string {
	s := h.row[:]
	h = k
	s[2] = v
	return fmt.Sprint(h)
}

func concrete(v int) string {
	h := cholder{n: 1, row: crow{3}}
	k := cholder{n: 5, row: crow{3}}
	s := h.row[:]
	h = k
	s[2] = v
	return fmt.Sprint(h)
}

func main() {
	fmt.Println("generic:", generic(6))
	fmt.Println("in body:", inBody(holder[[3]int]{n: 1, row: [3]int{3}}, holder[[3]int]{n: 5, row: [3]int{3}}, 6))
	fmt.Println("concrete:", concrete(6))
}
