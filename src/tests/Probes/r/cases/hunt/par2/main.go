package main

import "fmt"

type box struct{ n int }

func (b *box) grow() int { x := (b); x.n++; return b.n }

func kind(a any) string { return fmt.Sprintf("%T", a) }

func alias(p *box) int {
	x := (p)
	x.n++
	x.n++
	return p.n
}

func main() {
	b := &box{1}
	fmt.Println(alias(b), b.n)
	fmt.Println(b.grow(), b.n)
	fmt.Println(func(p *box) string { return kind((p)) }(b))
}
