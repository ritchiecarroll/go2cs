package main

import (
	"fmt"
	"runtime"
)

func where() int { _, _, l, _ := runtime.Caller(1); return l }

type Num struct{ v int }

type C chan int
type C3 C

func pick(a, b int) string { return fmt.Sprint(a, b) }

var g = 1

func bump() int { g++; return g }

var xx = pick(g, bump())

type P struct{ a, b int }

func two(pp **P) (int, int) { *pp = &P{}; return 1, 2 }

func ga[K comparable, V any](m map[K]V) V { return m[*new(K)] }

func main() {
	fmt.Println(xx)
	old := &P{}
	p := old
	p.a, p.b = two(&p)
	fmt.Println(*p, *old)
	a1 := any([]struct{ A byte }{{1}})
	_, ok := a1.([]struct{ A uint8 })
	fmt.Println(ok)
	a2 := any(map[string]struct{ A rune }{})
	_, ok = a2.(map[string]struct{ A int32 })
	fmt.Println(ok)
	a3 := any(struct{ A any }{1})
	_, ok = a3.(struct{ A interface{} })
	fmt.Println(ok)
	a4 := any([]interface{ M(byte) }{})
	_, ok = a4.([]interface{ M(uint8) })
	fmt.Println(ok)
	var s1 float32 = 0.1 * (1 << 3) * 0.3
	fmt.Println(s1, float32(1+1.0/(1<<24)+1.0/(1<<60)))
	type count int
	f := func() count { return 1 + 2 }
	fmt.Printf("%T %T %v\n", f, f(), f())
	fi := func() int { return 1 + 2 }
	fmt.Printf("%T\n", fi)
//line gram.y:123
	_, file, line, _ := runtime.Caller(0)
	fmt.Println(file[len(file)-7:], line)
}
