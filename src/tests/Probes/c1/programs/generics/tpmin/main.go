package main

import "fmt"

func elem[E any](s []E, v E) { p := &s[1]; *p = v }

func elemS[S ~[]E, E any](s S, v E) { p := &s[1]; *p = v }

func main() {
	b := []int{1, 2, 3}
	elem(b, 20)
	fmt.Println(b)
	elemS(b, 30)
	fmt.Println(b)
}
