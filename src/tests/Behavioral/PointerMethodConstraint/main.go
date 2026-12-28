package main

import (
	"fmt"
	"strings"
)

// The pointer-method constraint idiom: a type parameter T, and a second parameter PT constrained to *T with
// methods, so a generic body can construct a T and call pointer-receiver methods on it.

type Ref struct{ N int }

func (r *Ref) Set(s string) { r.N = len(s) }

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = strings.ToUpper(s) }

// 1. The inline spelling.
func FromStrings[T any, PT interface {
	*T
	Set(string)
}](in []string) []T {
	out := make([]T, len(in))
	for i, s := range in {
		p := PT(&out[i])
		p.Set(s)
	}
	return out
}

// 2. The named spelling.
type Setter[T any] interface {
	*T
	Set(string)
}

func New[T any, PT Setter[T]](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}

// 3. A value-receiver method beside the pointer one: *T's method set holds both.
type Count struct{ C int }

func (c *Count) Add(n int) { c.C += n }

func (c Count) Get() int { return c.C }

type Adder[T any] interface {
	*T
	Add(int)
	Get() int
}

// 4. Two methods, both called through PT.
func Sum[T any, PT Adder[T]](ns ...int) int {
	var v T
	p := PT(&v)
	for _, n := range ns {
		p.Add(n)
	}
	return p.Get()
}

// 5. An embedded core: the constraint embeds an interface that carries the method.
type Resetter interface{ Reset() }

type ResetPtr[T any] interface {
	*T
	Resetter
}

func (c *Count) Reset() { c.C = 0 }

func Cleared[T any, PT ResetPtr[T]](v T) T {
	PT(&v).Reset()
	return v
}

// 6. A generic type over the pair.
type Box[T any, PT Setter[T]] struct{ items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.items = append(b.items, v)
}

// 7. A function value: the instantiated function passed and called later.
func apply(f func(string) Ref, s string) Ref { return f(s) }

// 8. nil: a PT that is nil, compared and tested before use.
func SetOrSkip[T any, PT Setter[T]](p PT, s string) bool {
	if p == nil {
		return false
	}
	p.Set(s)
	return true
}

func main() {
	fmt.Println(FromStrings[Ref]([]string{"a", "bb"}), FromStrings[Label]([]string{"a"}))
	fmt.Println(New[Ref]("1234567"), New[Label]("b"))
	fmt.Println(Sum[Count](1, 2, 3))
	fmt.Println(Cleared[Count](Count{C: 9}))
	var b Box[Label, *Label]
	b.Put("x")
	b.Put("yz")
	fmt.Println(b.items)
	fmt.Println(apply(New[Ref], "abc"))
	var none *Ref
	r := Ref{}
	fmt.Println(SetOrSkip[Ref](none, "q"), SetOrSkip[Ref](&r, "qq"), r)
	shapes()
	helpers()
	ifaces()
	forwards()
	onward()
	typeNames()
}
