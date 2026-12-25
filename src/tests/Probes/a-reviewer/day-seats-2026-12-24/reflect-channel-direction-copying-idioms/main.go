// One-way channels in the idioms of a copying or decoding library: a new value of a field's type that is then set,
// a struct copied field by field, a slice, an array and a map copied element by element, reflect.Copy, AppendSlice,
// a pointer's target, a channel of channels, a made two-way channel given to one-way slots, and Select. Go runs
// every unit down to the line of dashes; after it come four that Go stops.
package main

import (
	"fmt"
	"reflect"
)

type RecvOnly <-chan int
type SendOnly chan<- int

type S struct {
	R  <-chan int
	W  chan<- int
	B  chan int
	NR RecvOnly
	NW SendOnly
	Rs []<-chan int
	Ws []chan<- int
	A  [1]<-chan int
	M  map[string]chan<- int
	MR map[string]<-chan int
	P  *<-chan int
	F  func(<-chan int) string
	I  any
}

var base = make(chan int, 1)

func drain() {
	for len(base) > 0 {
		<-base
	}
}

func useRecv(c <-chan int) string {
	if c == nil {
		return "nil"
	}
	drain()
	base <- 8
	return fmt.Sprint("got ", <-c)
}

func useSend(c chan<- int) string {
	if c == nil {
		return "nil"
	}
	drain()
	c <- 7
	return fmt.Sprint("sent ", <-base)
}

func declared(c <-chan int) string { return useRecv(c) }

func mk() S {
	r := (<-chan int)(base)
	return S{R: base, W: base, B: base, NR: RecvOnly(base), NW: SendOnly(base), Rs: []<-chan int{base}, Ws: []chan<- int{base},
		A: [1]<-chan int{base}, M: map[string]chan<- int{"k": base}, MR: map[string]<-chan int{"k": base}, P: &r, F: declared}
}

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

// clone is the copying library: a new value of v's type, filled from v by kind.
func clone(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Struct:
		out := reflect.New(v.Type()).Elem()
		for i := 0; i < v.NumField(); i++ {
			out.Field(i).Set(clone(v.Field(i)))
		}
		return out
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			out.Index(i).Set(clone(v.Index(i)))
		}
		return out
	case reflect.Array:
		out := reflect.New(v.Type()).Elem()
		for i := 0; i < v.Len(); i++ {
			out.Index(i).Set(clone(v.Index(i)))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		out := reflect.MakeMapWithSize(v.Type(), v.Len())
		for it := v.MapRange(); it.Next(); {
			out.SetMapIndex(it.Key(), clone(it.Value()))
		}
		return out
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		out := reflect.New(v.Type().Elem())
		out.Elem().Set(clone(v.Elem()))
		return out
	default:
		out := reflect.New(v.Type()).Elem()
		out.Set(v)
		return out
	}
}

func main() {
	s := mk()
	sv := reflect.ValueOf(s)
	for i := 0; i < sv.NumField(); i++ {
		name := sv.Type().Field(i).Name
		show("clone of field "+name, func() string {
			c := clone(sv.Field(i))
			return fmt.Sprint(c.Kind(), " ", c.Type() == sv.Field(i).Type())
		})
	}
	show("clone of the struct, then its channels", func() string {
		c := clone(sv).Interface().(S)
		return fmt.Sprint(useRecv(c.R), " ", useSend(c.W), " ", useRecv(c.NR), " ", useSend(c.NW), " ", useRecv(c.Rs[0]), " ", useSend(c.Ws[0]),
			" ", useRecv(c.A[0]), " ", useSend(c.M["k"]), " ", useRecv(c.MR["k"]), " ", useRecv(*c.P), " ", c.F(c.R))
	})
	show("new of the value's type, set, R", func() string {
		v := reflect.ValueOf(s.R)
		n := reflect.New(v.Type()).Elem()
		n.Set(v)
		return useRecv(n.Interface().(<-chan int))
	})
	show("new of the value's type, set, W", func() string {
		v := reflect.ValueOf(s.W)
		n := reflect.New(v.Type()).Elem()
		n.Set(v)
		return useSend(n.Interface().(chan<- int))
	})
	show("new of the field's type, set from the field, R", func() string {
		n := reflect.New(sv.Field(0).Type()).Elem()
		n.Set(sv.Field(0))
		return useRecv(n.Interface().(<-chan int))
	})
	show("new of the struct field's declared type, set from a two-way channel", func() string {
		f, _ := reflect.TypeOf(s).FieldByName("W")
		n := reflect.New(f.Type).Elem()
		n.Set(reflect.ValueOf(base))
		return useSend(n.Interface().(chan<- int))
	})
	show("zero of a one-way type set into the field", func() string {
		t := mk()
		reflect.ValueOf(&t).Elem().Field(0).Set(reflect.Zero(reflect.TypeOf(t.R)))
		return useRecv(t.R)
	})
	show("field set from the same field of another struct", func() string {
		var t S
		tv := reflect.ValueOf(&t).Elem()
		for i := 0; i < 5; i++ {
			tv.Field(i).Set(sv.Field(i))
		}
		return fmt.Sprint(useRecv(t.R), " ", useSend(t.W), " ", useRecv(t.NR), " ", useSend(t.NW))
	})
	show("reflect.Copy of a slice of receive-only channels", func() string {
		dst := make([]<-chan int, 1)
		n := reflect.Copy(reflect.ValueOf(dst), reflect.ValueOf(s.Rs))
		return fmt.Sprint(n, " ", useRecv(dst[0]))
	})
	show("reflect.AppendSlice of send-only channels", func() string {
		out := reflect.AppendSlice(reflect.ValueOf([]chan<- int(nil)), reflect.ValueOf(s.Ws)).Interface().([]chan<- int)
		return useSend(out[0])
	})
	show("append of an element read from the same slice type", func() string {
		out := reflect.Append(reflect.ValueOf([]<-chan int(nil)), reflect.ValueOf(s.Rs).Index(0)).Interface().([]<-chan int)
		return useRecv(out[0])
	})
	show("pointer's target set from the field", func() string {
		var r <-chan int
		reflect.ValueOf(&r).Elem().Set(sv.Field(0))
		return useRecv(r)
	})
	show("interface field set to a receive-only channel, then asserted", func() string {
		t := mk()
		reflect.ValueOf(&t).Elem().FieldByName("I").Set(reflect.ValueOf(t.R))
		c, ok := t.I.(<-chan int)
		_, two := t.I.(chan int)
		return fmt.Sprint(ok, two, " ", useRecv(c))
	})
	show("func field called with the field", func() string { return sv.FieldByName("F").Call([]reflect.Value{sv.Field(0)})[0].String() })
	show("func literal field called with the field", func() string {
		t := mk()
		t.F = func(c <-chan int) string { return useRecv(c) }
		return reflect.ValueOf(t).FieldByName("F").Call([]reflect.Value{sv.Field(0)})[0].String()
	})
	show("channel of receive-only channels: send the field, receive, use", func() string {
		cc := reflect.MakeChan(reflect.TypeOf((chan (<-chan int))(nil)), 1)
		cc.Send(sv.Field(0))
		x, _ := cc.Recv()
		return useRecv(x.Interface().(<-chan int))
	})
	made := reflect.MakeChan(reflect.TypeOf(base), 1)
	show("made two-way channel into a declared func's receive-only parameter", func() string {
		return fmt.Sprint(len(reflect.ValueOf(func(c <-chan int) string { return "ran" }).Call([]reflect.Value{made})), " ",
			reflect.ValueOf(declaredLen).Call([]reflect.Value{made})[0])
	})
	show("made two-way channel into elements, entries and a new value of one-way types", func() string {
		rs := make([]<-chan int, 1)
		reflect.ValueOf(rs).Index(0).Set(made)
		ws := map[string]chan<- int{}
		reflect.ValueOf(ws).SetMapIndex(reflect.ValueOf("k"), made)
		n := reflect.New(reflect.TypeOf((*chan<- int)(nil)).Elem()).Elem()
		n.Set(made)
		cc := make(chan (<-chan int), 1)
		reflect.ValueOf(cc).Send(made)
		return fmt.Sprint(cap(rs[0]), cap(ws["k"]), n.Cap(), cap(<-cc))
	})
	show("converted two-way channel into a send-only element", func() string {
		ws := make([]chan<- int, 1)
		reflect.ValueOf(ws).Index(0).Set(reflect.ValueOf(base).Convert(reflect.TypeOf(base)))
		return useSend(ws[0])
	})
	show("Select: receive from the receive-only field, send on the send-only field", func() string {
		drain()
		i, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: sv.Field(1), Send: reflect.ValueOf(5)}})
		j, x, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: sv.Field(0)}})
		return fmt.Sprint(i, j, x, ok)
	})
	show("Recv on the receive-only field, Send on the send-only field, Len and Cap", func() string {
		drain()
		sv.Field(1).Send(reflect.ValueOf(4))
		x, ok := sv.Field(0).Recv()
		return fmt.Sprint(x, ok, sv.Field(0).Len(), sv.Field(1).Cap())
	})
	fmt.Println("----")
	show("Send on the receive-only field", func() string { sv.Field(0).Send(reflect.ValueOf(1)); return "ran" })
	show("Recv on the send-only field", func() string { sv.Field(1).Recv(); return "ran" })
	show("Select: send on the receive-only field", func() string {
		reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: sv.Field(0), Send: reflect.ValueOf(5)}})
		return "ran"
	})
	show("receive-only field set from the send-only field", func() string {
		var t S
		reflect.ValueOf(&t).Elem().Field(0).Set(sv.Field(1))
		return "ran"
	})
}

func declaredLen(c <-chan int) int { return cap(c) }
