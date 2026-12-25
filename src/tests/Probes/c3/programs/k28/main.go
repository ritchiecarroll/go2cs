package main

import "fmt"

var shared = []func(int, int){func(a, b int) { fmt.Println("old", a, b) }, func(a, b int) { fmt.Println("second", a, b) }}

func fs() []func(int, int) { fmt.Print("fs "); return shared }
func change() (int, int) {
	fmt.Print("change ")
	shared[0] = func(a, b int) { fmt.Println("new", a, b) }
	return 1, 2
}

type st struct{ f func(int, int) }

var one = &st{shared[1]}

func mkp() *st { fmt.Print("mkp "); return one }
func swap() (int, int) {
	fmt.Print("swap ")
	one.f = shared[0]
	return 3, 4
}
func try(f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()
	f()
}

type inner struct{ s *st }

func (s *st) call(a, b int) { fmt.Println("call", a, b) }

func in() []inner { fmt.Print("in "); return []inner{{one}} }

func main() {
	fs()[0](change())
	mkp().f(swap())
	one.f = shared[1]
	(*mkp()).f(swap())
	try(func() { fs()[5](change()) })
	in()[0].s.f(swap())
	in()[0].s.call(swap())
	m := map[string]func(int, int){}
	try(func() { m["x"](change()) })
	try(func() { var p *st; p.f(change()) })
	try(func() { var p *st; (*p).f(change()) })
	i := 5
	try(func() { shared[i](change()) })
	arr := func() map[string][]func(int, int) { fmt.Print("arr "); return map[string][]func(int, int){"k": shared} }
	arr()["k"][1](change())
	defer in()[0].s.f(swap())
	func() { defer fs()[0](change()) }()
	x := func() int { return 1 }() + func() int { fs()[1](change()); return 2 }()
	fmt.Println(x)
	any(fs()[1]).(func(int, int))(change())
	fs()[1:][0](change())
}

func chg1() int { shared[0] = func(a, b int) { fmt.Println("newer", a, b) }; fmt.Print("chg1 "); return 9 }

func init() {
	shared[0] = func(a, b int) { fmt.Println("orig", a, b) }
	fs()[0](chg1(), 2)
	shared[0] = func(a, b int) { fmt.Println("orig", a, b) }
	shared[0](chg1(), 2)
	one.f = func(a, b int) { fmt.Println("orig f", a, b) }
	set := func() int { one.f = func(a, b int) { fmt.Println("new f", a, b) }; return 1 }
	mkp().f(set(), 2)
	one.f = func(a, b int) { fmt.Println("orig f", a, b) }
	one.f(set(), 2)
	shared[0] = func(a, b int) { fmt.Println("old", a, b) }
	one = &st{shared[1]}
}
