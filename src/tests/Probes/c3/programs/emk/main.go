package main

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	. "emk/dot"
	"emk/lib"
)

type Namer interface{ Who() string }
type a struct{ lib.Namer }
type b struct{ lib.Alias }
type c struct{ Dotted }
type d struct {
	lib.Gen[int]
	*lib.Has
}
type e struct{ error }
type f struct {
	io.Reader
	io.Writer
	fmt.Stringer
}
type g struct{ sort.Interface }

func (x g) Less(i, j int) bool { return x.Interface.Less(j, i) }

type Self struct{ Namer } // the field and its type have one name
type Outer struct{ Self }
type string2 interface{ String() string }
type low struct {
	string2
	Namer
}
type Type interface{ Type() string }
type HasType struct {
	Type2
	n int
}
type Type2 = Type
type kind struct{}

func (kind) Type() string { return "kind" }

type gen[T Namer] struct {
	Namer
	v T
}
type inner struct{ lib.HasSealed }
type wr struct{ strings.Builder }

func who(n Namer) string     { return n.Who() }
func get(g lib.Gen[int]) int { return g.Get() }
func typ(t Type) string      { return t.Type() }

func main() {
	n := lib.Num(3)
	fmt.Println(who(a{n}), who(&a{n}), who(b{n}), who(&b{n}), who(c{n}), who(&c{n}))
	fmt.Println(get(d{n, &lib.Has{Namer: n}}), get(&d{n, &lib.Has{Namer: n}}), who(d{n, &lib.Has{Namer: lib.Num(4)}}), who(&d{n, &lib.Has{Namer: lib.Num(5)}}))
	var err error = e{errors.New("e")}
	fmt.Println(err, &e{errors.New("p")}, errors.As(err, new(e)))
	w := &strings.Builder{}
	x := f{strings.NewReader("abc"), w, n2{}}
	k, err := io.Copy(&x, x)
	fmt.Println(k, err, w, x, fmt.Sprint(&x))
	s := []int{1, 3, 2}
	sort.Sort(g{sort.IntSlice(s)})
	fmt.Println(s)
	sort.Sort(&g{sort.IntSlice(s)})
	fmt.Println(s)
	fmt.Println(who(Self{n}), who(&Self{n}), who(Outer{Self{n}}), who(&Outer{Self{n}}))
	fmt.Println(low{n2{}, n}, who(low{n2{}, n}), who(&low{n2{}, n}))
	fmt.Println(typ(HasType{kind{}, 1}), typ(&HasType{kind{}, 1}))
	fmt.Println(who(gen[lib.Num]{n, 4}), who(&gen[lib.Num]{n, 4}))
	type loc interface{ Who() string }
	type hasLoc struct{ loc }
	fmt.Println(who(hasLoc{n}), who(&hasLoc{n}))
	fmt.Println(who(struct{ Namer }{n}), who(&struct{ Namer }{n}))
	h := lib.HasGen[int]{Gen: n, Namer: lib.Num(9)}
	fmt.Println(get(h), get(&h), h.Namer.Who())
	m := lib.Mk(io.EOF)
	fmt.Println(who(m), who(&m), error(m), error(&m))
	i := inner{lib.HasSealed{Sealed: lib.Impl{S: "x"}, Extra: n}}
	fmt.Println(lib.Open(i), lib.Open(&i), lib.Open(i.HasSealed), lib.Open(&i.HasSealed))
	defer func() { fmt.Println("nil:", recover() != nil) }()
	fmt.Println(who(a{}))
}

type n2 struct{}

func (n2) String() string { return "n2" }
