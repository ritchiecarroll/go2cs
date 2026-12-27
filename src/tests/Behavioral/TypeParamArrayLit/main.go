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

	arrayConversions()
}
