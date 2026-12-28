// A type parameter that no method of a constraint names: `type Marker[U any] interface{ Name() string }`. In Go one type meets it
// at every U. A C# struct implements it at one, so the calls at the others take the witness that golib binds at run time.
package main

import (
	"fmt"

	"UnnamedConstraintParameter/base"
	"UnnamedConstraintParameter/lib"
)

type Marker[U any] interface{ Name() string }
type Far[E any] struct {
	base.Tag
	E E
}
type Near[E any] struct{ e E }
type Plain struct{ s string }
type Num[E any] int
type List[E any] []E
type Fn[E any] func(E) string
type Count[E any] struct{ n int }

type Own[E any] struct {
	base.Tag
	E E
}

func (o Own[E]) Name() string { return "own " + o.Tag.Name() }

func (n Near[E]) Name() string  { return fmt.Sprintf("near %T", n.e) }
func (p Plain) Name() string    { return "plain " + p.s }
func (n Num[E]) Name() string   { return fmt.Sprintf("num %d", int(n)) }
func (l List[E]) Name() string  { return fmt.Sprintf("list %v", []E(l)) }
func (f Fn[E]) Name() string    { var e E; return "fn " + f(e) }
func (c Count[E]) Name() string { c.n++; return fmt.Sprint("count ", c.n) }

func NameOf[T Marker[U], U any](t T, u U) string { return t.Name() + fmt.Sprintf(" %T", u) }
func Pass[T Marker[U], U any](t T, u U) string   { return NameOf(t, u) + "/" + lib.NameOf(t, u) }
func Many[T Marker[U], U any](u U, ts ...T) (n int) {
	for _, t := range ts {
		n += len(t.Name())
	}
	return
}
func Conv[T Marker[U], U any](t T, u U) string {
	var m Marker[U] = t
	_, ok := any(t).(Marker[int])
	f := t.Name
	return m.Name() + fmt.Sprint(ok) + f()
}
func Make[T Marker[U], U any](u U) (T, map[string]T) { var t T; return t, map[string]T{"a": t} }

type Two[A, B any] interface{ Name() string }

func Pair[T Two[A, B], A, B any](t T, a A, b B) string { return t.Name() + fmt.Sprintf(" %T %T", a, b) }

func main() {
	values()
	pointers()
	unexported()
	selfNamed()
	funcs()
	packages()
	embeds()
}

func values() {
	f := Far[int]{Tag: base.Tag{S: "f"}}
	n := Near[int]{1}
	p := Plain{"p"}
	fmt.Println(NameOf(f, 1), NameOf(f, "s"), NameOf(n, 1), NameOf(n, 2.5), NameOf(p, 1), NameOf(p, "s"))
	fmt.Println(NameOf(Num[int](3), "s"), NameOf(List[int]{1, 2}, "s"))
	o := Own[int]{Tag: base.Tag{S: "o"}}
	fmt.Println(Pass(o, 1), Pass(o, "s"), Pass(n, true), Pass(p, 'r'))
	fmt.Println(Many("u", f, f), Many(1, n), Many[Near[int], string]("u"))
	fmt.Println(Conv(f, 1), Conv(f, "s"), Conv(n, "s"))
	m, mm := Make[Near[int], string]("u")
	fmt.Println(m.Name(), len(mm), fmt.Sprintf("%T %T", m, mm))
	fmt.Println(lib.NameOf(o, 1), lib.NameOf(o, "s"), lib.NameOf(n, "s"), lib.NameOf(lib.Box[int]{1}, 1), lib.NameOf(lib.Box[int]{1}, "s"), lib.NameOf(p, "s"))
	fmt.Println(lib.New(o, 1).Say(), lib.New(o, "s").Say(), lib.New(lib.Box[int]{4}, "s").Say(), lib.Holder[Near[bool], string]{}.Say())
	fmt.Printf("%T\n", lib.New(o, "s"))
	fmt.Println(NameOf(lib.Box[int]{5}, 1), NameOf(lib.Box[int]{5}, "s"))
	fmt.Println(Pair(n, 1, "s"), Pair(n, "s", 1), Pair(f, 1, 1), Pair(p, 1, true))
	g := NameOf[Far[int], string]
	h := NameOf[Far[int], int]
	fmt.Println(g(f, "x"), h(f, 1))
	c := Count[int]{}
	fmt.Println(NameOf(c, "s"), NameOf(c, 1), c.n)
}
