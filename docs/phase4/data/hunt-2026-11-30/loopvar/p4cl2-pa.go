package main

import "fmt"

type cell struct{ n int }

func (c *cell) Add(d int) { c.n += d }

type wide struct {
	arr [2]cell
	one cell
}

type grid [2]cell

// a: a pointer method on an array element of a field of the clause variable
func fieldElem() {
	var fs []func() int
	for v := (wide{}); v.arr[0].n < 9; {
		fs = append(fs, func() int { return v.arr[0].n })
		v.arr[0].Add(3)
	}
	fmt.Println("field elem:", len(fs), fs[0](), fs[1](), fs[2]())
}

// b: the clause variable is the array
func arrayElem() {
	var fs []func() int
	for v := (grid{}); v[0].n < 9; {
		fs = append(fs, func() int { return v[0].n })
		v[0].Add(3)
	}
	fmt.Println("array elem:", len(fs), fs[0](), fs[1](), fs[2]())
}

// c: the write in the post statement, and through a variable index
func postElem() {
	var fs []func() int
	i := 1
	for v := (wide{}); v.arr[i].n < 6; v.arr[i].Add(3) {
		fs = append(fs, func() int { return v.arr[i].n + v.one.n })
		v.one.Add(1)
	}
	fmt.Println("post elem:", len(fs), fs[0](), fs[1]())
}

// d: no closure, the control
func plain() {
	sum := 0
	for v := (wide{}); v.arr[0].n < 9; {
		v.arr[0].Add(3)
		sum += v.arr[0].n
	}
	fmt.Println("plain:", sum)
}

func main() {
	fieldElem()
	arrayElem()
	postElem()
	plain()
}
