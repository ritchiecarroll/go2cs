package main

import "fmt"

type one interface {
	A() string
	Set(int)
}
type two interface {
	A() string
	C() int
}
type narrow[T any] interface {
	*T
	one
	two
}
type obj struct{ n int }

func (t *obj) A() string { return fmt.Sprint("a", t.n) }
func (t *obj) Set(n int) { t.n = n }
func (t *obj) C() int    { return t.n }

func fresh[T any, P narrow[T]](n int) string {
	var t T
	p := P(&t)
	p.Set(n)
	return fmt.Sprint(p.C())
}

func main() { fmt.Println(fresh[obj](3)) }
