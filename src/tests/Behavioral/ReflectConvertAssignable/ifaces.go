package main

import (
	"errors"
	"fmt"
	"io"
	"reflect"
)

// A type that is itself an interface implements another one when its method set holds every method of it: by name and
// signature, whatever the two are called and whether one embeds the other.
type zeroer interface{ IsZero() bool }

type alsoZeroer interface{ IsZero() bool }

type zeroStringer interface {
	IsZero() bool
	String() string
}

type embedsBoth interface {
	zeroer
	fmt.Stringer
}

type countsZeros interface{ IsZero() int }

type doer interface {
	Do(x int, y ...string) (zeroer, error)
}

type doCloser interface {
	Do(x int, y ...string) (zeroer, error)
	io.Closer
}

type sliceDoer interface {
	Do(x int, y []string) (zeroer, error)
}

// Lengths and directions are part of a signature.
type takesThree interface{ M(a [3]int) }

type takesFour interface{ M(a [4]int) }

type alsoThree interface{ M(b [3]int) }

type givesThree interface{ M() [3]int }

type givesFour interface{ M() (r [4]int) }

type anyWay interface{ M(c chan int) }

type sendOnly interface{ M(c chan<- int) }

type alsoSendOnly interface{ M(chan<- int) }

type givesReceiver interface{ M() <-chan int }

type givesChannel interface{ M() chan int }

type takesFunc interface{ M(f func([2]int) [3]int) }

type takesOtherFunc interface{ M(f func([2]int) [4]int) }

type number struct{ n int }

func (n number) IsZero() bool { return n.n == 0 }

func (n number) String() string { return fmt.Sprint("number ", n.n) }

type cells struct {
	A   alsoZeroer
	S   zeroStringer
	E   error
	Any any
}

func relations(name string, t reflect.Type, others ...reflect.Type) {
	fmt.Print(name)
	for _, u := range others {
		fmt.Print(" ", t.Implements(u), t.AssignableTo(u), t.ConvertibleTo(u))
	}
	fmt.Println()
}

func attempt(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func interfaces() {
	unnamed := reflect.TypeFor[interface{ IsZero() bool }]()
	others := []reflect.Type{reflect.TypeFor[zeroer](), reflect.TypeFor[alsoZeroer](), unnamed, reflect.TypeFor[zeroStringer](),
		reflect.TypeFor[embedsBoth](), reflect.TypeFor[countsZeros](), reflect.TypeFor[any](), reflect.TypeFor[error]()}
	relations("zeroer", reflect.TypeFor[zeroer](), others...)
	relations("alsoZeroer", reflect.TypeFor[alsoZeroer](), others...)
	relations("unnamed", unnamed, others...)
	relations("zeroStringer", reflect.TypeFor[zeroStringer](), others...)
	relations("embedsBoth", reflect.TypeFor[embedsBoth](), others...)
	relations("countsZeros", reflect.TypeFor[countsZeros](), others...)
	relations("any", reflect.TypeFor[any](), others...)
	relations("number", reflect.TypeFor[number](), others...)
	relations("doCloser", reflect.TypeFor[doCloser](), reflect.TypeFor[doer](), reflect.TypeFor[sliceDoer](), reflect.TypeFor[io.Closer]())
	relations("error", reflect.TypeFor[error](), reflect.TypeFor[interface{ Error() string }](), reflect.TypeFor[fmt.Stringer]())
	relations("takesThree", reflect.TypeFor[takesThree](), reflect.TypeFor[takesFour](), reflect.TypeFor[alsoThree]())
	relations("givesThree", reflect.TypeFor[givesThree](), reflect.TypeFor[givesFour](), reflect.TypeFor[interface{ M() [3]int }]())
	relations("anyWay", reflect.TypeFor[anyWay](), reflect.TypeFor[sendOnly]())
	relations("sendOnly", reflect.TypeFor[sendOnly](), reflect.TypeFor[anyWay](), reflect.TypeFor[alsoSendOnly]())
	relations("givesReceiver", reflect.TypeFor[givesReceiver](), reflect.TypeFor[givesChannel]())
	relations("givesChannel", reflect.TypeFor[givesChannel](), reflect.TypeFor[givesReceiver](), reflect.TypeFor[interface{ M() chan int }]())
	relations("takesFunc", reflect.TypeFor[takesFunc](), reflect.TypeFor[takesOtherFunc](), reflect.TypeFor[interface {
		M(func([2]int) [3]int)
	}]())
	relations("ReadWriteCloser", reflect.TypeFor[io.ReadWriteCloser](), reflect.TypeFor[io.ReadWriter](), reflect.TypeFor[io.Seeker]())

	var from zeroer = number{3}
	var to alsoZeroer
	var both zeroStringer = number{4}
	attempt("set", func() any { reflect.ValueOf(&to).Elem().Set(reflect.ValueOf(&from).Elem()); return to })
	attempt("set from a wider one", func() any { reflect.ValueOf(&to).Elem().Set(reflect.ValueOf(&both).Elem()); return to })
	from = nil
	attempt("set from nil", func() any { reflect.ValueOf(&to).Elem().Set(reflect.ValueOf(&from).Elem()); return to == nil })
	attempt("convert", func() any {
		v := reflect.ValueOf(&both).Elem().Convert(reflect.TypeFor[zeroer]())
		return fmt.Sprint(v.Type(), " ", v.Kind(), " ", v.Interface())
	})
	c := cells{A: number{1}, S: number{2}, E: errors.New("e")}
	fields := reflect.ValueOf(&c).Elem()
	attempt("a field from a field", func() any { fields.Field(0).Set(fields.Field(1)); return c.A })
	attempt("any from an error", func() any { fields.Field(3).Set(fields.Field(2)); return c.Any })
	attempt("an argument", func() any {
		f := func(x alsoZeroer) string { return fmt.Sprint("called with ", x) }
		return reflect.ValueOf(f).Call([]reflect.Value{fields.Field(1)})[0]
	})
	attempt("append", func() any {
		return reflect.Append(reflect.ValueOf([]alsoZeroer{number{7}}), reflect.ValueOf(&both).Elem()).Interface()
	})
	attempt("a map's value", func() any {
		m := map[string]alsoZeroer{}
		reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(&both).Elem())
		return m
	})

	declared()
}
