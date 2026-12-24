package main

import (
	"fmt"
	"reflect"
)

type T struct{ n int }

func (T) Recv(c <-chan int) string { return kind(c) }
func (T) Send(c chan<- int) string { return kind(c) }
func (T) Both(c chan int) string   { return kind(c) }

type E struct{ T }

type I interface {
	Recv(<-chan int) string
	Send(chan<- int) string
	Both(chan int) string
}

type (
	Named  chan int
	NamedR <-chan int
	RF     func(<-chan int) string
)

func kind(c any) string { return fmt.Sprintf("%T", c) }

func recv(c <-chan int) string              { return kind(c) }
func send(c chan<- int) string              { return kind(c) }
func both(c chan int) string                { return kind(c) }
func named(c Named) string                  { return kind(c) }
func namedR(c NamedR) string                { return kind(c) }
func many(n int, cs ...<-chan int) string   { return fmt.Sprint(n, len(cs), cap(cs[0])) }
func manyBoth(cs ...chan int) string        { return fmt.Sprint(len(cs)) }
func fixed(c <-chan int, n ...int) string   { return fmt.Sprint(kind(c), n) }
func two(a chan<- int, b <-chan int) string { return kind(a) + kind(b) }

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	c := make(chan int, 1)
	args := []struct {
		n string
		v reflect.Value
	}{{"<-chan", reflect.ValueOf((<-chan int)(c))}, {"chan<-", reflect.ValueOf((chan<- int)(c))}, {"chan", reflect.ValueOf(c)}, {"chan string", reflect.ValueOf(make(chan string))},
		{"Named", reflect.ValueOf(Named(c))}, {"NamedR", reflect.ValueOf(NamedR(c))}, {"nil <-chan", reflect.Zero(reflect.TypeOf((<-chan int)(c)))}}
	t := T{1}
	var i I = t
	iv := reflect.ValueOf(&i).Elem()
	callees := []struct {
		n string
		f [3]reflect.Value
	}{
		{"func", [3]reflect.Value{reflect.ValueOf(recv), reflect.ValueOf(send), reflect.ValueOf(both)}},
		{"literal", [3]reflect.Value{reflect.ValueOf(func(c <-chan int) string { return kind(c) }), reflect.ValueOf(func(c chan<- int) string { return kind(c) }), reflect.ValueOf(func(c chan int) string { return kind(c) })}},
		{"method value", [3]reflect.Value{reflect.ValueOf(t.Recv), reflect.ValueOf(t.Send), reflect.ValueOf(t.Both)}},
		{"method", [3]reflect.Value{reflect.ValueOf(t).MethodByName("Recv"), reflect.ValueOf(t).MethodByName("Send"), reflect.ValueOf(t).MethodByName("Both")}},
		{"promoted", [3]reflect.Value{reflect.ValueOf(E{t}).MethodByName("Recv"), reflect.ValueOf(E{t}).MethodByName("Send"), reflect.ValueOf(E{t}).MethodByName("Both")}},
		{"interface", [3]reflect.Value{iv.MethodByName("Recv"), iv.MethodByName("Send"), iv.MethodByName("Both")}},
		{"interface value", [3]reflect.Value{reflect.ValueOf(i.Recv), reflect.ValueOf(i.Send), reflect.ValueOf(i.Both)}},
	}
	for _, f := range callees {
		for k, p := range []string{"<-chan", "chan<-", "chan"} {
			for _, a := range args {
				try(fmt.Sprintf("%s(%s) of %s:", f.n, p, a.n), func() any { return f.f[k].Call([]reflect.Value{a.v})[0] })
			}
		}
	}
	for _, a := range args {
		x := []reflect.Value{a.v}
		try("Named of "+a.n, func() any { return reflect.ValueOf(named).Call(x)[0] })
		try("NamedR of "+a.n, func() any { return reflect.ValueOf(namedR).Call(x)[0] })
		try("RF of "+a.n, func() any { return reflect.ValueOf(RF(recv)).Call(x)[0] })
		try("variadic of "+a.n, func() any { return reflect.ValueOf(many).Call([]reflect.Value{reflect.ValueOf(7), a.v, a.v})[0] })
		try("variadic chan of "+a.n, func() any { return reflect.ValueOf(manyBoth).Call(x)[0] })
		try("fixed of "+a.n, func() any { return reflect.ValueOf(fixed).Call([]reflect.Value{a.v, reflect.ValueOf(3)})[0] })
		try("CallSlice fixed of "+a.n, func() any {
			return reflect.ValueOf(fixed).CallSlice([]reflect.Value{a.v, reflect.ValueOf([]int{3, 4})})[0]
		})
		mk := func(f any) reflect.Value {
			return reflect.MakeFunc(reflect.TypeOf(f), func(in []reflect.Value) []reflect.Value {
				return []reflect.Value{reflect.ValueOf("made " + kind(in[0].Interface()))}
			})
		}
		try("MakeFunc of "+a.n, func() any { return mk(recv).Call(x)[0] })
		try("MakeFunc both of "+a.n, func() any { return mk(both).Call(x)[0] })
		try("Method.Func of "+a.n, func() any {
			m, _ := reflect.TypeOf(t).MethodByName("Recv")
			return m.Func.Call([]reflect.Value{reflect.ValueOf(t), a.v})[0]
		})
		try("expression of "+a.n, func() any { return reflect.ValueOf(T.Recv).Call([]reflect.Value{reflect.ValueOf(t), a.v})[0] })

		m := map[string]<-chan int{}
		try("SetMapIndex of "+a.n, func() any { reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), a.v); return len(m) })
		s := []<-chan int{nil}
		try("Append of "+a.n, func() any { return reflect.Append(reflect.ValueOf(s), a.v).Len() })
		try("Index.Set of "+a.n, func() any { reflect.ValueOf(s).Index(0).Set(a.v); return cap(s[0]) })
		cc := make(chan (<-chan int), 1)
		try("Send of "+a.n, func() any { reflect.ValueOf(cc).Send(a.v); return cap(<-cc) })
		mb, sb, cb := map[string]chan int{}, []chan int{nil}, make(chan chan int, 1)
		try("SetMapIndex both of "+a.n, func() any { reflect.ValueOf(mb).SetMapIndex(reflect.ValueOf("k"), a.v); return len(mb) })
		try("Append both of "+a.n, func() any { return reflect.Append(reflect.ValueOf(sb), a.v).Len() })
		try("Index.Set both of "+a.n, func() any { reflect.ValueOf(sb).Index(0).Set(a.v); return cap(sb[0]) })
		try("Send both of "+a.n, func() any { reflect.ValueOf(cb).Send(a.v); return cap(<-cb) })
		var st struct {
			R <-chan int
			B chan int
		}
		e := reflect.ValueOf(&st).Elem()
		try("field of "+a.n, func() any { e.Field(0).Set(a.v); return cap(st.R) })
		try("field both of "+a.n, func() any { e.Field(1).Set(a.v); return cap(st.B) })
	}
	try("two", func() any { return reflect.ValueOf(two).Call([]reflect.Value{args[1].v, args[0].v})[0] })
	try("two swapped", func() any { return reflect.ValueOf(two).Call([]reflect.Value{args[0].v, args[1].v})[0] })
}
