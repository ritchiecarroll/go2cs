package main

import (
	"fmt"
	"reflect"
)

func handler(args []reflect.Value) []reflect.Value {
	fmt.Println("handler", recover(), len(args))
	return nil
}
func withInt(args []reflect.Value) []reflect.Value {
	fmt.Println("withInt", recover(), args[0].Int())
	return []reflect.Value{args[0]}
}
func outer(args []reflect.Value) []reflect.Value { catch(); return nil }
func catch()                                     { fmt.Println("catch", recover()) }
func catchN(n int) int                           { fmt.Println("catchN", recover(), n); return n }
func helper()                                    { catch() }

type H struct{ n int }

func (h H) Do(args []reflect.Value) []reflect.Value {
	fmt.Println("do", recover(), h.n)
	return nil
}

type G[T any] struct{ v T }

func (g G[T]) M()        { fmt.Println("G.M", recover(), g.v) }
func (g *G[T]) P(n T)    { fmt.Println("G.P", recover(), n) }
func (g G[T]) Q() (T, int) { fmt.Println("G.Q", recover()); return g.v, 1 }

type F func()

func (f F) Run() { fmt.Println("F.Run", recover()) }

type N func(int) int
type E struct{ H }

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "went on:", r)
		}
	}()
	f()
}
func main() {
	fn := reflect.TypeOf((func())(nil))
	run("named", func() {
		f := reflect.MakeFunc(fn, handler).Interface().(func())
		defer f()
		panic(1)
	})
	run("args", func() {
		f := reflect.MakeFunc(reflect.TypeOf(func(int) int { return 0 }), withInt).Interface().(func(int) int)
		defer f(7)
		panic(3)
	})
	run("method", func() {
		f := reflect.MakeFunc(fn, H{4}.Do).Interface().(func())
		defer f()
		panic(4)
	})
	run("var", func() {
		var f func()
		reflect.ValueOf(&f).Elem().Set(reflect.MakeFunc(fn, handler))
		defer f()
		panic(5)
	})
	run("convert", func() {
		f := reflect.ValueOf(catch).Convert(reflect.TypeOf(F(nil))).Interface().(F)
		defer f()
		panic(8)
	})
	run("convert int", func() {
		f := reflect.ValueOf(catchN).Convert(reflect.TypeOf(N(nil))).Interface().(N)
		defer f(2)
		panic(9)
	})
	run("convert back", func() {
		f := reflect.ValueOf(N(catchN)).Convert(reflect.TypeOf(catchN)).Interface().(func(int) int)
		defer f(2)
		panic(10)
	})
	run("convert helper", func() {
		f := reflect.ValueOf(helper).Convert(reflect.TypeOf(F(nil))).Interface().(F)
		defer f()
		panic(11)
	})
	run("func type's method", func() {
		f := F(helper)
		defer f.Run()
		panic(12)
	})
	run("func type's method value", func() {
		f := F(helper).Run
		defer f()
		panic(13)
	})
	run("generic", func() {
		defer reflect.ValueOf(G[int]{3}).Method(0).Interface().(func())()
		panic(14)
	})
	run("generic func", func() {
		defer reflect.TypeOf(G[string]{}).Method(0).Func.Interface().(func(G[string]))(G[string]{"g"})
		panic(15)
	})
	run("generic pointer", func() {
		m, _ := reflect.TypeOf(&G[string]{}).MethodByName("P")
		defer m.Func.Interface().(func(*G[string], string))(&G[string]{"g"}, "x")
		panic(16)
	})
	run("generic results", func() {
		m, _ := reflect.TypeOf(G[string]{}).MethodByName("Q")
		defer m.Func.Interface().(func(G[string]) (string, int))(G[string]{"g"})
		panic(17)
	})
	run("generic through pointer", func() {
		m, _ := reflect.TypeOf(&G[string]{}).MethodByName("M")
		defer m.Func.Interface().(func(*G[string]))(&G[string]{"g"})
		panic(18)
	})
	run("promoted", func() {
		m, _ := reflect.TypeOf(E{}).MethodByName("Do")
		defer m.Func.Interface().(func(E, []reflect.Value) []reflect.Value)(E{H{6}}, nil)
		panic(19)
	})
	run("assign", func() {
		var f F
		reflect.ValueOf(&f).Elem().Set(reflect.ValueOf(helper))
		defer f()
		panic(20)
	})
	run("func value helper", func() {
		fs := []func(){helper}
		defer fs[0]()
		panic(21)
	})
	run("handler calls catch", func() {
		f := reflect.MakeFunc(fn, outer).Interface().(func())
		defer f()
		panic(22)
	})
}
