package main

import "fmt"

type impl struct{ s string }

func (i *impl) Parse(s string) bool { i.s = s; return true }

type ptrCore[T any] interface {
	*T
	Parse(string) bool
}

func mk[T any, P ptrCore[T]](s string) P {
	p := P(new(T))
	p.Parse(s)
	return p
}

func each[T any, P ptrCore[T]](m map[string]P) int {
	n := 0
	for k, p := range m {
		if p.Parse(k) {
			n++
		}
	}
	return n
}

func main() {
	fmt.Println(mk[impl]("x").s)
	fmt.Println(each(map[string]*impl{"a": {}, "b": {}}))
}
