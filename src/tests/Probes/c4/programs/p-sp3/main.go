package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

type page struct {
	id  int
	buf [4096]byte
}
type small struct {
	id  int
	buf [16]byte
}

func bench(name string, f func()) {
	f()
	t := time.Now()
	for range 5 {
		f()
	}
	fmt.Fprintln(os.Stderr, name, time.Since(t)/5)
}

func main() {
	var s []int
	for range 3 {
		fmt.Println(testing.AllocsPerRun(10, func() { s = append(s[:0:0], 1, 2, 3) }))
	}
	fmt.Println(testing.AllocsPerRun(1000, func() { s = append(s[:0:0], 1, 2, 3) }))
	var a [][2]int
	fmt.Println(testing.AllocsPerRun(1000, func() { a = append(a[:0:0], [2]int{1}, [2]int{1}, [2]int{1}) }))
	bench("page x20000", func() {
		var p []page
		for i := range 20000 {
			p = append(p, page{id: i})
		}
		if len(p) != 20000 {
			panic(1)
		}
	})
	bench("small x500000", func() {
		var p []small
		for i := range 500000 {
			p = append(p, small{id: i})
		}
	})
	bench("[2]int one-element appends", func() {
		for i := range 300000 {
			var p [][2]int
			p = append(p, [2]int{i})
			a = p
		}
	})
	bench("clone 1000", func() {
		x := make([][2]int, 1000)
		for range 300 {
			a = append([][2]int(nil), x...)
		}
	})
}
