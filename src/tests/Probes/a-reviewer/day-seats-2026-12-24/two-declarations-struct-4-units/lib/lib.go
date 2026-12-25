// A generic struct over a constraint whose two embedded interfaces both declare A.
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

type Narrow interface {
	One
	Two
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
	return t + fmt.Sprint(b.V.B(), b.V.C())
}

func (b *Box[S]) Add(s S) { b.Items = append(b.Items, s) }

func NewBox[S Narrow](v S) *Box[S] { return &Box[S]{V: v} }

func CallA[S Narrow](s S) string { return s.A() + fmt.Sprint(s.B(), s.C()) }
