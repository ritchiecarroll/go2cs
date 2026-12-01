package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }
type Number interface{ ~int | ~int8 | ~float64 }
type MyC complex128

type Box[T Cplx] struct{ V T }

func (b *Box[T]) Set(v T) { b.V = v }

func declNum[T Number](v T) bool { var o T = 1; return v == o }
func declVal[T Cplx](v, w T) bool { var o T = w; return v == o }
func declConst[T Cplx](v T) bool { var o T = 1; return v == o }
func declTwo[T Cplx](v T) bool { var a, b T = v, 1; return a == b }
func zeroAssign[T Cplx](v T) bool { var o T; o = 1; return v == o }
func tupleAssign[T Cplx](v T) bool { a, b := v, v; a, b = 1, 2i; return a == b }
func ret[T Cplx]() T { return 1 }
func retNamed[T Cplx]() (r T) { r = 1; return }
func arg[T Cplx](v T) bool { return declVal(v, 1) }
func lit[T Cplx](v T) bool { s := []T{1, v}; return s[0] == v }
func arr[T Cplx](v T) bool { a := [2]T{1, 1}; return a == [2]T{v, v} }
func mp[T Cplx](v T) bool { m := map[string]T{"a": 1}; return m["a"] == v }
func key[T Cplx](v T) bool { m := map[T]int{v: 1}; return m[1] == 1 }
func send[T Cplx](v T) bool { ch := make(chan T, 1); ch <- 1; return <-ch == v }
func box[T Cplx](v T) bool { b := Box[T]{V: 1}; b.Set(1); return b.V == v }
func anys[T Cplx](v T) bool { var o T = v; xs := []any{o, v}; return xs[0] == xs[1] }
func clos[T Cplx](v T) bool { f := func(x T) bool { return x == v }; return f(1) }
func app[T Cplx](v T) bool { s := append([]T{}, 1); return s[0] == v }
func conv[T Cplx](v T) bool { return v == T(1) }
func convAny[T Cplx](v T) bool { var a any = T(1); return a == any(v) }
func rng[T Cplx](v T) int { n := 0; for _, x := range []T{v} { if x == v { n++ } }; return n }
func varBlock[T Cplx](v T) bool {
	var (
		p T = 2
		q   = v
	)
	return p == q
}
func ifInit[T Cplx](v T) bool { if o := v; o == v { return true }; return false }
func swInit[T Cplx](v T) int { switch o := v; o { case v: return 1 }; return 0 }
func swTagless[T Cplx](v T) int { switch { case v == v: return 1 }; return 0 }
func idx[T Cplx](v T) bool { s := []T{v}; s[0] = 1; return s[0] == v }
func field[T Cplx](v T) bool { b := Box[T]{}; b.V = 1; return b.V == v }
func ptr[T Cplx](v T) bool { p := &v; *p = 1; return *p == v }
func opAssign[T Cplx](v T) T { v += 1; v *= 2; return v }
func incdec[T Cplx](v T) T { v++; return v }

func main() {
	fmt.Println(declNum(1), declNum(2.0), declVal(complex(1, 0), complex(1, 0)), declVal(MyC(1), MyC(2)))
	fmt.Println(declConst(complex(1, 0)), declTwo(complex64(1)), zeroAssign(MyC(1)), tupleAssign(complex(0, 0)))
	fmt.Println(ret[complex128](), retNamed[MyC](), arg(complex(1, 0)), lit(complex(1, 0)), arr(complex64(1)), mp(MyC(1)), key(complex(1, 0)))
	fmt.Println(send(complex(1, 0)), box(MyC(1)), anys(complex(2, 1)), clos(complex(1, 0)), app(complex64(1)), conv(MyC(1)), convAny(complex(1, 0)))
	fmt.Println(rng(1i), varBlock(complex(2, 0)), ifInit(1i), swInit(1i), swTagless(1i), idx(complex(1, 0)), field(MyC(1)), ptr(complex(3, 0)))
	fmt.Println(opAssign(complex(1, 1)), incdec(MyC(1i)))
}
