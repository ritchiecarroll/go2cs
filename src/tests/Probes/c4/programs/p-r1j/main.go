package main

import "fmt"

type handler func(any) string

func main() {
	n := 1
	h := handler(func(x any) string { return fmt.Sprintf("%T %v", x, x) })
	s := "abc"[n:]
	fmt.Println(h(s), h("abc"))
}
