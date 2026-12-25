package main

import "fmt"

func set[S ~[]E, E any](s S, v E) {
	p := &s[1]
	*p = v
}

func plain[E any](s []E, v E) {
	p := &s[1]
	*p = v
}

func main() {
	a := []int{1, 2, 3}
	set(a, 9)
	fmt.Println(a)
	b := []int{1, 2, 3}
	plain(b, 9)
	fmt.Println(b)
}
