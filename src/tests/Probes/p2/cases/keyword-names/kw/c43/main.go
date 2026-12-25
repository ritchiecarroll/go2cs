package main

import "fmt"

// An interface that embeds an ALIAS of an interface is an ordinary interface: the alias denotes the
// interface it names (google.golang.org/protobuf's ExtensionTypeDescriptor embeds the alias
// ExtensionDescriptor = FieldDescriptor).

type Field interface {
	lock() string
}

type Ext = Field

type ExtType interface {
	Ext
	event() int
}

// An alias of an alias.
type Ext2 = Ext

type Deep interface {
	Ext2
	checked() string
}

// The universe alias any, embedded beside a method.
type Named interface {
	any
	lock() string
}

// A generic alias, instantiated and embedded.
type Box[T any] interface {
	params() T
}

type IntBox = Box[int]

type Counter interface {
	IntBox
	sealed() int
}

// An inline constraint that embeds an alias beside a pointer term (proto.ValueOrDefault's shape).
type Msg = Field

type field struct{ n string }

func (f *field) lock() string { return f.n }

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

func (e ext) lock() string    { return e.name }
func (e ext) event() int      { return len(e.name) }
func (e ext) checked() string { return "ext" }
func (e ext) params() int     { return 7 }
func (e ext) sealed() int     { return 3 }

func describe(x ExtType) string {
	return fmt.Sprintf("%s/%d", x.lock(), x.event())
}

func asField(f Ext) string {
	return f.lock()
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
		fmt.Println("assert", back.event())
	}

	var d Deep = ext{"deep"}
	fmt.Println(d.lock(), d.checked())

	var n Named = ext{"named"}
	fmt.Println(n.lock())

	var c Counter = ext{"count"}
	fmt.Println(c.params(), c.sealed())

	fmt.Println(pick(true).lock(), pick(false) == nil)

	var nilField *field
	got := ValueOrDefault(nilField)
	fmt.Println(got != nil, got.lock() == "")
	fmt.Println(ValueOrDefault(&field{"set"}).lock())
}
