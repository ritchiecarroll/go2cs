package main

import "fmt"

func main() {
	ch := make(chan [3]int)
	close(ch)
	v := <-ch
	switch x := any(v).(type) {
	case [2]int:
		fmt.Println("two", x)
	case [3]int:
		fmt.Println("three", x)
	default:
		fmt.Println("other")
	}
	w, ok := <-ch
	_, is := any(w).([3]int)
	_, is4 := any(w).([4]int)
	fmt.Println(w, ok, is, is4)
	for _, c := range []any{ch} {
		_, a := c.(chan [3]int)
		_, b := c.(chan [2]int)
		fmt.Println(a, b)
	}
}
