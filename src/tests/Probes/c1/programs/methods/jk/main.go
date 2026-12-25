package main

import (
	"fmt"
	"reflect"
)

type S struct{ n int }

func (s S) Val(a [2]int) [3]int            { return [3]int{s.n} }
func (s S) Ch(c <-chan int) chan<- int     { return nil }
func (s *S) Uses(a [2]int) int             { s.n++; return s.n }
func (s *S) Unused(a [2]int) int           { return a[0] }
func (*S) NoName(a *[2]int, c <-chan int)  {}
func (s *S) ChUses(c <-chan int)           { s.n++ }
func (s *S) Cb(f func([2]int, <-chan int)) { s.n++ }

type E struct{ S }

func decl(c <-chan int) chan<- int { return nil }
func cb(f func(<-chan int))        {}

type T struct{ F func(<-chan int) }

func main() {
	s := S{}
	for _, t := range []reflect.Type{reflect.TypeOf(&s), reflect.TypeOf(&E{})} {
		for i := range t.NumMethod() {
			fmt.Println("type ", t.Method(i).Name, t.Method(i).Type)
		}
	}
	for i := range reflect.TypeOf(&s).NumMethod() {
		fmt.Println("bound", reflect.TypeOf(&s).Method(i).Name, reflect.ValueOf(&s).Method(i).Type())
	}
	fmt.Println("expr  Val", reflect.TypeOf(S.Val))
	fmt.Println("expr  Uses", reflect.TypeOf((*S).Uses))
	fmt.Println("expr  Unused", reflect.TypeOf((*S).Unused))
	fmt.Println("expr  E.Val", reflect.TypeOf(E.Val))
	fmt.Println("expr  E.Ch", reflect.TypeOf(E.Ch))
	fmt.Println("value Val", reflect.TypeOf(s.Val))
	fmt.Println("value Ch", reflect.TypeOf(s.Ch))
	fmt.Println("decl", reflect.TypeOf(decl))
	fmt.Println("cb", reflect.TypeOf(cb))
	fmt.Println("lit", reflect.TypeOf(func(c <-chan int) {}))
	var nf func(<-chan int)
	fmt.Println("nil", reflect.TypeOf(nf))
	fmt.Println("field", reflect.TypeOf(T{}).Field(0).Type)
	fmt.Println("for", reflect.TypeFor[func(<-chan int)]())
	fmt.Println("eq", reflect.TypeOf(decl) == reflect.TypeFor[func(<-chan int) chan<- int]())
	fmt.Println("dir", reflect.ValueOf(s).Method(0).Type().In(0).ChanDir())
}
