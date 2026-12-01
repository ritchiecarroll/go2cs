package main

import "fmt"

type C complex128
type M map[string]complex128
type S struct{ z complex128 }
type Cx interface{ ~complex64 | ~complex128 }

func div[T Cx](a, b T) T { return a / b }
func divAssign[T Cx](a, b T) T { a /= b; return a }
func div128[T complex128](a, b T) T { return a / b }

var gz complex128 = 1

func idx() int { fmt.Println("idx"); return 0 }
func key() string { fmt.Println("key"); return "k" }
func ps(s *S) *S { fmt.Println("ps"); return s }

const z0 = 0.0
const m1 = -1.0
const a1 = 0.1
const b2 = 0.2
const cc = 2 + 3i
const nc = -3.5i

func main() {
	var z, w complex128 = 1, 0
	fmt.Println(z / w)
	fmt.Println(div(z, w), divAssign(z, w), div128(z, w))
	var c64a, c64b complex64 = 1, 0
	fmt.Println(c64a/c64b, div(c64a, c64b))
	x := z
	x /= w
	a := []complex128{1}
	a[idx()] /= w
	m := M{"k": 1}
	m[key()] /= w
	mm := map[string]complex128{"k": 1}
	mm[key()] /= w
	s := &S{1}
	ps(s).z /= w
	p := &z
	*p /= w
	gz /= w
	var cn C = 1
	cn /= C(w)
	fmt.Println(x, a, m, mm, s.z, z, gz, cn, cn/C(w))
	fmt.Println(z/2, 1/z, z/(1+2i))
	var arr [2]complex128
	arr[1] /= z
	var e any = z
	fmt.Println(e.(complex128) / w)

	// float const shapes
	f1 := -0.0
	f2 := -z0
	f3 := z0 * m1
	f4 := 0.0 * -1
	f5 := -(0.0)
	var f6 float32 = -0.0
	f7 := z0 * -1
	f8 := -z0 * 1
	fmt.Println(1/f1, 1/f2, 1/f3, 1/f4, 1/f5, 1/f6, 1/f7, 1/f8)
	fmt.Println(a1+b2 == 0.3, 0.1+0.2 == 0.3, a1+0.2 == 0.3, a1+b2 != 0.3, a1+b2 > 0.3, a1+b2 <= 0.3)
	g := a1 + b2
	h := 0.1 + 0.2
	fmt.Println(g == 0.3, h == 0.3, g, h)
	var f32 float32 = 0.1
	fmt.Println(f32 == 0.1, float32(0.1) == 0.1, float64(float32(0.1)) == 0.1)
	fmt.Println(cc, nc, -cc, -nc, -(1 + 0i), -3.5i, -0i, complex(-0.0, 1), complex(0, -3.5))
	var e2 any = cc
	var e3 any = nc
	fmt.Printf("%T %T %v\n", e2, e3, e3)
	const tc complex64 = -2i
	fmt.Println(tc, complex64(-2i), complex128(-(0 + 2i)))
	fmt.Println(1e-324 == 0, 4.9e-324 == 5e-324, 1e400 > 1e399)
}
