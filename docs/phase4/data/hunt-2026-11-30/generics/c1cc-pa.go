package main

import (
	"fmt"
	"strings"
)

type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

type Tag string

func (t Tag) String() string { return "tag:" + string(t) }

type Stringer interface {
	~string
	String() string
}

// a: an inline constraint with the same two elements
func inline[T interface {
	~string
	String() string
}](t T) string {
	return t.String() + "|" + string(t)
}

// b: a constraint that embeds the named one and adds a method
type Sized interface {
	Stringer
	Size() int
}

func (m Mode) Size() int { return len(m) }

func sized[T Sized](t T) string { return fmt.Sprint(t.String(), t.Size(), len(t)) }

// c: a generic type over the constraint, with a method
type Box[T Stringer] struct{ v T }

func (b Box[T]) Show() string { return b.v.String() + "+" + string(b.v) }

// d: the ~string surface: range, comparison with a constant, a constant conversion, a switch, a map key
func surface[T Stringer](t T) string {
	n := 0
	for range t {
		n++
	}
	for i := 0; i < len(t); i++ {
		n += int(t[i])
	}
	eq := t == "on"
	c := T("lit")
	up := strings.ToUpper(string(t))
	m := map[T]int{t: 1}
	k := ""
	switch t {
	case "on":
		k = "is-on"
	default:
		k = "other"
	}
	return fmt.Sprint(n, eq, c.String(), up, m[t], k, t+"!", t[:1])
}

// e: T handed to an interface inside the body
func asIface[T Stringer](t T) string {
	var s fmt.Stringer = t
	var a any = t
	_, ok := a.(fmt.Stringer)
	return s.String() + fmt.Sprint(ok)
}

// f: explicit instantiation, a function value, two implementers
func show[T Stringer](t T) string { return t.String() }

// g: a slice of T and a variadic
func all[T Stringer](ts ...T) string {
	out := ""
	for _, t := range ts {
		out += t.String() + ";"
	}
	return out
}

// h: an alias of the constraint
type S2 = Stringer

func viaAlias[T S2](t T) string { return t.String() }

func main() {
	fmt.Println(inline(Mode("a")))
	fmt.Println(sized(Mode("abc")))
	fmt.Println(Box[Mode]{v: "x"}.Show(), Box[Tag]{v: "y"}.Show())
	fmt.Println(surface(Mode("on")), surface(Tag("zz")))
	fmt.Println(asIface(Mode("q")))
	f := show[Tag]
	fmt.Println(show[Mode]("m"), f("t"))
	fmt.Println(all(Mode("1"), Mode("2")), all[Tag]())
	fmt.Println(viaAlias(Tag("al")))
}
