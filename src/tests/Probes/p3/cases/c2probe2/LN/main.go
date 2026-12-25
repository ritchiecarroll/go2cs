package main

import "fmt"

type Stringer interface{ String() string }

// A Go interface named like a framework interface.
type IDisposable interface{ Dispose() string }

type res struct{ name string }

func (r res) Dispose() string { return "disposed " + r.name }

type pres struct{ name string }

func (r *pres) Dispose() string { return "pdisposed " + r.name }

// A struct with a pointer receiver that implements error.
type Exception struct{ msg string }

func (e *Exception) Error() string { return "exception: " + e.msg }

type Type int

func (t Type) String() string { return fmt.Sprint("type ", int(t)) }

type Enum int

func (e Enum) String() string { return fmt.Sprint("enum ", int(e)) }

// A generic type named like a generic framework type.
type Tuple[T any] struct{ a, b T }

func (t Tuple[T]) String() string { return fmt.Sprint(t.a, ",", t.b) }

type Lazy[T any] struct{ v T }

func (l *Lazy[T]) String() string { return fmt.Sprint("lazy ", l.v) }

type Index int

type Range struct{ lo, hi Index }

func (r Range) String() string { return fmt.Sprint(int(r.lo), "..", int(r.hi)) }

// Embedding a listed name: the promoted method set.
type Object struct {
	Type
	n int
}

type Array [3]int

func (a Array) String() string { return fmt.Sprint("array ", a[0]+a[1]+a[2]) }

type String string

func (s String) String() string { return "str " + string(s) }

type Guid [2]byte

func (g *Guid) String() string { return fmt.Sprint("guid ", g[0], g[1]) }

type Random struct{ seed int32 }

func (r *Random) Next() *int32 {
	r.seed = r.seed*3 + 1
	return &r.seed
}

type Half float32

func (h Half) String() string { return fmt.Sprint("half ", float32(h)) }

type Version struct{ major, minor int }

func (v Version) String() string { return fmt.Sprint("v", v.major, ".", v.minor) }

type Buffer struct{ data []byte }

func (b *Buffer) String() string { return "buf " + string(b.data) }

type Math struct{}

func (Math) String() string { return "math" }

type Console struct{}

func (Console) String() string { return "console" }

func show(s Stringer) { fmt.Println(s.String()) }

func main() {
	var d IDisposable = res{name: "a"}
	fmt.Println(d.Dispose())
	d = &pres{name: "b"}
	fmt.Println(d.Dispose())
	var err error = &Exception{msg: "boom"}
	fmt.Println(err.Error())
	show(Type(4))
	show(Enum(5))
	show(Type(Enum(6)))
	show(Enum(Type(7)))
	show(Tuple[int]{1, 2})
	show(Tuple[string]{"x", "y"})
	show(&Lazy[int]{v: 9})
	show(Range{lo: 2, hi: 5})
	show(Object{Type: 8})
	o := Object{Type: 10}
	show(&o)
	show(Array{1, 2, 3})
	show(String("s"))
	g := Guid{1, 2}
	show(&g)
	var r Random
	p := r.Next()
	*p += 2
	fmt.Println(r.seed, *r.Next())
	show(Half(1.5))
	show(Version{1, 2})
	show(&Buffer{data: []byte("xy")})
	show(Math{})
	show(Console{})
}
