package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }
type Number interface{ ~int | ~float64 }
type C128 complex128
type Text string

type Narrowed interface {
	~complex128 | ~string
	Cplx
}
type Reversed interface {
	Cplx
	~string | ~complex128
}
type Exact interface {
	~complex128 | ~string
	complex128 | C128 | string
	Cplx
}
type IntLike interface {
	~int | ~int64 | ~string
	~int | ~int64 | ~[]byte
}
type Words interface {
	~string | ~int
	~string | ~[]byte
}
type Slices interface {
	~[]int | ~string
	~[]int | ~map[int]int
}
type Shown interface {
	~int | ~string
	~int
	fmt.Stringer
}
type Age int

func (a Age) String() string { return fmt.Sprintf("age %d", int(a)) }

const k = 2

func eq[T Narrowed](v T) bool { return v == 1 || 2i == v || v != v }
func ne[T Reversed](v T) bool { return v != 1 }
func sw[T Exact](v T) string {
	switch v {
	case 1:
		return "one"
	case 2i:
		return "two i"
	}
	return "other"
}
func decl[T Narrowed](v T) (T, bool) {
	var o T = 1
	var p, q T = k, 3i
	return o + p*q, v == o
}
func arith[T Narrowed](v T) T { return v*2 + 1 - v/k }
func conv[T Narrowed]() T     { return T(1) + T(2i) }
func ret[T Narrowed]() T      { return 5 }
func set[T Narrowed](v T) T   { v = 3; v += 1; return -v }

func ints[T IntLike](v T) T                  { v++; return v*2 + T(k)<<3%7 }
func intEq[T IntLike](v T) bool              { return v == 4 }
func words[T Words](v T) (int, string, bool) { return len(v), string(v) + "!", v == "ab" }
func wordAdd[T Words](v T) T                 { return v + "c" }
func sl[T Slices](v T) (int, T)              { v = append(v, 4); return v[0], v[1:] }
func shown[T Shown](v T) string              { return fmt.Sprint(v+1, v.String()) }

func main() {
	fmt.Println(eq(complex(1, 0)), eq(C128(2i)), eq(3i))
	fmt.Println(ne(C128(1)), ne(complex(2, 0)))
	fmt.Println(sw(C128(1)), sw(complex128(2i)), sw(C128(7)))
	fmt.Println(decl(C128(1)))
	fmt.Println(decl(complex128(2)))
	fmt.Println(arith(C128(2i)), conv[C128](), ret[complex128](), set(C128(0)))
	fmt.Println(ints(3), ints(int64(4)), intEq(4), intEq(int64(5)))
	fmt.Println(words(Text("ab")))
	fmt.Println(wordAdd("ab"), wordAdd(Text("z")))
	fmt.Println(sl([]int{1, 2}))
	fmt.Println(shown(Age(3)))
	fmt.Printf("%T %T\n", ret[C128](), wordAdd(Text("z")))
}
