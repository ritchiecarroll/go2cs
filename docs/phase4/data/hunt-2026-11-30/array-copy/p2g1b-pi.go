package main

import "fmt"

type arr [2]int

func (a arr) Kids() []int { return a[:] }

func (a arr) Self() arr { return a }

type kidser interface{ Kids() []int }

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

func rangeConv[A ~[2]int](x A, mut func() int) int {
	s := 0
	for _, e := range [2]int(x) {
		mut()
		s += e
	}
	return s
}

func rangeParen[A ~[2]int](x A, mut func() int) int {
	s := 0
	for _, e := range x {
		mut()
		s += e
	}
	return s
}

func rangeSlice[A ~[2]int](x A, mut func() int) int {
	s := 0
	for _, e := range x[:] {
		mut()
		s += e
	}
	return s
}

func rangeKids[T kidser](x T, mut func() int) int {
	s := 0
	for _, e := range x.Kids() {
		mut()
		s += e
	}
	return s
}

func rangeBox[T any](b box[T], mut func() int) string {
	s := ""
	for i := 0; i < 2; i++ {
		s += fmt.Sprint(b.Get())
		mut()
	}
	return s
}

func rangeFunc[A ~[2]int](x A, mut func() int) int {
	s := 0
	for i := range len(x) {
		mut()
		s += x[i]
	}
	return s
}

func forCond[A ~[2]int](x A, mut func() int) int {
	n := 0
	for i := 0; x[0] < 5 && i < 3; i++ {
		mut()
		n++
	}
	return n
}

func forPost[A ~[2]int](x A, mut func() int) int {
	n := 0
	for i := 0; i < 2; i, n = i+1, n+x[0] {
		mut()
	}
	return n
}

func switchTag[A ~[2]int](x A, mut func() int) int {
	switch mut() {
	case x[0]:
		return 100
	case 0:
		return x[0]
	}
	return -1
}

func selectSend[T any](x T, ch chan T, mut func() int) T {
	select {
	case ch <- x:
	}
	mut()
	return <-ch
}

func labeled[A ~[2]int](x A, mut func() int) int {
	n := 0
outer:
	for {
		n += x[0]
		mut()
		if n > 1 {
			break outer
		}
	}
	return n
}

func main() {
	var src arr
	reset := func() { src = arr{1, 2} }
	mut := func() int { src[0] = 9; return 0 }
	reset()
	fmt.Println(rangeConv(src, mut))
	reset()
	fmt.Println(rangeParen(src, mut))
	reset()
	fmt.Println(rangeSlice(src, mut))
	reset()
	fmt.Println(rangeKids(src, mut))
	reset()
	fmt.Println(rangeBox(box[arr]{src}, mut))
	reset()
	fmt.Println(rangeFunc(src, mut))
	reset()
	fmt.Println(forCond(src, mut))
	reset()
	fmt.Println(forPost(src, mut))
	reset()
	fmt.Println(switchTag(src, mut))
	reset()
	fmt.Println(selectSend(src, make(chan arr, 1), mut))
	reset()
	fmt.Println(labeled(src, mut))
}
