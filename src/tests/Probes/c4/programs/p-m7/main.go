package main

import "fmt"

func alloc(name string, n, c int) {
	defer func() { fmt.Println(name, "=>", recover()) }()
	s := make([]int, n, c)
	fmt.Println(name, len(s), cap(s))
	for i := range s {
		s[i] = i
	}
	s = append(s, 7)
	fmt.Println(s, len(s), cap(s))
}

func main() {
	alloc("cap<len", 3, 1)
	alloc("cap 0", 3, 0)
	alloc("cap neg", 0, -1)
	alloc("cap neg len", 3, -5)
	alloc("ok", 0, 0)
	alloc("ok2", 0, 2)
	defer func() { fmt.Println(recover()) }()
	n := 0
	z := make([]struct{}, 2, n)
	fmt.Println(len(z), cap(z))
}
