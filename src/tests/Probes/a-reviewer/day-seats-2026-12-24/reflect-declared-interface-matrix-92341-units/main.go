// A reflect.Value got in 13 ways from a slot of 9 declared interface types holding 5 payloads, and in 5 ways that give
// the concrete value, put into 15 slot types by 12 operations. First a line for every source: its Kind and Type. Then
// a line for every source x slot x operation: what the slot holds afterwards, or the panic.
// PG_FROM and PG_TO (source numbers, 1-based) limit the second part.
package main

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
)

type T1 struct{ n int }

func (t T1) String() string { return "T1" }
func (t T1) Zero() bool     { return t.n == 0 }
func (t T1) Get() int       { return t.n }
func (t T1) hid()           {}

type myErr struct{ code int }

func (e *myErr) Error() string { return "myErr" }

type zeroer interface {
	String() string
	Zero() bool
}
type Any interface{}
type Any2 interface{}
type plus interface {
	fmt.Stringer
	Zero() bool
}
type getter[V any] interface{ Get() V }
type hider interface{ hid() }

// unnamed is an alias, so the type stays the unnamed interface; written out as a type argument the converter refuses it.
type unnamed = interface{ String() string }

type holder[D any] struct{ F D }

func text(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int:
		return strconv.Itoa(v)
	case string:
		return strconv.Quote(v)
	case T1:
		return "T1{" + strconv.Itoa(v.n) + "}"
	case *T1:
		if v == nil {
			return "(*T1)(nil)"
		}
		return "&T1{" + strconv.Itoa(v.n) + "}"
	case *myErr:
		if v == nil {
			return "(*myErr)(nil)"
		}
		return "&myErr{" + strconv.Itoa(v.code) + "}"
	}
	return "?"
}

func held(d reflect.Value) string {
	if !d.IsValid() {
		return "invalid"
	}
	return d.Kind().String() + " " + d.Type().String() + " " + text(d.Interface())
}

type source struct {
	name string
	get  func() reflect.Value
}

type sink struct {
	name string
	do   func(x reflect.Value) string
}

func hold[D any](p any) (d D, ok bool) {
	if p == nil {
		return d, true
	}
	d, ok = p.(D)
	return
}

func vof[D any](d D) reflect.Value { return reflect.ValueOf(d) }

var payloads = []struct {
	name string
	p    any
}{{"an int", 7}, {"a struct", T1{3}}, {"a pointer", &T1{4}}, {"an error", &myErr{5}}, {"nil", nil}}

func sourcesFor[D any](dn string) (out []source) {
	for _, pl := range payloads {
		d, ok := hold[D](pl.p)
		if !ok {
			continue
		}
		add := func(way string, get func() reflect.Value) {
			out = append(out, source{dn + " holding " + pl.name + ", " + way, get})
		}
		add("a variable through its pointer", func() reflect.Value { v := d; return reflect.ValueOf(&v).Elem() })
		add("Indirect of its pointer", func() reflect.Value { v := d; return reflect.Indirect(reflect.ValueOf(&v)) })
		add("a struct field", func() reflect.Value { return reflect.ValueOf(&holder[D]{d}).Elem().Field(0) })
		add("a struct field, not addressable", func() reflect.Value { return reflect.ValueOf(holder[D]{d}).Field(0) })
		add("a slice element", func() reflect.Value { return reflect.ValueOf([]D{d}).Index(0) })
		add("a map element", func() reflect.Value { return reflect.ValueOf(map[string]D{"k": d}).MapIndex(reflect.ValueOf("k")) })
		add("a map range's value", func() reflect.Value {
			it := reflect.ValueOf(map[string]D{"k": d}).MapRange()
			it.Next()
			return it.Value()
		})
		add("a map key", func() reflect.Value {
			m := reflect.MakeMap(reflect.MapOf(reflect.TypeFor[D](), reflect.TypeOf(0)))
			k := reflect.New(reflect.TypeFor[D]()).Elem()
			if pl.p != nil {
				k.Set(reflect.ValueOf(pl.p))
			}
			m.SetMapIndex(k, reflect.ValueOf(1))
			return m.MapKeys()[0]
		})
		add("a call's result", func() reflect.Value { return reflect.ValueOf(func() D { return d }).Call(nil)[0] })
		add("a MakeFunc body's argument", func() reflect.Value {
			var got reflect.Value
			f := reflect.MakeFunc(reflect.TypeOf(func(D) {}), func(a []reflect.Value) []reflect.Value { got = a[0]; return nil })
			f.Interface().(func(D))(d)
			return got
		})
		add("received from a channel", func() reflect.Value {
			c := make(chan D, 1)
			c <- d
			v, _ := reflect.ValueOf(c).Recv()
			return v
		})
		add("received by Select", func() reflect.Value {
			c := make(chan D, 1)
			c <- d
			_, v, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)}})
			return v
		})
		add("a range over a slice", func() reflect.Value {
			var got reflect.Value
			for _, e := range reflect.ValueOf([]D{d}).Seq2() {
				got = e
			}
			return got
		})
		if pl.p == nil {
			add("Zero of the type", func() reflect.Value { return reflect.Zero(reflect.TypeFor[D]()) })
			add("New of the type, its element", func() reflect.Value { return reflect.New(reflect.TypeFor[D]()).Elem() })
			continue
		}
		add("ValueOf", func() reflect.Value { return reflect.ValueOf(d) })
		add("ValueOf in a generic function", func() reflect.Value { return vof(d) })
		add("the element of the variable", func() reflect.Value { v := d; return reflect.ValueOf(&v).Elem().Elem() })
		add("Interface and ValueOf again", func() reflect.Value { v := d; return reflect.ValueOf(reflect.ValueOf(&v).Elem().Interface()) })
		add("the element of a slice element", func() reflect.Value { return reflect.ValueOf([]D{d}).Index(0).Elem() })
	}
	return
}

func catch(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprintf("PANIC %v", r)
		}
	}()
	return f()
}

func sinksFor[T any](tn string) []sink {
	t := reflect.TypeFor[T]()
	return []sink{
		{tn + ", Set of a variable", func(x reflect.Value) string { var s T; d := reflect.ValueOf(&s).Elem(); d.Set(x); return held(d) }},
		{tn + ", Set of a slice element", func(x reflect.Value) string {
			s := make([]T, 1)
			d := reflect.ValueOf(s).Index(0)
			d.Set(x)
			return held(d)
		}},
		{tn + ", Set of a struct field", func(x reflect.Value) string {
			var h holder[T]
			d := reflect.ValueOf(&h).Elem().Field(0)
			d.Set(x)
			return held(d)
		}},
		{tn + ", SetMapIndex, the element", func(x reflect.Value) string {
			m := map[string]T{}
			reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), x)
			return held(reflect.ValueOf(m).MapIndex(reflect.ValueOf("k")))
		}},
		{tn + ", SetMapIndex, the key", func(x reflect.Value) string {
			if !t.Comparable() {
				return "-"
			}
			m := reflect.MakeMap(reflect.MapOf(t, reflect.TypeOf(0)))
			m.SetMapIndex(x, reflect.ValueOf(1))
			return strconv.Itoa(m.Len()) + " " + held(m.MapKeys()[0])
		}},
		{tn + ", MapIndex, the key", func(x reflect.Value) string {
			if !t.Comparable() {
				return "-"
			}
			m := reflect.MakeMap(reflect.MapOf(t, reflect.TypeOf(0)))
			return strconv.FormatBool(m.MapIndex(x).IsValid())
		}},
		{tn + ", Call, the argument", func(x reflect.Value) string {
			f := func(a T) string { return text(any(a)) }
			return reflect.ValueOf(f).Call([]reflect.Value{x})[0].String()
		}},
		{tn + ", MakeFunc, the result", func(x reflect.Value) string {
			f := reflect.MakeFunc(reflect.TypeOf(func() (z T) { return }), func([]reflect.Value) []reflect.Value { return []reflect.Value{x} })
			return held(f.Call(nil)[0])
		}},
		{tn + ", Send", func(x reflect.Value) string { c := make(chan T, 1); reflect.ValueOf(c).Send(x); return text(any(<-c)) }},
		{tn + ", Select, a send", func(x reflect.Value) string {
			c := make(chan T, 1)
			reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(c), Send: x}})
			return text(any(<-c))
		}},
		{tn + ", Convert", func(x reflect.Value) string { return held(x.Convert(t)) }},
		{tn + ", Append", func(x reflect.Value) string { return held(reflect.Append(reflect.ValueOf([]T(nil)), x).Index(0)) }},
	}
}

func env(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return v
	}
	return def
}

func main() {
	var srcs []source
	srcs = append(srcs, sourcesFor[any]("any")...)
	srcs = append(srcs, sourcesFor[fmt.Stringer]("fmt.Stringer")...)
	srcs = append(srcs, sourcesFor[error]("error")...)
	srcs = append(srcs, sourcesFor[zeroer]("zeroer")...)
	srcs = append(srcs, sourcesFor[unnamed]("an unnamed interface")...)
	srcs = append(srcs, sourcesFor[Any]("an empty defined interface")...)
	srcs = append(srcs, sourcesFor[plus]("an interface that embeds another")...)
	srcs = append(srcs, sourcesFor[getter[int]]("a generic interface")...)
	srcs = append(srcs, sourcesFor[hider]("an interface with an unexported method")...)
	var sinks []sink
	sinks = append(sinks, sinksFor[int]("int")...)
	sinks = append(sinks, sinksFor[string]("string")...)
	sinks = append(sinks, sinksFor[T1]("T1")...)
	sinks = append(sinks, sinksFor[*T1]("*T1")...)
	sinks = append(sinks, sinksFor[*myErr]("*myErr")...)
	sinks = append(sinks, sinksFor[any]("any")...)
	sinks = append(sinks, sinksFor[fmt.Stringer]("fmt.Stringer")...)
	sinks = append(sinks, sinksFor[error]("error")...)
	sinks = append(sinks, sinksFor[unnamed]("unnamed")...)
	sinks = append(sinks, sinksFor[zeroer]("zeroer")...)
	sinks = append(sinks, sinksFor[Any]("Any")...)
	sinks = append(sinks, sinksFor[Any2]("Any2")...)
	sinks = append(sinks, sinksFor[plus]("plus")...)
	sinks = append(sinks, sinksFor[getter[int]]("getter[int]")...)
	sinks = append(sinks, sinksFor[hider]("hider")...)
	fmt.Println("sources", len(srcs), "sinks", len(sinks))
	for i, s := range srcs {
		fmt.Printf("S%03d %s: %s\n", i+1, s.name, catch(func() string {
			v := s.get()
			if !v.IsValid() {
				return "invalid"
			}
			return v.Kind().String() + " " + v.Type().String() + fmt.Sprintf(" addressable %v settable %v", v.CanAddr(), v.CanSet())
		}))
	}
	from, to := env("PG_FROM", 1), env("PG_TO", len(srcs))
	for i, s := range srcs {
		if i+1 < from || i+1 > to {
			continue
		}
		for _, k := range sinks {
			fmt.Printf("S%03d %s -> %s: %s\n", i+1, s.name, k.name, catch(func() string { return k.do(s.get()) }))
		}
	}
}
