package main

import "fmt"

type handler func(any) string

type server struct{ h handler }

func main() {
	n := 1
	h := handler(func(x any) string { return fmt.Sprintf("%T %v", x, x) })
	fmt.Println(h("abc"[n:]))
	fmt.Println(server{h}.h("abc"[n:]))
}
