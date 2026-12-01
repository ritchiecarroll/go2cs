package main

import "fmt"

type Box[T any] struct {
	V T
	N int
}

type Pair[KT comparable, VT any] struct {
	K KT
	V VT
}

type Opt[T any] struct {
	v  T
	ok bool
}

func (o Opt[T]) String() string {
	if !o.ok {
		return "None"
	}
	return fmt.Sprintf("Some(%v)", o.v)
}

func main() {
	b := Box[string]{"x", 1}
	fmt.Printf("%v|%+v|%T\n", b, b, b)
	p := Pair[string, []int]{"k", []int{1}}
	fmt.Printf("%v|%+v|%T\n", p, p, p)
	fmt.Printf("%T %T\n", &b, []Box[int]{})
	fmt.Println(Opt[int]{3, true}, Opt[string]{})
	fmt.Printf("%v %s %T\n", Opt[float64]{1.5, true}, Opt[int]{}, Opt[Box[int]]{})
	fmt.Printf("%#v\n", Box[int]{2, 3})
}
