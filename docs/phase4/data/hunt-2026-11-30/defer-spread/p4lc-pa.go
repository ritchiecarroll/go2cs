package main

import "fmt"

type Stop func(error)

func f1(tag string, n int) { fmt.Println("f1", tag, n) }
func f2(tag string, n int) { fmt.Println("f2", tag, n) }

func two() (int, func(error)) { return 7, func(error) { fmt.Println("stop from two") } }

func use1(n int, s Stop) { fmt.Println("use1", n); s(nil) }
func use2(n int, s Stop) { fmt.Println("use2", n); s(nil) }

// 1: a generic body's parameter, set to nil afterwards
func generic[T any](f func(string, T), x T) {
	defer f("generic", x)
	f = nil
}

// 2: a local that calls itself, reassigned afterwards
func selfRef() {
	var f func(string, int)
	f = func(tag string, n int) {
		if n > 0 {
			f(tag, n-1)
			return
		}
		fmt.Println("self", tag)
	}
	defer f("self-ref", 1)
	f = f2
}

// 3: a named result with a result of its own, arity zero
func namedZero() (c func() int) {
	c = func() int { fmt.Println("c1"); return 1 }
	defer c()
	c = func() int { fmt.Println("c2"); return 2 }
	return
}

// 4: a multi-value spread into a parameter callee, defer and go
func spreadParam(c func(int, Stop)) {
	defer c(two())
	c = use2
}

func spreadGo(c func(int, Stop)) {
	go c(two())
	c = use2
}

// 5: go on a parameter, on a local a literal writes, and at arity zero with a result
func goForms(f func(string, int), z func() int, ch chan bool) {
	go f("go param", 1)
	f = f2
	<-ch
	g := f
	g = func(tag string, n int) { f1(tag, n); ch <- true }
	go g("go boxed", 2)
	func() { g = f2 }()
	<-ch
	go z()
	z = func() int { fmt.Println("z2"); ch <- true; return 0 }
	<-ch
}

// 6: an argument that assigns the callee
func argAssigns(f func(string, int)) {
	swap := func() int { f = f2; return 3 }
	defer f("arg assigns", swap())
}

// 7: a per-iteration local, a shadow, a comma-ok binding and a nil check
func locals(fs []func(string, int), x any) {
	for i := 0; i < 2; i++ {
		f := fs[i]
		defer f("loop", i)
		f = f2
	}
	f := fs[0]
	{
		f := f
		defer f("shadow", 1)
		f = f2
	}
	if g, ok := x.(func(string, int)); ok {
		defer g("comma-ok", 2)
		g = f2
	}
	if f != nil {
		defer f("nil check", 3)
	}
	f = f2
}

// 8: a method's parameter, and a void parameter at arity zero
type T struct{ name string }

func (t *T) run(f func(string, int), c func()) {
	defer f(t.name, 4)
	defer c()
	f = f2
	c = func() { fmt.Println("c2") }
}

func main() {
	generic(func(tag string, n int) { fmt.Println("g1", tag, n) }, 5)
	selfRef()
	fmt.Println(namedZero()())
	spreadParam(use1)
	done := make(chan bool)
	spreadGo(func(n int, s Stop) { fmt.Println("go use1", n); s(nil); done <- true })
	<-done
	ch := make(chan bool)
	goForms(func(tag string, n int) { f1(tag, n); ch <- true }, func() int { fmt.Println("z1"); ch <- true; return 0 }, ch)
	argAssigns(f1)
	locals([]func(string, int){f1, f1}, f1)
	(&T{"method"}).run(f1, func() { fmt.Println("c1") })
}
