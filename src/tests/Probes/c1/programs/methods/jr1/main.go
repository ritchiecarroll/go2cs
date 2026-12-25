package main

import (
	"fmt"
	"reflect"
)

func recv(c <-chan int) int          { return cap(c) }
func send(c chan<- int)              { c <- 7 }
func many(c ...<-chan int) int       { return len(c) }
func ret(c <-chan int) <-chan int    { return c }
func slc(c []<-chan int) int         { return len(c) }
func ptr(c *<-chan int) int          { return cap(*c) }
func mp(c map[string]<-chan int) int { return len(c) }
func st(b box) int                   { return cap(b.C) }

type box struct{ C <-chan int }
type RC <-chan int

func named(c RC) int { return cap(c) }

type S struct{}

func (S) M(c <-chan int) int { return cap(c) }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	c := make(chan int, 4)
	c <- 1
	c <- 2
	c <- 3
	var r <-chan int = c
	var s chan<- int = c
	call := func(f any, a ...any) any {
		in := make([]reflect.Value, len(a))
		for i := range a {
			in[i] = reflect.ValueOf(a[i])
		}
		out := reflect.ValueOf(f).Call(in)
		if len(out) == 0 {
			return "ok"
		}
		return out[0].Kind()
	}
	try("recv", func() any { return call(recv, r) })
	try("recv both", func() any { return call(recv, c) })
	try("recv send", func() any { return call(recv, s) })
	try("send", func() any { return call(send, s) })
	try("lit", func() any { return call(func(x <-chan int) int { return cap(x) }, r) })
	try("many", func() any { return call(many, r, r) })
	try("ret", func() any { return call(ret, r) })
	try("ret of ret", func() any {
		o := reflect.ValueOf(ret).Call([]reflect.Value{reflect.ValueOf(r)})
		return reflect.ValueOf(ret).Call(o)[0].Kind()
	})
	try("slc", func() any { return call(slc, []<-chan int{r}) })
	try("ptr", func() any { return call(ptr, &r) })
	try("map", func() any { return call(mp, map[string]<-chan int{"a": r}) })
	try("struct", func() any { return call(st, box{r}) })
	try("named", func() any { return call(named, r) })
	try("named2", func() any { return call(named, RC(r)) })
	try("recv named", func() any { return call(recv, RC(r)) })
	try("method", func() any { return reflect.ValueOf(S{}).Method(0).Call([]reflect.Value{reflect.ValueOf(r)})[0] })
	try("expr", func() any { return call(S.M, S{}, r) })
	try("bidi", func() any { return call(func(x chan int) int { return cap(x) }, r) })
	try("callslice", func() any {
		return reflect.ValueOf(many).CallSlice([]reflect.Value{reflect.ValueOf([]<-chan int{r})})[0]
	})
	try("makefunc", func() any {
		f := reflect.MakeFunc(reflect.TypeOf(ret), func(a []reflect.Value) []reflect.Value { return a })
		return f.Interface().(func(<-chan int) <-chan int)(r) == r
	})
	try("field", func() any { b := &box{}; reflect.ValueOf(b).Elem().Field(0).Set(reflect.ValueOf(r)); return b.C == r })
	try("elem", func() any {
		x := []<-chan int{nil}
		reflect.ValueOf(x).Index(0).Set(reflect.ValueOf(r))
		return x[0] == r
	})
	try("append", func() any {
		x := []<-chan int{nil}
		return reflect.Append(reflect.ValueOf(x), reflect.ValueOf(r)).Len()
	})
	try("append nil", func() any { var x []<-chan int; return reflect.Append(reflect.ValueOf(x), reflect.ValueOf(r)).Len() })
	try("setmap", func() any {
		m := map[string]<-chan int{}
		reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(r))
		return len(m)
	})
	try("setmapkey", func() any {
		m := map[<-chan int]int{r: 5}
		return reflect.ValueOf(m).MapIndex(reflect.ValueOf(r))
	})
	try("ptrset", func() any { var x <-chan int; reflect.ValueOf(&x).Elem().Set(reflect.ValueOf(r)); return x == r })
	try("send val", func() any {
		cc := make(chan (<-chan int), 1)
		reflect.ValueOf(cc).Send(reflect.ValueOf(r))
		return len(cc)
	})
	try("arr", func() any {
		var x [1]<-chan int
		reflect.ValueOf(&x).Elem().Index(0).Set(reflect.ValueOf(r))
		return x[0] == r
	})
	try("new", func() any {
		x := reflect.New(reflect.TypeOf(r))
		x.Elem().Set(reflect.ValueOf(r))
		return x.Elem().Kind()
	})
	try("callnew", func() any {
		x := reflect.New(reflect.TypeOf(recv).In(0))
		x.Elem().Set(reflect.ValueOf(r))
		return reflect.ValueOf(recv).Call([]reflect.Value{x.Elem()})[0]
	})
}
