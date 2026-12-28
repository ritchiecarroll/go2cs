package main

import (
	"fmt"
	"reflect"

	"ChannelDirectionInTypes/lib"
	"ChannelDirectionInTypes/typefor"
)

type S struct {
	A []<-chan int
	B map[string]chan<- int
	P *<-chan int
	F func(<-chan int) chan<- int
	N [2][]<-chan int
}
type Named []<-chan int
type NC <-chan int

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	f()
}

func typ[T any]() reflect.Type { return reflect.TypeFor[T]() }
func none() <-chan int         { return nil }
func recv(c <-chan int)        {}

func main() {
	c := make(chan int, 4)
	c <- 1
	c <- 2
	var r <-chan int = c
	var s chan<- int = c
	fmt.Println("== types")
	for _, v := range []any{r, s, c, []<-chan int{r}, []chan<- int{s}, []chan int{c}, [1]<-chan int{r}, map[string]<-chan int{"a": r}, map[<-chan int]int{r: 1},
		&r, []*<-chan int{&r}, [][]<-chan int{{r}}, func(<-chan int) {}, func() <-chan int { return r }, recv, S{}, Named{r}, []NC{r}, struct{ X []<-chan int }{},
		make(chan (<-chan int)), make(chan<- (<-chan int)), []func(<-chan int){}, map[string][]chan<- int{}} {
		fmt.Printf("%T | %v\n", v, reflect.TypeOf(v))
	}
	fmt.Println("== TypeFor")
	fmt.Println(typ[[]<-chan int](), typ[map[string]chan<- int](), typ[*[]<-chan int](), typ[func(...<-chan int)]())
	st := reflect.TypeOf(S{})
	for i := range st.NumField() {
		f := st.Field(i)
		fmt.Println(f.Name, f.Type, f.Type.Kind())
	}
	fmt.Println(st.Field(0).Type.Elem().ChanDir(), st.Field(1).Type.Elem().ChanDir(), st.Field(4).Type.Elem().Elem())
	fmt.Println("== equal")
	a, b, d := reflect.TypeOf([]<-chan int{}), reflect.TypeOf([]chan int{}), reflect.TypeOf([]chan<- int{})
	fmt.Println(b != nil, a == d, a == typ[[]<-chan int](), a.AssignableTo(d), a.ConvertibleTo(d), a.Elem().AssignableTo(b.Elem()), b.Elem().AssignableTo(a.Elem()))
	fmt.Println(reflect.SliceOf(reflect.TypeOf(r)), reflect.SliceOf(reflect.TypeOf(r)) == a, reflect.MapOf(reflect.TypeOf(""), reflect.TypeOf(s)), reflect.ArrayOf(2, a.Elem()))
	fmt.Println("== any")
	var x any = []<-chan int{r}
	_, ok1 := x.([]<-chan int)
	_, ok2 := x.([]chan int)
	_, ok3 := x.([]chan<- int)
	fmt.Println(ok1, ok2, ok3)
	switch x.(type) {
	case []chan int:
		fmt.Println("both")
	case []chan<- int:
		fmt.Println("send")
	case []<-chan int:
		fmt.Println("recv")
	}
	var y any = map[string]<-chan int{"k": r}
	_, ok1 = y.(map[string]<-chan int)
	_, ok2 = y.(map[string]chan int)
	fmt.Println(ok1, ok2)
	fmt.Println(any([1]<-chan int{r}) == any([1]<-chan int{r}))
	fmt.Println("== read")
	mv := reflect.ValueOf(map[string]<-chan int{"a": r})
	e := mv.MapIndex(reflect.ValueOf("a"))
	fmt.Println(e.Type(), e.CanConvert(reflect.TypeOf(c)), e.Type().ChanDir())
	e = reflect.ValueOf([]<-chan int{r}).Index(0)
	fmt.Println(e.Type())
	try("send", func() { e.Send(reflect.ValueOf(3)); fmt.Println("sent") })
	fmt.Println(reflect.ValueOf(func() <-chan int { return r }).Call(nil)[0].Type())
	fmt.Println("== write")
	m2 := map[string]<-chan int{}
	try("setmap", func() {
		reflect.ValueOf(m2).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(s))
		fmt.Println("stored")
	})
	try("append", func() { reflect.Append(reflect.ValueOf([]<-chan int{}), reflect.ValueOf(s)); fmt.Println("stored") })
	try("append both", func() {
		fmt.Println(reflect.Append(reflect.ValueOf([]<-chan int{}), reflect.ValueOf(c)).Index(0).Type())
	})
	try("index", func() {
		q := []<-chan int{nil}
		reflect.ValueOf(q).Index(0).Set(reflect.ValueOf(s))
		fmt.Println("stored")
	})
	try("call", func() {
		reflect.ValueOf(func(<-chan int) {}).Call([]reflect.Value{reflect.ValueOf(s)})
		fmt.Println("called")
	})
	try("makefunc", func() {
		f := reflect.MakeFunc(reflect.TypeOf(func() <-chan int { return nil }), func([]reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf(r)} })
		fmt.Println(f.Interface().(func() <-chan int)() == r)
	})
	fmt.Println("== nil")
	fmt.Println(reflect.ValueOf([]<-chan int{nil}).Index(0).Type(), reflect.ValueOf(none).Call(nil)[0].Type())
	fmt.Println("== a package's switch and defined types")
	fmt.Println(lib.Kind([]<-chan int{r}), lib.Kind([]chan<- int{s}), lib.Kind([]chan int{c}), lib.Kind(lib.Done{r}), lib.Kind(map[string]<-chan int{}))
	fmt.Println(reflect.TypeOf(lib.Done{}).Elem(), reflect.TypeOf([]<-chan int{}).AssignableTo(reflect.TypeOf(lib.Done{})), reflect.TypeOf([]chan<- int{}).AssignableTo(reflect.TypeOf(lib.Done{})))
	vr, vs := reflect.ValueOf(r), reflect.ValueOf(s)
	fmt.Println("== variadic")
	sum := reflect.ValueOf(func(n int, cs ...<-chan int) int { return n + len(cs) })
	fmt.Println(sum.Call([]reflect.Value{reflect.ValueOf(1), reflect.ValueOf(r), reflect.ValueOf(c)})[0], sum.Type())
	fmt.Println(sum.CallSlice([]reflect.Value{reflect.ValueOf(1), reflect.ValueOf([]<-chan int{r})})[0])
	try("variadic", func() { sum.Call([]reflect.Value{reflect.ValueOf(1), reflect.ValueOf(s)}) })
	try("slice", func() { sum.CallSlice([]reflect.Value{reflect.ValueOf(1), reflect.ValueOf([]chan<- int{c})}) })
	fmt.Println("== slots")
	mk := reflect.ValueOf(map[<-chan int]chan<- int{})
	mk.SetMapIndex(vr, vs)
	mk.SetMapIndex(vr, reflect.ValueOf(c))
	fmt.Println(mk.Len(), mk.MapIndex(vr).Type(), mk.MapIndex(vr).Pointer() == vs.Pointer(), mk.MapKeys()[0].Type())
	mk.SetMapIndex(vr, reflect.Value{})
	fmt.Println(mk.Len())
	try("key", func() { mk.SetMapIndex(vs, vs); fmt.Println("stored") })
	try("key get", func() { fmt.Println(mk.MapIndex(vs)) })
	try("elem", func() { mk.SetMapIndex(vr, vr) })
	cc := make(chan (<-chan int), 4)
	reflect.ValueOf(cc).Send(vr)
	reflect.ValueOf(cc).Send(reflect.ValueOf(c))
	try("send", func() { reflect.ValueOf(cc).Send(vs) })
	got, _ := reflect.ValueOf(cc).Recv()
	fmt.Println(got.Type(), len(cc))
	none := make(chan (<-chan int))
	close(none)
	got, _ = reflect.ValueOf(none).Recv()
	_, sel, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(none)}})
	fmt.Println(got.Type(), got.IsNil(), sel.Type())
	try("select", func() {
		reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(cc), Send: vs}})
	})
	reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(cc), Send: vr}})
	fmt.Println(len(cc), reflect.AppendSlice(reflect.ValueOf([]<-chan int{r}), reflect.ValueOf([]<-chan int{r})).Len())
	try("append slice", func() { reflect.AppendSlice(reflect.ValueOf([]<-chan int{r}), reflect.ValueOf([]chan<- int{c})) })
	fmt.Println(reflect.Copy(reflect.ValueOf(make([]<-chan int, 2)), reflect.ValueOf([]<-chan int{r})))
	fmt.Println("== defined types")
	defined()
	fmt.Println("== plain channels")
	plain()
	fmt.Println("== pointers and funcs")
	pointers()
	fmt.Println("== type arguments")
	typefor.Run()
	fmt.Println("== foreign")
	foreign()
}
