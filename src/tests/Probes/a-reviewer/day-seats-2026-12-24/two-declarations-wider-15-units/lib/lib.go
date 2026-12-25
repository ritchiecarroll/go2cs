// Constraints that embed two or three interfaces which each declare the same method.
package lib

import "fmt"

type One interface {
	A() string
	B() int
}

type Two interface {
	A() string
	C() int
}

type Third interface {
	A() string
	D() int
}

type Narrow interface {
	One
	Two
}

type Three3 interface {
	One
	Two
	Third
}

type Deep interface {
	Narrow
	One
}

type Multi interface {
	M(x int, s ...string) (int, error)
	A() string
}

type Multi2 interface {
	M(x int, s ...string) (int, error)
	C() int
}

type MultiBoth interface {
	Multi
	Multi2
}

type GOne[T any] interface {
	Get() T
	A() string
}

type GTwo[T any] interface {
	Get() T
	Set(v T)
}

type GBoth[T any] interface {
	GOne[T]
	GTwo[T]
}

func CallA[S Narrow](s S) string  { return s.A() + fmt.Sprint(s.B(), s.C()) }
func CallA3[S Three3](s S) string { return s.A() + fmt.Sprint(s.B(), s.C(), s.D()) }
func CallDeep[S Deep](s S) string { return s.A() + fmt.Sprint(s.B()) }
func CallOne[S One](s S) string   { return "1" + s.A() }
func CallTwo[S Two](s S) string   { return "2" + s.A() }
func Hand[S Narrow](s S) string   { return CallOne(s) + CallTwo(s) + CallA(s) }

func CallInline[S interface {
	One
	Two
}](s S) string {
	return s.A() + fmt.Sprint(s.C())
}

func CallM[S MultiBoth](s S) string {
	n, err := s.M(1, "a", "b")
	m, _ := s.M(2)
	return fmt.Sprint(n, err, m, s.A(), s.C())
}

func CallG[T any, S GBoth[T]](s S, v T) string {
	s.Set(v)
	return fmt.Sprint(s.Get(), s.A())
}

func Dyn[S Narrow](s S) string {
	var n Narrow = s
	var o One = n
	var t Two = s
	return n.A() + o.A() + t.A()
}

type Box[S Narrow] struct {
	V     S
	Items []S
}

func (b Box[S]) All() string {
	t := b.V.A()
	for _, v := range b.Items {
		t += v.A()
	}
	return t
}

func (b *Box[S]) Add(s S) { b.Items = append(b.Items, s) }

func NewBox[S Narrow](v S) *Box[S] { return &Box[S]{V: v} }

type OneBox[S One] struct{ V S }

func (b OneBox[S]) A() string { return "ob" + b.V.A() }

func Narrowed[S Narrow](s S) OneBox[S] { return OneBox[S]{s} }

func Each[S Narrow](s ...S) string {
	t := ""
	for _, v := range s {
		t += v.A()
	}
	f := func(v S) string { return v.A() + fmt.Sprint(v.C()) }
	return t + f(s[0])
}
