package main

import "fmt"

// An interface that embeds an ALIAS of an interface is an ordinary interface: the alias denotes the
// interface it names (google.golang.org/protobuf's ExtensionTypeDescriptor embeds the alias
// ExtensionDescriptor = FieldDescriptor).

type Field interface {
	Name() string
}

type Ext = Field

type ExtType interface {
	Ext
	New() int
}

// An alias of an alias.
type Ext2 = Ext

type Deep interface {
	Ext2
	Kind() string
}

// The universe alias any, embedded beside a method.
type Named interface {
	any
	Name() string
}

// A generic alias, instantiated and embedded.
type Box[T any] interface {
	Get() T
}

type IntBox = Box[int]

type Counter interface {
	IntBox
	Count() int
}

// An inline constraint that embeds an alias beside a pointer term (proto.ValueOrDefault's shape).
type Msg = Field

type field struct{ n string }

func (f *field) Name() string { return f.n }

func ValueOrDefault[T interface {
	*P
	Msg
}, P any](val T) T {
	if val == nil {
		return T(new(P))
	}
	return val
}

type ext struct{ name string }

func (e ext) Name() string { return e.name }
func (e ext) New() int      { return len(e.name) }
func (e ext) Kind() string  { return "ext" }
func (e ext) Get() int      { return 7 }
func (e ext) Count() int    { return 3 }

func describe(x ExtType) string {
	return fmt.Sprintf("%s/%d", x.Name(), x.New())
}

func asField(f Ext) string {
	return f.Name()
}

func pick(ok bool) ExtType {
	if ok {
		return ext{"picked"}
	}
	return nil
}

func main() {
	var x ExtType = ext{"abc"}
	fmt.Println(describe(x))
	fmt.Println(asField(x))

	var f Field = x
	if back, ok := f.(ExtType); ok {
		fmt.Println("assert", back.New())
	}

	var d Deep = ext{"deep"}
	fmt.Println(d.Name(), d.Kind())

	var n Named = ext{"named"}
	fmt.Println(n.Name())

	var c Counter = ext{"count"}
	fmt.Println(c.Get(), c.Count())

	fmt.Println(pick(true).Name(), pick(false) == nil)

	var nilField *field
	got := ValueOrDefault(nilField)
	fmt.Println(got != nil, got.Name() == "")
	fmt.Println(ValueOrDefault(&field{"set"}).Name())
}
