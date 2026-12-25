package main

import "fmt"

type Document struct{ n int }

type parseFn = func(*Document, int, stopFn) (int, string)
type stopFn = func(*Document, int) bool

func parseA(d *Document, i int, stop stopFn) (int, string) {
	for !stop(d, i) {
		i++
	}
	return i, "a"
}

var parseFns = []parseFn{parseA}

func main() {
	d := &Document{n: 3}
	for _, f := range parseFns {
		fmt.Println(f(d, 0, func(d *Document, i int) bool { return i >= d.n }))
	}
}
