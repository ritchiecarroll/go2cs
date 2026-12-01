package main

import (
	"fmt"
	"iter"
)

func gen(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer fmt.Println("gen done")
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func pairs() iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		for i, s := range []string{"a", "b", "c"} {
			if !yield(s, i) {
				return
			}
		}
	}
}

func find() (r int) {
	defer func() { r *= 2 }()
	for v := range gen(10) {
		if v == 4 {
			return v
		}
	}
	return -1
}

func main() {
	ch := make(chan int, 1)
outer:
	for v := range gen(5) {
		ch <- v
		select {
		case x := <-ch:
			if x == 2 {
				continue outer
			}
			if x == 3 {
				break outer
			}
			fmt.Println("got", x)
		}
	}
	for k, v := range pairs() {
		switch k {
		case "b":
			continue
		}
		fmt.Println(k, v)
	}
	fmt.Println(find())
	func() {
		defer func() { fmt.Println("recovered", recover()) }()
		for v := range gen(3) {
			if v == 1 {
				panic("in body")
			}
		}
	}()
}
