package main

import "fmt"

type T struct{ a int }
type S []int

func f[P any](p P) bool {
	var e error
	var fn func()
	var s []int
	var m map[int]int
	var c chan int
	var ptr *T
	_ = e != nil
	_ = fn == nil
	_ = s == nil
	_ = m == nil
	_ = c == nil
	_ = ptr == nil
	_ = any(p) == nil
	_ = T{}
	_ = &T{}
	_ = S{}
	_ = struct{}{}
	var r rune = 'a'
	_ = r == 'b'
	x := 'c'
	_ = x
	fmt.Println('d')
	var b byte = 'e'
	_ = b
	var u32 uint32 = 1
	var y = u32 | 2
	_ = y
	_ = (u32 & 3) == 0
	_ = u32 + u32&4
	return true
}

func main() { f(1) }
