package main

import "fmt"

type node struct {
	v    int
	next *node
}

func low(p *int) {
	q := &p
	_ = q
	*p += 1
}

func lowNode(p *node) {
	q := &p
	_ = q
	p.v++
}

func lowCmp(p *node) bool {
	p.v++
	return &p != nil
}

func lowText(p *int) int {
	n := len(fmt.Sprint(&p != nil))
	*p += 1
	return n
}

func lowTwo(p, o *int) int {
	q := &p
	*p += 1
	*q = o
	*p += 1
	return *o
}

func lowSlice(p *[]int) {
	q := &p
	_ = q
	*p = append(*p, 1)
}

func lowArr(p *[2]int) {
	q := &p
	_ = q
	p[0]++
}

func main() {
	i, j := 1, 5
	a := &node{v: 1}
	low(&i)
	lowNode(a)
	fmt.Println("low", i, a.v)
	fmt.Println("cmp", lowCmp(a), a.v)
	fmt.Println("text", lowText(&i), i)
	fmt.Println("two", lowTwo(&i, &j), i, j)
	s := []int{0}
	lowSlice(&s)
	arr := [2]int{1, 2}
	lowArr(&arr)
	fmt.Println("slice, array", s, arr)
}
