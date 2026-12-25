// Structs declared inside functions, exported and not, that embed an interface directly or below a struct embed.
package main

import "fmt"

type Namer interface{ Name() string }

type N int

func (n N) Name() string   { return fmt.Sprint("N", int(n)) }
func (n N) String() string { return fmt.Sprint("S", int(n)) }

func ReorderModels() string {
	type Dependency struct {
		fmt.Stringer
		n int
	}
	type inner struct{ Namer }
	type Outer struct {
		inner
		Dependency
	}
	d := Dependency{N(1), 2}
	o := Outer{inner{N(3)}, d}
	var s fmt.Stringer = d
	var n Namer = o
	return fmt.Sprint(d.String(), o.Name(), o.String(), s.String(), n.Name(), d.n)
}

func lower() string {
	type Upper struct{ Namer }
	type P struct{ *Upper }
	u := Upper{N(4)}
	p := P{&u}
	var n Namer = p
	return fmt.Sprint(u.Name(), p.Name(), n.Name())
}

type T struct{}

func (T) Method() string {
	type Local struct{ error }
	type Wrap struct{ Local }
	w := Wrap{Local{fmt.Errorf("e%d", 5)}}
	var err error = w
	return fmt.Sprint(w.Error(), err)
}

func Generic[X fmt.Stringer](x X) string {
	type Box struct{ fmt.Stringer }
	b := Box{x}
	return b.String()
}

func main() {
	fmt.Println("01", ReorderModels())
	fmt.Println("02", lower())
	fmt.Println("03", T{}.Method())
	fmt.Println("04", Generic(N(6)))
	f := func() string {
		type InLit struct{ Namer }
		return InLit{N(7)}.Name()
	}
	fmt.Println("05", f())
}
