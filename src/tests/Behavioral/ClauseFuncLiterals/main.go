// A func literal in a clause of a control statement (an if, switch or type switch init, a type switch guard, a loop's
// condition or post) assigns the enclosing function's variables, as it does anywhere else.
package main

import "fmt"

type C struct{ n int }

type E struct{ msg string }

func (e E) Error() string { return e.msg }

func id(f func() int) int { return f() }

func guard() {
	i := 1
	switch v := func() any { i = 2; return C{i} }().(type) {
	case C:
		fmt.Println("guard", v.n, i)
	}
}

func guardExpr() {
	i := 1
	switch func() any { i = 2; j := i; i := 7; j += i; return j }().(type) {
	case int:
		fmt.Println("guardExpr", i)
	}
}

func guardInit() {
	i := 1
	switch k := id(func() int { i = 3; return i }); v := any(k).(type) {
	case int:
		fmt.Println("guardInit", v, i)
	}
}

func guardInitCall() {
	i := 1
	switch id(func() int { i = 3; return i }); v := any(i).(type) {
	case int:
		fmt.Println("guardInitCall", v, i)
	}
}

func switchTag() {
	i := 1
	switch id(func() int { i = 4; return i }) {
	case 4:
		fmt.Println("switchTag", i)
	}
}

func switchInitCall() {
	i := 1
	switch id(func() int { i = 4; return i }); i {
	case 4:
		fmt.Println("switchInitCall", i)
	}
}

func switchCase() {
	i := 1
	switch 5 {
	case id(func() int { i = 5; return i }):
		fmt.Println("switchCase", i)
	}
}

func ifInit() {
	i := 1
	if id(func() int { i = 6; return i }); i == 6 {
		fmt.Println("ifInit", i)
	}
	if k := id(func() int { i = 7; return i }); k == 7 {
		fmt.Println("ifInit2", i)
	}
	if id(func() int { i = 8; return i }) == 8 {
		fmt.Println("ifCond", i)
	}
}

func forParts() {
	i := 1
	for k := id(func() int { i = 9; return 0 }); k < id(func() int { i = 10; return 1 }); k += id(func() int { i++; return 1 }) {
		fmt.Println("for", i)
	}
	fmt.Println("for", i)
}

func rangeX() {
	i := 1
	for range func() []int { i = 11; return []int{1} }() {
		fmt.Println("range", i)
	}
}

func sel() {
	i := 1
	ch := make(chan int, 1)
	select {
	case ch <- id(func() int { i = 12; return i }):
		fmt.Println("send", i)
	}
	select {
	case v := <-func() chan int { i = 13; return ch }():
		fmt.Println("recv", v, i)
	}
	a := []int{0}
	ch <- 1
	select {
	case a[id(func() int { i = 14; return 0 })] = <-ch:
		fmt.Println("recvassign", a, i)
	}
}

func others() {
	i := 1
	a := []int{0, 0}
	a[id(func() int { i = 15; return 1 })]++
	fmt.Println("incdec", a, i)
	ch := make(chan int, 1)
	ch <- id(func() int { i = 16; return 1 })
	fmt.Println("chansend", i)
	a[id(func() int { i = 17; return 0 })] += 3
	fmt.Println("opassign", a, i)
	a[id(func() int { i = 18; return 0 })] = 3
	fmt.Println("assign", a, i)
	var z = id(func() int { i = 19; return 0 })
	fmt.Println("var", z, i)
	func() {
		defer fmt.Println("defer", id(func() int { i = 20; return i }))
	}()
	fmt.Println(i)
	done := make(chan int)
	go func(n int) { done <- n }(id(func() int { i = 21; return i }))
	fmt.Println(<-done, i)
	var err error = E{"x"}
	switch e := func() error { i = 22; return err }().(type) {
	case nil:
	case E:
		fmt.Println(e.msg, i)
	default:
		fmt.Println(e, i)
	}
	switch func() error { i = 23; return err }() {
	case nil:
		fmt.Println("nil", i)
	case err:
		fmt.Println("same", i)
	}
	switch func() error { i = 24; return err }().(type) {
	case E:
		fmt.Println("E", i)
	}
	switch n := func() int { i = 25; return len(err.Error()) }(); n {
	case 1:
		fmt.Println("one", n, i)
	default:
		fmt.Println("other", n, i)
	}
}

func main() {
	guard()
	guardExpr()
	guardInit()
	guardInitCall()
	switchTag()
	switchInitCall()
	switchCase()
	ifInit()
	forParts()
	rangeX()
	sel()
	others()
	forClauses()
}
