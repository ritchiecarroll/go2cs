// reflect's Implements, AssignableTo and ConvertibleTo between two types that are both interfaces, and what a value of
// an interface type can then do.
package main

import (
	"errors"
	"fmt"
	"reflect"

	"ri2/lib"
)

type Namer interface{ Name() string }
type Namer2 interface{ Name() string }
type NameHid interface {
	Name() string
	hid()
}
type NameErr interface{ Name() (string, error) }
type NameInt interface{ Name() int }
type NameArg interface{ Name(int) string }
type Two interface {
	Name() string
	Size() int
}
type TwoRev interface {
	Size() int
	Name() string
}
type Emb interface {
	Namer
	Size() int
}
type EmbLib interface {
	lib.Open
	Size() int
}
type Var interface{ M(xs ...int) }
type Sl interface{ M(xs []int) }
type A3 interface{ M(a [3]int) }
type A4 interface{ M(a [4]int) }
type R3 interface{ M() [3]int }
type R4 interface{ M() [4]int }
type ChBoth interface{ M(c chan int) }
type ChSend interface{ M(c chan<- int) }
type ChRecv interface{ M(c <-chan int) }
type Fn1 interface{ M(f func(int) string) }
type Fn2 interface{ M(f func(int32) string) }
type PtrA interface{ M(p *int) }
type PtrB interface{ M(p *int64) }
type MapA interface{ M(m map[string]int) }
type MapB interface{ M(m map[string]int64) }
type Rune interface{ M(r rune) }
type I32 interface{ M(r int32) }
type Byte interface{ M(b byte) }
type U8 interface{ M(b uint8) }
type Any1 interface{ M(v any) }
type Any2 interface{ M(v interface{}) }
type ErrArg interface{ M(e error) }
type MyInt int
type Named interface{ M(v MyInt) }
type Plain interface{ M(v int) }
type Gen[T any] interface{ Get() T }
type GetInt interface{ Get() int }
type GetStr interface{ Get() string }
type St interface{ M(s struct{ A int }) }
type St2 interface{ M(s struct{ B int }) }
type Timeouter interface{ Timeout() bool }
type Errer interface {
	error
	Timeout() bool
}

type two struct{ n int }

func (t two) Name() string { return "two" }
func (t two) Size() int    { return t.n }
func (t two) hid()         {}

type tmo struct{}

func (tmo) Error() string { return "tmo" }
func (tmo) Timeout() bool { return true }

type holder struct {
	N  Namer
	N2 Namer2
	T  Two
	E  Emb
	A  any
	Er error
	Tm Timeouter
	Ee Errer
}

func ty[T any]() reflect.Type { return reflect.TypeFor[T]() }

func impl(a, b reflect.Type) any {
	if b.Kind() != reflect.Interface {
		return "-"
	}
	return a.Implements(b)
}

func row(tag string, a, b reflect.Type) {
	fmt.Printf("%-18s impl=%-5v asg=%-5v conv=%-5v | back impl=%-5v asg=%-5v conv=%-5v\n", tag,
		impl(a, b), a.AssignableTo(b), a.ConvertibleTo(b), impl(b, a), b.AssignableTo(a), b.ConvertibleTo(a))
}

func try(tag string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "panic:", r)
		}
	}()
	f()
}

func takeNamer(n Namer) string     { return "namer " + n.Name() }
func takeAny(v any) string         { return fmt.Sprintf("any %v", v) }
func takeMany(ns ...Namer2) string { return fmt.Sprint("many ", len(ns), " ", ns[0].Name()) }

func main() {
	row("Namer/Namer2", ty[Namer](), ty[Namer2]())
	row("Namer/NameHid", ty[Namer](), ty[NameHid]())
	row("NameHid/lib.Hid", ty[NameHid](), ty[lib.Hid]())
	row("Namer/lib.Open", ty[Namer](), ty[lib.Open]())
	row("Namer/NameErr", ty[Namer](), ty[NameErr]())
	row("Namer/NameInt", ty[Namer](), ty[NameInt]())
	row("Namer/NameArg", ty[Namer](), ty[NameArg]())
	row("Two/TwoRev", ty[Two](), ty[TwoRev]())
	row("Two/Emb", ty[Two](), ty[Emb]())
	row("Emb/EmbLib", ty[Emb](), ty[EmbLib]())
	row("Two/Namer", ty[Two](), ty[Namer]())
	row("Namer/any", ty[Namer](), ty[any]())
	row("any/error", ty[any](), ty[error]())
	row("Var/Sl", ty[Var](), ty[Sl]())
	row("A3/A4", ty[A3](), ty[A4]())
	row("R3/R4", ty[R3](), ty[R4]())
	row("ChBoth/ChSend", ty[ChBoth](), ty[ChSend]())
	row("ChSend/ChRecv", ty[ChSend](), ty[ChRecv]())
	row("Fn1/Fn2", ty[Fn1](), ty[Fn2]())
	row("PtrA/PtrB", ty[PtrA](), ty[PtrB]())
	row("MapA/MapB", ty[MapA](), ty[MapB]())
	row("Rune/I32", ty[Rune](), ty[I32]())
	row("Byte/U8", ty[Byte](), ty[U8]())
	row("Any1/Any2", ty[Any1](), ty[Any2]())
	row("Any1/ErrArg", ty[Any1](), ty[ErrArg]())
	row("Named/Plain", ty[Named](), ty[Plain]())
	row("Gen[int]/GetInt", ty[Gen[int]](), ty[GetInt]())
	row("Gen[int]/GetStr", ty[Gen[int]](), ty[GetStr]())
	row("Gen[int]/Gen[str]", ty[Gen[int]](), ty[Gen[string]]())
	row("St/St2", ty[St](), ty[St2]())
	row("Errer/error", ty[Errer](), ty[error]())
	row("Errer/Timeouter", ty[Errer](), ty[Timeouter]())
	row("error/Stringer", ty[error](), ty[fmt.Stringer]())
	row("two/Two", ty[two](), ty[Two]())
	row("two/NameHid", ty[two](), ty[NameHid]())
	row("two/lib.Hid", ty[two](), ty[lib.Hid]())
	row("lib.T/NameHid", ty[lib.T](), ty[NameHid]())

	h := holder{T: two{3}, E: two{4}, Ee: tmo{}}
	v := reflect.ValueOf(&h).Elem()
	try("set N from T", func() { v.Field(0).Set(v.Field(2)); fmt.Println("set N from T:", h.N.Name()) })
	try("set N2 from N", func() { v.Field(1).Set(v.Field(0)); fmt.Println("set N2 from N:", h.N2.Name()) })
	try("set T from N", func() { v.Field(2).Set(v.Field(0)); fmt.Println("set T from N: no panic") })
	try("set A from E", func() { v.Field(4).Set(v.Field(3)); fmt.Println("set A from E:", h.A) })
	try("set Er from Ee", func() { v.Field(5).Set(v.Field(7)); fmt.Println("set Er from Ee:", h.Er) })
	try("set Tm from Ee", func() { v.Field(6).Set(v.Field(7)); fmt.Println("set Tm from Ee:", h.Tm.Timeout()) })
	try("convert E to Namer", func() {
		c := v.Field(3).Convert(ty[Namer]())
		fmt.Println("convert E to Namer:", c.Type(), c.Kind(), c.Elem().Type(), c.Interface().(Namer).Name())
	})
	try("convert N to Two", func() { fmt.Println("convert N to Two:", v.Field(0).Convert(ty[Two]()).Type()) })
	try("convert nil N2", func() {
		var z holder
		c := reflect.ValueOf(&z).Elem().Field(1).Convert(ty[Namer]())
		fmt.Println("convert nil N2:", c.Type(), c.IsNil())
	})
	try("call takeNamer", func() {
		out := reflect.ValueOf(takeNamer).Call([]reflect.Value{v.Field(3)})
		fmt.Println("call takeNamer:", out[0])
	})
	try("call takeAny", func() {
		out := reflect.ValueOf(takeAny).Call([]reflect.Value{v.Field(2)})
		fmt.Println("call takeAny:", out[0])
	})
	try("call takeMany", func() {
		out := reflect.ValueOf(takeMany).Call([]reflect.Value{v.Field(0), v.Field(3)})
		fmt.Println("call takeMany:", out[0])
	})
	try("append", func() {
		s := reflect.MakeSlice(reflect.TypeFor[[]Namer](), 0, 2)
		s = reflect.Append(s, v.Field(2), v.Field(3))
		fmt.Println("append:", s.Len(), s.Index(1).Interface().(Namer).Name(), s.Index(0).Elem().Type())
	})
	try("map", func() {
		m := reflect.MakeMap(reflect.TypeFor[map[Namer]Namer2]())
		m.SetMapIndex(v.Field(2), v.Field(3))
		fmt.Println("map:", m.Len(), m.MapIndex(reflect.ValueOf(two{3})).Interface().(Namer2).Name())
	})
	try("chan", func() {
		c := reflect.MakeChan(reflect.TypeFor[chan Namer](), 1)
		c.Send(v.Field(3))
		x, ok := c.Recv()
		fmt.Println("chan:", x.Type(), ok, x.Elem().Type())
	})
	try("hid", func() {
		hv := reflect.ValueOf(&struct{ H lib.Hid }{lib.NewHid()}).Elem().Field(0)
		fmt.Println("hid:", hv.Type().Implements(ty[NameHid]()), hv.Type().Implements(ty[lib.Open]()), hv.Type().Implements(ty[Namer]()))
		v.Field(0).Set(hv)
		fmt.Println("hid set:", h.N.Name())
	})

	var err error = fmt.Errorf("wrapped: %w", tmo{})
	var tm Timeouter
	var ee Errer
	var nm Namer
	fmt.Println("as Timeouter:", errors.As(err, &tm), tm != nil)
	fmt.Println("as Errer:", errors.As(err, &ee), ee != nil)
	fmt.Println("as Namer:", errors.As(err, &nm), nm != nil)
}
