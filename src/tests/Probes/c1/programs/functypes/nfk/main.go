package main

import "fmt"

type S []int
type M map[string]int
type C chan int

func (s S) Len() int  { return len(s) }
func (m M) Len() int  { return len(m) }
func (c C) Nil() bool { return c == nil }

func main() {
	var s S
	var m M
	var c C
	fmt.Println((*S).Len(&s), (*M).Len(&m), (*C).Nil(&c))
	e := (*M).Len
	fmt.Println(e(&m), e(new(M)))
}
