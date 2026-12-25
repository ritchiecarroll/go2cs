package main

import (
	"fmt"
	"time"

	"lim/lib"
)

type numStr interface {
	~int64
	String() string
}

func num[S numStr](s S) string { return s.String() }

func keys[S interface {
	comparable
	fmt.Stringer
}](m map[S]int) int {
	n := 0
	for k := range m {
		n += len(k.String())
	}
	return n
}

func main() {
	fmt.Println(num(time.Second))
	fmt.Println(keys(map[time.Duration]int{1: 1}))
	fmt.Println(lib.Zero[time.Duration]())
	fmt.Println(lib.Named(time.Second))
	f := lib.Describe[time.Duration]
	fmt.Println(f(2))
	fmt.Println(lib.Num(time.Second))
	fmt.Println(lib.Keys(map[time.Duration]int{1: 1}))
}
