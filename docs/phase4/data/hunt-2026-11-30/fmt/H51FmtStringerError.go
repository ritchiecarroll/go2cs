package main

import (
	"errors"
	"fmt"
)

type V struct{ X int }

func (v V) String() string { return fmt.Sprintf("V<%d>", v.X) }

type P struct{ X int }

func (p *P) String() string { return fmt.Sprintf("P<%d>", p.X) }

type E struct{ msg string }

func (e E) Error() string { return "E:" + e.msg }

type Both struct{}

func (Both) String() string { return "stringer" }
func (Both) Error() string  { return "error" }

func main() {
	v := V{1}
	p := P{2}
	fmt.Println(v, &v, p, &p)
	fmt.Printf("%v %s %d %+v %#v\n", v, v, v, v, v)
	fmt.Printf("%v %v\n", []V{{1}, {2}}, []*P{{3}})
	fmt.Println(E{"bad"}, Both{})
	err := fmt.Errorf("wrap: %w", E{"inner"})
	fmt.Println(err, errors.Unwrap(err))
	var ps *P
	fmt.Println(ps)
	fmt.Printf("%v|%s|%d\n", map[V]int{{1}: 1}, []any{v, p}, v)
}
