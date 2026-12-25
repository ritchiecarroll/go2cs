// Review probe: imports named like .NET types, the runtime's names of renamed functions, and a generic struct
// that embeds a generic func type.
package main

import (
	Array "slices"
	Console "os"
	Exception "errors"
	"fmt"
	Math "math"
	"reflect"
	"runtime"
	Action "sort"
	Func "strconv"
	String "strings"
	Type "unicode"
)

func caller() string {
	pc, _, _, _ := runtime.Caller(1)
	return runtime.FuncForPC(pc).Name()
}

func nameOf(f any) string { return runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name() }

// Functions whose names C# has uses for.
func Main() string        { return caller() }
func ToString() string    { return caller() }
func Equals() string      { return caller() }
func GetType() string     { return caller() }
func Finalize() string    { return caller() }
func Δelta() string       { return caller() }
func MemberwiseClone() string { return caller() }

type Δt struct{ n int }

func (d Δt) Invoke() string    { return caller() }
func (d *Δt) ToString() string { return caller() }

type gen[T any] struct{ v T }

func (g gen[T]) Invoke() string     { return caller() }
func (g *gen[T]) GetType() string   { return caller() }
func (g gen[T]) Equals(o T) string  { return caller() }

type iface interface {
	Invoke() string
	ToString() string
}

// A generic func type with methods, embedded in generic structs.
type Pipe[T any] func(T) T

func (p Pipe[E]) Run(v E) E         { return p(v) }
func (p Pipe[E]) Twice(v E) E       { return p(p(v)) }
func (p *Pipe[E]) Set(f func(E) E)  { *p = f }
func (p Pipe[E]) Invoke(v E) string { return caller() + fmt.Sprint(" ", p(v)) }

type second[K comparable, V any] struct {
	Pipe[V]
	key K
}

type third[A any] struct{ second[string, A] }

type viaPtr[V any] struct{ *Pipe[V] }

type own[V any] struct {
	Pipe[V]
}

func (o own[V]) Run(v V) V { return v }

type runner[T any] interface{ Run(T) T }
type setter[T any] interface{ Set(func(T) T) }

func apply(a func(), f func(int) string, g func(string) (int, error)) string {
	a()
	n, err := g("42")
	return f(n) + fmt.Sprint(" ", err)
}

func main() {
	var act func() = func() { fmt.Print("") }
	var cmp func(a, b int) int = func(a, b int) int { return a - b }
	xs := []int{3, 1, 2}
	Array.SortFunc(xs, cmp)
	Action.Ints(xs)
	fmt.Println("01", xs, Func.Itoa(7), String.ToUpper("a"), Math.Sqrt(16), Type.IsUpper('A'), Exception.New("e"), Console.Getenv("P3_NONE") == "")
	fmt.Println("02", apply(act, Func.Itoa, Func.Atoi))
	fs := []func(){act, func() {}}
	m := map[string]func(int) int{"d": func(i int) int { return i * 2 }}
	fmt.Println("03", len(fs), m["d"](4), reflect.TypeOf(act).String(), reflect.TypeOf(cmp).String())
	var e error = Exception.New("x")
	var tp reflect.Type = reflect.TypeOf(e)
	fmt.Println("04", tp.String(), Exception.Is(e, e))

	fmt.Println("05", Main(), ToString(), Equals(), GetType(), Finalize(), Δelta(), MemberwiseClone())
	d := Δt{1}
	fmt.Println("06", d.Invoke(), d.ToString(), iface(&d).Invoke(), iface(&d).ToString())
	g := gen[int]{1}
	fmt.Println("07", g.Invoke(), g.GetType(), g.Equals(2))
	fmt.Println("08", nameOf(Main), nameOf(ToString), nameOf(Δelta), nameOf(Δt.Invoke), nameOf((*Δt).ToString), nameOf(d.Invoke))
	fmt.Println("09", reflect.TypeOf(d).String(), reflect.TypeOf(d).Method(0).Name, reflect.TypeOf(&d).NumMethod(), fmt.Sprintf("%T %v %+v", d, d, d))

	double := Pipe[int](func(i int) int { return i * 2 })
	s := second[string, int]{double, "k"}
	fmt.Println("10", s.Run(3), s.Twice(3), s.key, s.Pipe(5), s.Invoke(1))
	s.Set(func(i int) int { return i + 100 })
	fmt.Println("11", s.Run(3), s.Pipe.Run(3))
	_, r := any(s).(runner[int])
	_, st := any(&s).(setter[int])
	_, sv := any(s).(setter[int])
	fmt.Println("12", r, st, sv)
	t := third[float64]{second[string, float64]{func(f float64) float64 { return f / 2 }, "t"}}
	fmt.Println("13", t.Run(3), t.Twice(8), t.key)
	t.Set(func(f float64) float64 { return -f })
	var rn runner[float64] = t
	fmt.Println("14", rn.Run(2), t.Run(2))
	up := Pipe[string](String.ToUpper)
	vp := viaPtr[string]{&up}
	fmt.Println("15", vp.Run("a"), vp.Twice("b"))
	vp.Set(String.ToLower)
	fmt.Println("16", vp.Run("A"), up("B"))
	_, st2 := any(vp).(setter[string])
	fmt.Println("17", st2)
	o := own[int]{double}
	fmt.Println("18", o.Run(3), o.Twice(3), o.Pipe.Run(3))
	fmt.Println("19", reflect.TypeOf(s).NumMethod(), reflect.TypeOf(&s).NumMethod(), reflect.ValueOf(s).MethodByName("Twice").Call([]reflect.Value{reflect.ValueOf(1)})[0].Int())
}
