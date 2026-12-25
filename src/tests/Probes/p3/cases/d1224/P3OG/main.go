// A struct behind a pointer that embeds a type with methods: the interfaces it satisfies, beside the assertion.
package main

import (
	"fmt"
	"sync"
)

type namer interface{ Name() string }
type base struct{ n string }

func (b base) Name() string  { return b.n }
func (b *base) Set(n string) { b.n = n }

func mk() any {
	return &struct {
		base
		N int
	}{base{"a"}, 1}
}
func ask(a any) (string, bool) {
	p, ok := a.(*struct {
		base
		N int
	})
	if !ok {
		return "", false
	}
	p.Set("b")
	var nm namer = p
	return nm.Name(), ok
}
func asIface(a any) string {
	if nm, ok := a.(namer); ok {
		return nm.Name()
	}
	return "-"
}
func lock(a any) bool {
	l, ok := a.(sync.Locker)
	if ok {
		l.Lock()
		l.Unlock()
	}
	return ok
}
func mkLock() any {
	return &struct {
		sync.Mutex
		N int
	}{}
}
func askLock(a any) bool {
	_, ok := a.(*struct {
		sync.Mutex
		N int
	})
	return ok
}

func main() {
	a := mk()
	fmt.Println(1, asIface(a))
	fmt.Println(2, fmt.Sprint(ask(a)))
	fmt.Println(3, asIface(a))
	l := mkLock()
	fmt.Println(4, lock(l), askLock(l), lock(a))
	v := &struct {
		base
		K int
	}{base{"k"}, 2}
	var x any = v
	q, ok := x.(*struct {
		base
		K int
	})
	fmt.Println(5, ok, q.Name(), asIface(x))
}
