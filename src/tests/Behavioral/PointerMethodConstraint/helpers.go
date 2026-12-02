package main

import "fmt"

// The idiom's ordinary helper shapes: a *T parameter converted to PT, a goroutine started through PT, a PT local
// passed on, compared, boxed into an interface and asserted back, and a PT parameter passed on with explicit type
// arguments, directly and from a closure.

type Tally struct{ N int }

func (t *Tally) Set(s string) { t.N += len(s) }
func (t *Tally) Get() string  { return fmt.Sprint("tally:", t.N) }

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

// A *T parameter converted to PT: the pointer itself, not the value it points to.
func Direct[T any, PT SetGetter[T]](v *T, s string) string {
	PT(v).Set(s)
	q := PT(v)
	return q.Get()
}

// A goroutine started through PT. Signal's Set sends what it is given, so main reads the goroutine's write.
type Signal struct{ ch chan string }

func (s *Signal) Set(x string) { s.ch <- "got " + x }
func (s *Signal) Get() string  { return "signal" }

func StartSet[T any, PT SetGetter[T]](v *T, s string) {
	go PT(v).Set(s)
}

func setVia[T any, PT SetGetter[T]](p PT, s string) { p.Set(s) }

// A PT local passed to an inferred call.
func Inferred[T any, PT SetGetter[T]](s string) string {
	var v T
	p := PT(&v)
	setVia(p, s)
	return p.Get()
}

// PT locals compared, boxed into an interface, and asserted back.
func Compare[T any, PT SetGetter[T]]() (bool, bool, bool, string) {
	var v, w T
	q := PT(&v)
	r := PT(&v)
	other := PT(&w)
	var x any = q
	back := x.(PT)
	back.Set("abc")
	return q == r, q == other, x != nil, q.Get()
}

// A PT parameter passed on with explicit type arguments, directly and from a closure.
func Explicit[T any, PT SetGetter[T]](n int, p PT) string {
	if n == 0 {
		return p.Get()
	}
	p.Set("x")
	return Explicit[T, PT](n-1, p)
}

func FromClosure[T any, PT SetGetter[T]](n int, p PT) string {
	if n == 0 {
		return p.Get()
	}
	p.Set("y")
	f := func() string { return FromClosure[T, PT](n-1, p) }
	return f()
}

// The pointer term spelled through a generic alias: the same idiom.
type Ptr[T any] = *T

type AliasSetter[T any] interface {
	Ptr[T]
	Set(string)
	Get() string
}

func ViaAlias[T any, PT AliasSetter[T]](v *T, s string) string {
	PT(v).Set(s)
	return PT(v).Get()
}

func ViaInlineAlias[T any, PT interface {
	Ptr[T]
	Set(string)
}](v *T, s string) {
	PT(v).Set(s)
}

func helpers() {
	var t Tally
	fmt.Println(Direct[Tally](&t, "four"), t.N)
	s := Signal{ch: make(chan string)}
	StartSet[Signal](&s, "go")
	fmt.Println(<-s.ch)
	fmt.Println(Inferred[Tally]("abcd"))
	fmt.Println(Compare[Tally]())
	var e, c Tally
	fmt.Println(Explicit[Tally](2, &e), e.N, FromClosure[Tally](3, &c), c.N)
	var a Tally
	ViaInlineAlias[Tally](&a, "ab")
	fmt.Println(ViaAlias[Tally](&a, "cde"))
}
