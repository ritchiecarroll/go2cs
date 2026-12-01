package main

import "fmt"

type impl struct{ s string }

func (i *impl) Parse(s string) bool { i.s = s; return true }

type ptrCore[T any] interface {
	*T
	Parse(string) bool
}

func viaPtrCore[T any, P ptrCore[T]](s string) T {
	var t T
	P(&t).Parse(s)
	return t
}

func all[T any, P ptrCore[T]](ss []string) []T {
	out := make([]T, len(ss))
	for i, s := range ss {
		p := P(&out[i])
		p.Parse(s)
	}
	return out
}

func main() {
	fmt.Println("declared only")
}
