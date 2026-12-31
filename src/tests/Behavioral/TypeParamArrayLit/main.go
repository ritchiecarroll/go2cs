// An array literal of the type that a type parameter stands for.
package main

import "fmt"

type Pair [2]int
type Hash [4]byte
type Names [3]string
type Grid [2][3]int
type P struct{ X, Y int }
type Points [2]P
type Same = [2]int

func (p Pair) Sum() int { return p[0] + p[1] }

func pair[A ~[2]T, T any](x, y T) A         { return A{x, y} }
func consts[A ~[2]int]() A                  { return A{1, 2} }
func bytes4[A ~[4]byte]() A                 { return A{'x', 'y', 2: 'z'} }
func empty[A ~[2]int]() A                   { return A{} }
func part[A ~[3]string](s string) A         { return A{s} }
func keyed[A ~[3]string]() A                { return A{2: "c", 0: "a"} }
func grid[A ~[2][3]int](n int) A            { return A{{n}, {1: n + 1}} }
func points[A ~[2]P](n int) A               { return A{{n, n}, {Y: n}} }
func elems[A ~[2][]T, T any](v T) A         { return A{{v}, {v, v}} }
func ptrs[A ~[2]*P]() A                     { return A{{1, 2}, nil} }
func anys[A ~[3]any]() A                    { return A{1, "s", nil} }
func exact[A [2]int]() A                    { return A{7, 8} }
func index[A ~[2]T, T any](x, y T, i int) T { return A{x, y}[i] }
func length[A ~[4]byte]() (int, int) {
	n := 0
	for range (A{1}) {
		n++
	}
	return len(A{}), n
}
func equal[A interface {
	~[2]T
	comparable
}, T comparable](x, y T) bool {
	return A{x, y} == A{x, y} && A{x, y} != A{y, x}
}
func local[A ~[2]int]() (A, A) {
	a := A{1, 2}
	b := a
	b[0] = 9
	return a, b
}
func pointer[A ~[2]int](n int) *A {
	p := &A{n, n}
	(*p)[1]++
	return p
}
func inSlice[A ~[2]int]() []A            { return []A{{1, 2}, {3}, A{4, 5}} }
func inMap[A ~[2]int]() map[string]A     { return map[string]A{"a": {1, 2}, "b": {}} }
func inStruct[A ~[2]int]() struct{ V A } { return struct{ V A }{A{3, 4}} }

type holder[A ~[2]T, T any] struct{ v A }

func (h *holder[A, T]) set(x, y T) { h.v = A{x, y} }
func (h holder[A, T]) make(x T) A  { return A{x, x} }

func boxed[A ~[2]int]() any  { return A{5, 6} }
func boxedE[A ~[2]int]() any { return A{} }

// The elements that a literal leaves out, where the element is itself an array.
func first[A ~[2]T, T any](x T) A            { return A{x} }
func second[A ~[2]T, T any](x T) A           { return A{1: x} }
func none[A ~[2]T, T any]() A                { return A{} }
func forward[A ~[2]T, T any](x T) A          { return first[A](x) }
func inFunc[A ~[2]T, T any](x T) A           { return func() A { return A{x} }() }
func inPtrs[A ~[2]T, T any](x T) []*A        { return []*A{{x}} }
func plainPtrs[T any](x T) []*[2]T           { return []*[2]T{{x}} }
func inner[A ~[2][3]T, T any](x T) A         { return A{{x}} }
func ofArray[A ~[2]T, T ~[2]int]() A         { return A{{1}} }
func sliceOf[S ~[]T, T any](x T) S           { return S{2: x} }
func (h holder[A, T]) first(x T) A           { return A{x} }
func (h holder[A, T]) second(x T) A          { return A{1: x} }
func write[A ~[2]T, T ~[2]int](x T, n int) A { a := A{x}; a[1][1] = n; return a }

type nest[A ~[2][2]T, T any] struct{}

func (nest[A, T]) lit(x T) A { return A{{x}} }

// An array that exists keeps its elements' length.
func (h *holder[A, T]) clear()                   { h.v = A{} }
func (h *holder[A, T]) reset(p *A, s []A, a A) A { *p, s[0] = A{}, A{}; a = A{}; return a }
func (h *holder[A, T]) orErr(x T, fail bool) (A, bool) {
	if fail {
		return A{}, false
	}
	return A{x, x}, true
}

func omitted() {
	type cells [2][2]int
	x := [2]int{1, 2}
	fmt.Println(first[[2][2]int](x), second[[2][2]int](x), none[[2][2]int](), len(none[[2][2]int]()[1]))
	fmt.Println(first[cells](x), second[cells](x), none[cells](), none[cells]() == cells{})
	fmt.Println(first[[2]Pair](Pair{3, 4}), none[[2]Pair](), first[[2]*[2]int](&x)[1] == nil)
	fmt.Println(forward[[2][2]int](x), inFunc[[2][2]int](x), *inPtrs[[2][2]int](x)[0], *plainPtrs(x)[0])
	fmt.Println(inner[[2][3][2]int](x), ofArray[[2][2]int](), sliceOf[[][2]int](x), write[[2][2]int](x, 5))
	fmt.Println(first[[2][2][3]int]([2][3]int{{7}}), none[[2][2][3]int]())
	var h holder[[2][2]int, [2]int]
	fmt.Println(h.first(x), h.second(x), len(h.first(x)[1]), h.first(x) == [2][2]int{x})
	h.set(x, x)
	h.clear()
	fmt.Println(h.v, len(h.v[1]), h.v == [2][2]int{})
	h.set(x, x)
	at, in := h.v, [][2][2]int{h.v}
	fmt.Println(h.reset(&at, in, h.v), at, in, h.v)
	_, ok := h.orErr(x, true)
	fmt.Println(ok)
	fmt.Println(h.orErr(x, false))
	var c holder[cells, [2]int]
	fmt.Println(c.first(x), c.second(x))
	fmt.Println(nest[[2][2][2]int, [2]int]{}.lit(x))
}

func main() {
	fmt.Println(pair[[2]int](1, 2), pair[Pair](3, 4).Sum(), pair[[2]string]("a", "b"))
	fmt.Println(consts[Pair](), consts[[2]int](), consts[Same](), bytes4[Hash](), bytes4[[4]byte]())
	fmt.Println(empty[Pair](), empty[[2]int](), len(empty[[2]int]()), len(empty[Pair]()))
	fmt.Printf("%q %q %q %q\n", part[Names]("p"), part[[3]string]("q"), keyed[Names](), keyed[[3]string]())
	fmt.Println(grid[Grid](4), grid[[2][3]int](5), points[Points](6), points[[2]P](7))
	fmt.Println(elems[[2][]int](1), elems[[2][]string]("e"))
	x := ptrs[[2]*P]()
	fmt.Println(*x[0], x[1] == nil, anys[[3]any](), exact[[2]int]())
	fmt.Println(index[Pair](1, 2, 1), index[[2]string]("i", "j", 0))
	fmt.Println(length[Hash]())
	fmt.Println(length[[4]byte]())
	fmt.Println(equal[Pair](1, 2), equal[[2]string]("a", "b"))
	fmt.Println(local[Pair]())
	fmt.Println(local[[2]int]())
	fmt.Println(*pointer[Pair](1), *pointer[[2]int](2))
	fmt.Println(inSlice[Pair](), inSlice[[2]int](), inMap[Pair](), inMap[[2]int](), inStruct[Pair]().V, inStruct[[2]int]().V)
	var h holder[Pair, int]
	h.set(8, 9)
	fmt.Println(h.v, h.make(3))
	k := &holder[[2]string, string]{}
	k.set("s", "t")
	fmt.Println(k.v, k.make("u"))
	fmt.Printf("%T %T %T %T\n", boxed[Pair](), boxed[[2]int](), boxedE[Pair](), boxedE[[2]int]())
	_, ok := boxedE[[2]int]().([2]int)
	fmt.Println(ok, boxedE[[2]int]() == any([2]int{}), boxed[[2]int]() == any([2]int{5, 6}))
	omitted()
	arrayConversions()
}
