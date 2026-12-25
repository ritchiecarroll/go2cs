package main

import "fmt"

type Fn func() int
type Fns []func() int
type Box[T any] struct{ v T }
type Boxes []struct{ v int }
type Pair struct{ a, b int }
type Pairs []Pair
type IDs []ID
type ID int
type Ifs []any
type Errs []error

type myErr struct{}

func (myErr) Error() string { return "e" }

func one() int { return 1 }

func main() {
	var fns Fns
	var f Fn = func() int { return 5 }
	var nf Fn
	fns = append(fns, f, nf, one, Fn(one))
	fmt.Println(fns[0](), fns[1] == nil, fns[2](), fns[3](), len(fns))
	var bx Boxes
	b := Box[int]{3}
	bx = append(bx, b, Box[int]{4})
	b.v = 30
	fmt.Println(bx, b)
	var ps Pairs
	p := Pair{1, 2}
	ps = append(ps, p, Pair{3, 4}, struct{ a, b int }{5, 6})
	p.a = 9
	fmt.Println(ps, p)
	var ids IDs
	ids = append(ids, 1, 2+3, ID(4), 'a')
	fmt.Println(ids)
	var ifs Ifs
	ifs = append(ifs, 1, "s", 1+2, nil, 1.5, 'a', true)
	fmt.Printf("%v %T %T %T\n", ifs, ifs[0], ifs[2], ifs[5])
	var es Errs
	es = append(es, myErr{}, nil)
	fmt.Println(es[0], es[1] == nil, len(es))
}
