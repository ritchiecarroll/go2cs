// A goroutine started with one string argument for a parameter of an empty interface type.
package main

import "fmt"

type T struct{ tag string }

type Any = any

type Named interface{}

type MyS string

var out = make(chan string)

func named(x any)          { out <- fmt.Sprintf("%T:%v", x, x) }
func namedA(x Any)         { out <- fmt.Sprintf("%T:%v", x, x) }
func namedN(x Named)       { out <- fmt.Sprintf("%T:%v", x, x) }
func (t T) method(x any)   { out <- fmt.Sprintf("%s %T:%v", t.tag, x, x) }
func (t *T) pmethod(x any) { out <- fmt.Sprintf("%s %T:%v", t.tag, x, x) }
func generic[X any](x X)   { out <- fmt.Sprintf("%T:%v", x, x) }
func variadic(xs ...any)   { out <- fmt.Sprintf("%d %T:%v", len(xs), xs[0], xs[0]) }
func withResult(x any) int { out <- fmt.Sprintf("%T:%v", x, x); return 1 }
func name() string         { return "called" }

func main() {
	s := "str"
	t := T{"t"}
	fv := named
	var iface interface{ method(any) } = t

	go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }(s)
	fmt.Println("01 literal, variable |", <-out)
	go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }("lit")
	fmt.Println("02 literal, constant |", <-out)
	go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }(name())
	fmt.Println("03 literal, call |", <-out)
	go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }(s + "!")
	fmt.Println("04 literal, expression |", <-out)
	go func(x Any) { out <- fmt.Sprintf("%T:%v", x, x) }(s)
	fmt.Println("05 literal, alias of any |", <-out)
	go func(x Named) { out <- fmt.Sprintf("%T:%v", x, x) }(s)
	fmt.Println("06 literal, named empty interface |", <-out)
	go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }(MyS("mine"))
	fmt.Println("07 literal, defined string type |", <-out)
	go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }(nil)
	fmt.Println("08 literal, nil |", <-out)
	go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }(any(s))
	fmt.Println("09 literal, converted to any |", <-out)
	go named(s)
	fmt.Println("10 named function |", <-out)
	go named("lit")
	fmt.Println("11 named function, constant |", <-out)
	go namedA(s)
	fmt.Println("12 named function, alias of any |", <-out)
	go namedN(s)
	fmt.Println("13 named function, named interface |", <-out)
	go t.method(s)
	fmt.Println("14 method value |", <-out)
	go (&t).pmethod(s)
	fmt.Println("15 pointer method |", <-out)
	go fv(s)
	fmt.Println("16 func variable |", <-out)
	go iface.method(s)
	fmt.Println("17 interface method |", <-out)
	go generic(s)
	fmt.Println("18 generic function |", <-out)
	go generic[any](s)
	fmt.Println("19 generic function at any |", <-out)
	go variadic(s)
	fmt.Println("20 variadic |", <-out)
	go withResult(s)
	fmt.Println("21 with a result |", <-out)
	go func(x any) int { out <- fmt.Sprintf("%T:%v", x, x); return 1 }(s)
	fmt.Println("22 literal with a result |", <-out)
	go func(x any, n int) { out <- fmt.Sprintf("%T:%v %d", x, x, n) }(s, 2)
	fmt.Println("23 literal, two parameters |", <-out)
	go func(x fmt.Stringer) { out <- fmt.Sprintf("%v", x == nil) }(nil)
	fmt.Println("24 literal, non-empty interface |", <-out)
	func() {
		defer func(x any) { fmt.Println("25 defer of a literal |", fmt.Sprintf("%T:%v", x, x)) }(s)
		defer named2(s)
	}()
	for _, v := range []string{"a", "b"} {
		go func(x any) { out <- fmt.Sprintf("%T:%v", x, x) }(v)
		fmt.Println("27 literal in a loop |", <-out)
	}
}

func named2(x any) { fmt.Println("26 defer of a named function |", fmt.Sprintf("%T:%v", x, x)) }
