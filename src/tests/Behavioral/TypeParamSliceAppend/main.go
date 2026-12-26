package main

import (
	"errors"
	"fmt"
	"slices"
)

type Name string
type Num int
type Mark bool
type Pair struct{ A, B int }
type Row []int
type Named []any
type Texts []string
type Strs interface{ ~[]any }
type Op func(int) int
type Shower interface{ Show() string }
type Val struct{ n int }

func (v Val) Show() string { return fmt.Sprint("val ", v.n) }

type Ptr struct{ n int }

func (p *Ptr) Show() string {
	if p == nil {
		return "ptr nil"
	}
	return fmt.Sprint("ptr ", p.n)
}

const named = "named"
const big = 1 << 40

func constants[S ~[]any](s S) S {
	s = append(s, "x")
	s = append(s, 1, 2.5, 'r', true, 1i, named, big, "a"+"b", "")
	return append(s, nil)
}

func variables[S ~[]any](s S, b byte, str string, n Name, m Num, f float32, p Pair, r Row, e error, sh Shower) S {
	s = append(s, b, str)
	s = append(s, n, m, f, p)
	s = append(s, r)
	s = append(s, e, sh)
	s = append(s, [2]int{1, 2}, []string{"q"}, map[string]int{"k": 1}, struct{ X int }{3})
	return append(s, any("already"))
}

func pointers[S ~[]any](s S, p *Pair, q *Ptr, sl []int, m map[int]int, c chan int, f func() int) S {
	s = append(s, p)
	s = append(s, q, sl)
	return append(s, m, c, f)
}

func ofT[S ~[]any, T any](s S, v T, p *T) S { return append(s, v, p, []T{v}) }

func viaNamed[S Strs](s S) S { return append(s, "strs", 7) }

func shows[S ~[]Shower](s S, v Val, p *Ptr) S {
	s = append(s, v)
	s = append(s, p, v)
	s = append(s, &Ptr{9}, Val{8})
	return append(s, nil)
}

func errs[S ~[]error](s S, e error) S { return append(s, e, errors.New("new"), nil) }

func nilPtr[S ~[]*Pair](s S) S            { return append(append(s, nil), nil, &Pair{1, 2}) }
func nilSlice[S ~[][]int](s S) S          { return append(append(s, nil), []int{1}, nil) }
func nilMap[S ~[]map[string]int](s S) S   { return append(s, nil) }
func nilFunc[S ~[]func() int](s S) S      { return append(s, nil, func() int { return 4 }) }
func nilE[S ~[]*E, E any](s S, e *E) S    { return append(append(s, nil), e) }
func rows[S ~[]Row](s S, plain []int) S   { return append(s, plain, []int{5}, nil) }
func ops[S ~[]Op](s S, f func(int) int) S { return append(s, f, func(x int) int { return x * 3 }) }
func nums[S ~[]Num](s S, n Num) S         { return append(s, 1, n, 1<<3) }
func f32s[S ~[]float32](s S) S            { return append(s, 1, 2.5) }
func names[S ~[]Name](s S) S              { return append(s, "a", "", named, "b"+"c") }
func strs[S ~[]string](s S, t string) S {
	return append(append(append(s, "p", "q"), t, "r", ""), "a"+"b", named)
}
func flags[S ~[]bool](s S, n int) S { return append(s, true, n > 2, !(n > 2)) }
func marks[S ~[]Mark](s S, n int) S { return append(s, true, n > 2) }
func arrays[S ~[][2]int](s S) S {
	a := [2]int{1, 2}
	s = append(s, a, a)
	a[0] = 9
	return s
}
func elems[S ~[]E, E any](s S, e E) S              { return append(s, e, e) }
func constE[S ~[]E, E ~int | ~float64](s S, e E) S { return append(s, 3, e) }
func inExpr[S ~[]any](s S) int                     { return len(append(s, "x", 1)) }

func types(xs []any) {
	for i, x := range xs {
		if _, isFunc := x.(func() int); isFunc {
			fmt.Printf("  %d %T\n", i, x)
			continue
		}
		if _, isChan := x.(chan int); isChan {
			fmt.Printf("  %d %T nil=%v\n", i, x, x == nil)
			continue
		}
		fmt.Printf("  %d %T %v nil=%v\n", i, x, x, x == nil)
	}
}

func main() {
	types(constants([]any{}))
	types(constants(Named{}))
	types(variables([]any{}, 1, "s", "n", 4, 1.5, Pair{1, 2}, Row{3}, errors.New("e"), Val{1}))
	types(variables(Named{}, 1, "s", "n", 4, 1.5, Pair{1, 2}, Row{3}, nil, nil))
	fmt.Printf("%T\n", variables(Named{}, 1, "s", "n", 4, 1.5, Pair{1, 2}, Row{3}, nil, nil))
	pp := pointers([]any{}, nil, nil, nil, nil, nil, nil)
	for i, x := range pp {
		fmt.Printf("  %d %T nil=%v\n", i, x, x == nil)
	}
	types(pointers(Named{}, &Pair{1, 2}, nil, []int{1}, map[int]int{1: 2}, make(chan int), func() int { return 1 })[2:4])
	o := ofT(Named{}, "five", nil)
	fmt.Printf("%T %T %T %v\n", o[0], o[1], o[2], o[1] == nil)
	x := new(string)
	*x = "deep"
	o = ofT(o, "z", x)
	*x = "changed"
	fmt.Println(o[3], *o[4].(*string), o[5])
	types(viaNamed(Named{}))
	for _, s := range shows([]Shower{}, Val{1}, nil) {
		if s == nil {
			fmt.Println("nil shower")
			continue
		}
		fmt.Printf("%T %s\n", s, s.Show())
	}
	fmt.Println(errs([]error{}, errors.New("a")))
	fmt.Println(len(nilPtr([]*Pair{})), len(nilSlice([][]int{})), len(nilMap([]map[string]int{})), len(nilFunc([]func() int{})), len(nilE([]*int{}, new(int))))
	rs := rows([]Row{}, []int{1, 2})
	fmt.Println(rs, rs[2] == nil)
	fmt.Println(ops([]Op{}, func(x int) int { return x + 1 })[0](4), ops([]Op{}, nil)[1](4))
	fmt.Println(nums([]Num{}, 5), f32s([]float32{}), names([]Name{}), arrays([][2]int{}))
	fmt.Println(strs([]string{}, "t"), strs(Texts{}, "t"), flags([]bool{}, 3), marks([]Mark{}, 1))
	fmt.Println(elems([]any{}, any("e")), elems([]string{}, "f"), constE([]float64{}, 1.5), constE([]Num{}, 2))
	fmt.Println(inExpr([]any{1}))
	fmt.Println(slices.Contains([]any{"z", 1}, "z"), slices.Index([]any{"z", 1, true}, true), slices.Index([]any{"z", 1}, 1), slices.Contains([]any{"z"}, "q"))
	fmt.Println(slices.Insert([]any{"z"}, 0, "a", 1), slices.Insert([]Shower{}, 0, Shower(Val{2})))
}
