// TypeParamCompositeLit guards composite literals whose type is a type parameter: `S{e}` with S ~[]E, as samber/lo's
// PartitionBy writes it, and `M{"a": v}` with M ~map[K]V. An empty literal, and make(M), give an empty value that is
// not nil, for a defined type too.
package main

import "fmt"

type Names []string

type Names2 []int

type Table map[string]int

type Shapes []fmt.Stringer

type Grids [][2]int

func one[S ~[]E, E any](e E) S { return S{e} }

func groups[S ~[]E, E comparable](s S) []S {
	var out []S
	seen := map[E]int{}
	for i := range s {
		if at, ok := seen[s[i]]; ok {
			out[at] = append(out[at], s[i])
		} else {
			seen[s[i]] = len(out)
			out = append(out, S{s[i]})
		}
	}
	return out
}

func empty[S ~[]E, E any]() S { return S{} }

func keyed[S ~[]E, E any](e E) S { return S{2: e, e, 0: e} }

func nested[S ~[]E, E any](a, b E) []S { return []S{{a}, {a, b}, {}} }

func byKey[S ~[]E, E any](e E) map[string]S { return map[string]S{"a": {e}} }

func ptr[S ~[]E, E any](e E) *S { return &S{e, e} }

func ints[S ~[]int]() S { return S{1, 2, 3} }

func table[M ~map[string]V, V any](v V) M { return M{"a": v, "b": v} }

func noTable[M ~map[K]V, K comparable, V any]() M { return M{} }

func tables[M ~map[string]V, V any](v V) []M { return []M{{"n": v}, {}} }

func lines[M ~map[string]S, S ~[]E, E any](a, b E) M {
	return M{
		"one": {a},
		// two of them
		"two": {a, b}, // the second
	}
}

type Dot struct{ id int }

func (d Dot) String() string { return fmt.Sprint("dot", d.id) }

type Ring struct{ id int }

func (r *Ring) String() string { return fmt.Sprint("ring", r.id) }

func shapes[S ~[]fmt.Stringer, M ~map[int]fmt.Stringer, A ~[]any](d Dot, r *Ring) (S, M, A) {
	return S{d, r, nil}, M{1: d, 2: r}, A{1, "s", d, nil}
}

func funcs[S ~[]func(int) int](n int) S {
	return S{
		func(x int) int { return x + n },
		double,
	}
}

func double(x int) int { return 2 * x }

func grids[S ~[][2]int]() S { return S{{1, 2}, {3}} }

// The elements are copies, and a variadic call takes the literal's storage.
func total[S ~[]int](xs ...int) int {
	t := 0
	for _, x := range append(S{100}, xs...) {
		t += x
	}
	return t
}

// The sum of two bytes wraps before it is stored.
func bytesOf[S ~[]byte, M ~map[string]uint8](a, b byte) (S, M) {
	return S{a + b, a * b}, M{"sum": a + b}
}

func made[M ~map[string]int, S ~[]int]() (M, S) {
	m := make(M)
	m["made"] = 1
	return m, make(S, 0)
}

func main() {
	fmt.Printf("%T %v\n", one[Names]("x"), one[Names]("x"))
	fmt.Println(groups([]int{1, 2, 1, 3, 2}), groups(Names{"a", "b", "a"}))
	fmt.Println(empty[[]int]() == nil, empty[Names]() == nil, len(empty[Names]()))
	fmt.Println(keyed[[]int](7), len(keyed[Names]("k")))
	fmt.Println(nested[Names]("p", "q"), nested[[]int](1, 2)[2] == nil)
	fmt.Println(byKey[Names]("z"), *ptr[Names]("w"), ints[[]int]())
	fmt.Printf("%T %v %v\n", table[Table](1), table[Table](1), table[map[string]bool](true))
	m := noTable[Table]()
	m["k"] = 5
	fmt.Println(m, noTable[map[int]int]() == nil)
	fmt.Println(tables[Table](4), tables[Table](4)[1] == nil)
	fmt.Println(lines[map[string]Names]("p", "q"))
	s, sm, a := shapes[Shapes, map[int]fmt.Stringer, []any](Dot{1}, &Ring{2})
	fmt.Println(s[0].String(), s[1].String(), s[2] == nil, sm[1].String(), sm[2].String(), a)
	fmt.Println(funcs[[]func(int) int](10)[0](1), funcs[[]func(int) int](0)[1](21))
	fmt.Println(grids[Grids](), len(grids[Grids]()[1]), total[[]int](1, 2))
	bs, bm := bytesOf[[]byte, map[string]uint8](200, 100)
	fmt.Println(bs, bm)
	mm, ms := made[Table, Names2]()
	fmt.Println(mm, ms == nil, len(ms))
}
