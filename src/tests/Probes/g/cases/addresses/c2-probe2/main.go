package main

import "fmt"

type T struct{ v int }

var sink *T
var isink *int

func boxes() {
	fmt.Println("start")

	var buf T
	sink = &buf

	x := T{v: 2}
	sink = &x

	n := 3
	isink = &n

	var m int
	isink = &m
	fmt.Println(buf.v, x.v, n, m)
}

func main() { boxes() }
