// A one-way channel as reflect's argument for a channel of the same direction: Call and CallSlice of a func, a method, a
// variadic one and one of MakeFunc, SetMapIndex, Append, Set of an element, and Send. A declared func or method says which
// direction its parameter has, so the calls that Go refuses are refused with Go's words. A func literal, a method value and
// the element of a container do not say it in C#, so only calls that Go runs are asked of those.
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
func fixed(c <-chan int, n ...int) string   { return fmt.Sprint(kind(c), n) }
func give() <-chan int                      { return nil }
func two(a chan<- int, b <-chan int) string { return kind(a) + kind(b) }

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	fmt.Println(name, f())
}

// What Go assigns to each kind of channel, by the names of args.
var assignable = map[string]map[string]bool{
	"<-chan": {"<-chan": true, "chan": true, "Named": true, "nil <-chan": true},
	"chan<-": {"chan<-": true, "chan": true, "Named": true},
	"chan":   {"chan": true, "Named": true},
}

func main() {
	c := make(chan int, 1)
	args := []struct {
		n string
		v reflect.Value
	}{{"<-chan", reflect.ValueOf((<-chan int)(c))}, {"chan<-", reflect.ValueOf((chan<- int)(c))}, {"chan", reflect.ValueOf(c)}, {"chan string", reflect.ValueOf(make(chan string))},
		{"Named", reflect.ValueOf(Named(c))}, {"nil <-chan", reflect.Zero(reflect.TypeOf((<-chan int)(c)))}}
	t := T{1}
	var i I = t
	iv := reflect.ValueOf(&i).Elem()
	callees := []struct {
		n    string
		open bool
		f    [3]reflect.Value
	}{
		{"func", false, [3]reflect.Value{reflect.ValueOf(recv), reflect.ValueOf(send), reflect.ValueOf(both)}},
		{"literal", true, [3]reflect.Value{reflect.ValueOf(func(c <-chan int) string { return kind(c) }), reflect.ValueOf(func(c chan<- int) string { return kind(c) }), reflect.ValueOf(func(c chan int) string { return kind(c) })}},
		{"method value", true, [3]reflect.Value{reflect.ValueOf(t.Recv), reflect.ValueOf(t.Send), reflect.ValueOf(t.Both)}},
		{"method", false, [3]reflect.Value{reflect.ValueOf(t).MethodByName("Recv"), reflect.ValueOf(t).MethodByName("Send"), reflect.ValueOf(t).MethodByName("Both")}},
		{"promoted", false, [3]reflect.Value{reflect.ValueOf(E{t}).MethodByName("Recv"), reflect.ValueOf(E{t}).MethodByName("Send"), reflect.ValueOf(E{t}).MethodByName("Both")}},
		{"interface", false, [3]reflect.Value{iv.MethodByName("Recv"), iv.MethodByName("Send"), iv.MethodByName("Both")}},
		{"interface value", true, [3]reflect.Value{reflect.ValueOf(i.Recv), reflect.ValueOf(i.Send), reflect.ValueOf(i.Both)}},
	}
	for _, f := range callees {
		for k, p := range []string{"<-chan", "chan<-", "chan"} {
			for _, a := range args {
				if f.open && !assignable[p][a.n] {
					continue
				}
				try(fmt.Sprintf("%s(%s) of %s:", f.n, p, a.n), func() any { return f.f[k].Call([]reflect.Value{a.v})[0] })
			}
		}
	}
	for _, a := range args {
		x := []reflect.Value{a.v}
		try("RF of "+a.n+":", func() any { return reflect.ValueOf(RF(recv)).Call(x)[0] })
		try("fixed of "+a.n+":", func() any { return reflect.ValueOf(fixed).Call([]reflect.Value{a.v, reflect.ValueOf(3)})[0] })
		try("CallSlice of "+a.n+":", func() any {
			return reflect.ValueOf(fixed).CallSlice([]reflect.Value{a.v, reflect.ValueOf([]int{3, 4})})[0]
		})
		try("Method.Func of "+a.n+":", func() any {
			m, _ := reflect.TypeOf(t).MethodByName("Recv")
			return m.Func.Call([]reflect.Value{reflect.ValueOf(t), a.v})[0]
		})
		try("expression of "+a.n+":", func() any { return reflect.ValueOf(T.Recv).Call([]reflect.Value{reflect.ValueOf(t), a.v})[0] })

		if a.n == "<-chan" || a.n == "chan<-" || a.n == "nil <-chan" {
			try("Named of "+a.n+":", func() any { return reflect.ValueOf(named).Call(x)[0] })
		}

		if !assignable["<-chan"][a.n] {
			continue
		}

		try("NamedR of "+a.n+":", func() any { return reflect.ValueOf(namedR).Call(x)[0] })
		try("variadic of "+a.n+":", func() any { return reflect.ValueOf(many).Call([]reflect.Value{reflect.ValueOf(7), a.v, a.v})[0] })
		try("MakeFunc of "+a.n+":", func() any {
			f := reflect.MakeFunc(reflect.TypeOf(recv), func(in []reflect.Value) []reflect.Value {
				return []reflect.Value{reflect.ValueOf(fmt.Sprint("made ", in[0].Cap()))}
			})
			return f.Call(x)[0]
		})
		try("MakeFunc result "+a.n+":", func() any {
			return reflect.MakeFunc(reflect.TypeOf(give), func([]reflect.Value) []reflect.Value { return x }).Call(nil)[0].Cap()
		})
		m := map[string]<-chan int{}
		try("SetMapIndex of "+a.n+":", func() any { reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), a.v); return cap(m["k"]) })
		s := []<-chan int{nil}
		try("Append of "+a.n+":", func() any {
			s := reflect.Append(reflect.ValueOf(s), a.v)
			return fmt.Sprint(s.Len(), s.Index(1).Cap())
		})
		try("Set of an element, "+a.n+":", func() any { reflect.ValueOf(s).Index(0).Set(a.v); return cap(s[0]) })
		r := [2]<-chan int{}
		try("Set of an array's, "+a.n+":", func() any { reflect.ValueOf(&r).Elem().Index(1).Set(a.v); return cap(r[1]) })
		cc := make(chan (<-chan int), 1)
		try("Send of "+a.n+":", func() any { reflect.ValueOf(cc).Send(a.v); return cap(<-cc) })
	}

	// The variable and the field say their direction.
	var st struct {
		R <-chan int
		S chan<- int
		B chan int
	}
	e := reflect.ValueOf(&st).Elem()
	var b chan int
	for _, a := range args {
		for i := range 3 {
			try(fmt.Sprint("field ", i, " of ", a.n, ":"), func() any { e.Field(i).Set(a.v); return e.Field(i).Cap() })
		}
		try("variable of "+a.n+":", func() any { reflect.ValueOf(&b).Elem().Set(a.v); return cap(b) })
	}
	try("two", func() any { return reflect.ValueOf(two).Call([]reflect.Value{args[1].v, args[0].v})[0] })
	try("two swapped", func() any { return reflect.ValueOf(two).Call([]reflect.Value{args[0].v, args[1].v})[0] })
	types()
}
