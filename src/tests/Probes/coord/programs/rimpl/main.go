package main

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"time"

	"example.com/rimpl/lib"
)

type a interface{ IsZero() bool }

type b interface{ IsZero() bool }

type more interface {
	IsZero() bool
	String() string
}

type embeds interface {
	a
	fmt.Stringer
}

type other interface{ IsZero() int }

type args interface {
	Do(x int, y ...string) (a, error)
}

type args2 interface {
	Do(x int, y ...string) (a, error)
	Close() error
}

type args3 interface {
	Do(x int, y []string) (a, error)
}

type hidden interface {
	IsZero() bool
	hidden() int
}

type own struct{ n int }

func (o own) IsZero() bool { return o.n == 0 }

func (o own) String() string { return fmt.Sprint("own", o.n) }

type holder struct {
	A a
	M more
	E error
	Z any
}

func row(name string, t reflect.Type, us ...reflect.Type) {
	fmt.Print(name)
	for _, u := range us {
		fmt.Print(" ", t.Implements(u), t.AssignableTo(u), t.ConvertibleTo(u))
	}
	fmt.Println()
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	us := []reflect.Type{reflect.TypeFor[a](), reflect.TypeFor[b](), reflect.TypeFor[more](), reflect.TypeFor[embeds](), reflect.TypeFor[other](),
		reflect.TypeFor[lib.Zeroer](), reflect.TypeFor[lib.Hidden](), reflect.TypeFor[lib.Wide](), reflect.TypeFor[hidden](), reflect.TypeFor[any](),
		reflect.TypeFor[interface{ IsZero() bool }](), reflect.TypeFor[args](), reflect.TypeFor[args3](), reflect.TypeFor[error]()}
	row("a", reflect.TypeFor[a](), us...)
	row("b", reflect.TypeFor[b](), us...)
	row("more", reflect.TypeFor[more](), us...)
	row("embeds", reflect.TypeFor[embeds](), us...)
	row("other", reflect.TypeFor[other](), us...)
	row("lib.Zeroer", reflect.TypeFor[lib.Zeroer](), us...)
	row("lib.Hidden", reflect.TypeFor[lib.Hidden](), us...)
	row("lib.Wide", reflect.TypeFor[lib.Wide](), us...)
	row("hidden", reflect.TypeFor[hidden](), us...)
	row("unnamed", reflect.TypeFor[interface{ IsZero() bool }](), us...)
	row("args", reflect.TypeFor[args](), us...)
	row("args2", reflect.TypeFor[args2](), us...)
	row("any", reflect.TypeFor[any](), us...)
	row("own", reflect.TypeFor[own](), us...)
	row("*own", reflect.TypeFor[*own](), us...)
	row("Impl", reflect.TypeFor[lib.Impl](), us...)
	row("time", reflect.TypeFor[time.Time](), us...)
	row("error", reflect.TypeFor[error](), reflect.TypeFor[interface{ Error() string }](), reflect.TypeFor[error](), reflect.TypeFor[a]())
	row("io", reflect.TypeFor[io.ReadWriteCloser](), reflect.TypeFor[io.Reader](), reflect.TypeFor[io.ReadWriter](), reflect.TypeFor[io.Seeker](), reflect.TypeFor[interface{ Close() error }]())

	var va a = own{3}
	var vb b
	var vm more = own{4}
	try("set", func() any { reflect.ValueOf(&vb).Elem().Set(reflect.ValueOf(&va).Elem()); return vb })
	try("set wider", func() any { reflect.ValueOf(&vb).Elem().Set(reflect.ValueOf(&vm).Elem()); return vb })
	try("set narrower", func() any { reflect.ValueOf(&vm).Elem().Set(reflect.ValueOf(&va).Elem()); return vm })
	va = nil
	try("set nil", func() any { reflect.ValueOf(&vb).Elem().Set(reflect.ValueOf(&va).Elem()); return vb })
	va = own{5}
	try("convert", func() any {
		v := reflect.ValueOf(&vm).Elem().Convert(reflect.TypeFor[a]())
		return fmt.Sprint(v.Type(), v.Kind(), v.Interface())
	})
	h := holder{A: own{1}, M: own{2}, E: errors.New("e")}
	hv := reflect.ValueOf(&h).Elem()
	try("field", func() any { hv.Field(0).Set(hv.Field(1)); return h })
	try("field any", func() any { hv.Field(3).Set(hv.Field(2)); return h })
	try("call", func() any {
		f := func(x b) string { return fmt.Sprint("called ", x) }
		return reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(&h).Elem().Field(1)})[0]
	})
	try("append", func() any {
		s := []b{own{7}}
		return reflect.Append(reflect.ValueOf(s), reflect.ValueOf(&vm).Elem()).Interface()
	})
	try("map", func() any {
		m := map[string]b{}
		reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(&vm).Elem())
		return m
	})
	try("send", func() any {
		c := make(chan b, 1)
		reflect.ValueOf(c).Send(reflect.ValueOf(&vm).Elem())
		return <-c
	})
}
