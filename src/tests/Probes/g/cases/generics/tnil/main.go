package main

import "fmt"

type P struct{ x int }

func show[E any](e E) string { return fmt.Sprintf("%T %v", e, e) }

func main() {
	var p *P
	fmt.Println(fmt.Sprintf("%T %v", p, p))
	fmt.Println(show(p))
	var q any = p
	fmt.Println(q == nil)
}
